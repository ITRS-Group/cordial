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
	"log/slog"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

var userKeyfileMutex sync.Mutex
var setCmdKeyfile config.KeyFile
var setCmdValues = values.Values{}
var setCmdRebuild, setCmdForce bool

//go:embed _docs/set.md
var setCmdDescription string

func init() {
	Cmd.AddCommand(setCmd)
	AddProtectedFlag(setCmd)
	AddDryRunFlag(setCmd)

	setCmd.Flags().VarP(&setCmdKeyfile, "keyfile", "k", "keyfile to use for encoding secrets\ndefault is instance configured keyfile,\nor user keyfile if not used by the instance type")

	setCmd.Flags().VarP(&setCmdValues.SecureParams, "secure", "s", "encode a secret for NAME, prompt if VALUE not supplied, using a keyfile")

	setCmd.Flags().VarP(&setCmdValues.Envs, "env", "e", values.EnvsOptionsText)
	setCmd.Flags().VarP(&setCmdValues.SecureEnvs, "secureenv", "E", "encode a secret for env var NAME, prompt if VALUE not supplied, using a keyfile")
	setCmd.Flags().VarP(&setCmdValues.Includes, "include", "i", values.IncludeValuesOptionsText)
	setCmd.Flags().VarP(&setCmdValues.Gateways, "gateway", "g", values.GatewaysOptionstext)
	setCmd.Flags().VarP(&setCmdValues.Attributes, "attribute", "a", values.AttributesOptionsText)
	setCmd.Flags().VarP(&setCmdValues.Types, "type", "t", values.TypesOptionsText)
	setCmd.Flags().VarP(&setCmdValues.Variables, "variable", "v", values.VarsOptionsText)

	setCmd.Flags().BoolVarP(&setCmdRebuild, "rebuild", "r", false, "Rebuild and reload after setting values, even if unchanged")
	setCmd.Flags().BoolVar(&setCmdRebuild, "reload", false, "Alias for --rebuild")
	setCmd.Flags().BoolVarP(&setCmdForce, "force", "F", false, "Force rebuild and reload, except when config.rebuild=never")

	setCmd.Flags().SortFlags = false
}

var setCmd = &cobra.Command{
	Use:     "set [flags] [TYPE] [NAME...] [KEY=VALUE...]",
	GroupID: CommandGroupConfig,
	Short:   "Set Instance Parameters",
	Long:    setCmdDescription,
	Example: `
geneos set gateway MyGateway licdsecure=false
geneos set infraprobe -e JAVA_HOME=/usr/lib/java8/jre -e TNS_ADMIN=/etc/ora/network/admin
geneos set -s secret netprobe local1
geneos set netprobe cloudapps1 -e SOME_CLIENT_ID=abcde -E SOME_CLIENT_SECRET
`,
	SilenceUsage: true,
	Annotations: map[string]string{
		CmdGlobal:        "true",
		CmdRequireHome:   "true",
		CmdWildcardNames: "true",
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		if len(args) == 0 && cmd.Flags().NFlag() == 0 {
			cmd.Usage()
			return
		}
		ct, names, params, err := FetchArgs(cmd)
		if err != nil {
			return
		}

		// check if secure args are set, prompt once for each without a supplied value

		if err = promptForSecrets("Parameter", setCmdValues.SecureParams); err != nil {
			return
		}
		for i := range setCmdValues.SecureParams {
			defer clear(setCmdValues.SecureParams[i].Secret)
		}

		if err = promptForSecrets("Environment Variable", setCmdValues.SecureEnvs); err != nil {
			return
		}
		for i := range setCmdValues.SecureEnvs {
			defer clear(setCmdValues.SecureEnvs[i].Secret)
		}

		for i, s := range setCmdValues.Variables {
			if s.Type == "secret" {
				// prompt for value, save at string, leave encoding
				// until later as multiple instances may have different
				// keyfiles
				if s.Value == "" {
					secret, err := config.ReadPasswordInput(true, 3,
						fmt.Sprintf("Enter Secret for variable %q", s.Name),
						fmt.Sprintf("Re-enter Secret for variable %q", s.Name),
					)
					if err != nil {
						return err
					}
					setCmdValues.Variables[i].Value = string(secret)
				}
			}
		}

		// anything that is not an instance name must be a setting, so
		// that a mistyped name is not applied to every instance
		for _, p := range params {
			if !config.ValidSetting(p) {
				return fmt.Errorf("%q is neither an instance name nor a KEY=VALUE setting", p)
			}
		}
		setCmdValues.Params = params
		return instance.Do(cmd.CommandPath(), geneos.GetHost(Hostname), ct, names, setValues, setCmdValues, instance.ProfileOnly).Report(os.Stdout)
	},
}

