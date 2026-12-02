package commands

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// endpointServer serves handlers for paths, plus the ping endpoint
func endpointServer(t *testing.T, handlers map[string]http.HandlerFunc) *Connection {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/gatewayinfo/timezone", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"gatewayinfo":{"timezone":"Australia/Sydney","localTime":"2026-12-02T11:12:46","offsetFromUtc":"+11:00"}}`)
	})
	for p, h := range handlers {
		mux.HandleFunc(p, h)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	c, err := DialGateway(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestGatewayInfo(t *testing.T) {
	c := endpointServer(t, nil)
	gi, err := c.GatewayInfo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gi.Timezone != "Australia/Sydney" || gi.OffsetFromUTC != "+11:00" {
		t.Errorf("info = %+v", gi)
	}
	tm, err := gi.Time()
	if err != nil {
		t.Fatal(err)
	}
	if _, off := tm.Zone(); off != 11*3600 || tm.Hour() != 11 {
		t.Errorf("time = %v", tm)
	}
}

func TestAlive(t *testing.T) {
	status := http.StatusOK
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/liveness": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) },
	})
	for _, tc := range []struct {
		status  int
		alive   bool
		wantErr bool
	}{
		{http.StatusOK, true, false},
		{http.StatusServiceUnavailable, false, false},
		{http.StatusInternalServerError, false, true},
	} {
		status = tc.status
		alive, err := c.Alive(t.Context())
		if alive != tc.alive || (err != nil) != tc.wantErr {
			t.Errorf("status %d: alive = %v, err = %v", tc.status, alive, err)
		}
	}
}

func TestCommandsAndAvailableCommands(t *testing.T) {
	const cmds = `{"commands":[{"name":"/SNOOZE:manualAllMe","menuPath":["Snooze","Manual"],"groups":["/GATEWAY","/SNOOZE"],"description":"Snooze until manually unsnoozed","type":"Internal","targets":["/geneos/gateway/directory/probe/managedEntity/sampler"],"arguments":[{"index":1,"type":"multi-line string","description":"User comment"},{"index":5,"type":"options","options":[{"name":"This ManagedEntity only","value":"this"}],"default":"this","description":"Snooze on"}],"mimeTypes":[{"execLog":"text/plain"},{"stdout":"text/plain"}]}]}`
	var gotBody string
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/commands/all": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			io.WriteString(w, cmds)
		},
		"/rest/commands/available": func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
			io.WriteString(w, cmds)
		},
	})

	all, err := c.Commands(t.Context())
	if err != nil || len(all) != 1 {
		t.Fatalf("commands = %v, err = %v", all, err)
	}
	cmd := all[0]
	if cmd.Name != "/SNOOZE:manualAllMe" || cmd.Type != "Internal" || !reflect.DeepEqual(cmd.MenuPath, []string{"Snooze", "Manual"}) {
		t.Errorf("command = %+v", cmd)
	}
	if want := (MimeTypes{"execLog": "text/plain", "stdout": "text/plain"}); !reflect.DeepEqual(cmd.MimeTypes, want) {
		t.Errorf("MimeTypes = %v, want %v", cmd.MimeTypes, want)
	}
	if len(cmd.Arguments) != 2 || cmd.Arguments[1].Index != 5 || cmd.Arguments[1].Default != "this" || cmd.Arguments[1].Options[0].Value != "this" {
		t.Errorf("arguments = %+v", cmd.Arguments)
	}

	if _, err := c.AvailableCommands(t.Context(), xpath.NewDataviewPath("dv"), "^/SNOOZE:"); err != nil {
		t.Fatal(err)
	}
	var req struct {
		Target      string
		NamePattern string
	}
	if err := json.Unmarshal([]byte(gotBody), &req); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(req.Target, `dataview[(@name="dv")]`) || req.NamePattern != "^/SNOOZE:" {
		t.Errorf("request = %s", gotBody)
	}
}

func TestValidate(t *testing.T) {
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/setup/validate": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"validationResult":{"maxSeverity":"Error","issues":[{"severity":"Error","module":"Sampler","description":"bad","xpathLocation":"/gateway/probes","includeFile":"inc.xml"},{"severity":"Warn","module":"X","description":"meh","xpathLocation":"/y"}]}}`)
		},
	})
	res, err := c.Validate(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if res.MaxSeverity != "Error" || len(res.Issues) != 2 || res.Issues[0].IncludeFile != "inc.xml" || res.Issues[1].Severity != "Warn" {
		t.Errorf("result = %+v", res)
	}
}

func TestRunCommandMulti(t *testing.T) {
	var gotBody string
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/runCommandOnMultipleTargets": func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
			if strings.Contains(gotBody, "Unknown") {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"mimetype":[{"stderr":"text/plain"}],"streamdata":[{"stderr":"Cannot find Command"}],"status":"error"}`)
				return
			}
			io.WriteString(w, `{"results":[{"target":"/geneos/gateway/directory/probe[(@name=\"p\")]","mimetype":[{"stdout":"text/plain"}],"streamdata":[{"stdout":"ok\n"}],"status":"finished"},{"target":"/geneos/gateway/directory/probe[(@name=\"q\")]","mimetype":[{"stderr":"text/plain"}],"streamdata":[{"stderr":"no snooze record"}],"status":"error"}],"status":"finished"}`)
		},
	})
	p := xpath.New(&xpath.Probe{Name: "p"})
	q := xpath.New(&xpath.Probe{Name: "q"})

	rs, err := c.RunCommandMulti(t.Context(), "/SNOOZE:unsnooze", []*xpath.XPath{p, q}, 0, Arg(1, "why"))
	if len(rs) != 2 || rs[0].Stdout != "ok\n" || rs[1].Stderr != "no snooze record" {
		t.Fatalf("responses = %+v", rs)
	}
	if err == nil || !strings.Contains(err.Error(), `"q"`) || strings.Contains(err.Error(), `"p"`) {
		t.Errorf("err = %v, want only target q to fail", err)
	}
	var req struct {
		Command string
		Targets []string
		Args    map[string]string
	}
	if err := json.Unmarshal([]byte(gotBody), &req); err != nil {
		t.Fatal(err)
	}
	if req.Command != "/SNOOZE:unsnooze" || len(req.Targets) != 2 || req.Args["1"] != "why" {
		t.Errorf("request = %s", gotBody)
	}

	rs, err = c.RunCommandMulti(t.Context(), "/SNOOZE:Unknown", []*xpath.XPath{p}, 0)
	var restErr *Error
	if len(rs) != 0 || !errors.As(err, &restErr) || restErr.Message != "Cannot find Command" {
		t.Errorf("rs = %v, err = %v", rs, err)
	}

	if _, err := c.RunCommandMulti(t.Context(), "/SNOOZE:x", nil, 0); !errors.Is(err, ErrNoMatch) {
		t.Errorf("no targets: err = %v", err)
	}
}
