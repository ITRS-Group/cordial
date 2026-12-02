package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// fakeGateway is a minimal Gateway REST command API. Commands against
// a target containing "bad" fail with an HTTP error.
type fakeGateway struct {
	*httptest.Server
	connections atomic.Int32
	targets     []*xpath.XPath
}

func newFakeGateway(t *testing.T, names ...string) *fakeGateway {
	t.Helper()
	g := &fakeGateway{}
	for _, n := range names {
		g.targets = append(g.targets, xpath.NewDataviewPath(n))
	}
	var paths []string
	for _, x := range g.targets {
		paths = append(paths, x.String())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/gatewayinfo/timezone", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("/rest/xpaths/commandTargets", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"status": "ok", "xpaths": paths})
	})
	mux.HandleFunc("/rest/runCommand", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "bad") {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, `{"error":"command failed"}`)
			return
		}
		io.WriteString(w, `{"status":"ok","streamdata":[{"stdout":"done"}]}`)
	})
	mux.HandleFunc("/rest/snapshot/dataview", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"ok","dataview":{"sample-time":"2024-01-02T03:04:05Z","headlines":{"h1":{"value":"1"}},"table":{"r1":{"c1":{"value":"a"},"c2":{"value":"b"}}}}}`)
	})
	g.Server = httptest.NewUnstartedServer(mux)
	g.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			g.connections.Add(1)
		}
	}
	g.Start()
	t.Cleanup(g.Close)
	return g
}

func (g *fakeGateway) dial(t *testing.T) *Connection {
	t.Helper()
	u, _ := url.Parse(g.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRunCommandAllReturnsPerTargetErrors(t *testing.T) {
	g := newFakeGateway(t, "good1", "bad1", "good2", "bad2")
	c := g.dial(t)

	responses, err := c.RunCommandAll(t.Context(), "/PLUGIN:sampleNow", xpath.NewDataviewPath("*"))
	if err == nil {
		t.Fatal("expected an error for the failing targets")
	}
	if len(responses) != 4 {
		t.Errorf("got %d responses, want one per target (4)", len(responses))
	}
	for _, name := range []string{"bad1", "bad2"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not identify target %q: %v", name, err)
		}
	}
	if strings.Contains(err.Error(), "good") {
		t.Errorf("error mentions a successful target: %v", err)
	}
	if u, ok := err.(interface{ Unwrap() []error }); !ok || len(u.Unwrap()) != 2 {
		t.Errorf("want two joined errors, got %v", err)
	}

	// the helpers built on RunCommandAll must report the failure
	if err := c.SampleNow(t.Context(), xpath.NewDataviewPath("*")); err == nil {
		t.Error("SampleNow() reported success although commands failed")
	}
}

func TestRunCommandAllNoErrorWhenAllSucceed(t *testing.T) {
	g := newFakeGateway(t, "one", "two")
	responses, err := g.dial(t).RunCommandAll(t.Context(), "/PLUGIN:sampleNow", xpath.NewDataviewPath("*"))
	if err != nil || len(responses) != 2 {
		t.Fatalf("responses = %d, err = %v", len(responses), err)
	}
}

func TestRunCommandAllNoMatches(t *testing.T) {
	g := newFakeGateway(t)
	responses, err := g.dial(t).RunCommandAll(t.Context(), "/PLUGIN:sampleNow", xpath.NewDataviewPath("*"))
	if !errors.Is(err, ErrNoMatch) || len(responses) != 0 {
		t.Fatalf("responses = %v, err = %v; want a no matches error", responses, err)
	}
}

func TestCookResponseKeepsAllMimeTypes(t *testing.T) {
	cr := cookResponse(CommandResponseRaw{
		MimeType:   []map[string]string{{"stdout": "text/plain"}, {"stderr": "text/html"}, {"execLog": "text/csv"}},
		StreamData: []map[string]string{{"stdout": "  a"}, {"stdout": "b\nc\n"}, {"stdout": "d"}, {"stderr": "e"}, {"unknown": "ignored"}},
	})
	want := map[string]string{"stdout": "text/plain", "stderr": "text/html", "execLog": "text/csv"}
	if !reflect.DeepEqual(cr.MimeType, want) {
		t.Errorf("MimeType = %v, want %v", cr.MimeType, want)
	}
	if cr.StdoutMimeType != "text/plain" {
		t.Errorf("StdoutMimeType = %q", cr.StdoutMimeType)
	}
	if cr.Stdout != "  a\nb\nc\nd" || cr.Stderr != "e" || cr.ExecLog != "" {
		t.Errorf("streams = %q %q %q", cr.Stdout, cr.Stderr, cr.ExecLog)
	}
}

// All calls on a connection must share one connection pool and not
// leave a new Transport with an idle connection behind for each call
func TestDoReusesConnection(t *testing.T) {
	g := newFakeGateway(t, "one")
	c := g.dial(t)
	for range 10 {
		if _, err := c.Do(t.Context(), "/rest/xpaths/commandTargets", &Command{Target: xpath.NewDataviewPath("one")}); err != nil {
			t.Fatal(err)
		}
	}
	if n := g.connections.Load(); n != 1 {
		t.Errorf("%d connections opened, want 1", n)
	}
}

func TestDialGatewaysKeepsCallerURLsAndJoinsErrors(t *testing.T) {
	var urls []*url.URL
	for _, s := range []string{"http://127.0.0.1:1/", "http://127.0.0.1:2/", "http://127.0.0.1:3/"} {
		u, _ := url.Parse(s)
		urls = append(urls, u)
	}
	orig := append([]*url.URL(nil), urls...)
	for range 5 {
		_, err := DialGateways(t.Context(), urls)
		if err == nil {
			t.Fatal("expected all gateways to fail")
		}
		if j, ok := err.(interface{ Unwrap() []error }); !ok || len(j.Unwrap()) != 3 {
			t.Fatalf("want 3 joined errors, got %v", err)
		}
		if !reflect.DeepEqual(urls, orig) {
			t.Fatalf("caller's slice was reordered: %v", urls)
		}
	}
}

func TestSnapshot(t *testing.T) {
	g := newFakeGateway(t, "dv")
	c := g.dial(t)

	dv, err := c.Snapshot(t.Context(), xpath.NewDataviewPath("dv"), "Name")
	if err != nil {
		t.Fatal(err)
	}
	if dv.Name != "dv" || dv.Headlines["h1"].Value != "1" {
		t.Errorf("dataview = %+v", dv)
	}
	if want := []string{"Name", "c1", "c2"}; !reflect.DeepEqual(dv.ColumnOrder, want) {
		t.Errorf("ColumnOrder = %v, want %v", dv.ColumnOrder, want)
	}

	dv, err = c.Snapshot(t.Context(), xpath.NewDataviewPath("dv"), "")
	if err != nil || dv.ColumnOrder[0] != "rowname" {
		t.Errorf("default rowname: %v, %v", dv.ColumnOrder, err)
	}
}

// a target that is not a dataview must not panic
func TestSnapshotRejectsNonDataviewTarget(t *testing.T) {
	g := newFakeGateway(t, "dv")
	c := g.dial(t)
	for name, target := range map[string]*xpath.XPath{
		"nil":     nil,
		"sampler": xpath.New(&xpath.Sampler{Name: "s"}),
		"empty":   {},
	} {
		if _, err := c.Snapshot(t.Context(), target, ""); !errors.Is(err, os.ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestErrorIsTyped(t *testing.T) {
	g := newFakeGateway(t, "bad1")
	c := g.dial(t)

	_, err := c.Do(t.Context(), "/rest/runCommand", &Command{Name: "x", Target: xpath.NewDataviewPath("bad1")})
	var restErr *Error
	if !errors.As(err, &restErr) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if restErr.StatusCode != http.StatusInternalServerError || restErr.Message != "command failed" {
		t.Errorf("error = %+v", restErr)
	}
	if want := "500 Internal Server Error: command failed"; err.Error() != want {
		t.Errorf("Error() = %q, want %q", err, want)
	}
}

func TestForbiddenIsReportedOnDial(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := r.BasicAuth(); !ok {
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, `{"error":"User cannot be authenticated"}`)
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)

	_, err := DialGateway(t.Context(), u)
	var restErr *Error
	if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusForbidden {
		t.Fatalf("err = %v, want a 403 *Error", err)
	}

	c, err := DialGateway(t.Context(), u, SetBasicAuth("user", []byte("pw")))
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}

func TestContextCancellation(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/gatewayinfo/timezone" {
			io.WriteString(w, `{"status":"finished"}`)
			return
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = c.Match(ctx, xpath.NewDataviewPath("x"), 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("call was not cancelled promptly")
	}
}

func TestHTTPClientOption(t *testing.T) {
	g := newFakeGateway(t, "one")
	var used atomic.Int32
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		used.Add(1)
		return http.DefaultTransport.RoundTrip(r)
	})}
	u, _ := url.Parse(g.URL)
	c, err := DialGateway(t.Context(), u, HTTPClient(client))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.CommandTargets(t.Context(), "x", xpath.NewDataviewPath("one")); err != nil {
		t.Fatal(err)
	}
	if used.Load() != 2 { // ping and command targets
		t.Errorf("supplied client used %d times, want 2", used.Load())
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMatchRetriesWithHintedLimit(t *testing.T) {
	var limits []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/gatewayinfo/timezone" {
			io.WriteString(w, `{"status":"finished"}`)
			return
		}
		var cmd struct {
			Limit int `json:"limit"`
		}
		json.NewDecoder(r.Body).Decode(&cmd)
		limits = append(limits, cmd.Limit)
		if cmd.Limit == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, `{"error":"target matches at least 150 items"}`)
			return
		}
		io.WriteString(w, `{"xpaths":["/geneos/gateway/directory/probe/managedEntity/sampler/dataview[(@name=\"a\")]"]}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Match(t.Context(), xpath.NewDataviewPath("*"), 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, err %v", got, err)
	}
	if want := []int{0, 300}; !reflect.DeepEqual(limits, want) {
		t.Errorf("limits = %v, want %v", limits, want)
	}
}

