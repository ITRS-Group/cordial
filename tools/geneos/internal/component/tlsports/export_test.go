package tlsports

import (
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// Stub replaces the functions that look at the ports in use for the
// duration of the test. A nil argument keeps the real function.
func Stub(t *testing.T,
	check func(geneos.Instance, uint16) (bool, error),
	all func(*geneos.Host) map[uint16]struct{},
) {
	t.Helper()
	oc, oa := checkPort, allPorts
	t.Cleanup(func() { checkPort, allPorts = oc, oa })
	if check != nil {
		checkPort = check
	}
	if all != nil {
		allPorts = all
	}
}
