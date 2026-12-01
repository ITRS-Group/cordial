package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/internal/cmdtest"

	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/gateway"
)

func TestDryRun(t *testing.T) {
	root := cmdtest.Env(t)
	for _, name := range []string{"gw1", "gw2"} {
		if res := cmdtest.Run(t, cmd.Cmd, "add", "gateway", name); res.Err != nil {
			t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
		}
	}
	home := func(name string) string { return filepath.Join(root, "gateway", "gateways", name) }

	for _, args := range [][]string{
		{"delete", "gateway", "--dry-run"},
		{"set", "gateway", "dryrunvalue=1", "-n"},
		{"reset", "gateway", "--dry-run"},
	} {
		res := cmdtest.Run(t, cmd.Cmd, args...)
		if res.Err != nil {
			t.Fatalf("%v: %v\n%s", args, res.Err, res.Stderr)
		}
		for _, name := range []string{"gw1", "gw2"} {
			if !strings.Contains(res.Stdout, name) || !strings.Contains(res.Stdout, "dry run") {
				t.Errorf("%v output does not report %s as a dry run:\n%s", args, name, res.Stdout)
			}
			b, err := os.ReadFile(filepath.Join(home(name), "gateway.json"))
			if err != nil {
				t.Fatalf("%v changed %s: %v", args, name, err)
			}
			if strings.Contains(string(b), "dryrunvalue") {
				t.Errorf("%v changed the configuration of %s", args, name)
			}
		}
	}

	// the option does not stay set for the next command
	if res := cmdtest.Run(t, cmd.Cmd, "delete", "gateway", "gw2"); res.Err != nil {
		t.Fatalf("delete: %v\n%s", res.Err, res.Stderr)
	}
	if _, err := os.Stat(home("gw2")); !os.IsNotExist(err) {
		t.Errorf("gw2 not deleted after an earlier dry run: %v", err)
	}
}
