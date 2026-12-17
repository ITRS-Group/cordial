package initcmd

import (
	"testing"

	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/floating"
	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/gateway"
	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/router"
	_ "github.com/itrs-group/cordial/tools/geneos/internal/component/san"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// every default template must be in the list of shipped templates, so
// that it can be recognised and upgraded when it is changed later
func TestCurrentTemplatesAreShipped(t *testing.T) {
	var found int
	for _, ct := range geneos.AllComponents() {
		for _, tmpl := range ct.Templates {
			found++
			if !geneos.IsShippedTemplate(tmpl.Filename, tmpl.Content) {
				t.Errorf("%s template %q is not in shippedTemplates; add its SHA-256 checksum in templates_shipped.go", ct, tmpl.Filename)
			}
		}
	}
	if found < 5 {
		t.Fatalf("found %d component templates, want at least 5", found)
	}
}
