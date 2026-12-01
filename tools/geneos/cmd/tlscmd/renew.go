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
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var renewCmdExpiry, renewCmdWithin int
var renewCmdPrepare, renewCmdRoll, renewCmdUnroll, renewCmdSigning, renewCmdForce bool

const (
	newFileSuffix = "new"
	oldFileSuffix = "old"
)

func init() {
	tlsCmd.AddCommand(renewCmd)
	cmd.AddProtectedFlag(renewCmd)
	cmd.AddDryRunFlag(renewCmd)

	renewCmd.Flags().BoolVar(&renewCmdSigning, "signing", false, "Renew the signing certificate instead of instance certificates")

	renewCmd.Flags().IntVarP(&renewCmdExpiry, "expiry", "E", 365, "Instance certificate expiry duration in days.\n(No effect with --signing)")

	renewCmd.Flags().IntVarP(&renewCmdWithin, "within", "W", 30, "Only renew certificates that expire within `DAYS`")
	renewCmd.Flags().BoolVarP(&renewCmdForce, "force", "F", false, "Renew certificates even if they do not expire within --within days\nor were not issued by the local root certificate")

	renewCmd.Flags().BoolVarP(&renewCmdPrepare, "prepare", "P", false, "Prepare renewal without overwriting existing certificates")
	renewCmd.Flags().BoolVarP(&renewCmdRoll, "roll", "R", false, "Roll previously prepared certificates and backup existing ones")
	renewCmd.Flags().BoolVarP(&renewCmdUnroll, "unroll", "U", false, "Unroll previously rolled certificates to restore backups")

	renewCmd.MarkFlagsMutuallyExclusive("prepare", "roll", "unroll")

	renewCmd.Flags().SortFlags = false
}

//go:embed _docs/renew.md
var renewCmdDescription string

var renewCmd = &cobra.Command{
	Use:          "renew [TYPE] [NAME...]",
	Short:        "Renew instance certificates",
	Long:         renewCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "true",
		cmd.CmdRequireHome:           "true",
		cmd.CmdWildcardNames:         "true",
		cmd.CmdNonInstanceArgsError:  "true",
		cmd.CmdAllInstancesMustMatch: "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		if renewCmdSigning {
			if instance.DryRun {
				return errors.New("--dry-run cannot be used with --signing")
			}
			// renew signing certificate
			confDir := config.AppConfigDir()
			if confDir == "" {
				return config.ErrNoUserConfigDir
			}
			rootCert, rootKey, err := geneos.ReadRootCertificateAndKey()
			if err != nil {
				return err
			}
			if rootKey == nil {
				return fmt.Errorf("no root private key found")
			}
			if reason := renewSigningSkipReason(rootCert); reason != "" {
				fmt.Println(reason)
				return nil
			}
			backups, err := geneos.BackupLocalFiles(
				geneos.LOCAL.Join(confDir, geneos.SigningCertBasename+certs.PEMExtension),
				geneos.LOCAL.Join(confDir, geneos.SigningCertBasename+certs.KEYExtension),
			)
			for _, b := range backups {
				fmt.Printf("existing file backed up to %s\n", b)
			}
			if err != nil {
				return err
			}
			if signing, err := certs.WriteNewSigningCert(geneos.LOCAL.Join(confDir, geneos.SigningCertBasename), rootCert, rootKey,
				cordial.ExecutableName()+" "+geneos.SigningCertLabel+" ("+geneos.LOCALHOST+")",
			); err != nil {
				return err
			} else {
				fmt.Println("signing certificate renewed")
				if !signing.NotAfter.Before(rootCert.NotAfter) {
					fmt.Printf("expiry limited to that of the root certificate (%s)\n", rootCert.NotAfter.UTC().Format(time.RFC3339))
				}
				fmt.Print(string(certs.CertificateComments(signing)))
			}
			return nil
		}

		ct, names, _, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}
		return instance.Do(command.CommandPath(), geneos.GetHost(cmd.Hostname), ct, names, renewInstanceCert).Report(os.Stdout)
	},
}

