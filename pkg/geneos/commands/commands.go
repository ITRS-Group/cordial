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

// Package commands wraps the Geneos Gateway REST Command API in Go
//
// Based on https://docs.itrsgroup.com/docs/geneos/current/Gateway_Reference_Guide/geneos_commands_tr.html#REST_Service
package commands

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/geneos/xpath"
	"github.com/itrs-group/cordial/pkg/rest"
)

// Command is the wrapper for a Geneos REST Command
type Command struct {
	Name   string       `json:"command,omitempty"`
	Target *xpath.XPath `json:"target,omitempty"`
	Args   CommandArgs  `json:"args,omitempty"`
	Scope  *Scope       `json:"scope,omitempty"`
	Limit  int          `json:"limit,omitempty"`
}

// CommandArgs is a map of argument indices to values
type CommandArgs map[string]string

// A Scope selects which properties the REST dataview snapshot command
// returns.
type Scope struct {
	Value          bool `json:"value,omitempty"`
	Severity       bool `json:"severity,omitempty"`
	Snooze         bool `json:"snooze,omitempty"`
	UserAssignment bool `json:"user-assignment,omitempty"`
}

// A CommandResponseRaw holds the raw response to a REST command. In
// general callers will only receive and use [CommandResponse]
type CommandResponseRaw struct {
	Target     *xpath.XPath        `json:"target"`
	MimeType   []map[string]string `json:"mimetype"`
	Status     string              `json:"status"`
	StreamData []map[string]string `json:"streamdata"`
	Dataview   *Dataview           `json:"dataview"` // for snapshots only
	XPaths     []string            `json:"xpaths"`
}

// A CommandResponse holds the response from a REST command. The fields
// with values will depends on the command called.
type CommandResponse struct {
	Target         *xpath.XPath      `json:"target"`
	MimeType       map[string]string `json:"mimetype"`
	Status         string            `json:"status"`
	Stdout         string            `json:"stdout"`
	StdoutMimeType string            `json:"stdout_mimetype"`
	Stderr         string            `json:"stderr"`
	ExecLog        string            `json:"execLog"`
	Dataview       *Dataview         `json:"dataview"` // for snapshots only
	XPaths         []string          `json:"xpaths"`
}

// A Connection defines the REST command connection details to a Geneos
// Gateway.
//
// A Connection is safe for concurrent use by multiple goroutines. If
// the connection is redialled while other calls are in progress then
// those calls may use whichever endpoint was most recently selected.
type Connection struct {
	// mu protects baseURL, the currently selected endpoint
	mu      sync.RWMutex
	baseURL *url.URL

	// redialMu serialises calls to Redial and protects rrurls
	redialMu sync.Mutex
	rrurls   []*url.URL

	// authentication, protected by mu
	authType authType
	username string
	password config.Secret
	token    Token

	// transport options, only used if the connection creates its own
	// HTTP client
	insecureSkipVerify bool
	tlsConfig          *tls.Config

	ping func(context.Context, *Connection) error

	// the HTTP client, and so its connection pool, is either supplied
	// with the HTTPClient option or is created on first use, and is
	// shared by all calls on the connection
	clientOnce sync.Once
	client     *http.Client
}

// httpClient returns the shared HTTP client for the connection
func (c *Connection) httpClient() *http.Client {
	c.clientOnce.Do(func() {
		if c.client != nil {
			return
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		tlsConfig := c.tlsConfig.Clone()
		if tlsConfig == nil {
			tlsConfig = &tls.Config{}
		}
		if c.insecureSkipVerify {
			tlsConfig.InsecureSkipVerify = true
		}
		transport.TLSClientConfig = tlsConfig
		c.client = &http.Client{
			Transport: transport,
		}
	})
	return c.client
}

// Close releases any idle network connections held by the Connection
// and clears the password or token it holds. The Connection must not be
// used after Close.
func (c *Connection) Close() {
	c.httpClient().CloseIdleConnections()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clearCredentials()
}

func (c *Connection) getBaseURL() *url.URL {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseURL
}

func (c *Connection) setBaseURL(u *url.URL) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseURL = u
}

// the default endpoint for normal commands
const endpoint = "/rest/runCommand"

// the largest response body that will be read from a Gateway
const maxResponseSize = 256 << 20

