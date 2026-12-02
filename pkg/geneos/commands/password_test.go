package commands

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// passwordGateway serves definitions of two commands and records the
// arguments of the commands run
func passwordGateway(t *testing.T) (*Connection, func() []map[string]string) {
	t.Helper()
	var mu sync.Mutex
	var runs []map[string]string
	defs := map[string]string{
		// a user command with the password option enabled, so the
		// Gateway lists the password argument
		"ls": `{"name":"ls","type":"User","arguments":[{"index":2,"type":"password","description":"Enter Netprobe Password"}]}`,
		// no password listed, so it is after the last argument
		// system commands with a "WithPassword" version define the
		// password argument themselves, and in the middle of the
		// arguments for stop, so it must be used as it is, and not added
		// after the last argument
		"/PLUGIN:PROCESSES:startWithPassword": `{"name":"/PLUGIN:PROCESSES:startWithPassword","type":"User","arguments":[{"index":1,"type":"xpath"},{"index":2,"type":"password","description":"Enter Password"}]}`,
		"/PLUGIN:PROCESSES:stopWithPassword":  `{"name":"/PLUGIN:PROCESSES:stopWithPassword","type":"User","arguments":[{"index":1,"type":"xpath"},{"index":2,"type":"password","description":"Enter Password"},{"index":3,"type":"boolean","description":"Do not auto-restart"}]}`,
		"/PROBE:viewLog":                      `{"name":"/PROBE:viewLog","type":"User","arguments":[{"index":2,"type":"integer"},{"index":3,"type":"options"},{"index":6,"type":"single-line string"}]}`,
	}
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/commands/available": func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				NamePattern string `json:"namePattern"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			var found []string
			for name, def := range defs {
				if req.NamePattern == "" || strings.Contains(req.NamePattern, name) {
					found = append(found, def)
				}
			}
			io.WriteString(w, `{"commands":[`+strings.Join(found, ",")+`]}`)
		},
		"/rest/xpaths/commandTargets": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"xpaths":["`+strings.ReplaceAll(passwordTarget.String(), `"`, `\"`)+`"]}`)
		},
		"/rest/runCommand": func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Args map[string]string `json:"args"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			mu.Lock()
			runs = append(runs, req.Args)
			mu.Unlock()
			if r.Header.Get("Accept") == "text/event-stream" {
				io.WriteString(w, "data: {\"stdout\":\"ok\"}\n\ndata: {\"status\":\"finished\"}\n\n")
				return
			}
			io.WriteString(w, `{"status":"finished","streamdata":[{"stdout":"ok\n"}]}`)
		},
	})
	return c, func() []map[string]string { mu.Lock(); defer mu.Unlock(); return runs }
}

var passwordTarget = xpath.New(&xpath.Entity{Name: "e"})

func TestNetprobePasswordIndex(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    map[string]string
	}{
		{"ls", map[string]string{"2": "secret"}},
		{"/PROBE:viewLog", map[string]string{"2": "5", "7": "secret"}},
		{"/PLUGIN:PROCESSES:startWithPassword", map[string]string{"1": "x", "2": "secret"}},
		{"/PLUGIN:PROCESSES:stopWithPassword", map[string]string{"1": "x", "2": "secret", "3": "true"}},
	} {
		t.Run(tc.command, func(t *testing.T) {
			c, runs := passwordGateway(t)
			args := []Args{NetprobePassword([]byte("secret"))}
			switch tc.command {
			case "/PROBE:viewLog":
				args = append(args, Arg(2, "5"))
			case "/PLUGIN:PROCESSES:startWithPassword":
				args = append(args, Arg(1, "x"))
			case "/PLUGIN:PROCESSES:stopWithPassword":
				args = append(args, Arg(1, "x"), Arg(3, "true"))
			}

			if _, err := c.RunCommand(t.Context(), tc.command, passwordTarget, args...); err != nil {
				t.Fatal(err)
			}
			if _, err := c.RunCommandAll(t.Context(), tc.command, passwordTarget, args...); err != nil {
				t.Fatal(err)
			}
			var streamed bool
			for _, err := range c.Stream(t.Context(), tc.command, passwordTarget, args...) {
				if err != nil {
					t.Fatal(err)
				}
				streamed = true
			}
			if !streamed {
				t.Error("no stream output")
			}

			got := runs()
			if len(got) != 3 {
				t.Fatalf("%d commands run, want 3", len(got))
			}
			for i, args := range got {
				if len(args) != len(tc.want) {
					t.Errorf("run %d args = %v, want %v", i, args, tc.want)
				}
				for k, v := range tc.want {
					if args[k] != v {
						t.Errorf("run %d args = %v, want %v", i, args, tc.want)
					}
				}
				if _, leaked := args[netprobePasswordKey]; leaked {
					t.Errorf("run %d sent the internal password key", i)
				}
			}
		})
	}
}

