/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package geneos

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
	"github.com/itrs-group/cordial/pkg/rest"
)

const defaultURL = "https://resources.itrsgroup.com/download/latest/"

// downloadTimeout returns the timeout for downloads, which is the
// `download.timeout` setting, or the environment variable
// `ITRS_DOWNLOAD_TIMEOUT`, as a duration, or 60 seconds if not set. See
// [newDownloadClient] for how it is used.
func downloadTimeout(cf *config.Config) time.Duration {
	if cf == nil {
		cf = config.Global()
	}
	return config.Get[time.Duration](cf, cf.Join("download", "timeout"), config.DefaultValue(60*time.Second))
}

// newDownloadClient returns an HTTP client for downloads that limits
// the time to connect and to receive the response headers to timeout,
// but not the total time to read the response body so that large
// archives can be downloaded on slow connections.
//
// Instead the time that a read of the response body waits for data is
// limited to timeout, so that a transfer that stalls fails with an
// error, while one that is progressing, however slowly, does not. A
// timeout of zero or less disables all of these limits.
//
// A redirect to another origin than the one requested does not send
// the Authorization header or the headers named in headers, which are
// the user's extra headers and may be tokens, a redirect from https to
// http is refused, and so is one that would send a request body, such
// as a login, to the other origin.
func newDownloadClient(timeout time.Duration, headers ...string) *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}).DialContext
	t.TLSHandshakeTimeout = timeout
	t.ResponseHeaderTimeout = timeout
	c := &http.Client{Transport: &idleTimeoutTransport{base: t, idle: timeout}}
	rest.RefuseBodyRedirects(c)
	rest.SameOriginRedirects(c, nil, headers...)
	return c
}

// headerNames returns the names from a list of NAME=VALUE headers
func headerNames(headers []string) (names []string) {
	for _, h := range headers {
		if name, _, found := strings.Cut(h, "="); found {
			names = append(names, name)
		}
	}
	return
}

// idleTimeoutTransport is a [http.RoundTripper] that fails the reading
// of a response body that does not receive any data for idle.
type idleTimeoutTransport struct {
	base http.RoundTripper
	idle time.Duration
}

func (t *idleTimeoutTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	if t.idle <= 0 {
		return t.base.RoundTrip(req)
	}

	// cancelling the context of the request is the only way to stop a
	// read of the body that is blocked
	ctx, cancel := context.WithCancel(req.Context())
	if resp, err = t.base.RoundTrip(req.WithContext(ctx)); err != nil {
		cancel()
		return
	}

	body := &idleTimeoutBody{ReadCloser: resp.Body, idle: t.idle, cancel: cancel}
	body.timer = time.AfterFunc(t.idle, func() {
		body.stalled.Store(true)
		cancel()
	})
	body.timer.Stop()
	resp.Body = body
	return
}

// idleTimeoutBody is a response body where each read has to receive
// some data, or fail, within idle. The time spent outside of a read,
// for example while the caller writes the data to disk, does not count.
type idleTimeoutBody struct {
	io.ReadCloser
	idle    time.Duration
	timer   *time.Timer
	cancel  context.CancelFunc
	stalled atomic.Bool
}

// errDownloadStalled is the error returned when no data is received for
// the idle time. It matches [os.ErrDeadlineExceeded].
type errDownloadStalled struct {
	idle time.Duration
}

func (e errDownloadStalled) Error() string {
	return fmt.Sprintf("download stalled: no data received for %s", e.idle)
}

func (e errDownloadStalled) Is(target error) bool {
	return target == os.ErrDeadlineExceeded
}

func (e errDownloadStalled) Timeout() bool { return true }

func (b *idleTimeoutBody) Read(p []byte) (n int, err error) {
	b.timer.Reset(b.idle)
	n, err = b.ReadCloser.Read(p)
	b.timer.Stop()
	if err != nil && err != io.EOF && b.stalled.Load() {
		err = errDownloadStalled{b.idle}
	}
	return
}