// DialGateway connects to a Geneos gateway on the given URL and check
// the connection. The connection is checked by trying a lightweight
// REST command (fetch gateway timezone and time) and if an error is
// returned then the connection should not be reused.
//
// Options can be given to set authentication, ignore unverifiable
// certificates and to override the default "ping" to check the gateway
// connection
func DialGateway(ctx context.Context, u *url.URL, options ...Option) (c *Connection, err error) {
	c = &Connection{
		rrurls: []*url.URL{u},
	}
	evalOptions(c, options...)
	if err = c.Redial(ctx); err != nil {
		// nobody else has the connection, so release what it holds
		c.Close()
		return nil, err
	}
	return c, nil
}

// DialGateways connects to a Geneos gateway given a slice of URLs. This
// is to support standby pairs. Each URL is checked in a random order
// and the first working one is returned. If all URLs fail the check
// then an error is returned.
//
// Options are the same as for DialGateway()
func DialGateways(ctx context.Context, urls []*url.URL, options ...Option) (c *Connection, err error) {
	c = &Connection{
		// copy as Redial shuffles the order
		rrurls: slices.Clone(urls),
	}
	evalOptions(c, options...)
	if err = c.Redial(ctx); err != nil {
		// nobody else has the connection, so release what it holds
		c.Close()
		return nil, err
	}
	return c, nil
}

// defaultPing checks the connection, including the credentials, using
// a lightweight command that is available on all Gateways with the
// REST service enabled.
func (c *Connection) defaultPing(ctx context.Context) error {
	cr, err := c.Do(ctx, "/rest/gatewayinfo/timezone", &Command{})
	if err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}
	if cr.Status == "error" {
		return fmt.Errorf("%s: %v", cr.Status, cr.Stderr)
	}
	return nil
}

// Redial checks that the connection to the current endpoint still
// works, using either the default ping function or the one provided when
// the connection was originally dialled, and if it does not then it
// finds the first working endpoint.
//
// An aggregated error is returned if all endpoints fail the connection
// test. The connection then has no endpoint selected, so calls fail
// until a later Redial succeeds, but it keeps its credentials, and is
// not closed, so that it can be redialled. The caller owns the
// connection and should [Connection.Close] it when it is no longer
// wanted.
func (c *Connection) Redial(ctx context.Context) (err error) {
	c.redialMu.Lock()
	defer c.redialMu.Unlock()

	// test existing connection, use default func if not overridden
	ping := func(ctx context.Context, c *Connection) error { return c.defaultPing(ctx) }
	if c.ping != nil {
		ping = c.ping
	}
	if c.getBaseURL() != nil && ping(ctx, c) == nil {
		return nil
	}

	// shuffle list of connections
	rand.Shuffle(len(c.rrurls), func(i, j int) {
		c.rrurls[i], c.rrurls[j] = c.rrurls[j], c.rrurls[i]
	})

	// loop through, pick the first valid endpoint
	// save all the errors in case no gateway is valid
	var errs []error
	for _, u := range c.rrurls {
		c.setBaseURL(u)
		if err = ping(ctx, c); err == nil {
			return nil
		}
		errs = append(errs, fmt.Errorf("gateway %q: %w", u, err))
		if ctx.Err() != nil {
			break
		}
	}

	// do not leave the last endpoint tried, which failed, selected
	c.setBaseURL(nil)
	return errors.Join(errs...)
}

// endpointURL returns the URL for the REST endpoint on the currently
// selected gateway. If the gateway URL has a path, e.g. when behind a
// reverse proxy, then it is used as the prefix in place of "/rest".
func (c *Connection) endpointURL(endpoint string) (*url.URL, error) {
	r, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	base := c.getBaseURL()
	if base == nil {
		return nil, errors.New("no gateway selected")
	}
	if basePath := strings.TrimSuffix(base.Path, "/"); basePath != "" {
		r = &url.URL{
			Path:     basePath + strings.TrimPrefix(r.Path, "/rest"),
			RawQuery: r.RawQuery,
		}
	}
	return base.ResolveReference(r), nil
}

// open sends an HTTP request to the REST endpoint using a
// [rest.Client] that shares the connection's HTTP client and
// authentication, and returns the response with the body unread, for
// any status. A redirect that would change the method is returned as a
// [*rest.RedirectError], as the command was then not run.
func (c *Connection) open(ctx context.Context, method string, u *url.URL, body any, accept string) (*http.Response, error) {
	// the request setup function cannot return an error, so check
	// that the credentials can be used first
	if err := c.authenticate(&http.Request{Header: make(http.Header)}); err != nil {
		return nil, err
	}
	rc := rest.NewClient(
		rest.BaseURL(u),
		rest.HTTPClient(c.httpClient()),
		rest.SetupRequestFunc(func(req *http.Request, _ *rest.Client, _ []byte) {
			_ = c.authenticate(req)
		}),
	)
	return rc.Open(ctx, method, u, body, accept)
}

