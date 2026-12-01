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
	"errors"
	"log/slog"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

func init() {
	Cmd.AddCommand(moveCmd)
	AddProtectedFlag(moveCmd)
}

//go:embed _docs/move.md
var moveCmdDescription string

var moveCmd = &cobra.Command{
	Use:          "move [TYPE] SOURCE DESTINATION [KEY=VALUE...]",
	GroupID:      CommandGroupManage,
	Aliases:      []string{"mv", "rename"},
	Short:        "Move instances",
	Long:         moveCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		CmdGlobal:        "false",
		CmdRequireHome:   "true",
		CmdWildcardNames: "true",
		CmdKeepHosts:     "true",
		CmdAuditActions:  "false",
	},
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, _ []string) (err error) {
		log := log.With("command", "move")

		ct, names, params, err := FetchArgs(cmd)
		if err != nil {
			return
		}
		if len(names) > 2 {
			if !strings.HasPrefix(names[len(names)-1], "@") {
				return errors.New("when moving more than one instance the last argument must be of the form @HOST")
			}
			for _, n := range names[:len(names)-1] {
				log.Debug("moving instance", slog.String("src", n), slog.String("destination", names[len(names)-1]))
				if moveErr := instance.Copy(ct, n, names[len(names)-1], instance.Move(), instance.AllowProtected(AllowProtected)); moveErr != nil {
					err = ReportFailure(n, moveErr)
				}
			}
			return
		}
		if len(names) == 0 && len(params) >= 2 && strings.HasPrefix(params[0], "@") && strings.HasPrefix(params[1], "@") {
			names = params[0:2]
			params = params[2:]
		} else if len(names) == 1 && len(params) >= 1 && strings.HasPrefix(params[0], "@") {
			names = append(names, params[0])
			params = params[1:]
		}
		if len(names) != 2 {
			return geneos.ErrInvalidArgs
		}

		return instance.Copy(ct, names[0], names[1], instance.Move(), instance.AllowProtected(AllowProtected), instance.Params(params...))
	},
}
