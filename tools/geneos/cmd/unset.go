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

package cmd

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

var unsetCmdValues = values.UnsetConfigValues{}
var unsetCmdRebuild, unsetCmdForce bool

func init() {
	Cmd.AddCommand(unsetCmd)
	AddProtectedFlag(unsetCmd)
	AddDryRunFlag(unsetCmd)

	unsetCmd.Flags().VarP(&unsetCmdValues.Keys, "key", "k", "Unset configuration parameter `KEY`\n(Repeat as required)")

	unsetCmd.Flags().VarP(&unsetCmdValues.Envs, "env", "e", "Remove an environment variable `NAME`\n(Repeat as required)")
	unsetCmd.Flags().VarP(&unsetCmdValues.Includes, "include", "i", "Remove an include file with `PRIORITY`\n(Repeat as required, gateways only)")
	unsetCmd.Flags().VarP(&unsetCmdValues.Gateways, "gateway", "g", "Remove the gateway `NAME`\n(Repeat as required, san and floating only)")
	unsetCmd.Flags().VarP(&unsetCmdValues.Attributes, "attribute", "a", "Remove the attribute `NAME`\n(Repeat as required, san only)")
	unsetCmd.Flags().VarP(&unsetCmdValues.Types, "type", "t", "Remove the type `NAME`\n(Repeat as required, san only)")
	unsetCmd.Flags().VarP(&unsetCmdValues.Variables, "variable", "v", "Remove the variable `NAME`\n(Repeat as required, san only)")

	unsetCmd.Flags().VarP(&unsetCmdValues.Entities, "entity", "M", "Remove a managed entity `NAME`\n(Repeat as required, san only)")

	unsetCmd.Flags().BoolVarP(&unsetCmdRebuild, "rebuild", "r", false, "Rebuild and reload after unsetting values, even if unchanged")
	unsetCmd.Flags().BoolVar(&unsetCmdRebuild, "reload", false, "Alias for --rebuild")
	unsetCmd.Flags().BoolVarP(&unsetCmdForce, "force", "F", false, "Force rebuild and reload, except when config.rebuild=never")

	unsetCmd.Flags().SortFlags = false
}

//go:embed _docs/unset.md
var unsetCmdDescription string

var unsetCmd = &cobra.Command{
	Use:     "unset [flags] [TYPE] [NAME...]",
	GroupID: CommandGroupConfig,
	Short:   "Unset Instance Parameters",
	Long:    unsetCmdDescription,
	Example: strings.ReplaceAll(`
geneos unset gateway GW1 -k aesfile
geneos unset san -g Gateway1
`, "|", "`"),
	SilenceUsage:          true,
	DisableFlagsInUseLine: true,
	Annotations: map[string]string{
		CmdGlobal:                "true",
		CmdRequireHome:           "true",
		CmdWildcardNames:         "true",
		CmdNonInstanceArgsError:  "true",
		CmdAllInstancesMustMatch: "true",
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ct, names, _, err := FetchArgs(cmd)
		if err != nil {
			return
		}
		// only the options of this command count, not global ones like
		// the host
		unsetFlags := 0
		cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if f.Changed {
				unsetFlags++
			}
		})
		if len(args) == 0 && unsetFlags == 0 {
			return cmd.Usage()
		}
		if unsetFlags == 0 {
			return fmt.Errorf("nothing to unset: perhaps you forgot to use -k KEY or one of the other options?")
		}
		return instance.Do(cmd.CommandPath(), geneos.GetHost(Hostname), ct, names, func(i geneos.Instance, _ ...any) (resp *responses.General) {
			resp = responses.New[responses.General](i)
			if resp.Err = instance.CheckProtected(i, AllowProtected); resp.Err != nil {
				return
			}

			cf := i.Config()

			changed := values.Unset(i, unsetCmdValues)

			if len(unsetCmdValues.Keys) > 0 {
				for _, k := range unsetCmdValues.Keys {
					k = cf.NormalizeKey(k)
					if cf.IsSet(k) {
						config.Delete(cf, k)
						changed = true
					}
				}
			}

			if !changed && !unsetCmdRebuild && !unsetCmdForce {
				resp.Err = fmt.Errorf("nothing unset: no matching values found")
				return
			}

			if changed {
				resp.Completed = []string{"values unset successfully"}
			}
			resp = responses.MergeResponse(resp, writeWithRebuild(i, unsetCmdRebuild, unsetCmdForce))
			return
		}, instance.ProfileOnly).Report(os.Stdout)
	},
}