// renewInstanceCert renews the certificate of instance i, if it has
// one, with a new private key and a certificate signed by the current
// signing certificate. The subject alternative names are copied from
// the existing certificate.
//
// Unless --force is given, certificates that do not expire within the
// number of days given by --within, or that were not issued by the
// local root certificate, are skipped. Before the files are replaced
// the existing ones are copied to backups that --unroll restores.
func renewInstanceCert(i geneos.Instance, _ ...any) (resp *responses.General) {
	var err error

	i.Log().Debug("renewing certificate for instance")

	cf := i.Config()

	resp = responses.New[responses.General](i)

	if resp.Err = instance.CheckProtected(i, cmd.AllowProtected); resp.Err != nil {
		return
	}

	confDir := config.AppConfigDir()
	if confDir == "" {
		resp.Err = config.ErrNoUserConfigDir
		return
	}

	switch {
	case renewCmdRoll:
		resp = migrateInstanceTLS(i)
		if resp.Err = checkPreparedCertificate(i); resp.Err != nil {
			return
		}
		if err = instance.RollFiles(i, newFileSuffix, oldFileSuffix, cf.Join(instance.TLSBASE, instance.CERTIFICATE), cf.Join(instance.TLSBASE, instance.PRIVATEKEY)); err != nil {
			resp.Err = err
			return
		}

		resp.Completed = append(resp.Completed, "new certificate and key deployed, previous versions backed up")
		return

	case renewCmdUnroll:
		resp = migrateInstanceTLS(i)
		if err = instance.RollFiles(i, oldFileSuffix, newFileSuffix, cf.Join(instance.TLSBASE, instance.CERTIFICATE), cf.Join(instance.TLSBASE, instance.PRIVATEKEY)); err != nil {
			resp.Err = err
			return
		}

		resp.Completed = append(resp.Completed, "certificate unrolled, previous versions restored")
		return

	default:
		// check the existing certificate, if it can be read, before
		// migrating so that skipped instances are left unchanged.
		// Instances that only have a Java keystore have no readable
		// certificate until they are migrated.
		leaf, chain, err := instance.ReadLeafAndChain(i)
		if err == nil {
			if resp.Completed = renewSkipReason(leaf, chain); resp.Completed != nil {
				return
			}
		}

		resp = migrateInstanceTLS(i)

		if leaf == nil {
			if leaf, chain, err = instance.ReadLeafAndChain(i); err != nil {
				// no certificate, nothing to renew
				if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, geneos.ErrNotExist) {
					resp.Err = err
				}
				return
			}
			if skipped := renewSkipReason(leaf, chain); skipped != nil {
				resp.Completed = append(resp.Completed, skipped...)
				return
			}
		}

		signingCert, signingKey, err := geneos.ReadSigningCertificateAndKey()
		if err != nil {
			resp.Err = err
			return
		}
		if signingKey == nil {
			resp.Err = fmt.Errorf("no signing private key found")
			return
		}

		template := certs.Template("geneos "+i.Type().String()+" "+i.Name(),
			certs.SANsFromCert(leaf),
			certs.Days(renewCmdExpiry),
		)

		cert, key, err := certs.CreateCertificate(template, signingCert, signingKey)
		resp.Err = err
		if resp.Err != nil {
			return
		}
		expires := cert.NotAfter
		if expires.Before(template.NotAfter) {
			resp.ResultText = append(resp.ResultText, fmt.Sprintf("expiry limited to that of the signing certificate (%s), renew it with `tls renew --signing`", expires.UTC().Format(time.RFC3339)))
		}

		if renewCmdPrepare {
			// write new files but do not update instance config
			if err = certs.WriteCertificates(i.Host(), instance.ComponentFilepath(i, "pem", newFileSuffix), cert, signingCert); err != nil {
				resp.Err = err
				return
			}

			if err = certs.WritePrivateKey(i.Host(), instance.ComponentFilepath(i, "key", newFileSuffix), key); err != nil {
				resp.Err = err
				return
			}

			resp.Completed = append(resp.Completed, fmt.Sprintf("certificate prepared (expires %s)", expires.UTC().Format(time.RFC3339)))
			return
		}

		if resp.Err = backupCertificateAndKey(i); resp.Err != nil {
			return
		}

		if resp.Err = instance.WriteCertificateAndKey(i, key, cert, signingCert); resp.Err != nil {
			return
		}

		resp.Completed = append(resp.Completed, "certificate renewed, previous versions backed up")
		resp.ResultText = append(resp.ResultText, string(certs.CertificateComments(cert)))

		resp = responses.MergeResponse(resp, instance.Write(i))
	}
	return
}

