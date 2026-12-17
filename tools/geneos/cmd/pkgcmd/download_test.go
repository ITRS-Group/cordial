package pkgcmd

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/internal/cmdtest"

	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/gateway"
	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/minimal"
)

// downloadTestSite is a fake ITRS download site with the given files,
// newest first. It matches the title as a substring of the file names,
// refuses a GET and returns the file for a POST with credentials.
func downloadTestSite(t *testing.T, files ...string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title := r.URL.Query().Get("title")
		for _, f := range files {
			if !strings.Contains(f, title) {
				continue
			}
			if r.Method == http.MethodGet {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Disposition", `attachment; filename="`+f+`"`)
			_, _ = io.WriteString(w, f)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	cf := config.Global()
	for key, value := range map[string]string{
		"download.url":      server.URL + "/",
		"download.username": "user",
		"download.password": "secret",
	} {
		previous := config.Get[string](cf, key, config.NoExpand())
		t.Cleanup(func() { config.Set(cf, key, previous) })
		config.Set(cf, key, value)
	}
}

func TestPackageDownloadRPM(t *testing.T) {
	root := cmdtest.Env(t)
	downloadTestSite(t,
		"geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.tar.gz",
		"geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.rpm",
		"geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm",
	)

	for _, test := range []struct {
		jre  []string
		want string
	}{
		{nil, "geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.rpm"},
		{[]string{"--jre=no"}, "geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm"},
	} {
		dest := t.TempDir()
		args := append([]string{"package", "download", "netprobe", "-V", "7.13.0", "-P", "el9", "-a", "amd64", "--format", "rpm", dest}, test.jre...)
		res := cmdtest.Run(t, cmd.Cmd, args...)
		if res.Err != nil {
			t.Fatalf("%v: %v\n%s%s", args, res.Err, res.Stdout, res.Stderr)
		}
		got, err := os.ReadFile(filepath.Join(dest, test.want))
		if err != nil || string(got) != test.want {
			t.Fatalf("%v: %s = %q, %v; want the RPM", args, test.want, got, err)
		}
	}

	// nothing is installed
	if _, err := os.Stat(filepath.Join(root, "packages", "netprobe")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("packages/netprobe exists after a download, stat err = %v", err)
	}
}

func TestPackageDownloadArgs(t *testing.T) {
	cmdtest.Env(t)
	downloadTestSite(t)

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{}, "give a component TYPE"},
		{[]string{"gateway", "--format", "rpm"}, "--format rpm needs the TYPE netprobe or minimal"},
		{[]string{"netprobe", "--format", "exe"}, `invalid --format "exe"`},
		{[]string{"gateway", "--format", "setup"}, "--format setup needs the TYPE netprobe or minimal"},
		{[]string{"netprobe", "--format", "setup", "-o", "linux"}, "only for --os windows"},
		{[]string{"netprobe", "--format", "setup", "-V", "7.12.1"}, "no Windows setup packages before 7.13.0"},
		{[]string{"netprobe", "--format", "rpm", "-N"}, "cannot be used with --nexus"},
		{[]string{"netprobe", "--format", "rpm", "-a", "arm64"}, "only for --arch amd64"},
		{[]string{"netprobe", "--format", "rpm", "-o", "windows"}, "only for --os linux"},
		{[]string{"netprobe", "--os", "solaris"}, `invalid --os "solaris"`},
		{[]string{"netprobe", "one", "two"}, "at most one destination DIRECTORY"},
		{[]string{"netprobe", "--format", "rpm", "-V", "7.13.0", "-P", "el8", "-a", "amd64"}, "no el8 RPM package after 7.11.1"},
	} {
		args := append([]string{"package", "download"}, test.args...)
		res := cmdtest.Run(t, cmd.Cmd, args...)
		if res.Err == nil || !strings.Contains(res.Err.Error(), test.want) {
			t.Errorf("%v: err = %v, want %q", args, res.Err, test.want)
		}
	}
}
