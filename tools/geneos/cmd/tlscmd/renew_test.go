package tlscmd

import (
	"crypto/sha1"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/internal/cmdtest"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// gatewayCert returns the fingerprint and origin of the gw1 certificate
func gatewayCert(t *testing.T) (fingerprint, origin string) {
	t.Helper()
	res := cmdtest.Run(t, cmd.Cmd, "tls", "list", "-l", "--json", "gateway", "gw1")
	if res.Err != nil {
		t.Fatalf("tls list: %v\n%s", res.Err, res.Stderr)
	}
	var results []struct {
		Fingerprint string `json:"fingerprint"`
		Origin      string `json:"origin"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &results); err != nil || len(results) != 1 {
		t.Fatalf("tls list output: %v\n%s", err, res.Stdout)
	}
	return results[0].Fingerprint, results[0].Origin
}

// externalCA creates a root certificate and key that are not related
// to the local root
func externalCA(t *testing.T, cn string) (*x509.Certificate, certs.PrivateKey) {
	t.Helper()
	tmpl := certs.Template(cn, certs.Days(3650), certs.IsCA(), certs.BasicConstraintsValid(),
		certs.KeyUsage(x509.KeyUsageCertSign|x509.KeyUsageCRLSign))
	root, key, err := certs.CreateCertificate(tmpl, tmpl, nil)
	if err != nil {
		t.Fatal(err)
	}
	return root, key
}

// externalLeaf writes a leaf certificate, with its root, and its key
// issued by root to files in a temporary directory and returns the
// paths and the leaf fingerprint
func externalLeaf(t *testing.T, root *x509.Certificate, rootKey certs.PrivateKey) (certFile, keyFile, fingerprint string) {
	t.Helper()
	leaf, key, err := certs.CreateCertificate(certs.Template("external", certs.Days(365)), root, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "leaf.pem"), filepath.Join(dir, "leaf.key")
	if err = certs.WriteCertificates(geneos.LOCAL, certFile, leaf, root); err != nil {
		t.Fatal(err)
	}
	if err = certs.WritePrivateKey(geneos.LOCAL, keyFile, key); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile, fmt.Sprintf("%X", sha1.Sum(leaf.Raw))
}

func TestTLSRenewAndImportGuards(t *testing.T) {
	root := cmdtest.Env(t)
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
		t.Fatalf("tls init: %v", res.Err)
	}
	if res := cmdtest.Run(t, cmd.Cmd, "add", "gateway", "gw1"); res.Err != nil {
		t.Fatalf("add: %v\n%s", res.Err, res.Stderr)
	}
	home := filepath.Join(root, "gateway", "gateways", "gw1")

	original, origin := gatewayCert(t)
	if origin != originLocal {
		t.Fatalf("origin of new certificate = %q, want %q", origin, originLocal)
	}

	// a certificate valid for a year is not renewed by default
	res := cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1")
	if res.Err != nil {
		t.Fatalf("renew: %v", res.Err)
	}
	if !strings.Contains(res.Stdout, "skipped") {
		t.Errorf("renew output does not report a skip:\n%s", res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp != original {
		t.Fatal("certificate renewed without --within or --force")
	}

	// a dry run changes nothing
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--force", "--dry-run"); res.Err != nil || !strings.Contains(res.Stdout, "dry run") {
		t.Fatalf("renew --dry-run: %v\n%s", res.Err, res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp != original {
		t.Fatal("certificate renewed by a dry run")
	}

	// renewed when it expires within the given days, with a backup
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--within", "400"); res.Err != nil {
		t.Fatalf("renew --within: %v", res.Err)
	}
	if fp, _ := gatewayCert(t); fp == original {
		t.Fatal("certificate not renewed with --within")
	}
	for _, f := range []string{"gateway.pem.old", "gateway.key.old"} {
		if _, err := os.Stat(filepath.Join(home, f)); err != nil {
			t.Errorf("no backup: %v", err)
		}
	}
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--unroll"); res.Err != nil {
		t.Fatalf("renew --unroll: %v", res.Err)
	}
	if fp, _ := gatewayCert(t); fp != original {
		t.Fatal("unroll did not restore the original certificate")
	}

	// prepare and roll, which checks the prepared files first
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--within", "400", "--prepare"); res.Err != nil {
		t.Fatalf("renew --prepare: %v", res.Err)
	}
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--roll"); res.Err != nil {
		t.Fatalf("renew --roll: %v\n%s", res.Err, res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp == original {
		t.Fatal("prepared certificate not rolled")
	}

	// replacing a local certificate with an external one needs no --force
	extRoot, extKey := externalCA(t, "external root")
	certFile, keyFile, extFP := externalLeaf(t, extRoot, extKey)
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "import", "gateway", "gw1", "-f", certFile, "-k", keyFile); res.Err != nil {
		t.Fatalf("import: %v\n%s", res.Err, res.Stdout)
	}
	if fp, origin := gatewayCert(t); fp != extFP || origin != originExternal {
		t.Fatalf("after import fingerprint = %s origin = %q, want %s %q", fp, origin, extFP, originExternal)
	}

	// external certificates are not renewed, even if expiring
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--within", "400"); res.Err != nil {
		t.Fatalf("renew: %v", res.Err)
	}
	if fp, _ := gatewayCert(t); fp != extFP {
		t.Fatal("external certificate renewed without --force")
	}

	// a certificate from the same root replaces it without --force
	certFile, keyFile, extFP = externalLeaf(t, extRoot, extKey)
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "import", "gateway", "gw1", "-f", certFile, "-k", keyFile); res.Err != nil {
		t.Fatalf("import same root: %v\n%s", res.Err, res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp != extFP {
		t.Fatal("certificate from the same root not imported")
	}

	// one from a different root needs --force
	otherRoot, otherKey := externalCA(t, "other root")
	certFile, keyFile, otherFP := externalLeaf(t, otherRoot, otherKey)
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "import", "gateway", "gw1", "-f", certFile, "-k", keyFile); res.Err != nil {
		t.Fatalf("import other root: %v\n%s", res.Err, res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp != extFP {
		t.Fatal("certificate from a different root imported without --force")
	}
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "import", "gateway", "gw1", "-f", certFile, "-k", keyFile, "--force"); res.Err != nil {
		t.Fatalf("import --force: %v\n%s", res.Err, res.Stdout)
	}
	if fp, _ := gatewayCert(t); fp != otherFP {
		t.Fatal("certificate from a different root not imported with --force")
	}

	// and --force renews it with a local certificate
	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--force"); res.Err != nil {
		t.Fatalf("renew --force: %v", res.Err)
	}
	if _, origin := gatewayCert(t); origin != originLocal {
		t.Fatalf("origin after renew --force = %q, want %q", origin, originLocal)
	}
}

func TestTLSRenewSigningGuard(t *testing.T) {
	cmdtest.Env(t)
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "init"); res.Err != nil {
		t.Fatalf("tls init: %v", res.Err)
	}
	before, _, err := geneos.ReadSigningCertificateAndKey()
	if err != nil {
		t.Fatal(err)
	}

	if res := cmdtest.Run(t, cmd.Cmd, "tls", "renew", "--signing", "--force", "--dry-run"); res.Err == nil || !strings.Contains(res.Err.Error(), "--dry-run") {
		t.Errorf("tls renew --signing --dry-run error = %v, want a --dry-run error", res.Err)
	}

	res := cmdtest.Run(t, cmd.Cmd, "tls", "renew", "--signing")
	if res.Err != nil {
		t.Fatalf("renew --signing: %v", res.Err)
	}
	after, _, _ := geneos.ReadSigningCertificateAndKey()
	if !after.Equal(before) {
		t.Fatalf("signing certificate renewed without --force:\n%s", res.Stdout)
	}

	if res = cmdtest.Run(t, cmd.Cmd, "tls", "renew", "--signing", "--force"); res.Err != nil {
		t.Fatalf("renew --signing --force: %v", res.Err)
	}
	after, _, _ = geneos.ReadSigningCertificateAndKey()
	if after.Equal(before) {
		t.Fatal("signing certificate not renewed with --force")
	}
	rootCert, _, _ := geneos.ReadRootCertificateAndKey()
	if after.NotAfter.After(rootCert.NotAfter) {
		t.Errorf("signing certificate expires %v, after the root %v", after.NotAfter, rootCert.NotAfter)
	}
}

func TestTLSProtectedInstance(t *testing.T) {
	cmdtest.Env(t)
	for _, args := range [][]string{{"tls", "init"}, {"add", "gateway", "gw1"}, {"protect", "gateway", "gw1"}} {
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
			t.Fatalf("%v: %v\n%s", args, res.Err, res.Stderr)
		}
	}
	original, _ := gatewayCert(t)

	extRoot, extKey := externalCA(t, "external root")
	certFile, keyFile, _ := externalLeaf(t, extRoot, extKey)
	for _, args := range [][]string{
		{"tls", "renew", "gateway", "gw1", "--force"},
		{"tls", "import", "gateway", "gw1", "-f", certFile, "-k", keyFile, "--force"},
	} {
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err == nil {
			t.Errorf("%v on a protected instance succeeded:\n%s", args, res.Stdout)
		}
		if fp, _ := gatewayCert(t); fp != original {
			t.Fatalf("%v changed the certificate of a protected instance", args)
		}
	}

	if res := cmdtest.Run(t, cmd.Cmd, "tls", "renew", "gateway", "gw1", "--force", "--protected"); res.Err != nil {
		t.Fatalf("renew --protected: %v\n%s", res.Err, res.Stderr)
	}
	if fp, _ := gatewayCert(t); fp == original {
		t.Error("certificate not renewed with --protected")
	}
}

func TestTLSNewProtectedInstance(t *testing.T) {
	cmdtest.Env(t)
	for _, args := range [][]string{{"tls", "init"}, {"add", "gateway", "gw1", "--insecure"}, {"protect", "gateway", "gw1"}} {
		if res := cmdtest.Run(t, cmd.Cmd, args...); res.Err != nil {
			t.Fatalf("%v: %v\n%s", args, res.Err, res.Stderr)
		}
	}
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "new", "gateway", "gw1"); res.Err == nil {
		t.Fatalf("tls new on a protected instance succeeded:\n%s", res.Stdout)
	}
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "new", "gateway", "gw1", "--protected"); res.Err != nil {
		t.Fatalf("tls new --protected: %v\n%s", res.Err, res.Stderr)
	}
	// with a valid certificate nothing changes, so no --protected is needed
	if res := cmdtest.Run(t, cmd.Cmd, "tls", "new", "gateway", "gw1"); res.Err != nil {
		t.Fatalf("tls new with an existing certificate: %v\n%s", res.Err, res.Stderr)
	}
}