// request sends an HTTP request to the REST endpoint and returns the
// response, with the body read (up to maxResponseSize) and closed. The
// Accept header is set to accept.
func (c *Connection) request(ctx context.Context, method, endpoint string, body any, accept string) (resp *http.Response, b []byte, err error) {
	u, err := c.endpointURL(endpoint)
	if err != nil {
		return
	}

	resp, err = c.open(ctx, method, u, body, accept)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	b, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return
	}
	if len(b) > maxResponseSize {
		err = fmt.Errorf("response from %s exceeds %d bytes", u.Redacted(), maxResponseSize)
	}
	return
}

// call sends a request and decodes a successful JSON response into out,
// if out is not nil. An error response is returned as an [*Error].
func (c *Connection) call(ctx context.Context, method, endpoint string, body, out any) error {
	resp, b, err := c.request(ctx, method, endpoint, body, "application/json")
	if err != nil {
		return err
	}
	// responses can include a token, so do not leave them behind
	defer clear(b)
	if resp.StatusCode > 299 {
		_, err = c.errorResponse(resp, b)
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("cannot unmarshal response: %w", err)
	}
	return nil
}

// Do executes command on the REST endpoint and returns the processed
// response.
//
// If the Gateway returns an HTTP error status, or the command reports
// an error, then the returned error is an [*Error], which can be
// examined using [errors.As], and the response Status and Stderr are
// also set.
func (c *Connection) Do(ctx context.Context, endpoint string, command *Command) (response CommandResponse, err error) {
	resp, b, err := c.request(ctx, http.MethodPost, endpoint, command, "application/json")
	if err != nil {
		return
	}

	if resp.StatusCode > 299 {
		return c.errorResponse(resp, b)
	}

	var raw CommandResponseRaw
	if err = json.Unmarshal(b, &raw); err != nil {
		err = fmt.Errorf("cannot unmarshal response: %w", err)
		return
	}
	raw.Target = command.Target

	response = cookResponse(raw)
	if response.Status == "error" {
		err = &Error{StatusCode: resp.StatusCode, Status: response.Status, Message: response.errorText()}
	}
	return
}

// errorResponse builds the error, and the partial response, for an HTTP
// error status. The Gateway returns errors in one of two forms: a
// simple {"error": "message"} document, e.g. for the "xpaths" endpoints
// and failed authentication, or a normal response document with a
// status of "error" and the message in the stderr stream, e.g. for a
// command that is unknown, not permitted or not applicable to the
// target.
func (c *Connection) errorResponse(resp *http.Response, body []byte) (response CommandResponse, err error) {
	restErr := &Error{StatusCode: resp.StatusCode, Status: resp.Status}

	var doc struct {
		CommandResponseRaw
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &doc) == nil {
		switch {
		case doc.Error != "":
			restErr.Message = doc.Error
		case len(doc.StreamData) > 0:
			response = cookResponse(doc.CommandResponseRaw)
			restErr.Message = response.errorText()
		}
	}
	if restErr.Message == "" {
		restErr.Message = fmt.Sprintf("unknown error (%s)", truncate(string(body), 200))
	}

	response.Status = "error"
	if response.Stderr == "" {
		response.Stderr = restErr.Message
	}
	return response, restErr
}