func (b *idleTimeoutBody) Close() error {
	b.timer.Stop()
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

// FilenameFromHTTPResp decodes and returns the filename from the
// HTTP(S) request. It tried to extract the filename from the
// COntent-Disposition header and if that fails returns the basename of
// the URL Path. The filename from the server is untrusted and only the
// final element of any path is used.
func FilenameFromHTTPResp(resp *http.Response, u *url.URL) (filename string, err error) {
	cd, ok := resp.Header[http.CanonicalHeaderKey("content-disposition")]
	if !ok && resp.Request.Response != nil {
		cd, ok = resp.Request.Response.Header[http.CanonicalHeaderKey("content-disposition")]
	}
	if ok {
		_, params, err := mime.ParseMediaType(cd[0])
		if err == nil {
			if f, ok := params["filename"]; ok {
				filename = safeFilename(f)
			}
		}
	}

	// if no content-disposition, or it is not usable, then grab the
	// path from the response URL
	if filename == "" {
		if filename, err = CleanRelativePath(path.Base(u.Path)); err != nil {
			return
		}
	}
	return
}

// safeFilename returns the final element of name, treating both '/' and
// '\' as separators, or an empty string if that is not a plain,
// local file name.
func safeFilename(name string) string {
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	if name == "" || name == "." || name == ".." || !filepath.IsLocal(name) {
		return ""
	}
	return name
}

// ReadAll opens and, if successful, reads the contents of the source
// passed, returning a byte slice of the contents or an error. source
// can be a local file or a URL. While ReadAll calls the internal
// openSourceFile(), no options are supported
func ReadAll(source string) (b []byte, err error) {
	var from io.ReadCloser
	from, _, _, err = openSource(source)
	if err != nil {
		return
	}
	defer from.Close()
	return io.ReadAll(from)
}

// openSource returns an io.ReadCloser and the base filename for the
// given source. The source can be a `https` or `http` URL, an `sftp`
// URL (including directories) or a path to a file or '-' for STDIN.
//
// `http` and `https` URLs are parsed and fetched with the `http.Get`
// function and so support proxies and basic authentication as supported
// by the http package.
//
// `sftp` URLs are parsed and fetched using the cordial `pkg/host` package.
//
// As a special case, if the file path begins '~/' then it is relative
// to the home directory of the calling user, otherwise it is opened
// relative to the working directory of the process. If passed the
// option `geneos.Homedir()` then this is used instead of the calling
// user's home directory
//
// If source is a path to a directory then `geneos.ErrIsADirectory` is
// returned. If any other stage fails then err is returned from the
// underlying package.
func openSource(source string, options ...GeneosOption) (from io.ReadCloser, filename string, filesize int64, err error) {
	opts := evalOptions(options...)

	filesize = -1 // unknown

	switch {
	case IsURL(source):
		u, err2 := url.ParseRequestURI(source)
		if err2 != nil {
			return nil, "", -1, err2
		}

		switch u.Scheme {
		case "http", "https":

			var req *http.Request
			var resp *http.Response

			client := newDownloadClient(downloadTimeout(nil), headerNames(opts.headers)...)

			req, err = http.NewRequest("GET", source, nil)
			if err != nil {
				return nil, "", -1, err
			}

			// add any headers
			for _, h := range opts.headers {
				name, value, found := strings.Cut(h, "=")
				if found {
					req.Header.Add(name, value)
				}
			}
			req1 := req.Clone(req.Context())
			resp, err = client.Do(req1)
			if err != nil {
				return
			}

			// only use auth if required
			if resp.StatusCode == 401 || resp.StatusCode == 403 {
				if opts.username != "" {
					resp.Body.Close()
					req2 := req.Clone(req.Context())
					pw := opts.password
					req2.SetBasicAuth(opts.username, string(pw))
					if resp, err = client.Do(req2); err != nil {
						return
					}
				}
			}

			if resp.StatusCode > 299 {
				resp.Body.Close()
				return nil, "", -1, fmt.Errorf("server returned %s for %q", resp.Status, source)
			}

			filename, err = FilenameFromHTTPResp(resp, resp.Request.URL)
			if err != nil {
				resp.Body.Close()
				return nil, "", -1, err
			}
			from = resp.Body
			filesize = resp.ContentLength
		case "sftp":
			// use the SSHRemote implementation to open the source. If
			// it's a directory then scan for matching releases
			port, err := strconv.Atoi(u.Port())
			if err != nil {
				port = 22
			}
			password, _ := u.User.Password()
			h := host.NewSSHRemote(
				u.Host,
				host.Hostname(u.Hostname()),
				host.Username(u.User.Username()), // username is the login name for the remote host
				host.Password([]byte(password)),  // password is the login password for the remote host
				host.Port(uint16(port)),
			)
			p := strings.TrimPrefix(u.Path, "/")
			s, err := h.Stat(p)
			if err != nil {
				return nil, "", -1, err
			}
			if s.IsDir() {
				// scan dir, later
				return nil, "", -1, fmt.Errorf("source is a directory, scanning for matching releases is not yet implemented")
			} else {
				from, err = h.Open(p)
				if err != nil {
					return nil, "", -1, err
				}
				filename = path.Base(p)
				filesize = s.Size()
			}
		default:
			return nil, "", -1, fmt.Errorf("unsupported URL scheme %q", u.Scheme)
		}
	case source == "-":
		from = os.Stdin
		filename = "STDIN"
	default:
		var s os.FileInfo
		source = config.ResolveHome(source)
		log.Debug("looking at source", slog.String("src", source))
		s, err = os.Stat(source)
		if err != nil {
			log.Debug("error stat-ing source", slog.String("src", source), slog.Any("error", err))
			return nil, "", -1, err
		}
		if s.IsDir() {
			return nil, "", -1, ErrIsADirectory
		}
		source, _ = filepath.Abs(source)
		source = filepath.ToSlash(source)
		from, err = os.Open(source)
		filename = path.Base(source)
		filesize = s.Size()
	}
	return
}
