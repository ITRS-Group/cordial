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
	_ "embed"
	"os"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var newCmdExpiry int

func init() {
	tlsCmd.AddCommand(newCmd)
	cmd.AddProtectedFlag(newCmd)

	newCmd.Flags().IntVarP(&newCmdExpiry, "expiry", "E", 365, "Certificate expiry duration in days")
}

//go:embed _docs/new.md
var newCmdDescription string

var newCmd = &cobra.Command{
	Use:          "new [TYPE] [NAME...]",
	Short:        "Create instance certificates and keys",
	Long:         newCmdDescription,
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
		return instance.Do(command.CommandPath(), geneos.GetHost(cmd.Hostname), ct, names, newInstanceCert).Report(os.Stdout)
	},
}

func newInstanceCert(i geneos.Instance, _ ...any) *responses.General {
	// an instance with a valid certificate is not changed, so only
	// check protection when a certificate would be created
	if _, err := instance.ReadLeafCertificate(i); err != nil {
		if err = instance.CheckProtected(i, cmd.AllowProtected); err != nil {
			resp := responses.New[responses.General](i)
			resp.Err = err
			return resp
		}
	}
	resp := instance.NewCertificate(i, certs.Days(newCmdExpiry))
	if resp.Err == nil {
		resp = responses.MergeResponse(resp, instance.Write(i))
	}
	return resp
}
