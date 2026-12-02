package commands

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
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
		// user commands run on the Gateway or a Netprobe with an optional
		// path argument after a static program: the Gateway lists the
		// password after the path when the password option is enabled
		"lsPath": `{"name":"lsPath","type":"User","arguments":[{"index":2,"type":"single-line string","description":"path"},{"index":3,"type":"password","description":"Enter Netprobe Password"}]}`,
		// and when it is not the password is not listed
		"lsNoPassword": `{"name":"lsNoPassword","type":"User","arguments":[{"index":2,"type":"single-line string","description":"path"}]}`,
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

func TestCommandPasswordIndex(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    map[string]string
	}{
		{"ls", map[string]string{"2": "secret"}},
		{"lsPath", map[string]string{"2": "/tmp", "3": "secret"}},
		{"lsNoPassword", map[string]string{"2": "/tmp", "3": "secret"}},
		{"/PROBE:viewLog", map[string]string{"2": "5", "7": "secret"}},
		{"/PLUGIN:PROCESSES:startWithPassword", map[string]string{"1": "x", "2": "secret"}},
		{"/PLUGIN:PROCESSES:stopWithPassword", map[string]string{"1": "x", "2": "secret", "3": "true"}},
	} {
		t.Run(tc.command, func(t *testing.T) {
			c, runs := passwordGateway(t)
			args := []ArgOption{CommandPassword([]byte("secret"))}
			switch tc.command {
			case "/PROBE:viewLog":
				args = append(args, Arg(2, "5"))
			case "lsPath", "lsNoPassword":
				args = append(args, Arg(2, "/tmp"))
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
			}
		})
	}
}

func TestCommandPasswordNotSetByDefault(t *testing.T) {
	c, runs := passwordGateway(t)
	if _, err := c.RunCommand(t.Context(), "ls", passwordTarget); err != nil {
		t.Fatal(err)
	}
	if got := runs(); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("args = %v, want none", got)
	}
}

func TestCommandPasswordErrors(t *testing.T) {
	c, runs := passwordGateway(t)

	// the argument is already in use
	_, err := c.RunCommand(t.Context(), "ls", passwordTarget, Arg(2, "x"), CommandPassword([]byte("secret")))
	if err == nil || !strings.Contains(err.Error(), "already set") {
		t.Errorf("err = %v", err)
	}

	// the command is not available on the target
	_, err = c.RunCommand(t.Context(), "nosuch", passwordTarget, CommandPassword([]byte("secret")))
	if !errors.Is(err, ErrNoMatch) {
		t.Errorf("err = %v, want ErrNoMatch", err)
	}

	// not for multiple targets
	_, err = c.RunCommandMulti(t.Context(), "/SNOOZE:manual", []*xpath.XPath{passwordTarget}, 0, CommandPassword([]byte("secret")))
	if err == nil {
		t.Error("RunCommandMulti accepted a command password")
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

// staticGateway serves a custom command that has static arguments at
// positions 1 to nstatic, which are not listed in its definition, and
// that rejects any attempt to set them
func staticGateway(t *testing.T, nstatic int, listPassword bool) (*Connection, func() []map[string]string) {
	t.Helper()
	var mu sync.Mutex
	var runs []map[string]string
	def := `{"name":"custom","type":"User","arguments":[]}`
	if listPassword {
		def = `{"name":"custom","type":"User","arguments":[{"index":2,"type":"password"}]}`
	}
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/commands/available": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"commands":[`+def+`]}`)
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
			for i := 1; i <= nstatic; i++ {
				if _, set := req.Args[strconv.Itoa(i)]; set {
					msg := "Cannot override argument " + strconv.Itoa(i) + " as it is a STATIC argument"
					w.WriteHeader(http.StatusBadRequest)
					if r.Header.Get("Accept") == "text/event-stream" {
						io.WriteString(w, "data: {\"stderr\":\""+msg+"\"}\n\ndata: {\"status\":\"error\"}\n\n")
						w.(http.Flusher).Flush()
						holdOpen(r)
						return
					}
					io.WriteString(w, `{"mimetype":[{"stderr":"text/plain"}],"streamdata":[{"stderr":"`+msg+`"}],"status":"error"}`)
					return
				}
			}
			if r.Header.Get("Accept") == "text/event-stream" {
				io.WriteString(w, "data: {\"stdout\":\"ok\"}\n\ndata: {\"status\":\"finished\"}\n\n")
				return
			}
			io.WriteString(w, `{"status":"finished","streamdata":[{"stdout":"ok\n"}]}`)
		},
	})
	return c, func() []map[string]string { mu.Lock(); defer mu.Unlock(); return runs }
}

