package geneos

import (
	"bytes"
	"crypto/x509"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
)

func TestImportRootsOnly(t *testing.T) {
	dir := t.TempDir()
	h := &Host{Host: host.NewLocal(), Config: config.New()}
	config.Set(h.Config, cordial.ExecutableName(), dir)

	root1, err := certs.WriteNewRootCert(filepath.Join(dir, "root1"), "root one", certs.ECDSA)
	if err != nil {
		t.Fatal(err)
	}
	root2, err := certs.WriteNewRootCert(filepath.Join(dir, "root2"), "root two", certs.ECDSA)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := importRootsOnly(&out, h, "file1.pem", []*x509.Certificate{root1}, 2, 1, true); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`Importing root certificate(s) from "file1.pem"`, "not changed", "root one", "Ignoring 2 non-root", "Ignoring 1 private key", "updated"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out.String())
		}
	}

	// a second root is added to the existing bundle, keeping the first
	out.Reset()
	if err := importRootsOnly(&out, h, "file2.pem", []*x509.Certificate{root2}, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "contains only root certificate(s)") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
	bundle, err := certs.ReadCertificates(h, PathToCABundlePEM(h))
	if err != nil {
		t.Fatal(err)
	}
	if len(bundle) != 2 {
		t.Fatalf("ca-bundle has %d certificates, want 2", len(bundle))
	}

	// importing again changes nothing
	out.Reset()
	if err := importRootsOnly(&out, h, "file2.pem", []*x509.Certificate{root2}, 0, 0, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "no changes made") {
		t.Errorf("unexpected output:\n%s", out.String())
	}

	if err := importRootsOnly(&out, h, "none.pem", nil, 3, 0, true); err == nil {
		t.Error("importRootsOnly() succeeded with no root certificates")
	}
}

// writeSigningBundle creates a signing certificate issued by root and
// writes it, with root, and its key to files in a temporary directory
func writeSigningBundle(t *testing.T, root *x509.Certificate, rootKey certs.PrivateKey) (bundleFile, keyFile string) {
	t.Helper()
	dir := t.TempDir()
	if _, err := certs.WriteNewSigningCert(filepath.Join(dir, "signing"), root, rootKey, "external signing"); err != nil {
		t.Fatal(err)
	}
	signing, err := certs.ReadCertificates(host.Localhost, filepath.Join(dir, "signing.pem"))
	if err != nil {
		t.Fatal(err)
	}
	bundleFile = filepath.Join(dir, "bundle.pem")
	if err = certs.WriteCertificates(host.Localhost, bundleFile, append(signing, root)...); err != nil {
		t.Fatal(err)
	}
	return bundleFile, filepath.Join(dir, "signing.key")
}

func TestTLSImportBundleGuard(t *testing.T) {
	confDir := useTestConfigDir(t)
	useTestComponents(t)
	setTestHosts(t, t.TempDir())

	if err := TLSInit(LOCALHOST, false, certs.DefaultKeyType); err != nil {
		t.Fatal(err)
	}
	created := readCAFiles(t, confDir)

	extDir := t.TempDir()
	extRoot, err := certs.WriteNewRootCert(filepath.Join(extDir, "ext"), "external root", certs.ECDSA)
	if err != nil {
		t.Fatal(err)
	}
	extKey, err := certs.ReadPrivateKey(host.Localhost, filepath.Join(extDir, "ext.key"))
	if err != nil {
		t.Fatal(err)
	}
	bundle, key := writeSigningBundle(t, extRoot, extKey)

	// a local root private key is not replaced without force
	if err = TLSImportBundle(bundle, key, nil, nil, false, false); err == nil {
		t.Fatal("signing bundle imported over a local root private key without force")
	}
	sameCAFiles(t, readCAFiles(t, confDir), created)

	// with force the existing files are kept as backups
	if err = TLSImportBundle(bundle, key, nil, nil, false, true); err != nil {
		t.Fatal(err)
	}
	for _, f := range caFiles {
		if b, err := os.ReadFile(filepath.Join(confDir, f+"."+oldSuffix)); err != nil || string(b) != string(created[f]) {
			t.Errorf("no backup of %s: %v", f, err)
		}
	}
	if _, err = os.Stat(filepath.Join(confDir, RootCABasename+certs.KEYExtension)); err == nil {
		t.Error("root private key left in place after importing a different root")
	}

	// another signing certificate from the same root needs no force
	bundle, key = writeSigningBundle(t, extRoot, extKey)
	if err = TLSImportBundle(bundle, key, nil, nil, false, false); err != nil {
		t.Fatalf("signing bundle from the same root not imported: %v", err)
	}

	// but one from a different root does
	otherRoot, err := certs.WriteNewRootCert(filepath.Join(extDir, "other"), "other root", certs.ECDSA)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := certs.ReadPrivateKey(host.Localhost, filepath.Join(extDir, "other.key"))
	if err != nil {
		t.Fatal(err)
	}
	bundle, key = writeSigningBundle(t, otherRoot, otherKey)
	if err = TLSImportBundle(bundle, key, nil, nil, false, false); err == nil {
		t.Fatal("signing bundle with a different root imported without force")
	}
}

func TestTLSInitOverwriteKeepsBackups(t *testing.T) {
	confDir := useTestConfigDir(t)
	useTestComponents(t)
	setTestHosts(t, t.TempDir())

	if err := TLSInit(LOCALHOST, false, certs.DefaultKeyType); err != nil {
		t.Fatal(err)
	}
	created := readCAFiles(t, confDir)
	if err := TLSInit(LOCALHOST, true, certs.DefaultKeyType); err != nil {
		t.Fatal(err)
	}
	for _, f := range caFiles {
		if b, err := os.ReadFile(filepath.Join(confDir, f+"."+oldSuffix)); err != nil || string(b) != string(created[f]) {
			t.Errorf("no backup of %s: %v", f, err)
		}
	}
}
