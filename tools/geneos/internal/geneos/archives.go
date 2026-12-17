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
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type downloadauth struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type dirtime struct {
	Name     string
	Modified time.Time
}

// errArchiveMismatch is returned when an archive is for a different
// component to the one being installed. Callers that try several
// component types in turn can skip it.
var errArchiveMismatch = fmt.Errorf("component mismatch: %w", ErrInvalidArgs)

var osMap = map[string]string{
	"amd64":   "x64",
	"x86_64":  "x64",
	"x64":     "x64",
	"arm64":   "aarch64",
	"aarch64": "aarch64",
}

// ValidArch returns true if arch is a recognised CPU architecture name
// for downloads.
func ValidArch(arch string) bool {
	_, ok := osMap[arch]
	return ok
}

// archiveCopiedFromCache is the size returned by OpenArchive, for a
// download to a directory, when the archive was copied from the download
// cache and not fetched from the download site.
const archiveCopiedFromCache = -2

// OpenArchive locates and returns an io.ReadCloser for an archive for
// the component ct.
//
// Options to control behaviour are passed as PackageOptions.
//
// If no options are set then the "latest" release from the ITRS
// releases web site is downloaded and returned using stored
// credentials. The source of the archive is given as an option.
//
// The order of precedence for options is:
//
// LocalOnly()
// DownloadOnly()
func OpenArchive(h *Host, ct *Component, options ...GeneosOption) (body io.ReadCloser, filename string, filesize int64, err error) {
	var resp *http.Response

	opts := evalOptions(options...)

	if opts.format != "" && !opts.downloadonly {
		return nil, "", 0, fmt.Errorf("%w: %s packages can only be downloaded, not installed", ErrInvalidArgs, opts.format)
	}

	if !opts.downloadonly {
		// try to open the given source directly first, if it exists and
		// is not a directory then return it

		log.Debug("source", slog.String("src", opts.source))
		body, filename, filesize, err = openSource(opts.source, options...)
		if err == nil {
			log.Debug("source opened, returning")
			return
		}
		if !errors.Is(err, ErrIsADirectory) && (opts.localOnly || opts.source != filepath.Join(LocalRoot(), "packages", "downloads")) {
			return
		}
		if IsDir(opts.source) && opts.source != filepath.Join(LocalRoot(), "packages", "downloads") {
			log.Debug("source is a directory, and not the download cache, so setting local directory search flag")
			opts.localOnly = true
		}
	}

	if opts.localOnly {
		// archive directory is local only
		if opts.version == "latest" {
			opts.version = ""
		}
		// matching rules for local files
		var archives []string
		archives, err = LocalArchives(ct, options...)
		if err != nil {
			log.Error("error retrieving local archives", slog.Any("error", err))
			return
		}
		log.Debug("local archives found", slog.Any("archives", archives))
		// filter list of archives by version
		archives = slices.DeleteFunc(archives, func(n string) bool {
			var ctMatch bool
			if ct.DownloadInfix != "" {
				ctMatch = strings.HasPrefix(n, "geneos-"+ct.DownloadInfix+"-") ||
					strings.HasPrefix(n, "geneos-"+ct.DownloadInfix) ||
					strings.HasPrefix(n, ct.DownloadInfix+"-")
			} else {
				normct := ParseComponent(ct.Name)
				check := normct.String()
				ctMatch = strings.HasPrefix(n, check+"-") ||
					strings.HasPrefix(n, "geneos-"+check+"-")
			}

			if opts.version != "" {
				return !ctMatch || !strings.Contains(n, opts.version)
			}

			return !ctMatch
		})
		log.Debug("archives (filtered by version)", slog.String("version", opts.version), slog.Any("archives", archives))
		if opts.variant != "" {
			archives = slices.DeleteFunc(archives, func(n string) bool {
				return !ArchiveIsVariant(ct, n, opts.variant)
			})
			log.Debug("archives (filtered by variant)", slog.String("variant", opts.variant), slog.Any("archives", archives))
		}
		if len(archives) > 0 {
			filename = archives[len(archives)-1]
		}

		if filename == "" {
			err = fmt.Errorf("local installation selected but no suitable file found for %s (%w)", ct, fs.ErrNotExist)
			return
		}
		var f io.ReadSeekCloser
		fp := filepath.Join(opts.source, filename)
		if f, err = LOCAL.Open(fp); err != nil {
			err = fmt.Errorf("local installation selected but no suitable file found for %s (%w)", ct, err)
			return
		}
		body = f

		var s fs.FileInfo
		s, err = LOCAL.Stat(fp)
		if err != nil {
			f.Close()
			body = nil
			return
		}
		filesize = s.Size()
		return
	}

	// else try one of the built-in download methods
	if filename, resp, err = openRemoteArchive(ct, options...); err != nil {
		return
	}

	ctFromFile, version, platform, _, _ := FilenameToComponentVersion(ct, filename)
	if platform != "" {
		version += "+" + platform
	}
	basedir := h.PathTo("packages", ctFromFile.String(), version)

	// an installed release only matters for an install; a request to
	// download to a directory must still produce the archive there
	if !opts.downloadonly {
		if _, err = h.Stat(basedir); err == nil {
			resp.Body.Close()
			return nil, filename, 0, fs.ErrExist
		}
	}

	LOCAL.MkdirAll(opts.source, 0775)
	archivePath := filepath.Join(opts.source, filename)
	s, err := LOCAL.Stat(archivePath)
	if err == nil && s.Size() == resp.ContentLength {
		if f, err := LOCAL.Open(archivePath); err == nil {
			log.Debug("not downloading, file with same size already exists", slog.String("file", archivePath))
			resp.Body.Close()
			return f, filename, -1, nil
		}
	}

	// when downloading to a directory other than the download cache,
	// copy an archive of the same size from the cache instead of
	// fetching it again
	if opts.downloadonly {
		if f, ok := copyFromDownloadCache(filename, archivePath, resp.ContentLength); ok {
			resp.Body.Close()
			return f, filename, archiveCopiedFromCache, nil
		}
	}

	filesize = resp.ContentLength

	// transient download
	if opts.nosave {
		err = nil
		body = resp.Body
		return
	}

	// ensure destination directory exists
	if err = LOCAL.MkdirAll(opts.source, 0775); err != nil {
		log.Error("cannot create directory for archive", slog.String("directory", opts.source), slog.Any("error", err))
		return
	}

	// save the archive to a hidden temporary file and only rename it
	// into place once complete, so a failed download is never mistaken
	// for a valid local archive later
	defer resp.Body.Close()
	var w *os.File
	w, err = os.CreateTemp(opts.source, ".download-*")
	if err != nil {
		return
	}
	tmpPath := w.Name()
	defer func() {
		if err != nil {
			w.Close()
			os.Remove(tmpPath)
		}
	}()

	bar, isterm := getbar(os.Stdout, filename, resp.ContentLength)
	_, err = io.Copy(io.MultiWriter(w, bar), resp.Body)
	if !isterm {
		fmt.Println(bar.String())
	}
	bar.Close()
	if err != nil {
		return
	}
	if err = w.Close(); err != nil {
		return
	}
	if err = os.Chmod(tmpPath, 0664); err != nil {
		return
	}
	if err = os.Rename(tmpPath, archivePath); err != nil {
		return
	}

	body, err = os.Open(archivePath)
	return
}

