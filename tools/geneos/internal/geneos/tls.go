/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package geneos

import (
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"
)

const (
	// RootCABasename is the file base name for the root certificate authority
	// created with the TLS commands
	RootCABasename = "rootCA"

	// CABundleFilename is the file name for the ca-bundle file used by
	// Geneos components to verify peer certificates. This file is
	// located in the geneos home directory on each hoist under `tls/`
	CABundleBasename string = "ca-bundle"

	// SigningCertLabel is the descriptive label for the signing
	// certificate created with the TLS commands. It is commonly
	// prefixed with the executable name and followed by a parenthesised
	// hostname to indicate where it is being used.
	SigningCertLabel = "signing certificate"
)

// SigningCertBasename is the file base name for the signing certificate
// created with the TLS commands. This is initialised to the executable
// name in the Init() function.
var SigningCertBasename string

// DeprecatedChainCertFile the is file name (including extension, as
// this does not need to be used for keys) for the consolidated chain
// file used to verify instance certificates. This is initialised to
// the executable name with "-chain.pem" suffix in the Init() function.
//
// This is deprecated in favour of using the ca-bundle file.
// Non-migrated instances may still require this file.
var DeprecatedChainCertFile string

// PathToCABundle returns the path to the ca-bundle file on the given
// host with extensions concatenated from ext. Without any ext parameter arguments
// the returned file will be "ca-bundle".
func PathToCABundle(h *Host, ext ...string) string {
	return h.PathTo("tls", strings.Join(append([]string{CABundleBasename}, ext...), ""))
}

// PathToCABundlePEM returns the path to the ca-bundle PEM file on the given
// host.
func PathToCABundlePEM(h *Host) string {
	return PathToCABundle(h, certs.PEMExtension)
}

// RootCertificatePath returns the path to the root CA certificate in
// the user's app config directory.
func RootCertificatePath() (string, error) {
	confDir := config.AppConfigDir()
	if confDir == "" {
		return "", config.ErrNoUserConfigDir
	}
	return LOCAL.Join(confDir, RootCABasename+certs.PEMExtension), nil
}

// ReadRootCertificateAndKey reads the root certificate and private key
// from the user's app config directory. If the private key cannot be
// found then nil is returned but no error.
func ReadRootCertificateAndKey() (cert *x509.Certificate, key certs.PrivateKey, err error) {
	file, err := RootCertificatePath()
	if err != nil {
		return
	}

	roots, err := certs.ReadCertificates(LOCAL, file)
	if err != nil {
		return
	}

	if len(roots) != 1 {
		err = fmt.Errorf("only one certificate allowed in %q", file)
		return
	}

	cert = roots[0]
	if !certs.IsValidRootCA(cert) {
		err = fmt.Errorf("certificate in %q is not valid as a root CA", file)
		return
	}

	confDir := config.AppConfigDir()
	if confDir == "" {
		err = config.ErrNoUserConfigDir
		return
	}

	if key, err = certs.ReadPrivateKey(LOCAL, LOCAL.Join(confDir, RootCABasename+certs.KEYExtension)); err != nil && errors.Is(err, os.ErrNotExist) {
		err = nil
	}

	return
}

// IssuedByLocalRoot returns true if cert was issued by the local root
// certificate, either directly or through one of the intermediates or
// the current signing certificate. Only signatures are checked, so
// expired certificates and those issued by an earlier signing
// certificate (if it is in intermediates) are still recognised. If
// there is no local root certificate then false is returned without
// an error.
func IssuedByLocalRoot(cert *x509.Certificate, intermediates ...*x509.Certificate) (local bool, err error) {
	rootPath, err := RootCertificatePath()
	if err != nil {
		return
	}
	roots, err := certs.ReadCertificates(LOCAL, rootPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		return
	}
	if len(roots) == 0 {
		return
	}

	// the signing certificate may have expired, so read it directly
	// rather than using readSigningCertificate()
	if signingPath, err := SigningCertificatePath(); err == nil {
		if signing, err := certs.ReadCertificates(LOCAL, signingPath); err == nil {
			intermediates = append(intermediates, signing...)
		}
	}

	return certs.IssuedBy(cert, roots[0], intermediates...), nil
}

// SigningCertificatePath returns the path to the signing certificate in
// the user's app config directory.
func SigningCertificatePath() (string, error) {
	confDir := config.AppConfigDir()
	if confDir == "" {
		return "", config.ErrNoUserConfigDir
	}
	return LOCAL.Join(confDir, SigningCertBasename+certs.PEMExtension), nil
}

