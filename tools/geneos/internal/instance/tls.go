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

package instance

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

const (
	// TLSBASE is the base path for TLS parameters in the instance configuration
	TLSBASE = "tls"

	// TLS parameters, which used to be top-lebel parameters, are now
	// under the TLSBASE path. The old parameters are still supported
	// for backwards compatibility.

	// CERTIFICATE TODO: Describe its purpose and intended use.
	CERTIFICATE         = "certificate"
	// PRIVATEKEY TODO: Describe its purpose and intended use.
	PRIVATEKEY          = "privatekey"
	// TLSVERIFY TODO: Describe its purpose and intended use.
	TLSVERIFY           = "verify"
	// CABUNDLE TODO: Describe its purpose and intended use.
	CABUNDLE            = "ca-bundle"
	// MINVERSION TODO: Describe its purpose and intended use.
	MINVERSION          = "minimumversion"
	// TRUSTSTORE TODO: Describe its purpose and intended use.
	TRUSTSTORE          = "truststore"
	// TRUSTSTORE_PASSWORD TODO: Describe its purpose and intended use.
	TRUSTSTORE_PASSWORD = "truststore-password"

	// SECUREPORT is the instance parameter for a separate TLS listener
	// port for Netprobes, passed as `-secure-port`. When it is set the
	// `port` listener stays plain, instead of being made secure with
	// the legacy `-secure` option.
	SECUREPORT = "secureport"

	// CERTCHAIN TODO: Describe its purpose and intended use.
	CERTCHAIN = "certchain" // deprecated, old parameter
	// USECHAIN TODO: Describe its purpose and intended use.
	USECHAIN  = "use-chain" // deprecated, old parameter
)

// NewCertificate creates a new certificate for an instance.
//
// this also creates a new private key
//
// skip if certificate exists and is valid
func NewCertificate(i geneos.Instance, options ...certs.TemplateOption) (resp *responses.General) {
	resp = responses.New[responses.General](i)

	if i == nil || i.Type() == nil {
		resp.Err = geneos.ErrInvalidArgs
		return
	}

	// skip if we can load an existing and valid certificate
	cert, err := ReadLeafCertificate(i)
	if err == nil {
		if certs.IsValidLeafCert(cert) {
			resp.ResultText = append(resp.ResultText, "certificate already exists and is valid (use the `renew` command to overwrite)")
			return
		}
	}

	signingCert, signingKey, err := geneos.ReadSigningCertificateAndKey()
	if err != nil {
		resp.Err = err
		return
	}

	template := certs.Template("geneos "+i.Type().String()+" "+i.Name(), options...)

	cert, key, err := certs.CreateCertificate(template, signingCert, signingKey)
	if err != nil {
		resp.Err = err
		return
	}

	if err = WriteCertificateAndKey(i, key, cert, signingCert); err != nil {
		resp.Err = err
		return
	}

	// update the instance reference to the ca-bundle, in all cases
	cf := i.Config()
	config.Set(cf, cf.Join(TLSBASE, CABUNDLE), geneos.PathToCABundlePEM(i.Host()))

	resp.Completed = append(resp.Completed, "new certificate and private key created")
	resp.ResultText = []string{string(certs.CertificateComments(cert))}
	return
}

// WriteCertificateAndKey writes the certificates and, if given, the
// private key to the instance i using standard file names and updates
// the instance configuration. It will set the instance
// `tls.certificate` and, when given a key, the `tls.privatekey`
// parameters and clear any values in the old style `certificate` and
// `privatekey` parameters. It does not write the instance
// configuration, expecting the caller to do so after any other updates.
func WriteCertificateAndKey(i geneos.Instance, key certs.PrivateKey, certChain ...*x509.Certificate) (err error) {
	if err = writeCertificates(i, certChain); err != nil {
		return
	}
	if key == nil {
		return
	}
	if err = writePrivateKey(i, key); err != nil {
		return
	}
	return
}

// WriteCertificateBundle writes the certificate, key and trust chain to
// the instance. It returns a boolean indicating if the trust chain was
// updated and any error encountered. If the trust chain is updated, the
// instance configuration `tls.ca-bundle` parameter is also updated.
func WriteCertificateBundle(i geneos.Instance, bundle *certs.CertificateBundle) (trustChainUpdated bool, err error) {
	if i == nil || i.Type() == nil || bundle == nil {
		return false, geneos.ErrInvalidArgs
	}

	if err = WriteCertificateAndKey(i, bundle.Key, bundle.FullChain...); err != nil {
		return false, err
	}

	trustChainUpdated, err = certs.UpdateCACertsFiles(i.Host(), geneos.PathToCABundle(i.Host()), bundle.Root)
	if trustChainUpdated {
		cf := i.Config()
		config.Set(cf, cf.Join(TLSBASE, CABUNDLE), geneos.PathToCABundlePEM(i.Host()))

	}
	return
}