// Gateways return command failures as an HTTP error status with a
// normal response document, not a {"error": "..."} document
func TestErrorStatusWithResponseDocument(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/runCommand" {
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, `{"mimetype":[{"stderr":"text/plain"}],"streamdata":[{"stderr":"Permission denied to run: '/PLUGIN:sampleNow'"}],"status":"error"}`)
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}

	cr, err := c.Do(t.Context(), "/rest/runCommand", &Command{Name: "/PLUGIN:sampleNow", Target: xpath.NewDataviewPath("x")})
	var restErr *Error
	if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusForbidden {
		t.Fatalf("err = %v, want a 403 *Error", err)
	}
	if want := "403 Forbidden: Permission denied to run: '/PLUGIN:sampleNow'"; err.Error() != want {
		t.Errorf("Error() = %q, want %q", err, want)
	}
	if cr.Status != "error" || !strings.Contains(cr.Stderr, "Permission denied") {
		t.Errorf("response = %+v", cr)
	}
}

func TestErrorStatusWithUnknownBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/runCommand" {
			w.WriteHeader(http.StatusBadGateway)
			io.WriteString(w, "<html>proxy error</html>")
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, _ := DialGateway(t.Context(), u)

	_, err := c.Do(t.Context(), "/rest/runCommand", &Command{})
	var restErr *Error
	if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusBadGateway || !strings.Contains(restErr.Message, "proxy error") {
		t.Fatalf("err = %v", err)
	}
}

