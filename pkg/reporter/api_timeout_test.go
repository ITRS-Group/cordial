package reporter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/plugins"
)

// a Netprobe that does not answer must not hold an operation for longer
// than the reporter's timeout
func TestAPIReporterTimeout(t *testing.T) {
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
	conn, err := plugins.Open(u, "e", "s")
	if err != nil {
		t.Fatal(err)
	}
	var rep Report
	rep.Title = "title"
	rep.Dataview.Group = "group"
	a := &APIReporter{conn: conn, timeout: 100 * time.Millisecond}

	start := time.Now()
	err = a.Prepare(rep)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Prepare err = %v, want deadline exceeded", err)
	}
	a.UpdateTable([]string{"a"}, [][]string{{"1"}})
	a.AddHeadline("h", "v")
	if err = a.Reset(rep); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Reset err = %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("operations took %s with a 100ms timeout", d)
	}
}