// SigningPrivateKeyPath returns the path to the signing certificate
// private key in the user's app config directory.
func SigningPrivateKeyPath() (string, error) {
	confDir := config.AppConfigDir()
	if confDir == "" {
		return "", config.ErrNoUserConfigDir
	}
	return LOCAL.Join(confDir, SigningCertBasename+certs.KEYExtension), nil
}

// ReadSigningCertificateAndKey reads the signing certificate and private
// key from the user's app config directory.
func ReadSigningCertificateAndKey() (cert *x509.Certificate, key certs.PrivateKey, err error) {
	cert, err = readSigningCertificate()
	if err != nil {
		return
	}
	key, err = readSigningPrivateKey()
	return
}

// readSigningCertificate reads the signing certificate from the user's
// app config directory. The signing certificate is verified against the
// default root certificate.
func readSigningCertificate() (signing *x509.Certificate, err error) {
	file, err := SigningCertificatePath()
	if err != nil {
		return
	}

	signings, err := certs.ReadCertificates(LOCAL, file)
	if err != nil {
		return
	}
	if len(signings) == 0 {
		return nil, fmt.Errorf("no certificates found in %q", file)
	}
	signing = signings[0]

	if !certs.IsValidSigningCA(signing) {
		err = fmt.Errorf("certificate in %q not valid as a signing certificate", file)
		return
	}

	// verify against root CA
	var root *x509.Certificate
	root, _, err = ReadRootCertificateAndKey()
	if err != nil {
		return
	}
	roots := x509.NewCertPool()
	roots.AddCert(root)
	_, err = signing.Verify(x509.VerifyOptions{
		Roots: roots,
	})
	return
}

// readSigningPrivateKey reads the signing certificate private key from the
// user's app config directory.
func readSigningPrivateKey() (key certs.PrivateKey, err error) {
	file, err := SigningPrivateKeyPath()
	if err != nil {
		return
	}

	key, err = certs.ReadPrivateKey(LOCAL, file)
	return
}

