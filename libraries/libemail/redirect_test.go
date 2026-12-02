package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// a webhook that redirects with a status that turns the POST into a GET
// must not count as sent, even if the GET is answered with a success
func TestPostWebhooksRedirects(t *testing.T) {
	for _, tc := range []struct {
		code     int
		wantSent int
		wantBody string
	}{
		{http.StatusMovedPermanently, 0, ""},
		{http.StatusFound, 0, ""},
		{http.StatusSeeOther, 0, ""},
		{http.StatusTemporaryRedirect, 1, `{"a":1}`},
		{http.StatusPermanentRedirect, 1, `{"a":1}`},
	} {
		var method atomic.Value
		var body atomic.Value
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			method.Store(r.Method)
			body.Store(string(b))
		}))
		redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, tc.code)
		}))

		sent := postWebhooks(http.DefaultClient, []string{redirector.URL}, []byte(`{"a":1}`))
		if sent != tc.wantSent {
			t.Errorf("%d: sent = %d, want %d", tc.code, sent, tc.wantSent)
		}
		if tc.wantSent == 0 && method.Load() != nil {
			t.Errorf("%d: the redirect target was called with %v", tc.code, method.Load())
		}
		if tc.wantSent == 1 && (method.Load() != "POST" || body.Load() != tc.wantBody) {
			t.Errorf("%d: target got %v %q", tc.code, method.Load(), body.Load())
		}
		redirector.Close()
		target.Close()
	}
}