func setValues(i geneos.Instance, args ...any) (resp *responses.General) {
	resp = responses.New[responses.General](i)
	if resp.Err = instance.CheckProtected(i, AllowProtected); resp.Err != nil {
		return
	}

	cf := i.Config()
	keyfile := setCmdKeyfile

	if len(args) != 1 {
		resp.Err = fmt.Errorf("invalid arguments to setValues: %v", args)
		return
	}
	v, ok := args[0].(values.Values)
	if !ok {
		resp.Err = fmt.Errorf("invalid argument type to setValues: %T", args[0])
		return
	}

	// only look for keyfile if secure params or envs are set, or if any
	// variable is of type secret
	var needKeyfile = len(v.SecureParams) > 0 || len(v.SecureEnvs) > 0
	for _, v := range v.Variables {
		if v.Type == "secret" {
			needKeyfile = true
			break
		}
	}

	if needKeyfile {
		if keyfile == "" {
			var created bool
			var err error
			keyfile, created, err = getKeyfile(i)
			if err != nil {
				resp.Err = fmt.Errorf("keyfile is required to set secure parameters or environment variables: %w", err)
				return
			}
			if created {
				// only the user keyfile is reported as created, and that is always local
				crc, err := keyfile.ReadCRC(host.Localhost)
				if err != nil {
					i.Log().Warn("created keyfile but failed to read CRC", slog.Any("error", err), slog.Any("keyfile", keyfile))
				}
				fmt.Printf("%s user keyfile created %X\n", keyfile, crc)
			}
		}
	}

	if cf, resp.Err = values.Set(i, v, keyfile); resp.Err != nil {
		return
	}

	// only overwrite instance config on success
	i.SetConfig(cf)

	resp = responses.MergeResponse(resp, writeWithRebuild(i, setCmdRebuild, setCmdForce))
	if resp.Err == nil {
		i.AuditEvent("action/set", nil, auditSetValues(v)...)
	}
	return
}

func promptForSecrets(prompt string, v values.SecureValues) (err error) {
	for _, s := range v {
		if len(s.Secret) == 0 {
			// prompt
			s.Secret, err = config.ReadPasswordInput(true, 3,
				fmt.Sprintf("Enter Secret for %s %q", prompt, s.Name),
				fmt.Sprintf("Re-enter Secret for %s %q", prompt, s.Name),
			)
			if err != nil {
				return
			}
		}
		// v[i] = s
	}
	return
}

// getKeyValue returns the keyfile for instance i, or if not configured
// then checks if the instance type uses keyfiles and creates one if so.
// If the instance does not use keyfiles then it tries to read or create
// a user keyfile. If no keyfile can be found or created then an error
// is returned.
func getKeyfile(i geneos.Instance) (keyFile config.KeyFile, created bool, err error) {
	cf := i.Config()
	ct := i.Type()

	var found bool
	if keyFile, found = config.Lookup[config.KeyFile](cf, "keyfile"); found {
		return
	}

	if slices.Contains(geneos.UsesKeyFiles(), ct) {
		if keyFile, _, err = instance.CreateAESKeyFile(i); err != nil {
			return
		}
		return
	}

	// try user keyfile or create for components that don't use key files.
	// Instances are processed concurrently and must all use the same
	// user keyfile, so do not let them race to create it
	userKeyfileMutex.Lock()
	defer userKeyfileMutex.Unlock()
	_, created, err = geneos.DefaultUserKeyfile.ReadOrCreate(host.Localhost)
	if err != nil {
		return keyFile, created, err
	}

	keyFile = geneos.DefaultUserKeyfile

	return
}

// auditSetValues returns audit attributes describing the names, but
// never the values, being set, as these may be secrets.
func auditSetValues(v values.Values) (attrs []any) {
	// names returns the part of each item before any "="
	names := func(items []string) (n []string) {
		for _, item := range items {
			name, _, _ := strings.Cut(item, "=")
			n = append(n, name)
		}
		return
	}
	secureNames := func(items values.SecureValues) (n []string) {
		for _, item := range items {
			n = append(n, item.Name)
		}
		return
	}
	add := func(key string, n []string) {
		if len(n) > 0 {
			attrs = append(attrs, slog.Any(key, n))
		}
	}

	add("params", names(v.Params))
	add("secure", secureNames(v.SecureParams))
	add("envs", names(v.Envs))
	add("secureenvs", secureNames(v.SecureEnvs))
	add("attributes", names(v.Attributes))
	add("gateways", v.Gateways)
	add("types", v.Types)
	add("includes", slices.Sorted(maps.Keys(v.Includes)))
	var vars []string
	for _, variable := range v.Variables {
		vars = append(vars, strings.TrimPrefix(variable.Type+":"+variable.Name, ":"))
	}
	add("variables", vars)
	return
}
