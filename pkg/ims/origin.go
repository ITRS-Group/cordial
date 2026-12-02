/*
Copyright © 2026 ITRS Group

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

package ims

import (
	"net/http"
	"net/url"

	"github.com/itrs-group/cordial/pkg/rest"
)

// ErrInsecureRedirect is returned for a redirect from https to http by a
// client that sends credentials.
var ErrInsecureRedirect = rest.ErrInsecureRedirect

// SameOrigin returns true if a and b have the same scheme, host name
// and port, using the default port for the scheme if there is none.
func SameOrigin(a, b *url.URL) bool {
	return rest.SameOrigin(a, b)
}

// OriginOnly returns a [http.RoundTripper] that sends requests for the
// same origin (scheme, host and port) as base using authed, which
// should add the credentials, such as an [oauth2.Transport], and all
// other requests, such as after a redirect to another host, port or from
// https to http, using plain with any Authorization or
// Proxy-Authorization header removed.
//
// A [http.Client] adds the token for every request it sends, including
// those that follow a redirect, so this stops the token being sent to
// any other origin.
func OriginOnly(base *url.URL, authed, plain http.RoundTripper) http.RoundTripper {
	if plain == nil {
		plain = http.DefaultTransport
	}
	return &originTransport{origin: *base, authed: authed, plain: plain}
}

type originTransport struct {
	origin url.URL
	authed http.RoundTripper
	plain  http.RoundTripper
}

func (t *originTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if SameOrigin(&t.origin, req.URL) {
		return t.authed.RoundTrip(req)
	}
	if req.Header.Get("Authorization") != "" || req.Header.Get("Proxy-Authorization") != "" {
		// a RoundTripper must not modify the request
		req = req.Clone(req.Context())
		req.Header.Del("Authorization")
		req.Header.Del("Proxy-Authorization")
	}
	return t.plain.RoundTrip(req)
}

// SameOriginRedirects sets the CheckRedirect of c so that a client that
// sends credentials in headers does not send them to another origin
// than base. It is [rest.SameOriginRedirects].
func SameOriginRedirects(c *http.Client, base *url.URL, headers ...string) {
	rest.SameOriginRedirects(c, base, headers...)
}
