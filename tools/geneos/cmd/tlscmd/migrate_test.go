package tlscmd

import (
	"crypto/sha1"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/internal/cmdtest"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// TestTLSMigrateExternalChain checks that an instance in the old
// layout with an external certificate, whose file has the leaf and an
// intermediate but not the root, is migrated when the root is in the
// ca-bundle, and is not changed when the root cannot be found.
func TestTLSMigrateExternalChain(t *testing.T) {
	for _, rootInBundle := range []bool{true, false} {
		t.Run(fmt.Sprintf("root in ca-bundle %v", rootInBundle), func(t *testing.T) {
			root := cmdtest.Env(t)
			if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
				t.Fatalf("tls init: %v", res.Err)
			}
			if res := cmdtest.Run(t, cmd.Cmd, "add", "gateway", "gw1"); res.Err != nil {
				t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
			}
			home := filepath.Join(root, "gateway", "gateways", "gw1")

			extRoot, extRootKey := externalCA(t, "external root")
			intTemplate := certs.Template("external intermediate", certs.Days(1000), certs.IsCA(), certs.BasicConstraintsValid(),
				certs.KeyUsage(x509.KeyUsageCertSign|x509.KeyUsageCRLSign), certs.MaxPathLen(0))
			intermediate, intKey, err := certs.CreateCertificate(intTemplate, extRoot, extRootKey)
			if err != nil {
				t.Fatal(err)
			}
			leaf, leafKey, err := certs.CreateCertificate(certs.Template("external leaf"), intermediate, intKey)
			if err != nil {
				t.Fatal(err)
			}
			if err = certs.WriteCertificates(geneos.LOCAL, filepath.Join(home, "gateway.pem"), leaf, intermediate); err != nil {
				t.Fatal(err)
			}
			if err = certs.WritePrivateKey(geneos.LOCAL, filepath.Join(home, "gateway.key"), leafKey); err != nil {
				t.Fatal(err)
			}
			if rootInBundle {
				if _, err = certs.UpdateCACertsFiles(geneos.LOCAL, geneos.PathToCABundle(geneos.LOCAL), extRoot); err != nil {
					t.Fatal(err)
				}
			}

			// change the instance configuration to the old layout
			for _, args := range [][]string{
				{"unset", "gateway", "gw1", "-k", "tls"},
				{"set", "gateway", "gw1", "certificate=" + filepath.Join(home, "gateway.pem"), "privatekey=" + filepath.Join(home, "gateway.key")},
			} {
				if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
					t.Fatalf("%v: %v\n%s", args, res.Err, res.Stderr)
				}
			}
			cfPath := filepath.Join(home, "gateway.json")
			old, err := os.ReadFile(cfPath)
			if err != nil {
				t.Fatal(err)
			}
			if regexp.MustCompile(`"tls"`).Match(old) {
				t.Fatalf("instance configuration still has tls parameters:\n%s", old)
			}

			res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "gateway", "gw1")
			after, _ := os.ReadFile(cfPath)

			if !rootInBundle {
				if res.Err == nil {
					t.Fatalf("migrate succeeded without the root:\n%s", res.Stdout)
				}
				if string(after) != string(old) {
					t.Errorf("configuration changed by failed migration:\n%s", after)
				}
				return
			}

			if res.Err != nil {
				t.Fatalf("migrate: %v\n%s%s", res.Err, res.Stdout, res.Stderr)
			}
			fp, origin := gatewayCert(t)
			if want := fmt.Sprintf("%X", sha1.Sum(leaf.Raw)); fp != want || origin != originExternal {
				t.Errorf("after migrate fingerprint = %s origin = %q, want %s %q", fp, origin, want, originExternal)
			}
			chain, err := certs.ReadCertificates(geneos.LOCAL, filepath.Join(home, "gateway.pem"))
			if err != nil || len(chain) != 2 || !chain[1].Equal(intermediate) {
				t.Errorf("certificate file after migrate has %d certificates, want leaf and intermediate (%v)", len(chain), err)
			}
		})
	}
}