func TestNetprobePasswordNotSetByDefault(t *testing.T) {
	c, runs := passwordGateway(t)
	if _, err := c.RunCommand(t.Context(), "ls", passwordTarget); err != nil {
		t.Fatal(err)
	}
	if got := runs(); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("args = %v, want none", got)
	}
}

func TestNetprobePasswordErrors(t *testing.T) {
	c, runs := passwordGateway(t)

	// the argument is already in use
	_, err := c.RunCommand(t.Context(), "ls", passwordTarget, Arg(2, "x"), NetprobePassword([]byte("secret")))
	if err == nil || !strings.Contains(err.Error(), "already set") {
		t.Errorf("err = %v", err)
	}

	// the command is not available on the target
	_, err = c.RunCommand(t.Context(), "nosuch", passwordTarget, NetprobePassword([]byte("secret")))
	if !errors.Is(err, ErrNoMatch) {
		t.Errorf("err = %v, want ErrNoMatch", err)
	}

	// not for multiple targets
	_, err = c.RunCommandMulti(t.Context(), "/SNOOZE:manual", []*xpath.XPath{passwordTarget}, 0, NetprobePassword([]byte("secret")))
	if err == nil {
		t.Error("RunCommandMulti accepted a Netprobe password")
	}

	if len(runs()) != 0 {
		t.Error("commands were run")
	}
}

// some commands report a problem, e.g. an invalid Netprobe password, in
// stdout, and with an HTTP error status
func TestErrorMessageFromStdout(t *testing.T) {
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/runCommand": func(w http.ResponseWriter, r *http.Request) {
			const msg = "ls not executed -  invalid password\n"
			if r.Header.Get("Accept") == "text/event-stream" {
				io.WriteString(w, "data: {\"stdout\":\""+strings.TrimSuffix(msg, "\n")+"\\n\"}\n\ndata: {\"status\":\"error\"}\n\n")
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, `{"mimetype":[{"stdout":"text/plain"}],"streamdata":[{"stdout":"`+strings.TrimSuffix(msg, "\n")+`\n"}],"status":"error"}`)
		},
	})
	want := "ls not executed -  invalid password"

	cr, err := c.Do(t.Context(), "/rest/runCommand", &Command{Name: "ls", Target: passwordTarget})
	var restErr *Error
	if !errors.As(err, &restErr) || restErr.Message != want || restErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("Do: err = %v", err)
	}
	if cr.Stdout != want+"\n" {
		t.Errorf("Stdout = %q", cr.Stdout)
	}

	for _, err := range c.Stream(t.Context(), "ls", passwordTarget) {
		if err != nil {
			if !errors.As(err, &restErr) || restErr.Message != want {
				t.Errorf("Stream: err = %v", err)
			}
		}
	}
}

// a command with a "WithPassword" version can also be given the
// password with Arg, like any other argument
func TestWithPasswordCommandsAsIs(t *testing.T) {
	c, runs := passwordGateway(t)
	if _, err := c.RunCommand(t.Context(), "/PLUGIN:PROCESSES:startWithPassword", passwordTarget, Arg(1, "x"), Arg(2, "secret")); err != nil {
		t.Fatal(err)
	}
	if got := runs(); len(got) != 1 || len(got[0]) != 2 || got[0]["1"] != "x" || got[0]["2"] != "secret" {
		t.Errorf("args = %v", got)
	}
}