// TLSImportBundle processes a PEM formatted signingBundle from a file
// or an embedded string with either an included private key and chain
// or separately specified in the same way.
//
// If rootsOnly is true then only the root certificates in the bundle
// are added to the ca-bundle and all other certificates and keys are
// ignored. It is an error if there are no valid root certificates.
//
// If the bundle contains only root certificates then these are added to
// the ca-bundle only, as if rootsOnly was true. In this case any
// privateKeySource parameter is ignored. If the bundle contains a
// signing certificate and private key then these are written to the
// user's app config directory along with the root certificate. The
// ca-bundle is updated with the root certificate.
//
// Unless force is true, an existing local signing certificate is only
// replaced if there is no local root private key, which would
// otherwise be lost, and the root certificate in the bundle is the
// same as the existing local root certificate. The existing files are
// kept with a ".old" suffix.
func TLSImportBundle(signingBundleSource, privateKeySource string, signingBundlePassword config.Secret, signingBundlePrompt func(bool, int, ...string) (config.Secret, error), rootsOnly, force bool) (err error) {
	confDir := config.AppConfigDir()
	if confDir == "" {
		return config.ErrNoUserConfigDir
	}

	var certBundle *certs.CertificateBundle

	if LOCAL.Ext(signingBundleSource) == ".pfx" || LOCAL.Ext(signingBundleSource) == ".p12" {
		if signingBundlePrompt != nil && len(signingBundlePassword) == 0 {
			signingBundlePassword, err = signingBundlePrompt(false, 0, "Password")
			if err != nil {
				return err
			}
			defer clear(signingBundlePassword)
		}
		if len(signingBundlePassword) == 0 {
			return errors.New("password required for P12/PFX signing bundle")
		}
		roots, others, keys, err := certs.P12ToRootCerts(signingBundleSource, signingBundlePassword)
		if err != nil {
			return err
		}
		if rootsOnly || (others == 0 && len(roots) > 0) {
			return importRootsOnly(os.Stdout, LOCAL, signingBundleSource, roots, others, keys, rootsOnly)
		}

		certBundle, err = certs.P12ToCertBundle(signingBundleSource, signingBundlePassword)
		if err != nil {
			return err
		}
	} else {
		signingBundle, err := config.ReadPEM(signingBundleSource, "signing certificate(s)")
		if err != nil {
			return err
		}

		leaf, intermediates, roots, keys, err := certs.DecodePEM(signingBundle)
		if err != nil {
			return err
		}
		if rootsOnly || (leaf == nil && len(intermediates) == 0 && len(roots) > 0) {
			ignored := len(intermediates)
			if leaf != nil {
				ignored++
			}
			return importRootsOnly(os.Stdout, LOCAL, signingBundleSource, roots, ignored, len(keys), rootsOnly)
		}

		privateKey, err := config.ReadPEM(privateKeySource, "signing key")
		if err != nil {
			return err
		}

		certBundle, err = certs.ParsePEM(signingBundle, privateKey)
		if err != nil {
			return err
		}
	}

	if !certBundle.Valid {
		return errors.New("signing bundle is not valid")
	}

	if certBundle.Leaf == nil {
		return errors.New("no certificates found in signing bundle")
	}

	cert := certBundle.Leaf
	key := certBundle.Key

	// basic validation
	if !cert.BasicConstraintsValid || !cert.IsCA || key == nil {
		return errors.New("no signing certificate with matching private key found in bundle")

	}

	if certBundle.Root == nil {
		return errors.New("no root certificate found in signing bundle")
	}

	if !force {
		if err = checkSigningReplace(confDir, certBundle.Root); err != nil {
			return err
		}
	}

	// keep the existing files, which also removes any existing root
	// private key that does not belong to the imported root
	backups, err := BackupLocalFiles(
		LOCAL.Join(confDir, SigningCertBasename+certs.PEMExtension),
		LOCAL.Join(confDir, SigningCertBasename+certs.KEYExtension),
		LOCAL.Join(confDir, RootCABasename+certs.PEMExtension),
		LOCAL.Join(confDir, RootCABasename+certs.KEYExtension),
	)
	for _, b := range backups {
		fmt.Printf("existing file backed up to %s\n", b)
	}
	if err != nil {
		return err
	}

	if err = certs.WriteCertificates(LOCAL, LOCAL.Join(confDir, SigningCertBasename+certs.PEMExtension), cert); err != nil {
		return err
	}
	fmt.Printf("%s signing certificate written to %s\n", cordial.ExecutableName(), LOCAL.Join(confDir, SigningCertBasename+certs.PEMExtension))

	if err = certs.WritePrivateKey(LOCAL, LOCAL.Join(confDir, SigningCertBasename+certs.KEYExtension), key); err != nil {
		return err
	}
	fmt.Printf("%s signing certificate key written to %s\n", cordial.ExecutableName(), LOCAL.Join(confDir, SigningCertBasename+certs.KEYExtension))

	if err = certs.WriteCertificates(LOCAL, LOCAL.Join(confDir, RootCABasename+certs.PEMExtension), certBundle.Root); err != nil {
		return err
	}
	fmt.Printf("root CA certificate written to %s\n", LOCAL.Join(confDir, RootCABasename+certs.PEMExtension))

	if updated, err := certs.UpdateCACertsFiles(LOCAL, PathToCABundle(LOCAL), certBundle.Root); err != nil {
		return err
	} else if updated {
		fmt.Printf("ca-bundle %s updated with root certificate\n", PathToCABundle(LOCAL, certs.PEMExtension))
	} else {
		fmt.Printf("ca-bundle %s already contains root certificate, no changes made\n", PathToCABundle(LOCAL, certs.PEMExtension))
	}

	return
}

// checkSigningReplace returns an error if the local signing and root
// certificates should not be replaced by a signing bundle with the
// root certificate root, because a local root private key would be
// lost or the root certificate is different.
func checkSigningReplace(confDir string, root *x509.Certificate) error {
	rootKeyPath := LOCAL.Join(confDir, RootCABasename+certs.KEYExtension)
	if _, err := LOCAL.Stat(rootKeyPath); err == nil {
		return fmt.Errorf("a local root private key exists (%s) and importing a signing bundle replaces the local root certificate, use `geneos tls import --force` to import it anyway, keeping the existing files with a %q suffix", rootKeyPath, "."+oldSuffix)
	}

	rootPath := LOCAL.Join(confDir, RootCABasename+certs.PEMExtension)
	existing, err := certs.ReadCertificates(LOCAL, rootPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("reading existing root certificate: %w", err)
	}
	if len(existing) > 0 && !existing[0].Equal(root) {
		return fmt.Errorf("the signing bundle has a different root certificate (%q) to the local one (%q), use `geneos tls import --force` to import it anyway, keeping the existing files with a %q suffix", root.Subject.CommonName, existing[0].Subject.CommonName, "."+oldSuffix)
	}
	return nil
}