// a single message is returned exactly as received, whether or not it
// is multi-line or ends with a newline
func TestCookResponseKeepsSingleMessageExactly(t *testing.T) {
	for _, msg := range []string{"one line", "one line\n", "<p>a</p>\n<p>b</p>", "  indented\n\ttabbed\n"} {
		cr := cookResponse(CommandResponseRaw{StreamData: []map[string]string{{"stdout": msg}}})
		if cr.Stdout != msg {
			t.Errorf("Stdout = %q, want %q", cr.Stdout, msg)
		}
	}
}

func TestBearerToken(t *testing.T) {
	var gotAuth atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth.Store(r.Header.Get("Authorization"))
		if r.URL.Path == "/rest/authorize" {
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			io.WriteString(w, `{"access_token":"tok1","expires":4102444800,"token_type":"Bearer"}`)
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)

	c, err := DialGateway(t.Context(), u, SetBearerToken(Token{AccessToken: []byte("tok0")}))
	if err != nil {
		t.Fatal(err)
	}
	if got := gotAuth.Load(); got != "Bearer tok0" {
		t.Errorf("Authorization = %v, want Bearer tok0", got)
	}

	tok, err := c.Authorize(t.Context())
	if err != nil || string(tok.AccessToken) != "tok1" || tok.Expired() {
		t.Fatalf("token = %+v, err = %v", tok, err)
	}
	c.SetToken(tok)
	if _, err := c.Do(t.Context(), "/rest/gatewayinfo/timezone", &Command{}); err != nil {
		t.Fatal(err)
	}
	if got := gotAuth.Load(); got != "Bearer tok1" {
		t.Errorf("Authorization = %v, want Bearer tok1", got)
	}

	// an expired token is not sent
	gotAuth.Store("")
	c.SetToken(Token{AccessToken: []byte("old"), Expires: 1})
	_, err = c.Do(t.Context(), "/rest/gatewayinfo/timezone", &Command{})
	if !errors.Is(err, ErrTokenExpired) {
		t.Errorf("err = %v, want ErrTokenExpired", err)
	}
	if got := gotAuth.Load(); got != "" {
		t.Errorf("a request was sent with an expired token: %v", got)
	}
}

func TestAuthorizeWithoutSSOAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/authorize" {
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, `{"error":"SSO agent not available"}`)
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Authorize(t.Context())
	var restErr *Error
	if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusForbidden || restErr.Message != "SSO agent not available" {
		t.Errorf("err = %v", err)
	}
}