// writeCertificates writes the certificates to a single file in the
// instance i directory using standard file name of
// TYPE+certs.PEMExtension and updates the `certificate` parameter. It
// does not write the instance configuration, expecting the caller to do
// so after any other updates.
//
// If any extensions are passed (as ext), they are appended to the
// filename with dot separators, e.g. for temporary files and the
// instance config is not updated.
func writeCertificates(i geneos.Instance, certSlice []*x509.Certificate) (err error) {
	if i == nil || i.Type() == nil {
		return geneos.ErrInvalidArgs
	}

	cf := i.Config()

	certFile := ComponentFilepath(i, certs.PEMExtension)
	if err = certs.WriteCertificates(i.Host(), certFile, certSlice...); err != nil {
		return
	}

	// do not update config if ext is given (used for temp files) or
	// if it's already set
	if config.Get[string](cf, cf.Join(TLSBASE, CERTIFICATE)) == certFile {
		return
	}
	config.Delete(cf, CERTIFICATE)
	config.Set(cf, cf.Join(TLSBASE, CERTIFICATE), certFile, config.Replace("home"))
	return
}

// writePrivateKey writes the private key in the instance i directory using
// standard file name of TYPE.key and updates the `privatekey` instance
// parameter. It does not write the instance configuration, expecting
// the caller to do so after any other updates.
//
// If any extensions are passed (as ext), they are appended to the
// filename with dot separators, e.g. for temporary files and the
// instance config is not updated.
func writePrivateKey(i geneos.Instance, key certs.PrivateKey, ext ...string) (err error) {
	if i == nil || i.Type() == nil {
		return geneos.ErrInvalidArgs
	}

	cf := i.Config()

	keyfile := ComponentFilepath(i, append([]string{certs.KEYExtension}, ext...)...)
	if err = certs.WritePrivateKey(i.Host(), keyfile, key); err != nil {
		return
	}
	// do not update config if ext is given (used for temp files) or
	// if it's already set
	if len(ext) > 0 || config.Get[string](cf, cf.Join(TLSBASE, PRIVATEKEY)) == keyfile {
		return
	}
	config.Delete(cf, PRIVATEKEY)
	config.Set(cf, cf.Join(TLSBASE, PRIVATEKEY), keyfile, config.Replace("home"))
	return
}

// ReadLeafCertificate reads the instance certificate and returns the
// leaf certificate.
func ReadLeafCertificate(i geneos.Instance, ext ...string) (cert *x509.Certificate, err error) {
	var certPath string

	if i == nil || i.Type() == nil {
		return nil, geneos.ErrInvalidArgs
	}

	cf := i.Config()

	if v, ok := config.Lookup[string](cf, cf.Join(TLSBASE, CERTIFICATE)); ok {
		certPath = v
	} else if v, ok := config.Lookup[string](cf, CERTIFICATE); ok {
		certPath = v
	} else {
		return nil, geneos.ErrNotExist
	}

	certChain, err := certs.ReadCertificates(i.Host(), strings.Join(append([]string{certPath}, ext...), "."))
	if err != nil {
		return nil, err
	}
	if len(certChain) == 0 {
		return nil, geneos.ErrNotExist
	}

	for _, c := range certChain {
		if certs.IsValidLeafCert(c) {
			return c, nil
		}
	}
	return nil, geneos.ErrNotExist
}

// ReadLeafAndChain reads the instance certificates and returns the
// leaf, which is the first certificate that is not a CA, and the other
// certificates. Unlike [ReadLeafCertificate] the leaf is returned even
// if it has expired. If there is no leaf certificate then
// geneos.ErrNotExist is returned.
func ReadLeafAndChain(i geneos.Instance, ext ...string) (leaf *x509.Certificate, chain []*x509.Certificate, err error) {
	all, err := ReadCertificates(i, ext...)
	if err != nil {
		return
	}
	for _, c := range all {
		if leaf == nil && !c.IsCA {
			leaf = c
			continue
		}
		chain = append(chain, c)
	}
	if leaf == nil {
		err = geneos.ErrNotExist
	}
	return
}

// ReadCertificatesWithKey TODO: Document its behavior, inputs, and effects.
func ReadCertificatesWithKey(i geneos.Instance, ext ...string) (certChain []*x509.Certificate, key certs.PrivateKey, err error) {
	certChain, err = ReadCertificates(i, ext...)
	if err != nil {
		return
	}
	key, err = ReadPrivateKey(i, ext...)
	if err != nil {
		return
	}
	return
}