// for a command that is not known in advance and has static arguments,
// the password is moved past them as the Gateway rejects each
func TestCommandPasswordSkipsStaticArguments(t *testing.T) {
	pw := CommandPassword([]byte("secret"))
	last := func(runs []map[string]string) map[string]string { return runs[len(runs)-1] }

	t.Run("RunCommand", func(t *testing.T) {
		c, runs := staticGateway(t, 2, false)
		cr, err := c.RunCommand(t.Context(), "custom", passwordTarget, pw)
		if err != nil || cr.Stdout != "ok\n" {
			t.Fatalf("cr = %+v, err = %v", cr, err)
		}
		got := runs()
		if len(got) != 3 || len(last(got)) != 1 || last(got)["3"] != "secret" {
			t.Errorf("runs = %v, want the password tried at 1, 2 and then 3", got)
		}
	})

	t.Run("RunCommandAll", func(t *testing.T) {
		c, runs := staticGateway(t, 1, false)
		if _, err := c.RunCommandAll(t.Context(), "custom", passwordTarget, pw); err != nil {
			t.Fatal(err)
		}
		if got := runs(); len(got) != 2 || last(got)["2"] != "secret" {
			t.Errorf("runs = %v", got)
		}
	})

	t.Run("Stream", func(t *testing.T) {
		c, runs := staticGateway(t, 2, false)
		var out string
		for ev, err := range c.Stream(t.Context(), "custom", passwordTarget, pw) {
			if err != nil {
				t.Fatal(err)
			}
			out += ev.Text
		}
		if got := runs(); out != "ok" || len(got) != 3 || last(got)["3"] != "secret" {
			t.Errorf("out = %q, runs = %v", out, got)
		}
	})

	t.Run("listed password is not moved", func(t *testing.T) {
		// the Gateway says where it is, so a rejection is a real error
		c, runs := staticGateway(t, 2, true)
		_, err := c.RunCommand(t.Context(), "custom", passwordTarget, pw)
		var restErr *Error
		if !errors.As(err, &restErr) || len(runs()) != 1 {
			t.Errorf("err = %v, runs = %v", err, runs())
		}
	})

	t.Run("gives up", func(t *testing.T) {
		c, runs := staticGateway(t, 100, false)
		if _, err := c.RunCommand(t.Context(), "custom", passwordTarget, pw); err == nil {
			t.Error("expected an error")
		}
		if n := len(runs()); n != maxPasswordTries+1 {
			t.Errorf("%d attempts, want %d", n, maxPasswordTries+1)
		}
	})

	t.Run("does not use an argument the caller set", func(t *testing.T) {
		c, runs := staticGateway(t, 1, false)
		if _, err := c.RunCommand(t.Context(), "custom", passwordTarget, Arg(2, "mine"), pw); err == nil {
			t.Error("expected an error")
		}
		if got := runs(); len(got) != 1 || got[0]["2"] != "mine" {
			t.Errorf("runs = %v", got)
		}
	})
}

// a user command that runs on the Gateway, with its password option
// enabled, lists the password in the same way, and reports an incorrect
// password in stderr with an HTTP error status
func TestGatewayCommandPassword(t *testing.T) {
	var got map[string]string
	c := endpointServer(t, map[string]http.HandlerFunc{
		"/rest/commands/available": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"commands":[{"name":"ls2","type":"User","arguments":[{"index":2,"type":"password","description":"Enter Gateway Command Password"}]}]}`)
		},
		"/rest/runCommand": func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Args map[string]string `json:"args"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			got = req.Args
			if req.Args["2"] != "geneos" {
				w.WriteHeader(http.StatusInternalServerError)
				io.WriteString(w, `{"streamdata":[{"stderr":"Failed to execute command 'ls2'.\n"},{"stderr":"Incorrect Gateway command password provided."}],"status":"error"}`)
				return
			}
			io.WriteString(w, `{"status":"finished","streamdata":[{"stdout":"ok\n"}]}`)
		},
		"/rest/xpaths/commandTargets": func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"xpaths":["/geneos/gateway/directory"]}`)
		},
	})
	dir, _ := xpath.Parse("/geneos/gateway/directory")

	_, err := c.RunCommand(t.Context(), "ls2", dir, CommandPassword([]byte("wrong")))
	var restErr *Error
	want := "Failed to execute command 'ls2'.\nIncorrect Gateway command password provided."
	if !errors.As(err, &restErr) || restErr.Message != want || restErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("err = %v, want message %q", err, want)
	}

	cr, err := c.RunCommand(t.Context(), "ls2", dir, CommandPassword([]byte("geneos")))
	if err != nil || cr.Stdout != "ok\n" || got["2"] != "geneos" || len(got) != 1 {
		t.Errorf("cr = %+v, err = %v, args = %v", cr, err, got)
	}
}

// the password is a copy that is cleared by the package, leaving the
// caller's copy alone, and is only put in the arguments sent
func TestCommandPasswordIsCopiedAndCleared(t *testing.T) {
	c, _ := passwordGateway(t)
	pw := []byte("secret")

	ra, err := c.resolveArguments(t.Context(), "ls", passwordTarget, []ArgOption{CommandPassword(pw)})
	if err != nil {
		t.Fatal(err)
	}

	// a copy, so the caller can clear theirs while the call is running
	clear(pw)
	if string(ra.password) != "secret" {
		t.Fatalf("copy = %q, changed when the caller cleared theirs", ra.password)
	}
	pw = []byte("secret")

	// the stored arguments never include the password
	if _, set := ra.args["2"]; set || len(ra.args) != 0 {
		t.Errorf("args = %v, want no password in them", ra.args)
	}
	if got := ra.body(); got["2"] != "secret" || len(got) != 1 {
		t.Errorf("body = %v", got)
	}
	// the body is a new map each time
	ra.body()["2"] = "changed"
	if got := ra.body(); got["2"] != "secret" {
		t.Errorf("body = %v after changing a previous one", got)
	}

	ra.clear()
	if string(ra.password) != strings.Repeat("\x00", len("secret")) {
		t.Errorf("copy = %q after clear, want zeros", ra.password)
	}
	if string(pw) != "secret" {
		t.Errorf("the caller's password was cleared: %q", pw)
	}
}

// the copies made for options that are replaced are cleared too
func TestCommandPasswordReplaced(t *testing.T) {
	a := evalArgOptions(CommandPassword([]byte("first")))
	first := a.password
	CommandPassword([]byte("second"))(a)
	if string(first) != strings.Repeat("\x00", 5) || string(a.password) != "second" {
		t.Errorf("first = %q, current = %q", first, a.password)
	}
}
