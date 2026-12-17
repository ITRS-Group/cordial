package profile_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/profile"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

// writeSources writes each name=contents pair under dir.
func writeSources(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func wantFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}

func backups(t *testing.T, path string) []string {
	t.Helper()
	b, err := filepath.Glob(path + ".*.old")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDeployProfileImportsComponentFiles(t *testing.T) {
	root := newProfileTestRoot(t)
	previousProfiles, previousCmdProfiles := profile.Profiles, cmd.Profiles
	t.Cleanup(func() {
		for _, member := range instance.Instances(geneos.LOCAL, nil) {
			_ = member.Unload()
		}
		profile.Profiles, cmd.Profiles = previousProfiles, previousCmdProfiles
	})

	src := filepath.Join(root, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSources(t, src, map[string]string{
		"foundation.xml": "foundation",
		"site.xml":       "site",
		"notes.txt":      "notes",
	})

	pf := config.New(config.WithDefaults([]byte(`profiles:
  shared-files:
    licd:
      - name: one
        params:
          - port=7141
        component:
          imports:
            - includes/=${option:src}/foundation.xml
            - includes/${site}-config/site.xml=${option:src}/site.xml
            - notes/=${option:src}/notes.txt
      - name: two
        params:
          - port=7142
        component:
          imports:
            - includes/foundation.xml=${option:src}/foundation.xml
`), "yaml"))
	profile.Profiles, cmd.Profiles = pf, pf
	params := []string{"src=" + src}
	profile.SetExpandOptions(geneos.LOCAL, pf, nil, params)

	deploy := func() {
		t.Helper()
		if err := profile.DeployProfile(geneos.LOCAL, "shared-files",
			profile.WithValues(values.Values{Params: params}),
			profile.WithFlags(pflag.NewFlagSet("test", pflag.ContinueOnError)),
			profile.WithInsecure(true),
		); err != nil {
			t.Fatal(err)
		}
	}
	deploy()

	licd := filepath.Join(root, "licd")
	foundation := filepath.Join(licd, "includes", "foundation.xml")
	wantFile(t, foundation, "foundation")
	wantFile(t, filepath.Join(licd, "includes", geneos.SiteName()+"-config", "site.xml"), "site")
	wantFile(t, filepath.Join(licd, "notes", "notes.txt"), "notes")

	for _, name := range []string{"one", "two"} {
		if _, err := instance.GetWithHost(geneos.LOCAL, geneos.ParseComponent("licd"), name); err != nil {
			t.Fatalf("licd %s: %v", name, err)
		}
	}

	// applying the profile again with the same sources changes nothing
	deployed, err := instance.GetWithHost(geneos.LOCAL, geneos.ParseComponent("profile"), "shared-files")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := deployed.Rebuild(true); err != nil {
		t.Fatal(err)
	}
	if b := backups(t, foundation); len(b) != 0 {
		t.Fatalf("unexpected backups after re-applying unchanged profile: %v", b)
	}

	// a changed source replaces the file and keeps the old one
	writeSources(t, src, map[string]string{"foundation.xml": "foundation v2"})
	if _, err := deployed.Rebuild(true); err != nil {
		t.Fatal(err)
	}
	wantFile(t, foundation, "foundation v2")
	if b := backups(t, foundation); len(b) != 1 {
		t.Fatalf("backups of %s = %v, want one", foundation, b)
	}
}

func TestImportComponentFilesConflict(t *testing.T) {
	root := newProfileTestRoot(t)
	writeSources(t, root, map[string]string{"a.xml": "a", "b.xml": "b"})

	pf := config.New(config.WithDefaults([]byte(`profiles:
  clash:
    gateway:
      - name: first
        component:
          imports:
            - includes/common.xml=`+filepath.Join(root, "a.xml")+`
    minimal:
      - name: second
        component:
          imports:
            - includes/common.xml=`+filepath.Join(root, "b.xml")+`
    netprobe:
      - name: third
        component:
          imports:
            - includes/first.xml=`+filepath.Join(root, "a.xml")+`
            - includes/common.xml=`+filepath.Join(root, "a.xml")+`
      - name: fourth
        component:
          imports:
            - includes/common.xml=`+filepath.Join(root, "b.xml")+`
`), "yaml"))

	err := profile.ImportComponentFiles(geneos.LOCAL, pf, "clash")
	if !errors.Is(err, geneos.ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
	// minimal and netprobe share the netprobe directory, the gateway
	// file is in a different one and does not clash
	for _, want := range []string{`minimal "second"`, `netprobe "third"`, filepath.Join("netprobe", "includes", "common.xml")} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	// nothing is imported when any entry is in conflict
	for _, path := range []string{
		filepath.Join(root, "gateway", "includes", "common.xml"),
		filepath.Join(root, "netprobe", "includes", "first.xml"),
	} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s imported despite conflict, stat err = %v", path, err)
		}
	}
}

func TestImportComponentFilesDuplicate(t *testing.T) {
	root := newProfileTestRoot(t)
	writeSources(t, root, map[string]string{"a.xml": "a"})
	source := filepath.Join(root, "a.xml")

	pf := config.New(config.WithDefaults([]byte(`profiles:
  same:
    minimal:
      - name: one
        component:
          imports:
            - includes/=`+source+`
    netprobe:
      - name: two
        component:
          imports:
            - includes/a.xml=`+source+`
`), "yaml"))

	if err := profile.ImportComponentFiles(geneos.LOCAL, pf, "same"); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "netprobe", "includes", "a.xml")
	wantFile(t, dest, "a")
	if b := backups(t, dest); len(b) != 0 {
		t.Fatalf("unexpected backups: %v", b)
	}
}

