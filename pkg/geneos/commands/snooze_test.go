package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

type multiRequest struct {
	Command string            `json:"command"`
	Targets []string          `json:"targets"`
	Args    map[string]string `json:"args"`
	Limit   int               `json:"limit"`
}

// snoozeGateway serves n matching targets for commandTargets and
// records the multiple target requests
func snoozeGateway(t *testing.T, n int) (*Connection, func() []multiRequest, func() []int) {
	t.Helper()
	var mu sync.Mutex
	var requests []multiRequest
	var limits []int
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/xpaths/commandTargets": func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Limit int `json:"limit"`
			}
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &req)
			mu.Lock()
			limits = append(limits, req.Limit)
			mu.Unlock()
			if req.Limit == 0 && n > 100 {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"error":"Command target matches at least %d items; limit is 100"}`, n)
				return
			}
			var paths []string
			for i := range n {
				paths = append(paths, xpath.New(&xpath.Probe{Name: fmt.Sprintf("p%03d", i)}).String())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"xpaths": paths})
		},
		"/rest/runCommandOnMultipleTargets": func(w http.ResponseWriter, r *http.Request) {
			var req multiRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			mu.Lock()
			requests = append(requests, req)
			mu.Unlock()
			var results []map[string]any
			for _, tg := range req.Targets {
				results = append(results, map[string]any{
					"target":     tg,
					"mimetype":   []map[string]string{{"stdout": "text/plain"}},
					"streamdata": []map[string]string{{"stdout": "info for " + tg + "\n"}},
					"status":     "finished",
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"results": results, "status": "finished"})
		},
	})
	return c, func() []multiRequest { mu.Lock(); defer mu.Unlock(); return requests },
		func() []int { mu.Lock(); defer mu.Unlock(); return limits }
}

func TestSnoozeCommandsForTargetTypes(t *testing.T) {
	entity := xpath.New(&xpath.Entity{Name: "e"})
	probe := xpath.New(&xpath.Probe{Name: "p"})
	dataview := xpath.NewDataviewPath("dv")
	headline := xpath.NewHeadlinePath("h")
	cell := xpath.NewTableCellPath("r", "c")

	tests := []struct {
		name       string
		target     *xpath.XPath
		snooze     string
		snoozeArgs map[string]string
		unsnooze   string
		unArgs     map[string]string
	}{
		{"entity", entity, "/SNOOZE:manual", map[string]string{"1": "why"}, "/SNOOZE:unsnooze", nil},
		{"probe", probe, "/SNOOZE:manual", map[string]string{"1": "why"}, "/SNOOZE:unsnooze", nil},
		{"dataview", dataview, "/SNOOZE:manualAllMe", map[string]string{"1": "why", "5": "this"}, "/SNOOZE:unsnoozeAllMe", map[string]string{"1": "this"}},
		{"headline", headline, "/SNOOZE:manualAllMe", map[string]string{"1": "why", "5": "this"}, "/SNOOZE:unsnoozeAllMe", map[string]string{"1": "this"}},
		{"cell", cell, "/SNOOZE:manualAllMe", map[string]string{"1": "why", "5": "this"}, "/SNOOZE:unsnoozeAllMe", map[string]string{"1": "this"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, requests, _ := snoozeGateway(t, 2)
			if err := c.SnoozeManual(t.Context(), tc.target, "why"); err != nil {
				t.Fatal(err)
			}
			if err := c.Unsnooze(t.Context(), tc.target); err != nil {
				t.Fatal(err)
			}
			got := requests()
			if len(got) != 2 {
				t.Fatalf("%d requests, want 1 for each of snooze and unsnooze", len(got))
			}
			for i, want := range []struct {
				command string
				args    map[string]string
			}{{tc.snooze, tc.snoozeArgs}, {tc.unsnooze, tc.unArgs}} {
				if got[i].Command != want.command || len(got[i].Targets) != 2 || len(got[i].Args) != len(want.args) {
					t.Errorf("request %d = %+v, want %s %v", i, got[i], want.command, want.args)
				}
				for k, v := range want.args {
					if got[i].Args[k] != v {
						t.Errorf("request %d args = %v, want %v", i, got[i].Args, want.args)
					}
				}
			}
		})
	}
}

func TestSnoozeUnsupportedTarget(t *testing.T) {
	c, requests, _ := snoozeGateway(t, 1)
	for _, target := range []*xpath.XPath{nil, {}} {
		if err := c.SnoozeManual(t.Context(), target, "x"); !errors.Is(err, ErrUnsupportedTarget) {
			t.Errorf("SnoozeManual(%v) err = %v", target, err)
		}
		if err := c.Unsnooze(t.Context(), target); !errors.Is(err, ErrUnsupportedTarget) {
			t.Errorf("Unsnooze(%v) err = %v", target, err)
		}
	}
	if len(requests()) != 0 {
		t.Error("requests were sent for unsupported targets")
	}
}

func TestSnoozeBatchesAndRetriesLimit(t *testing.T) {
	c, requests, limits := snoozeGateway(t, 250)
	if err := c.SnoozeManual(t.Context(), xpath.New(&xpath.Probe{Name: "*"}), "bulk"); err != nil {
		t.Fatal(err)
	}
	var sizes []int
	for _, r := range requests() {
		sizes = append(sizes, len(r.Targets))
		if r.Limit != len(r.Targets) {
			t.Errorf("limit = %d for %d targets", r.Limit, len(r.Targets))
		}
	}
	if len(sizes) != 3 || sizes[0] != 100 || sizes[1] != 100 || sizes[2] != 50 {
		t.Errorf("batch sizes = %v, want [100 100 50]", sizes)
	}
	if l := limits(); len(l) != 2 || l[0] != 0 || l[1] != 500 {
		t.Errorf("commandTargets limits = %v, want [0 500]", l)
	}
}

func TestSnoozeNoMatchAndInfo(t *testing.T) {
	c, _, _ := snoozeGateway(t, 0)
	if err := c.Unsnooze(t.Context(), xpath.New(&xpath.Probe{Name: "p"})); !errors.Is(err, ErrNoMatch) {
		t.Errorf("err = %v, want ErrNoMatch", err)
	}

	c, _, _ = snoozeGateway(t, 2)
	crs, err := c.SnoozeInfo(t.Context(), xpath.New(&xpath.Probe{Name: "*"}))
	if err != nil || len(crs) != 2 || crs[0].Stdout == "" {
		t.Errorf("crs = %+v, err = %v", crs, err)
	}
}
