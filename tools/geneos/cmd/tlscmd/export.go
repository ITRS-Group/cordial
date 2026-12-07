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
	"bytes"
	"crypto/x509"
	_ "embed"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/cmd"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var exportCmdOutput string
var exportCmdNoRoot bool

func init() {
	tlsCmd.AddCommand(exportCmd)

	exportCmd.Flags().StringVarP(&exportCmdOutput, "dest", "D", "", "Output destination, default to stdout")
	exportCmd.Flags().MarkDeprecated("dest", "use --output/-o")

	exportCmd.Flags().StringVarP(&exportCmdOutput, "output", "o", "", "Output to `FILE`, default to stdout")

	exportCmd.Flags().BoolVarP(&exportCmdNoRoot, "no-root", "N", false, "Do not include the root CA certificate")
	exportCmd.Flags().MarkDeprecated("no-root", "root CA should always be in the exported bundle")

	exportCmd.Flags().SortFlags = false
}

//go:embed _docs/export.md
var exportCmdDescription string

var exportCmd = &cobra.Command{
	Use:                   "export [flags] [TYPE] [NAME...]",
	Short:                 "Export certificate bundle including private key",
	Long:                  exportCmdDescription,
	SilenceUsage:          true,
	DisableFlagsInUseLine: true,
	Example: `
geneos tls export --out file.pem
geneos tls export gateway mygateway
`,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "false",
		cmd.CmdRequireHome:           "true",
		cmd.CmdWildcardNames:         "true",
		cmd.CmdAllowRoot:             "true",
		cmd.CmdNonInstanceArgsError:  "true",
		cmd.CmdAllInstancesMustMatch: "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		ct, names, _, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}

		if len(names) > 0 || ct != nil {
			// all instances would write to the same file
			if exportCmdOutput != "" && len(instance.Instances(geneos.GetHost(cmd.Hostname), ct, instance.MatchNames(names...))) > 1 {
				return fmt.Errorf("%w: --output can only be used with a single instance", geneos.ErrInvalidArgs)
			}
			return instance.Do(command.CommandPath(), geneos.GetHost(cmd.Hostname), ct, names, exportInstanceCert).Report(os.Stdout)
		}

		confDir := config.AppConfigDir()
		if confDir == "" {
			return config.ErrNoUserConfigDir
		}

		// gather the root cert, the signing cert and key
		root, _, err := geneos.ReadRootCertificateAndKey()
		if err != nil {
			err = fmt.Errorf("cannot read root certificate: %w", err)
			return
		}

		pemRoot := pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: root.Raw,
		})

		signingFile, err := geneos.SigningCertificatePath()
		if err != nil {
			return
		}
		signing, signingKey, err := geneos.ReadSigningCertificateAndKey()
		if err != nil {
			err = fmt.Errorf("signing certificate %q cannot be read: %w", signingFile, err)
			return
		}
		if signingKey == nil {
			err = fmt.Errorf("signing private key %q cannot be found", signingFile)
			return
		}
		pemSigning := pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: signing.Raw,
		})

		pemKey := pem.EncodeToMemory(&pem.Block{
			Type:  "PRIVATE KEY",
			Bytes: []byte(signingKey),
		})

		output := []byte("# Geneos Root and Signing Certificates\n#\n")
		output = append(output, certs.PrivateKeyComments(signingKey, "Signing Private Key")...)
		output = append(output, pemKey...)
		output = append(output, certs.CertificateComments(signing, "Signing Certificate")...)
		output = append(output, pemSigning...)
		output = append(output, certs.CertificateComments(root, "Root CA Certificate")...)
		output = append(output, pemRoot...)

		if exportCmdOutput != "" {
			return writeExportFile(exportCmdOutput, output)
		}

		fmt.Println(string(output))
		return
	},
}