// oldSuffix is appended to the names of local root and signing
// certificate files that are replaced
const oldSuffix = "old"

// BackupLocalFiles renames each of the existing local files in paths by
// appending oldSuffix, replacing any earlier backup. Files that do not
// exist are skipped. The names of the backups are returned.
func BackupLocalFiles(paths ...string) (backups []string, err error) {
	for _, p := range paths {
		if _, err = LOCAL.Stat(p); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				err = nil
				continue
			}
			return
		}
		b := p + "." + oldSuffix
		if err = LOCAL.Rename(p, b); err != nil {
			return
		}
		backups = append(backups, b)
	}
	return
}

// importRootsOnly adds roots to the ca-bundle on host h and reports
// what was done to w. The local root CA and signing certificate are
// never changed. ignoredCerts and ignoredKeys are the number of
// non-root certificates and private keys found in source that are not
// being imported, and explicit is true if the user asked for
// roots-only behaviour, as opposed to the source only containing roots.
func importRootsOnly(w io.Writer, h *Host, source string, roots []*x509.Certificate, ignoredCerts, ignoredKeys int, explicit bool) error {
	if len(roots) == 0 {
		return fmt.Errorf("no valid root CA certificates found in %q (a root CA certificate must be self-signed, a CA and within its validity period)", source)
	}

	if explicit {
		fmt.Fprintf(w, "Importing root certificate(s) from %q into the ca-bundle only\n", source)
	} else {
		fmt.Fprintf(w, "%q contains only root certificate(s), importing into the ca-bundle only\n", source)
	}
	fmt.Fprintf(w, "The local root CA and signing certificate are not changed\n")
	for _, r := range roots {
		fmt.Fprintf(w, "  root certificate %q, expires %s\n", r.Subject.CommonName, r.NotAfter.Format(time.DateOnly))
	}
	if ignoredCerts > 0 {
		fmt.Fprintf(w, "Ignoring %d non-root certificate(s)\n", ignoredCerts)
	}
	if ignoredKeys > 0 {
		fmt.Fprintf(w, "Ignoring %d private key(s)\n", ignoredKeys)
	}

	updated, err := certs.UpdateCACertsFiles(h, PathToCABundle(h), roots...)
	if err != nil {
		return err
	}
	if updated {
		fmt.Fprintf(w, "ca-bundle %s updated\n", PathToCABundle(h, certs.PEMExtension))
	} else {
		fmt.Fprintf(w, "ca-bundle %s already contains all the root certificate(s), no changes made\n", PathToCABundle(h, certs.PEMExtension))
	}
	return nil
}

// create the tls/ directory in Geneos and a CA / DCA as required
//
// later options to allow import of a DCA
//
// If overwrite is false then an existing and valid root certificate is
// never replaced: if the signing certificate is also valid then nothing
// is changed, otherwise only a new signing certificate is created from
// the existing root (if the root private key is available). An
// existing root certificate that cannot be used is an error and has to
// be replaced explicitly with overwrite set to true.
//
// This is also called from `init`, which must never overwrite the
// user-wide certificates.
func TLSInit(hostname string, overwrite bool, keytype certs.KeyType) (err error) {
	return TLSInitTo(io.Discard, hostname, overwrite, keytype)
}

