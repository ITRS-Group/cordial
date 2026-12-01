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

package hostcmd

import (
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

var deleteCmdForce, deleteCmdRecurse, deleteCmdStop bool

func init() {
	hostCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().BoolVarP(&deleteCmdForce, "force", "F", false, "Delete instances without checking if disabled")
	deleteCmd.Flags().BoolVarP(&deleteCmdRecurse, "instances", "R", false, "Also delete all instances on the host before removing the host config")

	// --all was the previous name of --instances
	deleteCmd.Flags().SetNormalizeFunc(func(f *pflag.FlagSet, name string) pflag.NormalizedName {
		if name == "all" {
			name = "instances"
		}
		return pflag.NormalizedName(name)
	})
	deleteCmd.Flags().BoolVarP(&deleteCmdStop, "stop", "S", false, "Stop all instances on the host before deleting the local entry")

	deleteCmd.Flags().SortFlags = false
}

//go:embed _docs/delete.md
var deleteCmdDescription string

var deleteCmd = &cobra.Command{
	Use:          "delete [flags] NAME...",
	Aliases:      []string{"rm", "remove"},
	Short:        "Delete a remote host configuration",
	Long:         deleteCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:                "false",
		cmd.CmdRequireHome:           "false",
		cmd.CmdAllInstancesMustMatch: "true",
		cmd.CmdNonInstanceArgsError:  "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		_, args, _, err := cmd.FetchArgs(command)
		if err != nil {
			return err
		}
		if len(args) == 0 {
			return geneos.ErrInvalidArgs
		}

		// check args are hosts ('any' means all non-local ?)
		var hosts []*geneos.Host
		for _, hostname := range args {
			h := geneos.GetHost(hostname)
			if !h.Exists() {
				log.Error("not a known host", slog.String("hostname", hostname))
				return fmt.Errorf("unknown host %q", hostname)
			}
			hosts = append(hosts, h)
		}

		if deleteCmdRecurse {
			deleteCmdStop = true
		}

		// a host is only removed if all of its instances were dealt with, but
		// the other hosts are still processed
		var failed error
	HOSTS:
		for _, h := range hosts {
			// stop and/or delete instances on host
			if deleteCmdStop {
				for _, c := range instance.Instances(h, nil) {
					if err := instance.Stop(c, instance.WithStopForce(deleteCmdForce)); err != nil && !errors.Is(err, os.ErrProcessDone) {
						failed = cmd.ReportFailure(c.String(), err)
						continue HOSTS
					}
					if deleteCmdRecurse {
						if deleteCmdForce || instance.IsDisabled(c) {
							if err := c.Host().RemoveAll(c.Home()); err != nil {
								failed = cmd.ReportFailure(c.String(), err)
								continue HOSTS
							}
							fmt.Printf("%s deleted %s:%s\n", c, c.Host().String(), c.Home())
							c.Unload()
						} else {
							failed = cmd.ReportFailure(c.String(), errors.New("not deleted as it is not disabled and no --force flag given"))
							continue HOSTS
						}
					}
				}
			}

			// remove host config
			h.Delete()
			fmt.Printf("%q deleted\n", h)
		}

		if err = geneos.SaveHostConfig(); err != nil {
			return err
		}
		return failed
	},
}
