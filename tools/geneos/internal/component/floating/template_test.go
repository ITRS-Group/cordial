package floating

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneostest"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

// the default floating template of v1.30.1, which fails for an
// insecure instance with the current template data
//
//go:embed testdata/floating.setup.xml.gotmpl.v1.30.1
var templateV1301 []byte

func wantGateways(t *testing.T, i geneos.Instance, want ...string) {
	t.Helper()
	b, err := os.ReadFile(instance.PathTo(i, "setup"))
	if err != nil {
		t.Fatal(err)
	}
	setup := string(b)
	for _, w := range want {
		if !strings.Contains(setup, w) {
			t.Errorf("setup file does not contain %q:\n%s", w, setup)
		}
	}
	if strings.Contains(setup, "<hostname>0</hostname>") {
		t.Errorf("setup file has a list index as a hostname:\n%s", setup)
	}
}

// #287: the gateways list is written as hostname and port
func TestSetupGateways(t *testing.T) {
	geneostest.NewRoot(t, "", "netprobe")
	i, err := instance.Add(geneos.LOCAL, &Component, "gw-setup", instance.Insecure(true),
		instance.WithValues(values.Values{Gateways: values.Gateways{"mygateway.example.com:7039", "b:7100"}}))
	if err != nil {
		t.Fatal(err)
	}
	wantGateways(t, i,
		"<hostname>mygateway.example.com</hostname>\n\t\t\t\t<port>7039</port>\n\t\t\t\t<secure>false</secure>",
		"<hostname>b</hostname>\n\t\t\t\t<port>7100</port>",
	)
}

func writeTemplate(t *testing.T, content []byte) string {
	t.Helper()
	dir := geneos.LOCAL.PathTo("netprobe", "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, templateName)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// an unmodified earlier default template is replaced before it is used
func TestEarlierDefaultTemplateIsUpgraded(t *testing.T) {
	geneostest.NewRoot(t, "", "netprobe")
	path := writeTemplate(t, templateV1301)

	i, err := instance.Add(geneos.LOCAL, &Component, "old-template", instance.Insecure(true),
		instance.WithValues(values.Values{Gateways: values.Gateways{"mygateway.example.com:7039"}}))
	if err != nil {
		t.Fatalf("add with the v1.30.1 template = %v", err)
	}
	wantGateways(t, i, "<hostname>mygateway.example.com</hostname>")

	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(template) {
		t.Fatalf("template on disk is not the current default, err = %v", err)
	}
	backups, _ := filepath.Glob(path + ".*.old")
	if len(backups) != 1 {
		t.Fatalf("backups = %v, want one", backups)
	}
	if b, _ := os.ReadFile(backups[0]); string(b) != string(templateV1301) {
		t.Fatalf("backup %s is not the earlier template", backups[0])
	}
}

// a changed template is never replaced, and an error suggests what to do
func TestChangedTemplateIsKept(t *testing.T) {
	geneostest.NewRoot(t, "", "netprobe")
	changed := append([]byte("{{/* site change */}}"), templateV1301...)
	path := writeTemplate(t, changed)

	_, err := instance.Add(geneos.LOCAL, &Component, "changed-template", instance.Insecure(true),
		instance.WithValues(values.Values{Gateways: values.Gateways{"mygateway.example.com:7039"}}))
	if err == nil || !strings.Contains(err.Error(), "geneos init templates") {
		t.Fatalf("add with a changed v1.30.1 template = %v, want an error that suggests geneos init templates", err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(changed) {
		t.Fatal("changed template was replaced")
	}
	if backups, _ := filepath.Glob(path + ".*.old"); len(backups) != 0 {
		t.Fatalf("backups = %v, want none", backups)
	}
}