// errorText returns the text to use as the message of an error for a
// response with an error status. This is normally the stderr stream but
// some commands, e.g. for an invalid Netprobe password, report the
// problem in stdout or execLog.
func (cr CommandResponse) errorText() string {
	for _, s := range []string{cr.Stderr, cr.Stdout, cr.ExecLog} {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return ""
}

// truncate returns s shortened to at most n bytes, with an ellipsis
// added if anything was removed
func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// Convert a raw response into a structured one where the interleaved
// stream messages are concatenated into strings for each stream.
//
// Each message is a complete piece of output, which can span many lines
// and may or may not end with a newline, so the text is kept exactly as
// received. If there is more than one message for a stream then a
// newline is added between messages that do not already end with one,
// so that separate messages are never joined together. Streams that are
// not known are ignored.
func cookResponse(raw CommandResponseRaw) (cr CommandResponse) {
	cr = CommandResponse{
		Status:   raw.Status,
		Dataview: raw.Dataview,
		XPaths:   raw.XPaths,
		Target:   raw.Target,
	}

	// merge all the mimetype entries, not just the last
	if len(raw.MimeType) > 0 {
		cr.MimeType = make(map[string]string)
		for _, m := range raw.MimeType {
			maps.Copy(cr.MimeType, m)
		}
		cr.StdoutMimeType = cr.MimeType["stdout"]
	}

	var stdout, stderr, execLog strings.Builder
	for _, s := range raw.StreamData {
		for k, v := range s {
			var w *strings.Builder
			switch k {
			case "stdout":
				w = &stdout
			case "stderr":
				w = &stderr
			case "execLog":
				w = &execLog
			default:
				continue
			}
			if w.Len() > 0 && !strings.HasSuffix(w.String(), "\n") {
				w.WriteString("\n")
			}
			w.WriteString(v)
		}
	}
	cr.Stdout, cr.Stderr, cr.ExecLog = stdout.String(), stderr.String(), execLog.String()
	return cr
}

// RunCommand runs command against exactly one target, returning the
// response. If the target does not match exactly one data item that
// supports the command then an error wrapping [ErrNotUnique] is
// returned.
func (c *Connection) RunCommand(ctx context.Context, command string, target *xpath.XPath, args ...ArgOption) (response CommandResponse, err error) {
	targets, err := c.CommandTargets(ctx, command, target)
	if err != nil {
		return
	}
	if len(targets) != 1 {
		err = fmt.Errorf("%w: %s", ErrNotUnique, target)
		return
	}
	ra, err := c.resolveArguments(ctx, command, targets[0], args)
	if err != nil {
		return
	}
	defer ra.clear()
	for {
		response, err = c.Do(ctx, endpoint, &Command{
			Name:   command,
			Target: target,
			Args:   ra.body(),
		})
		if err == nil || !ra.retry(err) {
			return
		}
	}
}

// RunCommandAll runs command against all matching data items,
// returning separately concatenated stdout, stderr and execlog when
// returned by the underlying command. A response is returned for every
// target run, including those that failed, and the errors for all the
// failed targets are returned joined together, each identifying its
// target. If there are no matching targets then an error wrapping
// [ErrNoMatch] is returned.
func (c *Connection) RunCommandAll(ctx context.Context, command string, target *xpath.XPath, args ...ArgOption) (responses []CommandResponse, err error) {
	targets, err := c.CommandTargets(ctx, command, target)
	if err != nil {
		return
	}
	if len(targets) == 0 {
		err = fmt.Errorf("%w: %s", ErrNoMatch, target)
		return
	}
	// the arguments of a command are the same for all targets
	ra, err := c.resolveArguments(ctx, command, targets[0], args)
	if err != nil {
		return
	}
	defer ra.clear()
	responses = []CommandResponse{}

	var errs []error
	for _, t := range targets {
		var cr CommandResponse
		var doErr error
		for {
			cr, doErr = c.Do(ctx, endpoint, &Command{
				Name:   command,
				Target: t,
				Args:   ra.body(),
			})
			if doErr == nil || !ra.retry(doErr) {
				break
			}
		}
		responses = append(responses, cr)
		if doErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", t, doErr))
			// no point carrying on if the caller has given up
			if ctx.Err() != nil {
				break
			}
		}
	}
	err = errors.Join(errs...)
	return
}

// resolvedArgs is the arguments for a command, and the position of the
// command password in them if there is one
type resolvedArgs struct {
	// args are the arguments set by the caller
	args CommandArgs

	// password is a copy of the command password, if there is one,
	// which is cleared when the arguments are finished with
	password    config.Secret
	hasPassword bool

	// index is the position of the password argument. If guessed is
	// true then it is the position after the last argument listed in
	// the command definition, which is wrong if the command also has
	// static arguments, as those are not listed. The Gateway rejects
	// the command, before running it, if the password is given in the
	// position of a static argument, so the next position is tried.
	index   int
	guessed bool
	tries   int
}

// the Gateway's error for an attempt to set a static argument
var staticArgRE = regexp.MustCompile(`Cannot override argument (\d+) as it is a STATIC argument`)

// the most positions tried for a guessed command password argument
const maxPasswordTries = 10

// retry moves the guessed command password to the next argument position
// if err is the Gateway rejecting the current one as a static argument.
// It returns true if the command should be run again.
func (r *resolvedArgs) retry(err error) bool {
	if r == nil || !r.guessed || r.tries >= maxPasswordTries {
		return false
	}
	var restErr *Error
	if !errors.As(err, &restErr) {
		return false
	}
	m := staticArgRE.FindStringSubmatch(restErr.Message)
	if m == nil || m[1] != strconv.Itoa(r.index) {
		return false
	}
	next := strconv.Itoa(r.index + 1)
	if _, set := r.args[next]; set {
		return false
	}
	r.index++
	r.tries++
	return true
}