func withDownloadTimeoutHint(err error) error {
	if err == nil {
		return nil
	}

	if timeoutErr, ok := errors.AsType[net.Error](err); !errors.Is(err, context.DeadlineExceeded) &&
		!errors.Is(err, os.ErrDeadlineExceeded) &&
		(!ok || !timeoutErr.Timeout()) {
		return err
	}

	return fmt.Errorf("%w; temporarily increase the timeout with ITRS_DOWNLOAD_TIMEOUT=5m", err)
}

// unarchive unpacks the gzipped archive passed as an io.Reader on the
// host given for the component. If there is an error then the caller
// must close the io.Reader
func unarchive(h *Host, ct *Component, archive io.Reader, filename string, filesize int64, options ...GeneosOption) (dest string, err error) {
	var version, platform, suffix string

	opts := evalOptions(options...)

	if opts.overrideVersion == "" {
		var ctFromFile *Component
		ctFromFile, version, platform, suffix, err = FilenameToComponentVersion(ct, filename)
		if err != nil {
			return
		}
		if platform != "" {
			version += "+" + platform
		}
		log.Debug("ctFromFile", slog.Any("ctFromFile", ctFromFile), slog.String("version", version), slog.String("platform", platform), slog.String("suffix", suffix))
		if ctFromFile == nil {
			ctFromFile = &RootComponent
		}
		// check the component in the filename
		// special handling for SANs
		switch ct.Name {
		// XXX abstract this
		// components that use other components... i.e. netprobes
		case RootComponentName, "san", "floating", "ca3":
			ct = ctFromFile
		case ctFromFile.Name:
			break
		default:
			// mismatch
			log.Debug("component type and archive mismatch", slog.String("filename", filename), slog.String("expected", ct.String()))
			err = fmt.Errorf("archive %q is for %s, not %s: %w", filename, ctFromFile, ct, errArchiveMismatch)
			return
		}
	} else {
		ct, version, err = OverrideToComponentVersion(opts.overrideVersion)
		if err != nil {
			return "", err
		}

		// grab suffix
		suffix = strings.TrimPrefix(filepath.Ext(filename), ".")
	}

	// unarchive in non-parent package dir, e.g. fa2 not netprobe
	basedir := h.PathTo("packages", ct.String(), version)
	log.Debug("basedir", slog.String("basedir", basedir), slog.String("ct", ct.String()), slog.String("version", version), slog.String("suffix", suffix))
	if _, err = h.Stat(basedir); err == nil {
		return h.HostPath(basedir), fs.ErrExist
	}

	// unpack into a hidden staging directory and rename it into place
	// only when complete, so that a failed or interrupted install never
	// leaves a partial release that later looks like it is installed
	finaldir := basedir
	staging := StagingDir(h, finaldir)
	if err = h.RemoveAll(staging); err != nil {
		return
	}
	if err = h.MkdirAll(staging, 0775); err != nil {
		return
	}
	defer func() {
		if err != nil {
			h.RemoveAll(staging)
		}
	}()
	basedir = staging

	stripFirstDir := func(name string) string {
		if _, after, ok := strings.Cut(name, "/"); ok {
			name = after
		}
		return name
	}
	if ct.ArchiveLeaveFirstDir {
		stripFirstDir = nil
	}

	switch suffix {
	case "tar.gz", "gz", "tgz":
		var gziplen uint32
		s, ok := archive.(io.ReadSeeker)
		if ok {
			_, err = s.Seek(-4, io.SeekEnd)
			if err != nil {
				log.Debug("error seeking in archive", slog.Any("error", err))
			} else {
				err = binary.Read(s, binary.LittleEndian, &gziplen)
				if err != nil {
					log.Debug("error reading gzip length", slog.Any("error", err))
				}
			}
			// reset
			_, err = s.Seek(0, io.SeekStart)
		}
		log.Debug("gzip length", slog.Int64("gziplen", int64(gziplen)))

		var tin *gzip.Reader
		tin, err = gzip.NewReader(archive)
		if err != nil {
			// cannot gunzip file
			return
		}
		defer tin.Close()
		tin.Multistream(false)

		if err = untar(h, basedir, tin, int64(gziplen), stripFirstDir); err != nil {
			return
		}

	case "zip":
		if err = unzip(h, basedir, archive, filesize, stripFirstDir); err != nil {
			return
		}

	default:
		err = fmt.Errorf("file extension %q not valid", suffix)
		return
	}

	if err = h.Rename(staging, finaldir); err != nil {
		return
	}
	basedir = finaldir

	log.Debug("installed archive", slog.String("filename", filename), slog.String("destination", h.HostPath(basedir)))

	// only create a new base link, not overwrite
	basedir = h.PathTo("packages", ct.String())
	basepath := h.Join(basedir, opts.basename)

	log.Debug("basepath", slog.String("basepath", basepath), slog.String("version", version))

	if _, err = h.Stat(basepath); err == nil {
		return h.HostPath(basedir), nil
	}

	if err = h.Symlink(version, basepath); err != nil {
		log.Debug("error creating symlink", slog.String("version", version), slog.String("basepath", basepath), slog.Any("error", err))
		return h.HostPath(basedir), err
	}

	fmt.Printf("%s %q on %s set to %s\n", ct, h.Base(basepath), h, version)
	return h.HostPath(basedir), nil

}

