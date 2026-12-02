package rest

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// ErrInsecureRedirect is returned for a redirect from https to http by a
// client that sends credentials.
var ErrInsecureRedirect = errors.New("refusing to follow a redirect from https to http")

// ErrBodyRedirect is returned when a redirect to another origin would
// send the request body, which may hold credentials, to it.
var ErrBodyRedirect = errors.New("refusing to send a request body to another origin on redirect")

// maxRedirects is the limit used when a client has no CheckRedirect,
// which is also the limit of [http.Client].
const maxRedirects = 10

// SameOrigin returns true if a and b have the same scheme, host name
// and port, using the default port for the scheme if there is none.
func SameOrigin(a, b *url.URL) bool {
	return sameOrigin(a, b)
}

// SameOriginRedirects sets the CheckRedirect of c so that a client that
// sends credentials in headers does not send them to another origin
// than base. A redirect to another origin (scheme, host or port) has the
// Authorization and Proxy-Authorization headers, and any others given in
// headers, such as an API key, removed, because the standard library
// only removes some headers, and only for another domain. A redirect
// from https to http is refused with [ErrInsecureRedirect]. Any
// CheckRedirect already set on c is then called, or the client is
// limited to 10 redirects.
//
// If base is nil then the origin is that of the URL the request was
// first made to, which allows one client to be used for many servers.
//
// c is modified, so use a copy of a client that is shared.
func SameOriginRedirects(c *http.Client, base *url.URL, headers ...string) {
	next := c.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 0 && strings.EqualFold(via[len(via)-1].URL.Scheme, "https") && strings.EqualFold(req.URL.Scheme, "http") {
			return ErrInsecureRedirect
		}
		origin := base
		if origin == nil && len(via) > 0 {
			origin = via[0].URL
		}
		if origin != nil && !sameOrigin(origin, req.URL) {
			req.Header.Del("Authorization")
			req.Header.Del("Proxy-Authorization")
			for _, h := range headers {
				req.Header.Del(h)
			}
		}
		if next != nil {
			return next(req, via)
		}
		if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
}

// RefuseBodyRedirects sets the CheckRedirect of c so that a redirect to
// another origin than the one first requested, which still has a
// request body, returns [ErrBodyRedirect]. This is for requests that
// have credentials in the body, such as a login: a 307 or 308 redirect
// re-sends the body, but the others turn the request into a GET without
// one, which is allowed. Any CheckRedirect already set on c is then
// called. c is modified.
func RefuseBodyRedirects(c *http.Client) {
	next := c.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 0 && req.Body != nil && req.Body != http.NoBody && !sameOrigin(via[0].URL, req.URL) {
			return ErrBodyRedirect
		}
		if next != nil {
			return next(req, via)
		}
		if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
}
