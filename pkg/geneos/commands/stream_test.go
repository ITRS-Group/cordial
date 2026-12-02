package commands

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// streamConnection returns a connection to a Gateway that serves the
// run command endpoint with handler, using a client with a short
// timeout to check that it does not apply to streams
func streamConnection(t *testing.T, handler http.HandlerFunc) *Connection {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/gatewayinfo/timezone", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"finished"}`)
	})
	mux.HandleFunc("/rest/runCommand", handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u, HTTPClient(&http.Client{Timeout: 100 * time.Millisecond}))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func writeSSE(w http.ResponseWriter, lines ...string) {
	for _, l := range lines {
		io.WriteString(w, l+"\n\n")
		w.(http.Flusher).Flush()
	}
}

// holdOpen waits for the client to close the connection, as a Gateway
// does after the final status message of a stream
func holdOpen(r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-time.After(10 * time.Second):
	}
}

func TestStream(t *testing.T) {
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("Accept = %q", got)
		}
		io.WriteString(w, "#Geneos Command Stream\n\n")
		writeSSE(w, `data: {"mimetype":[{"execLog":"text/plain"},{"stderr":"text/plain"},{"stdout":"text/html"}]}`,
			`data: {"stdout":"one\ntwo\n"}`)
		// longer than the client timeout
		time.Sleep(250 * time.Millisecond)
		writeSSE(w, `data: {"execLog":"log"}`, `data: {"stdout":"three"}`, `data: {"status":"finished"}`)
		holdOpen(r)
	})

	var got []Event
	for ev, err := range c.Stream(t.Context(), "/PLUGIN:x", xpath.NewDataviewPath("dv"), Arg(1, "a")) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, ev)
	}
	want := []Event{
		{"stdout", "one\ntwo\n", "text/html"},
		{"execLog", "log", "text/plain"},
		{"stdout", "three", "text/html"},
	}
	if len(got) != len(want) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestStreamCommandError(t *testing.T) {
	// a command that fails after it starts, with HTTP 200
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		writeSSE(w, `data: {"stderr":"it broke"}`, `data: {"status":"error"}`)
		holdOpen(r)
	})
	var events int
	var gotErr error
	for ev, err := range c.Stream(t.Context(), "/X:y", xpath.NewDataviewPath("dv")) {
		if err != nil {
			gotErr = err
			break
		}
		if ev.Stream != "stderr" {
			t.Errorf("event = %+v", ev)
		}
		events++
	}
	var restErr *Error
	if events != 1 || !errors.As(gotErr, &restErr) || restErr.Message != "it broke" {
		t.Errorf("events = %d, err = %v", events, gotErr)
	}
}

// the Gateway sends command errors as a stream with an HTTP error status
func TestStreamRejected(t *testing.T) {
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "#Geneos Command Stream\n\n"+
			"data: {\"mimetype\":[{\"stderr\":\"text/plain\"}]}\n\n"+
			"data: {\"stderr\":\"Cannot find Command: '/NOSUCH:cmd'\"}\n\n"+
			"data: {\"status\":\"error\"}\n\n")
		w.(http.Flusher).Flush()
		holdOpen(r)
	})
	for ev, err := range c.Stream(t.Context(), "/NOSUCH:cmd", xpath.NewDataviewPath("dv")) {
		if err == nil {
			t.Fatalf("unexpected event %+v", ev)
		}
		var restErr *Error
		if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusBadRequest || restErr.Message != "Cannot find Command: '/NOSUCH:cmd'" {
			t.Errorf("err = %v", err)
		}
	}

	// and other errors as JSON
	c = streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"error":"User cannot be authenticated"}`)
	})
	for _, err := range c.Stream(t.Context(), "/X:y", xpath.NewDataviewPath("dv")) {
		var restErr *Error
		if !errors.As(err, &restErr) || restErr.StatusCode != http.StatusForbidden || restErr.Message != "User cannot be authenticated" {
			t.Errorf("err = %v", err)
		}
	}
}

func TestStreamCutOff(t *testing.T) {
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		writeSSE(w, `data: {"stdout":"partial"}`)
	})
	var n int
	var gotErr error
	for _, err := range c.Stream(t.Context(), "/X:y", xpath.NewDataviewPath("dv")) {
		if err != nil {
			gotErr = err
			break
		}
		n++
	}
	if n != 1 || !errors.Is(gotErr, io.ErrUnexpectedEOF) {
		t.Errorf("events = %d, err = %v", n, gotErr)
	}
}

// stopping early, or cancelling, must end the request on the Gateway
func TestStreamStopsEarly(t *testing.T) {
	ended := make(chan struct{})
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		defer close(ended)
		writeSSE(w, `data: {"stdout":"first"}`)
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	})
	for ev, err := range c.Stream(t.Context(), "/X:y", xpath.NewDataviewPath("dv")) {
		if err != nil || ev.Text != "first" {
			t.Fatalf("ev = %+v, err = %v", ev, err)
		}
		break
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the request was not cancelled when the iteration stopped")
	}
}

func TestStreamContextCancel(t *testing.T) {
	c := streamConnection(t, func(w http.ResponseWriter, r *http.Request) {
		writeSSE(w, `data: {"stdout":"first"}`)
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var gotErr error
	for ev, err := range c.Stream(ctx, "/X:y", xpath.NewDataviewPath("dv")) {
		if err != nil {
			gotErr = err
			break
		}
		if strings.TrimSpace(ev.Text) == "first" {
			cancel()
		}
	}
	if !errors.Is(gotErr, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", gotErr)
	}
}