func TestTokenSecret(t *testing.T) {
	var tok Token
	if err := json.Unmarshal([]byte(`{"access_token":"abc.def_ghi","expires":4102444800,"token_type":"Bearer"}`), &tok); err != nil {
		t.Fatal(err)
	}
	if string(tok.AccessToken) != "abc.def_ghi" || tok.Expires != 4102444800 || tok.TokenType != "Bearer" {
		t.Errorf("token = %q %d %q", tok.AccessToken, tok.Expires, tok.TokenType)
	}

	// escaped text is decoded
	if err := json.Unmarshal([]byte(`{"access_token":"a\u0062c\"d"}`), &tok); err != nil || string(tok.AccessToken) != `abc"d` {
		t.Errorf("escaped token = %q, err = %v", tok.AccessToken, err)
	}

	// a token does not show its access token when printed
	tok = Token{AccessToken: []byte("sekrit"), Expires: 4102444800}
	for _, s := range []string{tok.String(), fmt.Sprint(tok), fmt.Sprintf("%v", &tok)} {
		if strings.Contains(s, "sekrit") {
			t.Errorf("printed token includes the access token: %q", s)
		}
	}
}

// the connection keeps its own copy of tokens and passwords, which it
// clears when they are replaced and when it is closed
func TestConnectionClearsCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)

	callers := []byte("tok0")
	c, err := DialGateway(t.Context(), u, SetBearerToken(Token{AccessToken: callers}))
	if err != nil {
		t.Fatal(err)
	}
	// a copy, so clearing it does not affect the caller's, or the other way
	held := c.token.AccessToken
	if string(held) != "tok0" || &held[0] == &callers[0] {
		t.Fatalf("held = %q, not a separate copy", held)
	}
	clear(callers)
	if string(c.token.AccessToken) != "tok0" {
		t.Errorf("connection's token changed when the caller cleared theirs")
	}

	// replaced
	c.SetToken(Token{AccessToken: []byte("tok1")})
	if string(held) != "\x00\x00\x00\x00" || string(c.token.AccessToken) != "tok1" {
		t.Errorf("old = %q, new = %q", held, c.token.AccessToken)
	}

	// switching to a password clears the token
	oldToken := c.token.AccessToken
	c.mu.Lock()
	SetBasicAuth("user", []byte("pw"))(c)
	c.mu.Unlock()
	if string(oldToken) != "\x00\x00\x00\x00" || c.authType != authBasic {
		t.Errorf("token = %q, authType = %v", oldToken, c.authType)
	}

	// closed
	pw := c.password
	c.Close()
	if string(pw) != "\x00\x00" || c.password != nil || c.authType != authNone {
		t.Errorf("password = %q, authType = %v after Close", pw, c.authType)
	}
}

// a failed dial must not leave the credentials it copied behind
func TestFailedDialClearsCredentials(t *testing.T) {
	var captured *Connection
	capture := func(c *Connection) { captured = c }
	u, _ := url.Parse("http://127.0.0.1:1/")

	pw := []byte("secret")
	_, err := DialGateway(t.Context(), u, SetBasicAuth("user", pw), capture)
	if err == nil {
		t.Fatal("expected the dial to fail")
	}
	if captured == nil || captured.password != nil || captured.authType != authNone {
		t.Errorf("connection still has credentials: %+v", captured)
	}
	if string(pw) != "secret" {
		t.Error("the caller's password was cleared")
	}

	captured = nil
	_, err = DialGateways(t.Context(), []*url.URL{u}, SetBearerToken(Token{AccessToken: []byte("tok")}), capture)
	if err == nil || captured == nil || captured.token.AccessToken != nil {
		t.Errorf("err = %v, token = %q", err, captured.token.AccessToken)
	}
}

// Redial on a connection that cannot reach a gateway leaves it with no
// endpoint, but able to be redialled
func TestRedialFailureKeepsConnectionUsable(t *testing.T) {
	var down atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, `{"status":"finished"}`)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)

	c, err := DialGateway(t.Context(), u, SetBasicAuth("user", []byte("pw")))
	if err != nil {
		t.Fatal(err)
	}

	down.Store(true)
	if err := c.Redial(t.Context()); err == nil {
		t.Fatal("expected Redial to fail")
	}
	if c.getBaseURL() != nil {
		t.Error("a failed endpoint is still selected")
	}
	if _, err := c.GatewayInfo(t.Context()); err == nil || !strings.Contains(err.Error(), "no gateway selected") {
		t.Errorf("err = %v, want no gateway selected", err)
	}
	if string(c.password) != "pw" {
		t.Error("credentials were cleared by a failed Redial")
	}

	down.Store(false)
	if err := c.Redial(t.Context()); err != nil {
		t.Fatalf("Redial after recovery: %v", err)
	}
	if _, err := c.Do(t.Context(), "/rest/gatewayinfo/timezone", &Command{}); err != nil {
		t.Errorf("call after Redial: %v", err)
	}
}
