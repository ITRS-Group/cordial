package tlscmd

import (
	"crypto/sha1"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

// oldLayoutGateway creates gateway gw1 and changes it to the old TLS
// layout with the given parameters, returning its home directory
func oldLayoutGateway(t *testing.T, root string, params ...string) string {
	t.Helper()
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
		t.Fatalf("tls init: %v", res.Err)
	}
	if res := cmdtest.Run(t, cmd.Cmd, "add", "gateway", "gw1"); res.Err != nil {
		t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
	}
	home := filepath.Join(root, "gateway", "gateways", "gw1")
	if res := cmdtest.Run(t, cmd.Cmd, "unset", "gateway", "gw1", "-k", "tls"); res.Err != nil {
		t.Fatalf("unset: %v\n%s", res.Err, res.Stderr)
	}
	if len(params) > 0 {
		args := append([]string{"set", "gateway", "gw1"}, params...)
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
			t.Fatalf("set: %v\n%s", res.Err, res.Stderr)
		}
	}
	return home
}

func wantOutput(t *testing.T, res cmdtest.Result, wants ...string) {
	t.Helper()
	out := res.Stdout + res.Stderr
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

// TestTLSMigrateReportsMissingFiles checks that migrate names the
// missing certificate, chain and key files (issue #342)
func TestTLSMigrateReportsMissingFiles(t *testing.T) {
	t.Run("no certificate set", func(t *testing.T) {
		root := cmdtest.Env(t)
		oldLayoutGateway(t, root)
		res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "gateway", "gw1")
		if res.Err == nil {
			t.Fatalf("migrate succeeded without a certificate:\n%s", res.Stdout)
		}
		wantOutput(t, res, "no instance certificate found", "no certificate file is set", "geneos tls new gateway gw1")
	})

	t.Run("certificate file missing", func(t *testing.T) {
		root := cmdtest.Env(t)
		home := filepath.Join(root, "gateway", "gateways", "gw1")
		oldLayoutGateway(t, root, "certificate="+filepath.Join(home, "missing.pem"))
		res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "gateway", "gw1")
		if res.Err == nil {
			t.Fatalf("migrate succeeded without a certificate:\n%s", res.Stdout)
		}
		wantOutput(t, res, "the certificate file missing.pem is missing or empty")
	})

	t.Run("chain and key missing", func(t *testing.T) {
		root := cmdtest.Env(t)
		home := filepath.Join(root, "gateway", "gateways", "gw1")
		// keep the certificate from add, but not the key
		oldLayoutGateway(t, root,
			"certificate="+filepath.Join(home, "gateway.pem"),
			"certchain="+filepath.Join(home, "chain.pem"),
			"privatekey="+filepath.Join(home, "nokey.key"))
		res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "gateway", "gw1")
		if res.Err != nil {
			t.Fatalf("migrate: %v\n%s%s", res.Err, res.Stdout, res.Stderr)
		}
		wantOutput(t, res,
			"certificate chain file chain.pem (set by certchain) not found, migrating without it",
			"the private key file nokey.key was not found")
	})
}

// TestTLSMigrateReportsMissingKeystore checks that a missing web server
// keystore is named, and told apart from one that cannot be read
func TestTLSMigrateReportsMissingKeystore(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keystore []byte // nil for a missing file
		want     string
	}{
		{name: "missing", want: "keystore config/missing.jks (set by keyStore in config/security.properties) not found"},
		{name: "unreadable", keystore: []byte("not a keystore"), want: "keystore config/missing.jks (set by keyStore in config/security.properties) cannot be read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := cmdtest.Env(t)
			if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
				t.Fatalf("tls init: %v", res.Err)
			}
			pkgConfig := filepath.Join(root, "packages", "webserver", "active_prod", "config")
			if err := os.MkdirAll(pkgConfig, 0o775); err != nil {
				t.Fatal(err)
			}
			for name, content := range map[string]string{"config.xml.min.tmpl": "<config/>\n", "security.properties": "# none\n"} {
				if err := os.WriteFile(filepath.Join(pkgConfig, name), []byte(content), 0o664); err != nil {
					t.Fatal(err)
				}
			}
			if res := cmdtest.Run(t, cmd.Cmd, "add", "webserver", "ws1", "--insecure"); res.Err != nil {
				t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
			}
			home := filepath.Join(root, "webserver", "webservers", "ws1")
			if err := os.WriteFile(filepath.Join(home, "config", "security.properties"), []byte("keyStore=config/missing.jks\nkeyStorePassword=changeit\n"), 0o664); err != nil {
				t.Fatal(err)
			}
			if tc.keystore != nil {
				if err := os.WriteFile(filepath.Join(home, "config", "missing.jks"), tc.keystore, 0o664); err != nil {
					t.Fatal(err)
				}
			}
			res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "webserver", "ws1")
			if res.Err == nil {
				t.Fatalf("migrate succeeded:\n%s", res.Stdout)
			}
			wantOutput(t, res, tc.want)
		})
	}
}

func TestTLSMigrateReportsMissingSecurityProperties(t *testing.T) {
	root := cmdtest.Env(t)
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
		t.Fatalf("tls init: %v", res.Err)
	}
	pkgConfig := filepath.Join(root, "packages", "webserver", "active_prod", "config")
	if err := os.MkdirAll(pkgConfig, 0o775); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"config.xml.min.tmpl": "<config/>\n", "security.properties": "# none\n"} {
		if err := os.WriteFile(filepath.Join(pkgConfig, name), []byte(content), 0o664); err != nil {
			t.Fatal(err)
		}
	}
	if res := cmdtest.Run(t, cmd.Cmd, "add", "webserver", "ws1", "--insecure"); res.Err != nil {
		t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
	}
	_ = os.Remove(filepath.Join(root, "webserver", "webservers", "ws1", "config", "security.properties"))
	res := cmdtest.Run(t, cmd.Cmd, "tls", "migrate", "webserver", "ws1")
	wantOutput(t, res, "config/security.properties not found, it is needed to find the keystore and truststore")
}
