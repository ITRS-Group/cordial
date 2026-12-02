package commands

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/itrs-group/cordial/pkg/rest"
)

// a Gateway behind a proxy that redirects a POST must not be seen to
// have run the command
func TestRedirectedCommandIsAnError(t *testing.T) {
	var posts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts++
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","streamdata":[]}`))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	c := &Connection{baseURL: u}
	_, err := c.Do(context.Background(), "/rest/runCommand", &Command{Name: "x"})
	var re *rest.RedirectError
	if !errors.As(err, &re) {
		t.Fatalf("err = %v, want *rest.RedirectError", err)
	}
	if posts != 1 {
		t.Errorf("posts = %d", posts)
	}
}

func TestErrorUnwrapsToHTTPError(t *testing.T) {
	var err error = &Error{StatusCode: http.StatusForbidden, Status: "403 Forbidden", Message: "no"}
	var he *rest.HTTPError
	if !errors.As(err, &he) || he.StatusCode != 403 || he.Status != "403 Forbidden" {
		t.Errorf("As = %v, %+v", errors.As(err, &he), he)
	}
	err = &Error{StatusCode: http.StatusOK, Status: "error", Message: "failed"}
	if errors.As(err, &he) {
		t.Error("a command error in a 200 response should not unwrap")
	}
}
