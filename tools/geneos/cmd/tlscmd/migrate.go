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

package tlscmd

import (
	"crypto/x509"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var migrateCmdCheck bool

func init() {
	migrateCmd.Flags().BoolVarP(&migrateCmdCheck, "check", "c", false, "check if instance is already migrated")

	tlsCmd.AddCommand(migrateCmd)
	cmd.AddProtectedFlag(migrateCmd)
	cmd.AddDryRunFlag(migrateCmd)
}

//go:embed _docs/migrate.md
var migrateCmdDescription string

var migrateCmd = &cobra.Command{
	Use:          "migrate [TYPE] [NAME...]",
	Short:        "Migrate certificates to the new TLS layout",
	Long:         migrateCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "true",
		cmd.CmdRequireHome:           "true",
		cmd.CmdWildcardNames:         "true",
		cmd.CmdNonInstanceArgsError:  "true",
		cmd.CmdAllInstancesMustMatch: "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		ct, names, _, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}
		// as each instance migration updates the ca-bundle, we need to
		// run them serially to avoid concurrent writes to the file. If
		// this becomes a bottleneck we can look at locking the file or
		// batching the updates.
		return instance.DoSerial(command.CommandPath(), geneos.GetHost(cmd.Hostname), ct, names, migrateInstanceTLS).Report(os.Stdout)
	},
}

