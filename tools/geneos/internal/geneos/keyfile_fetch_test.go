package geneos

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchKeyFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write([]byte("salt=abc\nkey=00\n"))
		case "/missing":
			http.Error(w, "<html>not found</html>", http.StatusNotFound)
		case "/huge":
			w.Write([]byte(strings.Repeat("x", maxKeyFileSize+10)))
		}
	}))
	defer srv.Close()

	if b, err := fetchKeyFile(srv.URL + "/ok"); err != nil || !strings.HasPrefix(string(b), "salt=abc") {
		t.Errorf("ok: %q, %v", b, err)
	}
	if _, err := fetchKeyFile(srv.URL + "/missing"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("missing: err = %v, want a 404 error", err)
	}
	if _, err := fetchKeyFile(srv.URL + "/huge"); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("huge: err = %v", err)
	}
}
