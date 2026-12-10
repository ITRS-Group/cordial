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

package pkgcmd

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

var updateCmdBase, updateCmdVersion, updateCmdJRE string
var updateCmdForce, updateCmdRestart, updateCmdInstall bool

func init() {
	packageCmd.AddCommand(updateCmd)
	cmd.AddProtectedFlag(updateCmd)

	updateCmd.Flags().StringVarP(&updateCmdVersion, "version", "V", "", "Update to this version, defaults to latest")

	updateCmd.Flags().StringVar(&updateCmdJRE, "jre", "", "Select release packages with (yes) or without (no) a bundled Java runtime for netprobe and minimal types.\nDefault is yes for netprobe and no for minimal, if both are installed")
	updateCmd.Flags().Lookup("jre").NoOptDefVal = "yes"
	updateCmd.Flags().BoolVarP(&updateCmdInstall, "install", "I", false, "Install package updates if necessary")
	updateCmd.Flags().MarkDeprecated("install", "please use the `package install` command instead")

	updateCmd.Flags().StringVarP(&updateCmdBase, "base", "b", "active_prod", "Base name for the symlink, defaults to active_prod")
	updateCmd.Flags().BoolVarP(&updateCmdRestart, "restart", "R", true, "Restart all instances that may have an update applied")

	updateCmd.Flags().BoolVarP(&updateCmdForce, "force", "F", false, "Will also update and restart protected instances")

	updateCmd.Flags().SortFlags = false
}

//go:embed _docs/update.md
var updateCmdDescription string

var updateCmd = &cobra.Command{
	Use:     "update [flags] [TYPE] [VERSION]",
	Short:   "Update the active version of installed Geneos package",
	Long:    updateCmdDescription,
	Aliases: []string{"upgrade"},
	Example: strings.ReplaceAll(`
geneos package update gateway -b active_prod
geneos package update gateway -b active_dev -V 5.11
geneos package update
geneos package update netprobe --version 5.13.2
geneos package update md-gateway-EXCH
`, "|", "`"),
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:          "false",
		cmd.CmdRequireHome:     "true",
		cmd.CmdPackageVariants: "true",
	},
	Args: cobra.RangeArgs(0, 2),
	RunE: func(command *cobra.Command, _ []string) (err error) {
		if _, err = geneos.ParseJRE(updateCmdJRE); err != nil {
			return err
		}
		log := log.With("command", "package update")
		ct, args, params, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}

		for _, p := range params {
			if strings.HasPrefix(p, "@") {
				return fmt.Errorf("@HOST not valid here, please use the `--host`/`-H` option")
			}
		}

		h := geneos.GetHost(cmd.Hostname)

		// try to install the wanted version, latest (the default) means check
		if updateCmdInstall {
			types := make(map[string]bool)
			for _, c := range instance.Instances(h, ct) {
				if pt := config.Get[string](c.Config(), "pkgtype"); pt != "" {
					types[pt] = true
				} else {
					types[c.Type().String()] = true
				}
			}
			for h := range h.OrList() {
				for t := range types {
					ct := geneos.ParseComponent(t)
					if err = geneos.Install(h, ct, geneos.Version(updateCmdVersion), geneos.JRE(updateCmdJRE)); err != nil {
						if errors.Is(err, fs.ErrNotExist) {
							continue
						}
						return err
					}
				}
			}
		}

		version := updateCmdVersion
		if len(instance.Instances(h, ct, instance.MatchParameters("protected=true", "version="+updateCmdBase))) > 0 && !updateCmdForce && !cmd.AllowProtected {
			return errors.New("there are one or more protected instances using the current version, use `--force` to override")
		}
		if updateCmdVersion == "" && len(args) > 0 {
			version = args[0]
		}

		instances := []geneos.Instance{}
		if updateCmdRestart {
			for ct := range ct.OrList() {
				for _, i := range instance.Instances(h, ct) {
					if config.Get[string](i.Config(), "version") != updateCmdBase {
						i.Log().Debug("base different")
						continue
					}
					instances = append(instances, i)
				}
			}
			log.Debug("instances to restart", slog.Any("instances", instances))
		}

		return geneos.Update(h, ct,
			geneos.Version(version),
			geneos.Variant(cmd.FetchVariant(command)),
			geneos.JRE(updateCmdJRE),
			geneos.Basename(updateCmdBase),
			geneos.Override(true),
			geneos.Restart(instances...),
			geneos.StartFunc(instance.Start),
			geneos.StopFunc(func(i geneos.Instance, _ ...any) error {
				return instance.Stop(i, instance.WithStopForce(updateCmdForce || cmd.AllowProtected))
			}))
	},
}
