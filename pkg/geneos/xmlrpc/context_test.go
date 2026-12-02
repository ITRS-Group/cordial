package xmlrpc

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// a cancelled context must end a request that the server is holding,
// for a client, a sampler and a dataview derived with WithContext
func TestWithContextEndsRequests(t *testing.T) {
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

	smp, _ := NewClient(u).Sampler("e", "s")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	if err := smp.WithContext(ctx).WriteMessage("x", "m"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("sampler err = %v", err)
	}
	dv := smp.WithContext(ctx).Dataview("g", "v")
	if _, err := dv.RowNames(); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("dataview err = %v", err)
	}
	if err := (smp.Client.WithContext(ctx)).String() == ""; err {
		t.Error("empty client string")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}

// WithContext must not change the original, nor affect its requests
func TestWithContextLeavesOriginal(t *testing.T) {
	r := newRPCRecorder(t, func(string) string { return boolTrue })
	s := r.sampler(t)
	ctx, cancel := context.WithCancel(context.Background())
	derived := s.WithContext(ctx)
	cancel()
	if err := derived.Heartbeat(); !errors.Is(err, context.Canceled) {
		t.Errorf("derived err = %v", err)
	}
	if err := s.Heartbeat(); err != nil {
		t.Errorf("original err = %v", err)
	}
}
