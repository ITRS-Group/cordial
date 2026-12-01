package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/internal/cmdtest"

	_ "github.com/itrs-group/cordial/tools/geneos/cmd/aescmd"
	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/gateway"
)

func TestProtectedInstances(t *testing.T) {
	root := cmdtest.Env(t)
	for _, args := range [][]string{{"add", "gateway", "gw1"}, {"protect", "gateway", "gw1"}} {
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
			t.Fatalf("%v: %v\n%s", args, res.Err, res.Stderr)
		}
	}
	src := filepath.Join(t.TempDir(), "extra.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"set", "gateway", "gw1", "guardvalue=1"},
		{"unset", "gateway", "gw1", "-k", "logfile"},
		{"rebuild", "gateway", "gw1"},
		{"import", "gateway", "gw1", src},
		{"move", "gateway", "gw1", "gw2"},
		{"revert", "gateway", "gw1"},
		{"aes", "new", "gateway", "gw1", "--update"},
	} {
		t.Run(strings.Join(args[:1], " "), func(t *testing.T) {
			res := cmdtest.Run(t, cmd.Cmd, args...)
			if res.Err == nil || !strings.Contains(res.Stdout+res.Stderr+res.Err.Error(), "protected") {
				t.Fatalf("%v on a protected instance: err=%v\n%s%s", args, res.Err, res.Stdout, res.Stderr)
			}
		})
	}

	b, err := os.ReadFile(filepath.Join(root, "gateway", "gateways", "gw1", "gateway.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "guardvalue") {
		t.Error("set changed a protected instance")
	}
	if _, err := os.Stat(filepath.Join(root, "gateway", "gateways", "gw1", "extra.txt")); err == nil {
		t.Error("import changed a protected instance")
	}

	// --protected allows the change
	if res := cmdtest.Run(t, cmd.Cmd, "set", "gateway", "gw1", "guardvalue=1", "--protected"); res.Err != nil {
		t.Fatalf("set --protected: %v\n%s", res.Err, res.Stderr)
	}
	if res := cmdtest.Run(t, cmd.Cmd, "import", "gateway", "gw1", src, "--protected"); res.Err != nil {
		t.Fatalf("import --protected: %v\n%s", res.Err, res.Stderr)
	}

	// and the protection can still be removed without it
	if res := cmdtest.Run(t, cmd.Cmd, "protect", "gateway", "gw1", "-U"); res.Err != nil {
		t.Fatalf("protect -U: %v\n%s", res.Err, res.Stderr)
	}
	if res := cmdtest.Run(t, cmd.Cmd, "set", "gateway", "gw1", "guardvalue=2"); res.Err != nil {
		t.Fatalf("set after unprotect: %v\n%s", res.Err, res.Stderr)
	}
}

func TestArgumentGuards(t *testing.T) {
	cmdtest.Env(t)
	if res := cmdtest.Run(t, cmd.Cmd, "add", "gateway", "gw1"); res.Err != nil {
		t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
	}
	src := filepath.Join(t.TempDir(), "extra.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"import", src}, "`all`"},
		{[]string{"set", "gw1,gw2", "guardvalue=1"}, "neither an instance name"},
		{[]string{"aes", "new", "gw1,gw2", "--update"}, "unexpected parameters"},
		{[]string{"clean", "--full", "gateway"}, "replaced by `reset`"},
		{[]string{"clean", "-F", "gateway"}, "replaced by `reset`"},
	} {
		res := cmdtest.Run(t, cmd.Cmd, tt.args...)
		if res.Err == nil || !strings.Contains(res.Err.Error(), tt.want) {
			t.Errorf("%v: error = %v, want one containing %q", tt.args, res.Err, tt.want)
		}
	}

	// TYPE and `all` are still accepted for import
	for _, args := range [][]string{{"import", "gateway", src}, {"import", "all", src}} {
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
			t.Errorf("%v: %v\n%s", args, res.Err, res.Stderr)
		}
	}
}