// body returns the arguments to send to the Gateway, including the
// password, if any, at its position. This is where the password is
// converted to a string, so it should be called for each request and the
// result not kept.
func (r *resolvedArgs) body() CommandArgs {
	if !r.hasPassword {
		return r.args
	}
	args := make(CommandArgs, len(r.args)+1)
	maps.Copy(args, r.args)
	args[strconv.Itoa(r.index)] = string(r.password)
	return args
}

// clear clears the copy of the password
func (r *resolvedArgs) clear() {
	if r != nil {
		clear(r.password)
	}
}

// resolveArguments evaluates the argument options for a command. If a
// command password was given then it is added as the argument after the
// ones defined by the command, which is found from the definition of
// the command on target. The caller must call clear on the result when
// finished with it, unless there is an error.
func (c *Connection) resolveArguments(ctx context.Context, command string, target *xpath.XPath, options []ArgOption) (*resolvedArgs, error) {
	a := evalArgOptions(options...)
	ra := &resolvedArgs{args: a.values, password: a.password, hasPassword: a.hasPassword}
	if !a.hasPassword {
		return ra, nil
	}

	index, guessed, err := c.passwordIndex(ctx, command, target)
	if err != nil {
		ra.clear()
		return nil, err
	}
	if _, set := ra.args[strconv.Itoa(index)]; set {
		ra.clear()
		return nil, fmt.Errorf("argument %d of %s is already set, cannot use it for the command password", index, command)
	}
	ra.index, ra.guessed = index, guessed
	return ra, nil
}

// passwordIndex returns the position of the command password argument
// for the command on target: that of the argument of type "password"
// if the Gateway lists one, otherwise, with guessed set to true, the
// position after the last argument listed.
func (c *Connection) passwordIndex(ctx context.Context, command string, target *xpath.XPath) (index int, guessed bool, err error) {
	defs, err := c.AvailableCommands(ctx, target, "^"+regexp.QuoteMeta(command)+"$")
	if err != nil {
		return 0, false, fmt.Errorf("cannot get the definition of %s: %w", command, err)
	}
	for _, def := range defs {
		if def.Name != command {
			continue
		}
		last := 0
		for _, a := range def.Arguments {
			if a.Type == "password" {
				return a.Index, false, nil
			}
			last = max(last, a.Index)
		}
		return last + 1, true, nil
	}
	return 0, false, fmt.Errorf("%w: %s is not available on %s", ErrNoMatch, command, target)
}

var limitRE = regexp.MustCompile(`matches at least (\d+) items`)

// Match returns a slice of all matching XPaths for the target up to
// limit items. If limit is 0 then first a match is tried with the
// default limit of 100 and if that fails with an error hinting at the
// approximate number of matches, then retry with twice this value. If
// limit is less than 0 then the default limit of 100 is used.
func (c *Connection) Match(ctx context.Context, target *xpath.XPath, limit int) (matches []*xpath.XPath, err error) {
	if limit < 0 {
		limit = 100
	}
	return c.xpaths(ctx, "/rest/xpaths/match", &Command{Target: target, Limit: limit})
}

// CommandTargets returns a slice of all XPaths that support the command
// for the given target. As with [Connection.Match], if the target
// matches more than the Gateway default of 100 items then the request is
// retried with a larger limit.
func (c *Connection) CommandTargets(ctx context.Context, command string, target *xpath.XPath) (matches []*xpath.XPath, err error) {
	return c.xpaths(ctx, "/rest/xpaths/commandTargets", &Command{Target: target, Name: command})
}

// xpaths runs a request on one of the endpoints that return a list of
// XPaths. If the command limit is zero and the request is rejected
// because there are more matches than the Gateway default limit, then
// it is retried once with twice the number of matches reported.
func (c *Connection) xpaths(ctx context.Context, endpoint string, command *Command) ([]*xpath.XPath, error) {
	cr, err := c.Do(ctx, endpoint, command)
	if err != nil && command.Limit == 0 {
		var restErr *Error
		if errors.As(err, &restErr) {
			if lims := limitRE.FindStringSubmatch(restErr.Message); lims != nil {
				newlimit, _ := strconv.Atoi(lims[1])
				retry := *command
				retry.Limit = newlimit * 2
				cr, err = c.Do(ctx, endpoint, &retry)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	return parseXPaths(cr.XPaths), nil
}

// parseXPaths converts the XPath strings returned by the Gateway into
// XPath structures. Any that cannot be parsed are skipped.
func parseXPaths(paths []string) (xpaths []*xpath.XPath) {
	for _, p := range paths {
		x, err := xpath.Parse(p)
		if err != nil {
			continue
		}
		xpaths = append(xpaths, x)
	}
	return
}
