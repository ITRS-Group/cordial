package streams

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/rest"
)

func TestRESTStreamWrite(t *testing.T) {
	var method, path, body atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		method.Store(r.Method)
		path.Store(r.URL.Path)
		body.Store(string(b))
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	s, err := NewRESTStream(u, "ent", "smp", "str")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	n, err := s.Write([]byte("hello"))
	if err != nil || n != 5 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
	if method.Load() != "PUT" || path.Load() != "/managedEntity/ent/sampler/smp/stream/str" || body.Load() != "hello" {
		t.Errorf("request = %v %v %v", method.Load(), path.Load(), body.Load())
	}
}

func TestRESTStreamServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "no such stream")
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x")
	n, err := s.Write([]byte("data"))
	if !errors.Is(err, ErrServerError) || !strings.Contains(err.Error(), "no such stream") || n != 0 {
		t.Errorf("n = %d, err = %v", n, err)
	}
}

// TLS certificates must be verified unless SkipVerify is given
func TestRESTStreamVerifiesTLSByDefault(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	s, _ := NewRESTStream(u, "e", "s", "x")
	if _, err := s.Write([]byte("data")); err == nil {
		t.Error("write to a server with an untrusted certificate succeeded without SkipVerify")
	}

	s, _ = NewRESTStream(u, "e", "s", "x", SkipVerify(true))
	if n, err := s.Write([]byte("data")); err != nil || n != 4 {
		t.Errorf("SkipVerify(true): n = %d, err = %v", n, err)
	}

	s, _ = NewRESTStream(u, "e", "s", "x", SkipVerify(false))
	if _, err := s.Write([]byte("data")); err == nil {
		t.Error("SkipVerify(false) must verify certificates")
	}
}

func TestRESTStreamTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x", RESTTimeout(100*time.Millisecond))
	start := time.Now()
	if _, err := s.Write([]byte("data")); err == nil {
		t.Fatal("expected a timeout")
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("write took %s", time.Since(start))
	}
}

func TestRESTStreamAuthAndHeaders(t *testing.T) {
	var user, pass, ct, auth atomic.Value
	var ok atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, has := r.BasicAuth()
		ok.Store(has)
		user.Store(u)
		pass.Store(p)
		ct.Store(r.Header.Get("Content-Type"))
		auth.Store(r.Header.Get("Authorization"))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	s, err := NewRESTStream(u, "e", "s", "x", BasicAuth("me", config.Secret("pw")))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	if !ok.Load() || user.Load() != "me" || pass.Load() != "pw" || ct.Load() != "text/plain; charset=utf-8" {
		t.Errorf("basic = %v %v %v %v", ok.Load(), user.Load(), pass.Load(), ct.Load())
	}
	s.Close()

	s, _ = NewRESTStream(u, "e", "s", "x", Header("Authorization", config.Secret("Bearer tok")))
	if _, err = s.Write([]byte("hi")); err != nil || auth.Load() != "Bearer tok" {
		t.Errorf("header = %v, err %v", auth.Load(), err)
	}
}

func TestRESTStreamTrimsAndReportsLength(t *testing.T) {
	var body atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body.Store(string(b))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x")
	n, err := s.Write([]byte("  hello\n"))
	if err != nil || n != 8 || body.Load() != "hello" {
		t.Errorf("n = %d, err = %v, body = %q", n, err, body.Load())
	}
}

func TestRESTStreamTypedErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "denied", http.StatusForbidden)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x")
	_, err := s.Write([]byte("data"))
	var he *rest.HTTPError
	if !errors.Is(err, ErrServerError) || !errors.As(err, &he) || he.StatusCode != 403 {
		t.Errorf("err = %v", err)
	}
}

// a redirected PUT is re-sent as a GET by Go, which must not look like
// the message was delivered
func TestRESTStreamRedirectIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x")
	n, err := s.Write([]byte("data"))
	var re *rest.RedirectError
	if !errors.As(err, &re) || n != 0 {
		t.Errorf("n = %d, err = %v", n, err)
	}
}

func TestRESTStreamWriteContext(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	u, _ := url.Parse(srv.URL)
	s, _ := NewRESTStream(u, "e", "s", "x", RESTTimeout(0))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := s.WriteContext(ctx, []byte("data")); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
}

func TestRESTStreamNames(t *testing.T) {
	u, _ := url.Parse("http://localhost")
	for _, n := range [][3]string{{"", "s", "x"}, {"e", "..", "x"}, {"e", "s", "a/b"}, {"e", "s", ""}} {
		if _, err := NewRESTStream(u, n[0], n[1], n[2]); err == nil {
			t.Errorf("%q accepted", n)
		}
	}
	if _, err := NewRESTStream(u, "my entity", "s", "x"); err != nil {
		t.Errorf("name with a space rejected: %v", err)
	}
}

func TestZeroRESTStreamDoesNotPanic(t *testing.T) {
	var s RESTStream
	if _, err := s.Write([]byte("x")); err == nil {
		t.Error("expected an error")
	}
	if err := s.Close(); err != nil {
		t.Error(err)
	}
}

func TestOpenValidates(t *testing.T) {
	u, _ := url.Parse("http://localhost")
	if s, err := Open(u, "", "s", ""); err == nil || s != nil {
		t.Errorf("Open with no entity = %v, %v", s, err)
	}
	s, err := Open(u, "e", "smp", "")
	if err != nil || s.name != "smp" {
		t.Fatalf("Open = %v, %v", s, err)
	}
	if err := s.Close(); err != nil {
		t.Error(err)
	}
}

func TestStreamWriteContext(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	u, _ := url.Parse(srv.URL)
	s, err := Open(u, "e", "smp", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if n, err := s.WriteContext(ctx, []byte("m")); !errors.Is(err, context.DeadlineExceeded) || n != 0 {
		t.Errorf("n = %d, err = %v", n, err)
	}
}