func TestImportComponentFilesBadDestination(t *testing.T) {
	root := newProfileTestRoot(t)
	writeSources(t, root, map[string]string{"a.xml": "a"})
	source := filepath.Join(root, "a.xml")

	for _, item := range []string{
		"../a.xml=" + source,
		"includes/../../a.xml=" + source,
		"/tmp/a.xml=" + source,
		"=" + source,
		"includes/=",
		"gateways/a.xml=" + source,
		"gateways/=" + source,
		"gateways/gw/a.xml=" + source,
		"./gateways/other/=" + source,
		"includes/../gateways/gw/a.xml=" + source,
		source,
		"a.xml=" + source,
		"./a.xml=" + source,
		"includes/..=" + source,
		"https://example.com/a.xml",
	} {
		t.Run(item, func(t *testing.T) {
			pf := config.New()
			config.Set(pf, "profiles", map[string]any{
				"bad": map[string]any{
					"gateway": []any{map[string]any{
						"name":      "gw",
						"component": map[string]any{"imports": []any{item}},
					}},
				},
			})
			err := profile.ImportComponentFiles(geneos.LOCAL, pf, "bad")
			if !errors.Is(err, geneos.ErrInvalidArgs) {
				t.Fatalf("err = %v, want ErrInvalidArgs", err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(root, "gateway")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("gateway directory created for rejected imports, stat err = %v", err)
	}

	// minimal and netprobe instances are both under the netprobe
	// directory, in their own directories of instances
	for _, item := range []string{"minimals/=" + source, "netprobes/probe/=" + source} {
		t.Run("minimal "+item, func(t *testing.T) {
			pf := config.New()
			config.Set(pf, "profiles", map[string]any{
				"bad": map[string]any{
					"minimal": []any{map[string]any{
						"name":      "probe",
						"component": map[string]any{"imports": []any{item}},
					}},
				},
			})
			if err := profile.ImportComponentFiles(geneos.LOCAL, pf, "bad"); !errors.Is(err, geneos.ErrInvalidArgs) {
				t.Fatalf("err = %v, want ErrInvalidArgs", err)
			}
		})
	}
}
