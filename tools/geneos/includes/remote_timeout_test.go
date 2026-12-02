package includes

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// a remote include that never answers must not stop a listing
func TestRemoteIncludeMetadataTimesOut(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	old := remoteIncludeTimeout
	remoteIncludeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { remoteIncludeTimeout = old })

	start := time.Now()
	_, _, status, _, _ := fetchRemoteIncludeMetadata(srv.URL + "/inc.xml")
	if status == includeStatusOK {
		t.Errorf("status = %q for a server that never answered", status)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}