func exportInstanceCert(i geneos.Instance, _ ...any) (resp *responses.General) {
	resp = responses.New[responses.General](i)

	h := i.Host()

	instanceCertChain, key, err := instance.ReadCertificatesWithKey(i)
	if err != nil {
		resp.Err = fmt.Errorf("cannot read certificates for %s %q: %w", i.Type(), i.Name(), err)
		return
	}

	// build and test trust chain
	rootPool, ok := certs.ReadCACertPool(h, geneos.PathToCABundlePEM(h))
	if !ok {
		// if there is no ca-bundle file on the host, try local root CA
		confDir := config.AppConfigDir()
		if confDir == "" {
			resp.Err = config.ErrNoUserConfigDir
			return
		}
		rootPool, ok = certs.ReadCACertPool(geneos.LOCAL, geneos.LOCAL.Join(confDir, geneos.RootCABasename+certs.PEMExtension))
		if !ok {
			resp.Err = fmt.Errorf("no CA certificates found to verify %s %q", i.Type(), i.Name())
			return
		}
	}

	if len(instanceCertChain) == 0 {
		resp.Err = fmt.Errorf("no certificates found for %s %q", i.Type(), i.Name())
		return
	}

	intermediatePool := x509.NewCertPool()
	for _, cert := range instanceCertChain[1:] {
		intermediatePool.AddCert(cert)
	}

	opts := x509.VerifyOptions{
		Roots:         rootPool,
		Intermediates: intermediatePool,
	}

	validatedCertChain, err := instanceCertChain[0].Verify(opts)
	if err != nil || len(validatedCertChain) == 0 {
		resp.Err = fmt.Errorf("cannot verify certificate chain for %s %q: %w", i.Type(), i.Name(), err)
		return
	}

	var b bytes.Buffer
	output := fmt.Appendf(nil, "# Certificate and Private Key for %s %q\n#\n", i.Type(), i.Name())

	if _, err = certs.WriteCertificatesAndKeyTo(&b, key, validatedCertChain[0]...); err != nil {
		resp.Err = err
		return
	}
	output = append(output, b.Bytes()...)

	if exportCmdOutput != "" {
		if err = writeExportFile(exportCmdOutput, output); err != nil {
			resp.Err = err
		}
		return
	}

	resp.ResultText = []string{"\n", string(output)}
	return
}

// writeExportFile writes output, which contains private keys, to the
// file path with mode 0600, whatever the umask or the mode of any
// existing file.
//
// The data is written to a new file in the same directory, which is
// created with mode 0600, and then renamed to path, so the file never
// has wider permissions than 0600 and a failure leaves any existing file
// untouched. If a regular file already exists then it is not changed,
// but renamed first, as `geneos backup` does for an existing archive, by
// adding its modification time to the name, e.g. "file-20260102030405.pem",
// and the new name is reported. A symbolic link to a regular file is
// followed, so the link is kept and the file it points to is written.
//
// Anything other than a regular file, such as /dev/stdout, is written
// to directly.
func writeExportFile(path string, output []byte) (err error) {
	st, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
	if err == nil && !st.Mode().IsRegular() {
		return os.WriteFile(path, output, 0600)
	}
	exists := err == nil
	if exists {
		// follow any symbolic link, to replace the target and not the link
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return
		}
	}

	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := os.CreateTemp(dir, "."+base+".*")
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	if err = tmp.Chmod(0600); err != nil {
		tmp.Close()
		return
	}
	if _, err = tmp.Write(output); err != nil {
		tmp.Close()
		return
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return
	}
	if err = tmp.Close(); err != nil {
		return
	}

	var kept string
	if exists {
		if kept, err = keepExistingFile(path, st); err != nil {
			return
		}
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		if kept != "" {
			// put the original back
			if rerr := os.Rename(kept, path); rerr != nil {
				err = errors.Join(err, rerr)
			}
		}
		return
	}
	if kept != "" {
		fmt.Fprintln(os.Stderr, "existing file renamed to", kept)
	}
	return
}

// keepExistingFile renames the regular file path, which has the file
// information st, without changing its contents, by adding its
// modification time before the file extension, in the same format as
// `geneos backup --datetime`. A further "-N" is added if that name is
// already in use. The new name is returned.
//
// The old file may hold a private key, so group and other access is
// removed before it is renamed. This is best effort, as only the owner
// can change the mode, and a failure is reported but is not an error.
func keepExistingFile(path string, st os.FileInfo) (kept string, err error) {
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext) + "-" + st.ModTime().Local().Format("20060102150405")

	kept = stem + ext
	for n := 1; ; n++ {
		if _, err = os.Lstat(kept); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return "", err
		}
		kept = fmt.Sprintf("%s-%d%s", stem, n, ext)
	}
	if perm := st.Mode().Perm(); perm&0o077 != 0 {
		if cerr := os.Chmod(path, perm&^0o077); cerr != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot restrict permissions on existing file %s: %v\n", path, cerr)
		}
	}
	if err = os.Rename(path, kept); err != nil {
		return "", err
	}
	return kept, nil
}