// ReadCertificates reads the instance certificate and returns a slice
// of certificates.
//
// For older Geneos versions that do not support full chains, this will
// check for an also load a chain file. The chain file path is taken
// from the `certchain` parameter if set and no optional extensions are
// added.
func ReadCertificates(i geneos.Instance, ext ...string) (certChain []*x509.Certificate, err error) {
	var certPath, chainPath string

	if i == nil || i.Type() == nil {
		return nil, geneos.ErrInvalidArgs
	}

	cf := i.Config()

	if v, ok := config.Lookup[string](cf, cf.Join(TLSBASE, CERTIFICATE)); ok {
		certPath = v
	} else if v, ok := config.Lookup[string](cf, CERTIFICATE); ok {
		certPath = v
		chainPath = config.Get[string](cf, CERTCHAIN)
	} else {
		return nil, geneos.ErrNotExist
	}

	certChain, err = certs.ReadCertificates(i.Host(), strings.Join(append([]string{certPath}, ext...), "."))
	if err != nil {
		return nil, err
	}
	if chainPath != "" {
		chainCerts, err := certs.ReadCertificates(i.Host(), chainPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return certChain, nil
			}
			return nil, err
		}
		certChain = append(certChain, chainCerts...)
	}

	return
}

// ReadPrivateKey reads the instance RSA private key
func ReadPrivateKey(i geneos.Instance, ext ...string) (key certs.PrivateKey, err error) {
	var keyPath string

	if i == nil || i.Type() == nil {
		return nil, geneos.ErrInvalidArgs
	}

	cf := i.Config()

	if v, ok := config.Lookup[string](cf, cf.Join(TLSBASE, PRIVATEKEY)); ok {
		keyPath = v
	} else if v, ok := config.Lookup[string](cf, PRIVATEKEY); ok {
		keyPath = v
	} else {
		return nil, geneos.ErrNotExist
	}

	return certs.ReadPrivateKey(i.Host(), strings.Join(append([]string{keyPath}, ext...), "."))
}

// IsTLSCapable checks if TLS is enabled for the instance by checking
// for the presence of certificate and key paths in the configuration
// and that the files exist.
func IsTLSCapable(i geneos.Instance) bool {
	cf := i.Config()

	certPath, certOK := config.Lookup[string](cf, cf.Join(TLSBASE, CERTIFICATE))
	keyPath, keyOK := config.Lookup[string](cf, cf.Join(TLSBASE, PRIVATEKEY))

	if !certOK || !keyOK {
		// check old style parameters for backwards compatibility
		certPath, certOK = config.Lookup[string](cf, CERTIFICATE)
		keyPath, keyOK = config.Lookup[string](cf, PRIVATEKEY)
	}

	if !certOK || !keyOK {
		return false
	}

	missing := CheckPaths(i, certPath, keyPath)
	return len(missing) == 0
}

// ImportCertificates imports the certificate bundle and private key for
// the instance. It supports both PFX/P12 and PEM formats. It does not
// write the instance configuration, even when updating parameters,
// which the caller is responsible for.
func ImportCertificates(i geneos.Instance, certBundlePath, privateKeyPath string, certBundlePassword config.Secret) (trustChainUpdated bool, err error) {
	var certBundle *certs.CertificateBundle

	if i == nil || i.Type() == nil {
		return false, geneos.ErrInvalidArgs
	}

	if path.Ext(certBundlePath) == ".pfx" || path.Ext(certBundlePath) == ".p12" {
		if len(certBundlePassword) == 0 {
			certBundlePassword, err = config.ReadPasswordInput(false, 0, "Password")
			if err != nil {
				return false, err
			}
			defer clear(certBundlePassword)
		}
		certBundle, err = certs.P12ToCertBundle(certBundlePath, certBundlePassword)
		if err != nil {
			return false, err
		}
	} else {
		certChain, err := config.ReadPEM(certBundlePath, "instance certificate(s)")
		if err != nil {
			return false, err
		}

		if len(privateKeyPath) > 0 {
			key, err := config.ReadPEM(privateKeyPath, "instance key")
			if err != nil {
				return false, err
			}
			certBundle, err = certs.ParsePEM(certChain, key)
			if err != nil {
				return false, err
			}
		} else {
			certBundle, err = certs.ParsePEM(certChain)
			if err != nil {
				return false, err
			}
		}
	}

	if !certBundle.Valid {
		return false, fmt.Errorf("certificate bundle is not valid, check trust chain and key match")
	}
	if certBundle.Leaf == nil || certBundle.Key == nil {
		return false, fmt.Errorf("no leaf certificate and/or matching key found in instance bundle")
	}

	return WriteCertificateBundle(i, certBundle)
}