// TLSInitTo is [TLSInit] but writes a message to w when an existing
// root certificate means that nothing is changed. TLSInit is silent in
// that case, for the commands that initialise TLS as a side effect.
func TLSInitTo(w io.Writer, hostname string, overwrite bool, keytype certs.KeyType) (err error) {
	confDir := config.AppConfigDir()
	if confDir == "" {
		return config.ErrNoUserConfigDir
	}

	if !overwrite {
		rootCert, rootKey, err := ReadRootCertificateAndKey()
		switch {
		case err == nil:
			defer clear(rootKey)
			rootPath, _ := RootCertificatePath()
			if _, err := readSigningCertificate(); err == nil {
				log.Debug("root and signing certificates already exist, skipping TLS initialisation")
				signingPath, _ := SigningCertificatePath()
				fmt.Fprintf(w, "TLS is already initialised, no changes made:\n  root certificate:    %s\n  signing certificate: %s\nUse --force to replace them, or `%s tls renew --signing` to renew only the signing certificate\n", rootPath, signingPath, cordial.ExecutableName())
				return nil
			}
			if rootKey == nil {
				log.Debug("root certificate exists without a private key, skipping TLS initialisation")
				fmt.Fprintf(w, "the root certificate %s has no private key, so a signing certificate cannot be created, no changes made\nUse --force to replace the root certificate, which breaks the trust chain of certificates already issued by it\n", rootPath)
				return nil
			}
			return createSigningCert(hostname, confDir, rootCert, rootKey)
		case !errors.Is(err, os.ErrNotExist):
			return fmt.Errorf("existing root certificate cannot be used, replace it explicitly: %w", err)
		}
		// no root certificate, create everything below
	}

	// directory permissions do not need to be restrictive
	if err = LOCAL.MkdirAll(confDir, 0775); err != nil {
		return err
	}

	// keep any existing root and signing files
	backups, err := BackupLocalFiles(
		LOCAL.Join(confDir, RootCABasename+certs.PEMExtension),
		LOCAL.Join(confDir, RootCABasename+certs.KEYExtension),
		LOCAL.Join(confDir, SigningCertBasename+certs.PEMExtension),
		LOCAL.Join(confDir, SigningCertBasename+certs.KEYExtension),
	)
	for _, b := range backups {
		fmt.Printf("existing file backed up to %s\n", b)
	}
	if err != nil {
		return err
	}

	root, err := certs.WriteNewRootCert(
		LOCAL.Join(confDir, RootCABasename),
		cordial.ExecutableName()+" root certificate",
		keytype)
	if err != nil {
		return err
	}
	fmt.Printf("CA certificate created for %s\n", RootCABasename)
	fmt.Print(string(certs.CertificateComments(root)))

	rootCert, rootKey, err := ReadRootCertificateAndKey()
	if err != nil {
		return err
	}
	defer clear(rootKey)
	if rootKey == nil {
		return fmt.Errorf("no root private key found")
	}

	_, err = certs.UpdateCACertsFiles(LOCAL, PathToCABundle(LOCAL), rootCert)
	if err != nil {
		return err
	}

	return createSigningCert(hostname, confDir, rootCert, rootKey)
}

// createSigningCert creates a new signing certificate and key in confDir
// from the given root and then syncs the ca-bundle files if the Geneos
// directory exists.
func createSigningCert(hostname, confDir string, rootCert *x509.Certificate, rootKey certs.PrivateKey) (err error) {
	signing, err := certs.WriteNewSigningCert(LOCAL.Join(confDir, SigningCertBasename), rootCert, rootKey,
		cordial.ExecutableName()+" "+SigningCertLabel+" ("+hostname+")",
	)
	if err != nil {
		return err
	}
	fmt.Printf("signing certificate created for %s\n", SigningCertBasename)
	fmt.Print(string(certs.CertificateComments(signing)))

	// sync if geneos root exists
	if d, err := os.Stat(LocalRoot()); err == nil && d.IsDir() {
		return TLSSync()
	}
	return nil
}

// TLSSync merges and updates the `CABundleFilename` file on all remote hosts.
func TLSSync() (err error) {
	allRoots := []*x509.Certificate{}
	// add local root cert if it exists - this is needed for syncing to
	// remote hosts but also to update local ca-bundle with any new root
	// cert created with TLSInit
	if rootCert, _, rerr := ReadRootCertificateAndKey(); rerr == nil {
		allRoots = append(allRoots, rootCert)
	}

	allHosts := append([]*Host{LOCAL}, RemoteHosts(false)...)
	for _, h := range allHosts {
		if certSlice, err := certs.ReadCertificates(h, PathToCABundle(h, certs.PEMExtension)); err == nil {
			allRoots = append(allRoots, certSlice...)
		}
	}

	log.Debug("found root certificates to sync", slog.Int("count", len(allRoots)))

	// carry on with the other hosts if one fails
	var errs []error
	for _, h := range allHosts {
		hostname := h.Hostname()
		updated, err := certs.UpdateCACertsFiles(h, PathToCABundle(h), allRoots...)
		if err != nil {
			log.Debug("failed to update ca-bundle on host", slog.String("host", hostname), slog.Any("error", err))
			errs = append(errs, fmt.Errorf("failed to update ca-bundle on host %s: %w", hostname, err))
			continue
		}
		if updated {
			fmt.Printf("ca-bundle updated on host %s\n", hostname)
		} else {
			fmt.Printf("ca-bundle on host %s is already up to date\n", hostname)
		}
	}

	return errors.Join(errs...)
}