// renewSkipReason returns a non-nil slice with the reason the
// certificate leaf should not be renewed, unless --force is set.
func renewSkipReason(leaf *x509.Certificate, chain []*x509.Certificate) []string {
	if renewCmdForce {
		return nil
	}

	local, err := geneos.IssuedByLocalRoot(leaf, chain...)
	if err != nil {
		return []string{fmt.Sprintf("skipped, cannot check issuer: %s", err)}
	}
	if !local {
		return []string{fmt.Sprintf("skipped, certificate not issued by the local root certificate (issuer %q), use --force to replace it", leaf.Issuer.CommonName)}
	}

	if days := time.Until(leaf.NotAfter); days > time.Duration(renewCmdWithin)*24*time.Hour {
		return []string{fmt.Sprintf("skipped, certificate expires %s (%d days), use --within or --force to renew it", leaf.NotAfter.UTC().Format(time.DateOnly), int(days.Hours()/24))}
	}

	return nil
}

// renewSigningSkipReason returns the reason the existing signing
// certificate should not be renewed, or an empty string if it should
// be renewed or there is no readable existing signing certificate.
func renewSigningSkipReason(rootCert *x509.Certificate) string {
	if renewCmdForce {
		return ""
	}
	signingPath, err := geneos.SigningCertificatePath()
	if err != nil {
		return ""
	}
	existing, err := certs.ReadCertificates(geneos.LOCAL, signingPath)
	if err != nil || len(existing) == 0 {
		return ""
	}
	signing := existing[0]
	if !certs.IssuedBy(signing, rootCert) {
		return fmt.Sprintf("signing certificate not renewed, it was not issued by the local root certificate (issuer %q), use --force to replace it", signing.Issuer.CommonName)
	}
	if days := time.Until(signing.NotAfter); days > time.Duration(renewCmdWithin)*24*time.Hour {
		return fmt.Sprintf("signing certificate not renewed, it expires %s (%d days), use --within or --force to renew it", signing.NotAfter.UTC().Format(time.DateOnly), int(days.Hours()/24))
	}
	return ""
}

// checkPreparedCertificate returns an error if the prepared certificate
// and private key for instance i are not usable.
func checkPreparedCertificate(i geneos.Instance) error {
	leaf, _, err := instance.ReadLeafAndChain(i, newFileSuffix)
	if err != nil {
		return fmt.Errorf("reading prepared certificate: %w", err)
	}
	if !certs.IsValidLeafCert(leaf) {
		return fmt.Errorf("prepared certificate is not valid (expires %s), prepare it again", leaf.NotAfter.UTC().Format(time.RFC3339))
	}
	key, err := instance.ReadPrivateKey(i, newFileSuffix)
	if err != nil {
		return fmt.Errorf("reading prepared private key: %w", err)
	}
	if !certs.CheckKeyMatch(key, leaf) {
		return errors.New("prepared private key does not match the prepared certificate, prepare it again")
	}
	return nil
}

// backupCertificateAndKey copies the current certificate and private
// key files of instance i to backup files, using the suffix that
// --unroll restores from. Backups are written next to the standard
// file names that the renewed files are written to.
func backupCertificateAndKey(i geneos.Instance) (err error) {
	cf := i.Config()
	h := i.Host()

	for _, f := range []struct {
		params []string
		ext    string
		perm   os.FileMode
	}{
		{[]string{cf.Join(instance.TLSBASE, instance.CERTIFICATE), instance.CERTIFICATE}, certs.PEMExtension, 0o644},
		{[]string{cf.Join(instance.TLSBASE, instance.PRIVATEKEY), instance.PRIVATEKEY}, certs.KEYExtension, 0o600},
	} {
		var src string
		for _, p := range f.params {
			if src = instance.PathTo(i, p); src != "" {
				break
			}
		}
		if src == "" {
			continue
		}
		b, err := h.ReadFile(src)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		if err = h.WriteFile(instance.ComponentFilepath(i, f.ext, oldFileSuffix), b, f.perm); err != nil {
			return err
		}
	}
	return
}