// migrateInstanceTLS migrates the TLS configuration of an instance to
// the new layout
//
// If a `tl.certificate` parameter is already set then the instance is
// assumed to have already been migrated and no action is taken.
//
// For Java keystore/truststore based instances (sso-agent, webserver)
// with their own configurations files referring to keystores and
// truststores, the first private key entry and its certificate chain is
// extracted and written to the instance certificate and private key
// files. Trusted certificates from the truststore are added to the
// local ca-bundle file.
//
// For all instances, the existing instance certificate file is read
// (and certchain file if set) and the full certificate chain is built.
// If the root CA certificate is not present in the chain it is added
// from the local root certificate. The ca-bundle file is updated with
// the root and the full chain (minus root) is written to the instance
// certificate file.
//
// Finally, the instance configuration is updated to use the new TLS
// parameters and old parameters are cleared.
func migrateInstanceTLS(i geneos.Instance, _ ...any) (resp *responses.General) {
	var truststorePath, keystorePath string
	// the settings that name the truststore and keystore, for messages
	var truststoreSetting, keystoreSetting string
	var truststorePassword, keystorePassword config.Secret

	resp = responses.New[responses.General](i)

	cf := i.Config()
	h := i.Host()

	// first check if already the instance already appears to have been
	// migrated
	if cf.IsSet(cf.Join(instance.TLSBASE, instance.CERTIFICATE)) {
		resp.Completed = append(resp.Completed, "already migrated ✔️")
		return
	}

	if migrateCmdCheck {
		resp.Completed = append(resp.Completed, "not migrated ❌")
		return
	}

	if resp.Err = instance.CheckProtected(i, cmd.AllowProtected); resp.Err != nil {
		return
	}

	// For components that use Java keystore/truststores, use
	// those for migration and extraction of certs/keys
	switch {
	case i.Type().IsA("sso-agent"):
		ssoConf := config.New()
		const ssoConfPath = "conf/sso-agent.conf"
		if err := ssoConf.MergeHOCONFile(instance.HomeRel(i, ssoConfPath)); err != nil {
			resp.Err = configFileError(ssoConfPath, err)
			return
		}
		truststoreSetting = "server.trust_store.location in " + ssoConfPath
		keystoreSetting = "server.key_store.location in " + ssoConfPath

		truststorePath = config.Get[string](ssoConf, ssoConf.Join("server", "trust_store", "location"), config.NoExpand())
		truststorePassword = config.Get[config.Secret](ssoConf, ssoConf.Join("server", "trust_store", "password"), config.NoExpand())
		defer clear(truststorePassword)
		keystorePath = config.Get[string](ssoConf, ssoConf.Join("server", "key_store", "location"), config.NoExpand())
		keystorePassword = config.Get[config.Secret](ssoConf, ssoConf.Join("server", "key_store", "password"), config.NoExpand())
		defer clear(keystorePassword)
	case i.Type().IsA("webserver"):
		const spRelPath = "config/security.properties"
		spPath := instance.HomeRel(i, spRelPath)

		// load the security.properties file, update the port and use the keystore values later
		sp, err := instance.ReadKVConfig(h, spPath)
		if err != nil {
			resp.Err = configFileError(spRelPath, err)
			return
		}
		truststoreSetting = "trustStore in " + spRelPath
		keystoreSetting = "keyStore in " + spRelPath

		truststorePath = sp["trustStore"]
		truststorePassword = cf.ExpandToPassword(sp["trustStorePassword"])
		defer clear(truststorePassword)

		keystorePath = sp["keyStore"]
		keystorePassword = cf.ExpandToPassword(sp["keyStorePassword"])
		defer clear(keystorePassword)
	default:
		// for other instance types, we don't expect to find
		// keystore/truststore parameters, do nothing
	}

	// extract trusted certs from truststore and update the global
	// ca-bundle files. Any failure, such as an unreadable truststore or
	// a wrong password, stops the migration before anything is
	// changed
	if truststorePath != "" {
		truststorePath = instance.HomeRel(i, truststorePath)
		if _, err := readStore(i, "truststore", truststoreSetting, truststorePath, truststorePassword); err != nil {
			resp.Err = err
			return
		}
		updated, err := certs.UpdateCACertsFileFromTrustStore(h, truststorePath, truststorePassword, geneos.PathToCABundle(h))
		if err != nil {
			resp.Err = fmt.Errorf("updating ca-bundle from truststore %q: %w", truststorePath, err)
			return
		}
		if updated {
			resp.Completed = append(resp.Completed, "updated ca-bundle from truststore")
		}
	}

	// extract first private key entry and its cert chain from
	// keystore and write to instance cert and key files. Any failure
	// stops the migration. The keystore itself is not changed here, it
	// is rebuilt later (in instance Rebuild())
	if keystorePath != "" {
		keystorePath = instance.HomeRel(i, keystorePath)
		k, err := readStore(i, "keystore", keystoreSetting, keystorePath, keystorePassword)
		if err != nil {
			resp.Err = err
			return
		}
		for _, alias := range k.Aliases() {
			var certChain []*x509.Certificate

			// leave the private key alone
			if i.Type().IsA("sso-agent") && alias == "ssokey" {
				continue
			}

			// trusted certificate entries are not private keys
			if !k.IsPrivateKeyEntry(alias) {
				continue
			}

			key, err := k.GetPrivateKeyEntry(alias, keystorePassword)
			if err != nil {
				resp.Err = fmt.Errorf("keystore %q: cannot decrypt private key entry %q (incorrect password?): %w", keystorePath, alias, err)
				return
			}

			for _, certData := range key.CertificateChain {
				cert, err := x509.ParseCertificate(certData.Content)
				if err != nil {
					resp.Err = fmt.Errorf("keystore %q: invalid certificate in entry %q: %w", keystorePath, alias, err)
					return
				}
				certChain = append(certChain, cert)
			}

			if len(certChain) == 0 {
				continue
			}

			if err = instance.WriteCertificateAndKey(i, key.PrivateKey, certChain...); err != nil {
				resp.Err = fmt.Errorf("writing certificate chain and private key from keystore %q: %w", keystorePath, err)
				return
			}

			resp.Completed = append(resp.Completed, "extracted first certificate chain and private key from keystore")
			break // only first key entry
		}
	}

	// some instances may already have multiple certificates in the
	// primary file, before migration, or they have just been created
	// from a Java keystore above
	instanceCertChain, err := instance.ReadCertificates(i)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, geneos.ErrNotExist) {
		resp.Err = fmt.Errorf("reading instance certificate %s: %w", relToHome(i, certificatePath(i)), err)
		return
	}
	if len(instanceCertChain) == 0 {
		resp.Err = noCertificateError(i, keystorePath)
		return
	}

	if certchain := instance.PathTo(i, instance.CERTCHAIN); certchain != "" {
		chain, err := certs.ReadCertificates(h, certchain)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			resp.ResultText = append(resp.ResultText, fmt.Sprintf("%s: certificate chain file %s (set by %s) not found, migrating without it", i, relToHome(i, certchain), instance.CERTCHAIN))
		case err != nil:
			resp.Err = fmt.Errorf("reading certificate chain file %s (set by %s): %w", relToHome(i, certchain), instance.CERTCHAIN, err)
			return
		default:
			instanceCertChain = append(instanceCertChain, chain...)
		}
	}

	var noLocalRoot string
	if !slices.ContainsFunc(instanceCertChain, certs.IsValidRootCA) {
		// try to make sure we have a full chain by adding the
		// candidate roots: the local root certificate and those
		// already trusted in the ca-bundle of the instance host, for
		// certificates from other CAs
		rootCert, _, err := geneos.ReadRootCertificateAndKey()
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			resp.Err = fmt.Errorf("cannot read root certificate: %w", err)
			return
		}
		if rootCert != nil {
			instanceCertChain = append(instanceCertChain, rootCert)
		} else if rootPath, err := geneos.RootCertificatePath(); err == nil {
			noLocalRoot = fmt.Sprintf(", the local root certificate %s was not found", rootPath)
		}
		if bundle, err := certs.ReadCertificates(h, geneos.PathToCABundlePEM(h)); err == nil {
			for _, c := range bundle {
				if certs.IsValidRootCA(c) {
					instanceCertChain = append(instanceCertChain, c)
				}
			}
		}
	}

	// parse the cert chain to get leaf, intermediates and root
	leaf, intermediates, root, err := certs.ParseCertChain(instanceCertChain...)
	if err != nil {
		resp.Err = fmt.Errorf("%w%s (if the certificate is from another CA, add its root certificate with `geneos tls import --roots-only` and try again)", err, noLocalRoot)
		return
	}

	// update ca-bundle file
	updated, err := certs.UpdateCACertsFiles(h, geneos.PathToCABundle(h), root)
	if err != nil {
		resp.Err = err
		return
	}
	if updated {
		resp.Completed = append(resp.Completed, "updated ca-bundle")
	}

	// write leaf and trust chain to certificate file - this updates
	// instance parameters for certificate
	err = instance.WriteCertificateAndKey(i, nil, append([]*x509.Certificate{leaf}, intermediates...)...)
	if err != nil {
		resp.Err = err
		return
	}
	resp.Completed = append(resp.Completed, "wrote fullchain to instance certificate file")

	// update instance parameters to new layout
	if pk, ok := config.Lookup[string](cf, instance.PRIVATEKEY, config.NoExpand()); ok {
		// this may have already been done above in webserver/sso-agent
		config.Delete(cf, instance.PRIVATEKEY)
		config.Set(cf, cf.Join(instance.TLSBASE, instance.PRIVATEKEY), pk, config.Replace("home"))
	}
	config.Set(cf, cf.Join(instance.TLSBASE, instance.CABUNDLE), geneos.PathToCABundlePEM(i.Host()))

	// only set tls.verify to false if `use-chain` is not set or false.
	// If tls.verify is not set, the default is `true`
	if usechain, ok := config.Lookup[bool](cf, instance.USECHAIN); !ok || !usechain {
		config.Set(cf, cf.Join(instance.TLSBASE, instance.TLSVERIFY), false)
	}

	config.Delete(cf, instance.USECHAIN)
	config.Delete(cf, instance.CERTCHAIN)
	config.Delete(cf, instance.TRUSTSTORE)
	config.Delete(cf, instance.TRUSTSTORE_PASSWORD)

	// a missing private key does not stop the migration, as the
	// certificate is still useful for trust, but say so
	if note := privateKeyNote(i); note != "" {
		resp.ResultText = append(resp.ResultText, note)
	}

	resp = responses.MergeResponse(resp, instance.Write(i))

	return
}

