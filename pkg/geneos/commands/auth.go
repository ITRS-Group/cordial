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

package commands

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// the authentication scheme in use on a connection
type authType int

const (
	authNone authType = iota
	authBasic
	authBearer
)

// Token is an SSO access token for a Gateway, as returned by the
// Gateway's /rest/authorize endpoint. The token is only valid for the
// Gateway that issued it, until it expires, and is sensitive.
type Token struct {
	AccessToken string `json:"access_token"`

	// Expires is the expiry time as seconds since the Unix epoch. If
	// zero then the token is not treated as expiring.
	Expires int64 `json:"expires,omitempty"`

	TokenType string `json:"token_type,omitempty"`
}

// Expiry returns the time the token expires, or the zero time if the
// token has no expiry.
func (t Token) Expiry() time.Time {
	if t.Expires == 0 {
		return time.Time{}
	}
	return time.Unix(t.Expires, 0)
}

// Expired returns true if the token has an expiry time that has passed.
func (t Token) Expired() bool {
	exp := t.Expiry()
	return !exp.IsZero() && !time.Now().Before(exp)
}

// authenticate adds the connection's credentials to the request. A
// bearer token that has expired is not sent.
func (c *Connection) authenticate(req *http.Request) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	switch c.authType {
	case authBasic:
		req.SetBasicAuth(c.username, string(c.password))
	case authBearer:
		if c.token.Expired() {
			return fmt.Errorf("%w at %s", ErrTokenExpired, c.token.Expiry().Format(time.RFC3339))
		}
		req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	}
	return nil
}

// SetToken replaces the connection's authentication with the SSO
// bearer token, e.g. after calling [Connection.Authorize] or when a
// token is refreshed. It is safe to call while the connection is in
// use.
func (c *Connection) SetToken(token Token) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.authType = authBearer
	c.token = token
	c.username, c.password = "", nil
}

// Authorize requests an SSO token from the Gateway's /rest/authorize
// endpoint, using whatever authentication the connection already has.
//
// The Gateway must be configured with an SSO agent, and the request must
// be authenticated by it, normally using Kerberos/SPNEGO. This package
// does not implement SPNEGO, so for that use [HTTPClient] to supply a
// client that does. Use [Connection.SetToken], or the [SetBearerToken]
// option on a new connection, to use the returned token. The Gateway
// returns an error if there is no SSO agent.
func (c *Connection) Authorize(ctx context.Context) (token Token, err error) {
	err = c.call(ctx, http.MethodGet, "/rest/authorize", nil, &token)
	if err == nil && token.AccessToken == "" {
		err = fmt.Errorf("no access token returned")
	}
	return
}
