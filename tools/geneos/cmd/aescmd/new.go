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

package aescmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
	"github.com/itrs-group/cordial/pkg/logger"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var newCmdKeyfile config.KeyFile
var newCmdBackupSuffix string
var newCmdShared, newCmdSaveUser, newCmdOverwriteKeyfile, newCmdUpdate bool

// var aesDefaultKeyfile = geneos.UserConfigFilePaths("keyfile.aes")[0]

func init() {
	aesCmd.AddCommand(newCmd)
	cmd.AddProtectedFlag(newCmd)

	newCmd.Flags().VarP(&newCmdKeyfile, "keyfile", "k", "Path to key file, defaults to STDOUT")
	newCmd.Flags().BoolVar(&newCmdSaveUser, "user", false, `Write to user key file (typically "${HOME}/.config/geneos/keyfile.aes")`)
	newCmd.Flags().StringVarP(&newCmdBackupSuffix, "backup", "b", "-prev", "Backup existing keyfile with extension given")

	newCmd.Flags().BoolVarP(&newCmdOverwriteKeyfile, "force", "F", false, "Force overwriting an existing key file")

	newCmd.Flags().BoolVarP(&newCmdShared, "shared", "S", false, "Write the keyfile to matching component shared directories")
	newCmd.Flags().BoolVarP(&newCmdUpdate, "update", "U", false, "Update keyfile settings on matching instances")

	newCmd.Flags().SortFlags = false
}

//go:embed _docs/new.md
var newCmdDescription string

var log = logger.Logger

var newCmd = &cobra.Command{
	Use:   "new [flags] [TYPE] [NAME...]",
	Short: "Create a new key file",
	Long:  newCmdDescription,
	Example: `
geneos aes new
geneos aes new -F ~/keyfile.aes
geneos aes new -S gateway
`,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "true",
		cmd.CmdRequireHome:           "true",
		cmd.CmdWildcardNames:         "true",
		cmd.CmdAllInstancesMustMatch: "true",
		cmd.CmdNonInstanceArgsError:  "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		// create new key values, may be overwritten later
		kv := config.NewKeyValues()
		defer kv.Destroy() // slightly pointless as we print the contents, optionally, below

		if newCmdSaveUser {
			newCmdKeyfile = geneos.DefaultUserKeyfile
		}

		if newCmdKeyfile != "" {
			if _, err = newCmdKeyfile.CreateWithBackup(host.Localhost, newCmdBackupSuffix); err != nil {
				return
			}
			if kv, err = newCmdKeyfile.Read(host.Localhost); err != nil {
				return
			}
			fmt.Printf("keyfile written to %s\n", newCmdKeyfile)
		}

		if newCmdShared {
			log.Debug("new shared keyfile")
			ct, names, _, err := cmd.FetchArgs(command)
			if err != nil {
				return err
			}
			h := geneos.GetHost(cmd.Hostname)

			paths, _, err := geneos.WriteSharedKeyValues(h, ct, kv)
			if err != nil {
				return err
			}
			for _, p := range paths {
				fmt.Printf("keyfile written to %s\n", p)
			}

			if newCmdUpdate {
				crc, err := kv.ChecksumString()
				if err != nil {
					return err
				}
				return instance.DoTypes(command.CommandPath(), h, ct, geneos.UsesKeyFiles(), names, aesNewSetInstanceShared, crc).Report(os.Stdout)
			}
		} else if newCmdUpdate {
			ct, names, _, err := cmd.FetchArgs(command)
			if err != nil {
				return err
			}
			h := geneos.GetHost(cmd.Hostname)

			return instance.DoTypes(command.CommandPath(), h, ct, geneos.UsesKeyFiles(), names, aesNewSetInstance, kv).Report(os.Stdout)
		} else {
			fmt.Print(kv.String())
		}

		return
	},
}

func aesNewSetInstance(i geneos.Instance, params ...any) (resp *responses.General) {
	resp = responses.New[responses.General](i)
	if resp.Err = instance.CheckProtected(i, cmd.AllowProtected); resp.Err != nil {
		return
	}
	if len(params) == 0 {
		resp.Err = geneos.ErrInvalidArgs
		return
	}

	kv, ok := params[0].(*config.KeyValues)
	if !ok {
		resp.Err = fmt.Errorf("wrong parameter type %T", params[0])
		return
	}

	keyfile, _, err := instance.RollAESKeyFile(i, kv, newCmdBackupSuffix)
	if err != nil {
		resp.Err = err
		return
	}

	resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile written to %q", keyfile))
	return responses.MergeResponse(resp, instance.Write(i))
}

func aesNewSetInstanceShared(i geneos.Instance, params ...any) (resp *responses.General) {
	resp = responses.New[responses.General](i)
	if resp.Err = instance.CheckProtected(i, cmd.AllowProtected); resp.Err != nil {
		return
	}

	if len(params) == 0 {
		resp.Err = geneos.ErrInvalidArgs
		return
	}

	crc, ok := params[0].(string)
	if !ok {
		resp.Err = fmt.Errorf("wrong parameter type %T", params[0])
		return
	}
	kp := instance.Shared(i, "keyfiles", crc+".aes")

	keyfile := config.KeyFile(kp)
	kv, err := keyfile.Read(i.Host())
	if err != nil {
		resp.Err = err
		return
	}

	if _, _, err = instance.RollAESKeyFile(i, kv, newCmdBackupSuffix); err != nil {
		resp.Err = err
		return
	}
	pkp := config.Get[string](i.Config(), "prevkeyfile")
	if pkp != "" {
		resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %q written, existing keyfile renamed to %q and marked a previous keyfile", keyfile, pkp))
	} else {
		resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %q written", keyfile))
	}
	return responses.MergeResponse(resp, instance.Write(i))
}