// relToHome returns path relative to the home directory of instance i
// if it is inside it, otherwise path unchanged, for messages
func relToHome(i geneos.Instance, path string) string {
	if rel, ok := strings.CutPrefix(path, i.Home()+"/"); ok {
		return rel
	}
	return path
}

// configFileError returns the error for a component configuration file,
// at rel in the instance home, that cannot be read
func configFileError(rel string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s not found, it is needed to find the keystore and truststore of the instance", rel)
	}
	return fmt.Errorf("reading %s: %w", rel, err)
}

// readStore reads the Java keystore or truststore (kind) at path, which
// is set by setting. The error says whether the file is missing or
// exists but cannot be read.
func readStore(i geneos.Instance, kind, setting, path string, password config.Secret) (*certs.KeyStore, error) {
	ks, err := instance.ReadKeyStore(i.Host(), path, password)
	switch {
	case err == nil:
		return ks, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%s %s (set by %s) not found: correct the setting or restore the file and try again", kind, relToHome(i, path), setting)
	default:
		return nil, fmt.Errorf("%s %s (set by %s) cannot be read, check its password and that it is a Java keystore: %w", kind, relToHome(i, path), setting, err)
	}
}

// certificatePath returns the path of the instance certificate file
// from the new or the old layout parameter, or an empty string
func certificatePath(i geneos.Instance) string {
	if p := instance.PathTo(i, config.Join(instance.TLSBASE, instance.CERTIFICATE)); p != "" {
		return p
	}
	return instance.PathTo(i, instance.CERTIFICATE)
}

