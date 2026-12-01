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
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var setCmdKeyfile string
var setCmdCRC, setCmdBackupSuffix string
var setCmdShared, setCmdNoRoll bool

func init() {
	aesCmd.AddCommand(setCmd)
	cmd.AddProtectedFlag(setCmd)

	setCmd.Flags().StringVarP(&setCmdKeyfile, "keyfile", "k", "", "Key file to use. `PATH|URL|-`\nPath to a local file, a URL or a dash for STDIN.\nThe default, unless --crc is given, is to read from STDIN.")
	setCmd.Flags().StringVarP(&setCmdCRC, "crc", "c", "", "`CRC` of an existing shared keyfile to use")
	setCmd.Flags().StringVarP(&setCmdBackupSuffix, "backup", "b", "-prev", "Backup any existing keyfile with extension given")

	setCmd.Flags().BoolVarP(&setCmdNoRoll, "no-roll", "N", false, "Do not roll any existing keyfile to previous keyfile setting")
	setCmd.Flags().BoolVarP(&setCmdShared, "shared", "s", false, "Set as a shared keyfile, using the CRC as the file name prefix")

	setCmd.MarkFlagsMutuallyExclusive("crc", "keyfile")
	setCmd.MarkFlagsMutuallyExclusive("crc", "shared")

	setCmd.Flags().SortFlags = false
}

//go:embed _docs/set.md
var setCmdDescription string

var setCmd = &cobra.Command{
	Use:          "set [flags] [TYPE] [NAME...]",
	Short:        "Set keyfile for instances",
	Long:         setCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "false",
		cmd.CmdRequireHome:           "true",
		cmd.CmdWildcardNames:         "true",
		cmd.CmdAllInstancesMustMatch: "true",
		cmd.CmdNonInstanceArgsError:  "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		ct, names, _, err := cmd.FetchArgs(command)
		if err != nil {
			return err
		}

		h := geneos.GetHost(cmd.Hostname)

		// the keyfile is read from stdin unless a CRC is given
		keyfile := setCmdKeyfile
		if keyfile == "" && setCmdCRC == "" {
			keyfile = "-"
		}

		if setCmdShared {
			paths, crc, err := geneos.ImportSharedKey(h, ct, keyfile, "Paste AES key file contents, end with newline and CTRL+D:")
			if err != nil {
				return err
			}
			for _, p := range paths {
				fmt.Printf("imported keyfile to %s\n", p)
			}

			return instance.Do(command.CommandPath(), h, ct, names, aesSetSharedAESInstance, crc).Report(os.Stdout)
		}

		if setCmdCRC != "" {
			// locate a shared keyfile for each matching host/type and set.
			return instance.Do(command.CommandPath(), h, ct, names, aesSetSharedAESInstance, setCmdCRC).Report(os.Stdout)
		}

		kv, err := geneos.ReadKeyValues(keyfile, "Paste AES key file contents, end with newline and CTRL+D:")
		if err != nil {
			return err
		}
		return instance.DoTypes(command.CommandPath(), h, ct, geneos.UsesKeyFiles(), names, aesSetAESInstance, kv).Report(os.Stdout)
	},
}

func aesSetAESInstance(i geneos.Instance, params ...any) (resp *responses.General) {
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
		resp.Err = geneos.ErrInvalidArgs
		return
	}

	// roll any old file unless `--no-roll`
	if !setCmdNoRoll {
		keyfile, _, err := instance.RollAESKeyFile(i, kv, setCmdBackupSuffix)
		if err != nil {
			resp.Err = err
			return
		}

		pkp := config.Get[string](i.Config(), "prevkeyfile")
		if pkp != "" {
			resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s written, existing keyfile renamed to %s and marked a previous keyfile\n", keyfile, pkp))
		} else {
			resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s written", keyfile))
		}
	} else {
		keyfile, _, err := instance.WriteAESKeyFile(i, kv)
		if err != nil {
			resp.Err = err
			return
		}
		resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s written", keyfile))
	}
	resp = responses.MergeResponse(resp, instance.Write(i))
	return

}

func aesSetSharedAESInstance(i geneos.Instance, params ...any) (resp *responses.General) {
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
		resp.Err = geneos.ErrInvalidArgs
		return
	}

	kp := instance.Shared(i, "keyfiles", crc+".aes")
	st, err := i.Host().Stat(kp)
	if err != nil || !st.Mode().IsRegular() {
		resp.Err = fmt.Errorf("shared keyfile %s not found: %w", kp, geneos.ErrNotExist)
		return
	}
	resp.Completed = append(resp.Completed, "already exists")

	cf := i.Config()

	// roll old file
	if !setCmdNoRoll {
		p := config.Get[string](cf, "keyfile")
		if p != "" {
			if p == kp {
				resp.ResultText = append(resp.ResultText, "new and existing keyfile have same CRC. Not updating")
			} else {
				config.Set(cf, "keyfile", kp)
				config.Set(cf, "prevkeyfile", p)
				resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s set, existing keyfile moved to prevkeyfile", crc))
			}
		} else {
			config.Set(cf, "keyfile", kp)
			resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s set", crc))
		}
	} else {
		config.Set(cf, "keyfile", kp)
		resp.ResultText = append(resp.ResultText, fmt.Sprintf("keyfile %s set", crc))
	}

	resp = responses.MergeResponse(resp, instance.Write(i))
	return
}
