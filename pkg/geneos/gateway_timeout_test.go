package geneos

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// a setup file URL that never answers must not hold the caller
// indefinitely when no timeout is given
func TestReadGatewayDefaultTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	old := defaultGatewayTimeout
	defaultGatewayTimeout = 100 * time.Millisecond
	t.Cleanup(func() { defaultGatewayTimeout = old })

	start := time.Now()
	if _, err := ReadGateway(srv.URL + "/setup.xml"); err == nil {
		t.Fatal("expected a timeout error")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}
