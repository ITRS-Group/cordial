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

// Package streams writes messages to Geneos API streams, either using
// the Gateway's XML-RPC API with [Open] or the REST API with
// [NewRESTStream].
package streams

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/geneos/xmlrpc"
	"github.com/itrs-group/cordial/pkg/rest"
)

// Stream writes messages to a stream of an API sampler using the
// XML-RPC API. Each call to Write or WriteString sends one message,
// with leading and trailing whitespace removed. The methods of the
// embedded [xmlrpc.Sampler], such as SignOnStream, are available for
// administering the stream.
type Stream struct {
	xmlrpc.Sampler
	name string
}

// Open opens a stream for writing, for the sampler in entity, using the
// XML-RPC API at url. stream is an optional stream name, and if it is
// empty the sampler name is used. Call [Stream.Close] when finished to
// release idle connections.
func Open(url *url.URL, entity, sampler string, stream string, options ...xmlrpc.Option) (s *Stream, err error) {
	if entity == "" || sampler == "" {
		return nil, errors.New("streams: entity and sampler names must be set")
	}
	name := sampler
	if stream != "" {
		name = stream
	}
	smpl, err := xmlrpc.NewClient(url, options...).Sampler(entity, sampler)
	if err != nil {
		return nil, err
	}
	return &Stream{name: name, Sampler: smpl}, nil
}

// Close releases any idle connections held by the stream.
func (s Stream) Close() error {
	s.Sampler.Client.CloseIdleConnections()
	return nil
}

// Write sends data as a message to the stream. Whitespace is trimmed
// from the message, but n is the length of data. Use the timeout option
// of the [xmlrpc] client, or [Stream.WriteContext], to limit the time
// taken.
func (s Stream) Write(data []byte) (n int, err error) {
	return s.WriteContext(context.Background(), data)
}

// WriteString sends data as a message to the stream. Whitespace is
// trimmed from the message, but n is the length of data.
func (s Stream) WriteString(data string) (n int, err error) {
	return s.WriteContext(context.Background(), []byte(data))
}

// WriteContext is like [Stream.Write] but ctx also limits the time
// taken, and ends the request if it is cancelled.
func (s Stream) WriteContext(ctx context.Context, data []byte) (n int, err error) {
	if s.name == "" {
		return 0, errors.New("streams: stream name not set")
	}
	if err = s.Sampler.WithContext(ctx).WriteMessage(s.name, strings.TrimSpace(string(data))); err != nil {
		return 0, err
	}
	return len(data), nil
}

// RESTStream writes to a stream using the Geneos REST API.
type RESTStream struct {
	client   *rest.Client
	endpoint *url.URL
}

// ErrServerError is returned, wrapped with the underlying
// [*rest.HTTPError], when the server responds with an HTTP status
// above 299. Use [errors.As] with a [*rest.HTTPError] to get the status
// code and response body.
var ErrServerError = errors.New("error from server (HTTP Status > 299)")

// DefaultRESTTimeout is the limit for each request made by a
// RESTStream unless changed with [RESTTimeout].
const DefaultRESTTimeout = 30 * time.Second

type restStreamOptions struct {
	skipVerify bool
	timeout    time.Duration
	header     string
	value      string
}

// RESTStreamOption is an option for [NewRESTStream].
type RESTStreamOption func(*restStreamOptions)

// SkipVerify disables verification of the server certificate when
// the stream URL is HTTPS. Certificates are verified by default.
func SkipVerify(skip bool) RESTStreamOption {
	return func(o *restStreamOptions) {
		o.skipVerify = skip
	}
}

// RESTTimeout sets the limit for each request, including reading the
// response. A zero value means no limit. Use [RESTStream.WriteContext]
// to limit a single call.
func RESTTimeout(timeout time.Duration) RESTStreamOption {
	return func(o *restStreamOptions) {
		o.timeout = timeout
	}
}

// BasicAuth sends the username and password with every request using
// HTTP Basic authentication. The password is cleared from the stream by
// [RESTStream.Close], but not the caller's copy.
func BasicAuth(username string, password config.Secret) RESTStreamOption {
	return func(o *restStreamOptions) {
		o.header = "Authorization"
		o.value = "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+string(password)))
	}
}

// Header sends the header, e.g. "Authorization" with a bearer token,
// with every request. Only one authentication option, this or
// [BasicAuth], applies, the last given.
func Header(name string, value config.Secret) RESTStreamOption {
	return func(o *restStreamOptions) {
		o.header = name
		o.value = string(value)
	}
}

// validName returns an error if name cannot be used as a single
// element of the stream URL path
func validName(kind, name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("streams: invalid %s name %q", kind, name)
	}
	return nil
}

// NewRESTStream returns a RESTStream that writes to the stream
// streamname of sampler in entity, using the REST API at url. For
// HTTPS URLs the server certificate is verified unless the
// [SkipVerify] option is given. An error is returned if any name is
// empty or cannot be used in a URL path. Call [RESTStream.Close] when
// finished to release idle connections and clear any credentials.
func NewRESTStream(url *url.URL, entity, sampler, streamname string, options ...RESTStreamOption) (stream RESTStream, err error) {
	opts := restStreamOptions{timeout: DefaultRESTTimeout}
	for _, o := range options {
		o(&opts)
	}
	for _, n := range [][2]string{{"entity", entity}, {"sampler", sampler}, {"stream", streamname}} {
		if err = validName(n[0], n[1]); err != nil {
			return
		}
	}
	endpoint := url.JoinPath("managedEntity", entity, "sampler", sampler, "stream", streamname)
	hc := &http.Client{
		Transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: opts.skipVerify},
			IdleConnTimeout: 90 * time.Second,
		},
		Timeout: opts.timeout,
	}
	stream.client = rest.NewClient(
		rest.BaseURL(url),
		rest.HTTPClient(hc),
		rest.SetupRequestFunc(func(req *http.Request, _ *rest.Client, _ []byte) {
			// stream messages are text
			req.Header.Set("Content-Type", "text/plain; charset=utf-8")
		}),
	)
	if opts.header != "" {
		stream.client.SetAuth(opts.header, opts.value)
	}
	stream.endpoint = endpoint
	return
}

// Close releases any idle connections held by the stream and clears any
// credentials. The stream must not be used afterwards.
func (s RESTStream) Close() error {
	if s.client != nil {
		s.client.Close()
	}
	return nil
}

// Write sends data as a message to the stream, with leading and
// trailing whitespace removed as for [Stream.Write], and n is the
// length of data. The time taken is limited by [RESTTimeout].
func (s RESTStream) Write(data []byte) (n int, err error) {
	return s.WriteContext(context.Background(), data)
}

// WriteContext is like [RESTStream.Write] but ctx also limits the time
// taken. If the server responds with an error status then err wraps
// [ErrServerError] and the [*rest.HTTPError], and a redirect that stops
// the message being delivered is a [*rest.RedirectError].
func (s RESTStream) WriteContext(ctx context.Context, data []byte) (n int, err error) {
	if s.client == nil {
		return 0, errors.New("streams: RESTStream not created with NewRESTStream")
	}
	_, err = s.client.Put(ctx, s.endpoint, bytes.TrimSpace(data), nil)
	if err != nil {
		var he *rest.HTTPError
		if errors.As(err, &he) {
			err = fmt.Errorf("%w: %w", ErrServerError, err)
		}
		return 0, err
	}
	return len(data), nil
}
