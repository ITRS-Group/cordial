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
	"crypto/tls"
	"net/http"
	"strconv"

	"github.com/itrs-group/cordial/pkg/config"
)

// Option is an option type used for commands functions
type Option func(*Connection)

func evalOptions(c *Connection, options ...Option) {
	for _, opt := range options {
		opt(c)
	}
}

// SetBasicAuth configures basic authentication on the connection, given
// a username and password (both as plain strings). The password is
// copied as the caller may clear their copy after initial use.
func SetBasicAuth(username string, password config.Secret) Option {
	return func(c *Connection) {
		if username != "" {
			c.clearCredentials()
			c.authType = authBasic
			c.username = username
			c.password = password.Clone()
		}
	}
}

// SetBearerToken configures SSO bearer token authentication on the
// connection, in place of a username and password. See
// [Connection.Authorize] for how to obtain a token. Calls made after
// the token expires fail with [ErrTokenExpired], without being sent;
// use [Connection.SetToken] to provide a new token.
func SetBearerToken(token Token) Option {
	return func(c *Connection) {
		c.clearCredentials()
		c.authType = authBearer
		c.token = token
		c.token.AccessToken = token.AccessToken.Clone()
	}
}

// AllowInsecureCertificates allows unverified connections over TLS to
// the gateway. It has no effect if an HTTP client is supplied with
// [HTTPClient].
func AllowInsecureCertificates(opt bool) Option {
	return func(c *Connection) {
		c.insecureSkipVerify = opt
	}
}

// TLSConfig sets the base TLS configuration, e.g. to trust a private
// certificate authority or to present a client certificate, for the
// HTTP client created by the connection. The configuration is cloned.
// It has no effect if an HTTP client is supplied with [HTTPClient].
func TLSConfig(config *tls.Config) Option {
	return func(c *Connection) {
		c.tlsConfig = config.Clone()
	}
}

// HTTPClient sets the HTTP client used for all requests on the
// connection, in place of one created by the connection. The TLSConfig
// and AllowInsecureCertificates options are not applied to a supplied
// client, as it is expected to be configured by the caller.
func HTTPClient(client *http.Client) Option {
	return func(c *Connection) {
		c.client = client
	}
}

// Ping overrides the built-in ping() function used to test the
// availability of the gateway when used with DialGateways() and
// Redial()
func Ping(ping func(context.Context, *Connection) error) Option {
	return func(c *Connection) {
		c.ping = ping
	}
}

// ArgOption is an option that sets an argument for a Geneos command run
// through the REST API. Use [Arg] and [CommandPassword] to create them.
type ArgOption func(*arguments)

// arguments is the arguments for a command as set by [ArgOption]s
type arguments struct {
	// values are the arguments by position, as strings of the position
	values CommandArgs

	// the command password, which is not put in values until its
	// position is known. It is a copy, to be cleared after use.
	password    config.Secret
	hasPassword bool
}

func evalArgOptions(options ...ArgOption) *arguments {
	a := &arguments{values: CommandArgs{}}
	for _, opt := range options {
		opt(a)
	}
	return a
}

// Arg sets a positional argument for a Geneos REST command. Use
// multiple Arg() options with [Connection.RunCommand],
// [Connection.RunCommandAll] or [Connection.Stream] to set the required
// values, e.g.
//
//	c.RunCommand(ctx, name, target, Arg(1, "value"), Arg(5, "string"))
//
// The positions and types of the arguments for a command are in the
// definitions returned by [Connection.Commands] and
// [Connection.AvailableCommands]. An argument that is not set is passed
// to the command as an empty string by the Gateway. Arguments that the
// Gateway defines as static cannot be set.
func Arg(index int, value string) ArgOption {
	return func(a *arguments) {
		a.values[strconv.Itoa(index)] = value
	}
}

// CommandPassword supplies the password for a command that requires
// one, without needing to know where the command runs or the position of
// the argument. This is for:
//
//   - a user command with its password option enabled, which asks for
//     the Gateway command password if it runs on the Gateway, or the
//     Netprobe password if it runs on a Netprobe
//
//   - a system command that runs on a Netprobe, when the Netprobe is
//     password protected
//
//   - a system command that has a "WithPassword" version, such as
//     /PLUGIN:PROCESSES:startWithPassword
//
// The Gateway accepts the password as an argument after all of the
// arguments that the command defines, but this is not documented. The
// position of the argument is taken from the command definition
// returned by the Gateway: if the Gateway lists an argument of type
// "password", as it does for a user command with its password option
// enabled and for the commands that have a "WithPassword" version, then
// that position is used and nothing is added, otherwise the position
// after the last argument listed. Those commands can also be given the
// password using [Arg] like any other argument.
//
// Static arguments are not listed in the definition, so in the second
// case the position can be inside them. The Gateway rejects that
// without running the command, and the next position is then tried
// until the Gateway accepts it. Use [Arg] instead if the position is
// known.
//
// A user command that runs on a Netprobe with its password option
// disabled did not accept a password in any position when tested, and
// is reported as having an invalid password.
//
// An argument the command defines that is not given, such as an
// optional path, is simply left out and the password is still added
// after it. The Gateway passes an argument that is not given to the
// command as an empty string, with or without a password, which a
// command may need to handle.
//
// A command that does not use the password ignores the extra argument,
// so it can be given for any command. The Gateway reports a missing or
// incorrect password as an error from the command.
//
// It can be used with [Connection.RunCommand], [Connection.RunCommandAll]
// and [Connection.Stream]. The password is copied for the duration of
// the call, and the copy is cleared when it returns, so the caller
// should clear their own. It is only converted to a string while the
// request is being sent, but as strings cannot be cleared that copy
// remains until it is garbage collected.
func CommandPassword(password config.Secret) ArgOption {
	return func(a *arguments) {
		clear(a.password)
		a.password, a.hasPassword = password.Clone(), true
	}
}
