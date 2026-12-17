package san

import (
	"os"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneostest"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

// the gateways list is written as hostname and port, as for floating
// probes (#287)
func TestSetupGateways(t *testing.T) {
	geneostest.NewRoot(t, "", "netprobe")
	i, err := instance.Add(geneos.LOCAL, &Component, "gw-setup", instance.Insecure(true),
		instance.WithValues(values.Values{Gateways: values.Gateways{"mygateway.example.com:7039", "b:7100"}}))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(instance.PathTo(i, "setup"))
	if err != nil {
		t.Fatal(err)
	}
	setup := string(b)
	for _, want := range []string{
		"<hostname>mygateway.example.com</hostname>\n\t\t\t\t<port>7039</port>\n\t\t\t\t<secure>false</secure>",
		"<hostname>b</hostname>\n\t\t\t\t<port>7100</port>",
	} {
		if !strings.Contains(setup, want) {
			t.Errorf("setup file does not contain %q:\n%s", want, setup)
		}
	}
	if strings.Contains(setup, "<hostname>0</hostname>") {
		t.Errorf("setup file has a list index as a hostname:\n%s", setup)
	}
}
