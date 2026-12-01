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

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

var stopCmdForce, stopCmdKill bool
var stopCmdPort uint16

func init() {
	Cmd.AddCommand(stopCmd)
	AddProtectedFlag(stopCmd)
	AddDryRunFlag(stopCmd)

	stopCmd.Flags().Uint16VarP(&stopCmdPort, "port", "p", 0, "Stop instance matching port (overrides TYPE and NAME)")
	stopCmd.Flags().BoolVarP(&stopCmdForce, "force", "F", false, "Stop protected instances")
	stopCmd.Flags().BoolVarP(&stopCmdKill, "kill", "K", false, "Force immediate stop by sending an immediate SIGKILL")

	stopCmd.Flags().SortFlags = false
}

//go:embed _docs/stop.md
var stopCmdDescription string

var stopCmd = &cobra.Command{
	Use:          "stop [flags] [TYPE] [NAME...]",
	GroupID:      CommandGroupProcess,
	Short:        "Stop Instances",
	Long:         stopCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		CmdGlobal:                "true",
		CmdRequireHome:           "true",
		CmdWildcardNames:         "true",
		CmdAllInstancesMustMatch: "true",
		CmdNonInstanceArgsError:  "true",
		CmdAuditCommand:          "always",
		CmdAuditActions:          "always",
	},
	RunE: func(cmd *cobra.Command, _ []string) (err error) {
		if stopCmdPort != 0 {
			instances := []geneos.Instance{}
			for h := range geneos.GetHost(Hostname).OrList(geneos.LOCAL) {
				i, err := instance.ByPort(h, stopCmdPort)
				if err != nil {
					continue
				}
				instances = append(instances, i)
			}
			if len(instances) == 0 {
				return fmt.Errorf("no instances using port %d found", stopCmdPort)
			}
			return instance.DoInstances(cmd.CommandPath(), instances,
				func(i geneos.Instance, a ...any) (resp *responses.General) {
					resp = responses.New[responses.General](i)
					resp.Err = instance.Stop(i, instance.WithStopForce(stopCmdForce || AllowProtected), instance.WithStopKill(stopCmdKill))
					resp.Audited = true
					return
				},
			).Report(os.Stdout,
				responses.ShowTimes(),
				responses.TimingFormat("%s stopped in %.2fs\n"),
			)
		}

		ct, names, _, err := FetchArgs(cmd)
		if err != nil {
			return
		}
		return instance.Do(cmd.CommandPath(), geneos.GetHost(Hostname), ct, names, func(i geneos.Instance, a ...any) (resp *responses.General) {
			resp = responses.New[responses.General](i)
			resp.Err = instance.Stop(i, instance.WithStopForce(stopCmdForce || AllowProtected), instance.WithStopKill(stopCmdKill))
			resp.Audited = true
			return
		}).Report(os.Stdout,
			responses.ShowTimes(),
			responses.TimingFormat("%s stopped in %.2fs\n"),
		)
	},
}
