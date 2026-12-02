package rest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBadResponseTypeNotSent(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()
	c := NewClient(BaseURLString(srv.URL))
	var v struct{ OK bool }
	if _, err := c.Post(context.Background(), "x", "{}", v); err == nil {
		t.Error("expected an error for a non-pointer response")
	}
	if hits.Load() != 0 {
		t.Errorf("request was sent %d times, want 0", hits.Load())
	}
}

func TestPatchAndAccept(t *testing.T) {
	var method, accept, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, accept = r.Method, r.Header.Get("Accept")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()
	c := NewClient(BaseURLString(srv.URL))
	var out map[string]any
	if _, err := c.Patch(context.Background(), "x", map[string]int{"a": 1}, &out); err != nil {
		t.Fatal(err)
	}
	if method != "PATCH" || body != `{"a":1}` {
		t.Errorf("got %s %q", method, body)
	}
	if !strings.HasPrefix(accept, "application/json") {
		t.Errorf("Accept = %q", accept)
	}
}

func TestMaxResponseSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, strings.Repeat("x", 100))
	}))
	defer srv.Close()
	var s string
	_, err := NewClient(BaseURLString(srv.URL), MaxResponseSize(10)).Get(context.Background(), "x", nil, &s)
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Errorf("err = %v, want ErrResponseTooLarge", err)
	}
	if _, err = NewClient(BaseURLString(srv.URL), MaxResponseSize(100)).Get(context.Background(), "x", nil, &s); err != nil || len(s) != 100 {
		t.Errorf("exact size: err = %v, len = %d", err, len(s))
	}
}

func TestTrailingJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true} {"second":1}`)
	}))
	defer srv.Close()
	var m map[string]any
	if _, err := NewClient(BaseURLString(srv.URL)).Get(context.Background(), "x", nil, &m); err == nil {
		t.Error("expected an error for trailing data")
	}
}

func TestClose(t *testing.T) {
	c := NewClient()
	c.SetAuth("X-Key", "secret")
	c.Close()
	if c.authValue != "" {
		t.Error("auth value not cleared")
	}
}

func TestOpenAndReadEvents(t *testing.T) {
	var accept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accept = r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "#Stream\n\ndata: {\"n\":1}\n\ndata:{\"n\":2}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done() // held open like the Gateway
	}))
	defer srv.Close()
	c := NewClient(BaseURLString(srv.URL), HTTPClient(&http.Client{Timeout: 1}))
	resp, err := c.Open(context.Background(), "POST", "x", map[string]int{}, "text/event-stream")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 || accept != "text/event-stream" {
		t.Errorf("status %d accept %q", resp.StatusCode, accept)
	}
	var got []string
	err = ReadEvents(resp.Body, func(d []byte) bool {
		got = append(got, string(d))
		return len(got) < 2
	})
	if err != nil || strings.Join(got, "|") != `{"n":1}|{"n":2}` {
		t.Errorf("err %v got %q", err, got)
	}
}

func TestLimitReader(t *testing.T) {
	b, err := io.ReadAll(LimitReader(strings.NewReader("12345"), 5))
	if err != nil || string(b) != "12345" {
		t.Errorf("exact: %q, %v", b, err)
	}
	if _, err = io.ReadAll(LimitReader(strings.NewReader("123456"), 5)); !errors.Is(err, ErrResponseTooLarge) {
		t.Errorf("over: err = %v", err)
	}
}