// noCertificateError returns the error for an instance with no
// certificate to migrate, listing what was checked
func noCertificateError(i geneos.Instance, keystorePath string) error {
	var checked []string
	if p := certificatePath(i); p != "" {
		checked = append(checked, fmt.Sprintf("the certificate file %s is missing or empty", relToHome(i, p)))
	} else {
		checked = append(checked, fmt.Sprintf("no certificate file is set (parameter %s)", instance.CERTIFICATE))
	}
	if keystorePath != "" {
		checked = append(checked, fmt.Sprintf("the keystore %s has no private key entry with a certificate", relToHome(i, keystorePath)))
	}
	return fmt.Errorf("no instance certificate found: %s. Create a new certificate with `geneos tls new %s %s` or import one with `geneos tls import %s %s --file FILE`",
		strings.Join(checked, ", and "), i.Type(), i.Name(), i.Type(), i.Name())
}

// privateKeyNote returns a message if the migrated instance has no
// private key, or its file is missing, otherwise an empty string
func privateKeyNote(i geneos.Instance) string {
	p := instance.PathTo(i, config.Join(instance.TLSBASE, instance.PRIVATEKEY))
	if p == "" {
		p = instance.PathTo(i, instance.PRIVATEKEY)
	}
	if p == "" {
		return fmt.Sprintf("%s: no private key is set, so the instance cannot use its certificate as a TLS server. Create a new certificate and key with `geneos tls new %s %s`", i, i.Type(), i.Name())
	}
	if _, err := i.Host().Stat(p); errors.Is(err, fs.ErrNotExist) {
		return fmt.Sprintf("%s: the private key file %s was not found, so the instance cannot use its certificate as a TLS server. Create a new certificate and key with `geneos tls new %s %s`", i, relToHome(i, p), i.Type(), i.Name())
	}
	return ""
}
