/*
Copyright © 2026 ITRS Group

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
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/ims-gateway/internal/migrate"
)

var migrateCmdOutput string
var migrateCmdForce bool

func init() {
	Cmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(migrateProxyCmd, migrateClientCmd)

	migrateCmd.PersistentFlags().StringVarP(&migrateCmdOutput, "output", "o", "-", "write the new configuration to `FILE`, '-' for standard output")
	migrateCmd.PersistentFlags().BoolVarP(&migrateCmdForce, "force", "F", false, "overwrite the output file if it exists")
}

//go:embed _docs/migrate.md
var migrateDescription string

var migrateCmd = &cobra.Command{
	Use:          "migrate",
	Short:        "Translate servicenow2 configuration files",
	Long:         migrateDescription,
	SilenceUsage: true,
	RunE: func(command *cobra.Command, args []string) error {
		return command.Help()
	},
}

var migrateProxyCmd = &cobra.Command{
	Use:   "proxy [FILE]",
	Short: "Translate a servicenow2 proxy configuration to ims-gateway",
	Long: `Translate a ` + "`servicenow2 proxy`" + ` configuration file to an ` + "`ims-gateway`" + ` one.

With no FILE the default ` + "`servicenow2.proxy.yaml`" + ` is read.`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,
	RunE: func(command *cobra.Command, args []string) error {
		return runMigrate(command, args, "servicenow2.proxy", migrate.Proxy)
	},
}

var migrateClientCmd = &cobra.Command{
	Use:   "client [FILE]",
	Short: "Translate a servicenow2 client configuration to geneos incident",
	Long: `Translate a ` + "`servicenow2 client`" + ` configuration file to an ` + "`ims.yaml`" + ` for the ` + "`geneos incident`" + ` commands.

With no FILE the default ` + "`servicenow2.client.yaml`" + ` is read.`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,
	RunE: func(command *cobra.Command, args []string) error {
		return runMigrate(command, args, "servicenow2.client", migrate.Client)
	},
}

func runMigrate(command *cobra.Command, args []string, defaultName string, translate func([]byte, string) ([]byte, *migrate.Notes, error)) error {
	source := ""
	if len(args) > 0 {
		source = args[0]
	} else {
		source = config.Path(defaultName, config.AppName("geneos"), config.Format("yaml"))
	}
	if source == "" {
		return fmt.Errorf("no file given and no %s.yaml found", defaultName)
	}

	in, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	out, notes, err := translate(in, source)
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}

	if err = writeOutput(command.OutOrStdout(), migrateCmdOutput, migrateCmdForce, out); err != nil {
		return err
	}

	// the notes go to stderr so that stdout can be redirected to a file
	w := command.ErrOrStderr()
	for _, c := range notes.Changes {
		fmt.Fprintln(w, "changed:", c)
	}
	for _, c := range notes.Checks {
		fmt.Fprintln(w, "check:  ", c)
	}
	return nil
}

func writeOutput(stdout io.Writer, file string, force bool, out []byte) error {
	if file == "" || file == "-" {
		_, err := stdout.Write(out)
		return err
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !force {
		flags |= os.O_EXCL
	}
	f, err := os.OpenFile(file, flags, 0600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s exists, use --force to overwrite it", file)
		}
		return err
	}
	if _, err = f.Write(out); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
