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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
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
//
// The access token is a [config.Secret], so that it can be cleared
// when finished with. A Token returned by [Connection.Authorize] is
// owned by the caller, who should clear it after use. The connection
// keeps its own copy of a token it is given, which it clears when the
// token is replaced and when the connection is closed.
type Token struct {
	AccessToken config.Secret `json:"access_token"`

	// Expires is the expiry time as seconds since the Unix epoch. If
	// zero then the token is not treated as expiring.
	Expires int64 `json:"expires,omitempty"`

	TokenType string `json:"token_type,omitempty"`
}

// UnmarshalJSON decodes the token from the Gateway's response, taking the
// access token as text, not as the base64 that the encoding/json package
// expects for a byte slice.
func (t *Token) UnmarshalJSON(b []byte) error {
	var raw struct {
		AccessToken json.RawMessage `json:"access_token"`
		Expires     int64           `json:"expires"`
		TokenType   string          `json:"token_type"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	defer clear(raw.AccessToken)

	*t = Token{Expires: raw.Expires, TokenType: raw.TokenType}
	switch {
	case len(raw.AccessToken) == 0 || bytes.Equal(raw.AccessToken, []byte("null")):
	case len(raw.AccessToken) >= 2 && raw.AccessToken[0] == '"' && bytes.IndexByte(raw.AccessToken, '\\') < 0:
		// the usual case, a string with nothing to unescape, which is
		// copied directly to avoid making a string
		t.AccessToken = config.Secret(bytes.Clone(raw.AccessToken[1 : len(raw.AccessToken)-1]))
	default:
		var s string
		if err := json.Unmarshal(raw.AccessToken, &s); err != nil {
			return err
		}
		t.AccessToken = config.Secret(s)
	}
	return nil
}

// String returns a description of the token without the access token,
// so that it is not written to logs or output by mistake.
func (t Token) String() string {
	if t.Expires == 0 {
		return "SSO token"
	}
	return "SSO token expiring " + t.Expiry().Format(time.RFC3339)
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
		req.Header.Set("Authorization", "Bearer "+string(c.token.AccessToken))
	}
	return nil
}

// SetToken replaces the connection's authentication with the SSO
// bearer token, e.g. after calling [Connection.Authorize] or when a
// token is refreshed. The connection keeps a copy of the token, so the
// caller can clear theirs, and clears any previous password or token. It
// is safe to call while the connection is in use.
func (c *Connection) SetToken(token Token) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clearCredentials()
	c.authType = authBearer
	c.token = token
	c.token.AccessToken = token.AccessToken.Clone()
}

// clearCredentials clears the password and token held by the
// connection. The caller must hold the lock, if the connection is in
// use.
func (c *Connection) clearCredentials() {
	clear(c.password)
	clear(c.token.AccessToken)
	c.username, c.password, c.token = "", nil, Token{}
	c.authType = authNone
}

// Authorize requests an SSO token from the Gateway's /rest/authorize
// endpoint, using whatever authentication the connection already has.
//
// The Gateway must be configured with an SSO agent, and the request must
// be authenticated by it, normally using Kerberos/SPNEGO. This package
// does not implement SPNEGO, so for that use [HTTPClient] to supply a
// client that does. Use [Connection.SetToken], or the [SetBearerToken]
// option on a new connection, to use the returned token. The caller owns
// the returned token and should clear its access token after use. The Gateway
// returns an error if there is no SSO agent.
func (c *Connection) Authorize(ctx context.Context) (token Token, err error) {
	err = c.call(ctx, http.MethodGet, "/rest/authorize", nil, &token)
	if err == nil && len(token.AccessToken) == 0 {
		err = fmt.Errorf("no access token returned")
	}
	return
}