// ArchiveIsVariant returns true if the archive filename is for package
// variant of component ct, e.g. `md-gateway-EXCH-1.0.0-linux-x64.tar.gz`
// for variant `EXCH`
func ArchiveIsVariant(ct *Component, filename, variant string) bool {
	_, _, platform, _, err := FilenameToComponentVersion(ct, filename)
	return err == nil && platform == variant
}

// copyFromDownloadCache copies the archive filename from the local
// download cache to dest, if the cache holds a file of that name with
// exactly size bytes, and returns dest opened for reading. A size that
// is not known (negative) or differs, a destination that is the cache
// file itself, or any error means that the caller must download the
// archive instead. The copy is made through a hidden temporary file, so
// a failed copy is never left as a valid archive.
func copyFromDownloadCache(filename, dest string, size int64) (f *os.File, ok bool) {
	cachePath := filepath.Join(LocalRoot(), "packages", "downloads", filename)
	if size < 0 || filepath.Clean(cachePath) == filepath.Clean(dest) {
		return nil, false
	}
	s, err := LOCAL.Stat(cachePath)
	if err != nil || s.Size() != size {
		return nil, false
	}
	in, err := os.Open(cachePath)
	if err != nil {
		return nil, false
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".download-*")
	if err != nil {
		return nil, false
	}
	tmpPath := tmp.Name()
	if _, err = io.Copy(tmp, in); err == nil {
		err = tmp.Close()
	} else {
		tmp.Close()
	}
	if err == nil {
		err = os.Chmod(tmpPath, 0664)
	}
	if err == nil {
		err = os.Rename(tmpPath, dest)
	}
	if err != nil {
		os.Remove(tmpPath)
		return nil, false
	}
	log.Debug("copied archive from the download cache", slog.String("from", cachePath), slog.String("to", dest))
	if f, err = os.Open(dest); err != nil {
		return nil, false
	}
	return f, true
}
