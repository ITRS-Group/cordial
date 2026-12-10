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

// Package initcmd contains all the init subsystem commands
package initcmd

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/logger"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/cmd/pscmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/profile"
	"github.com/itrs-group/cordial/tools/geneos/internal/restore"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

const archiveOptionsText = "URL, file, or directory of releases for installation.\nLocal paths use local archives only"

type initCmdOptions struct {
	Archive               string
	DLUsername            string
	Extras                values.Values
	Force                 bool
	GatewayTemplate       string
	Insecure              bool
	JRE                   string
	LicenseFile           string
	Logs                  bool
	Minimal               bool
	Name                  string
	Nexus                 bool
	NoInstall             bool
	Restore               string
	SigningBundle         string
	SigningBundlePassword config.Secret
	Site                  string
	Snapshot              bool
	Start                 bool
	TLS                   bool
	Version               string
}

var initOptions = initCmdOptions{}

var log = logger.Logger

func init() {
	cmd.Cmd.AddCommand(initCmd)

	// alias placeholder for `init tls` to `tls init`
	initCmd.AddCommand(initTLSCmd)

	// common flags, need checking

	initCmd.Flags().StringVarP(&initOptions.Restore, "restore", "R", "", "Restore from backup file `PATH`")
	initCmd.Flags().BoolVarP(&initOptions.NoInstall, "no-install", "X", false, "Don't install any releases after restore")
	initCmd.Flags().StringVarP(&initOptions.Name, "name", "n", "", "Override default Gateway, licence daemon and Webserver instance names for the all profile")
	initCmd.Flags().BoolVar(&initOptions.Start, "start", false, "Start restored instances")

	// flags from old 'demo' and 'all'
	initCmd.Flags().BoolVarP(&initOptions.Minimal, "minimal", "M", false, "use a minimal Netprobe release")
	initCmd.Flags().VarP(&initOptions.Extras.Includes, "include", "i", values.IncludeValuesOptionsText)
	initCmd.Flags().StringVarP(&initOptions.LicenseFile, "licence", "L", "geneos.lic", "Licence file location")

	initCmd.PersistentFlags().BoolVarP(&initOptions.Logs, "log", "l", false, "Follow logs after starting instance(s)")
	initCmd.PersistentFlags().BoolVarP(&initOptions.Force, "force", "F", false, "Ignore existing directories and files and overwrite")
	initCmd.Flags().StringVarP(&initOptions.Site, "site", "s", "", "Set the initial installation site name")

	initCmd.PersistentFlags().BoolVarP(&initOptions.TLS, "tls", "T", false, "Create internal certificates for TLS support")
	initCmd.PersistentFlags().MarkDeprecated("tls", "TLS is enabled by default, use --insecure to disable")

	initCmd.PersistentFlags().StringVarP(&initOptions.SigningBundle, "signing-bundle", "C", "", "signing bundle in PEM or PFX/PKCS#12 format.\nUse a dash ('-') to be prompted for PEM from console.\nPFX/PKCS#12 must be files and are identified by the .pfx or .p12 file extension")

	// set a default from env, if available. can be in expandable format
	if p, ok := os.LookupEnv("ITRS_CERTS_PASSWORD"); ok {
		initOptions.SigningBundlePassword = config.ExpandToPassword(p)
	}
	initCmd.PersistentFlags().Var(&initOptions.SigningBundlePassword, "signing-bundle-password", "Password for PFX/PKCS#12 certificate file.\nYou will be prompted if required and not supplied as an argument.\nThe default is taken from the ITRS_CERTS_PASSWORD environment variable, if set.\nThe password can be in cordial expandable format.")

	initCmd.PersistentFlags().BoolVarP(&initOptions.Insecure, "insecure", "", false, "Do not create internal certificates for TLS support")

	// initCmd.MarkFlagsMutuallyExclusive("tls", "signing-bundle")

	initCmd.PersistentFlags().StringVarP(&initOptions.Archive, "archive", "A", "", archiveOptionsText)
	initCmd.PersistentFlags().BoolVarP(&initOptions.Nexus, "nexus", "N", false, "Download from nexus.itrsgroup.com. Requires ITRS internal credentials")
	initCmd.PersistentFlags().BoolVarP(&initOptions.Snapshot, "snapshots", "S", false, "Download from nexus snapshots. Implies -N")

	initCmd.PersistentFlags().StringVarP(&initOptions.Version, "version", "V", "latest", "Download matching `VERSION`, defaults to latest. Doesn't work for EL8 archives.")
	initCmd.PersistentFlags().StringVar(&initOptions.JRE, "jre", "", "Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.\nValues are yes, no or auto; default for netprobe is yes and for minimal is no")
	initCmd.PersistentFlags().Lookup("jre").NoOptDefVal = "yes"
	initCmd.PersistentFlags().StringVarP(&initOptions.DLUsername, "username", "u", "", "Username for downloads (password prompted)")

	initCmd.PersistentFlags().StringVarP(&initOptions.GatewayTemplate, "gateway-template", "w", "", "A gateway template file")
	initCmd.PersistentFlags().MarkDeprecated("gateway-template", "no longer supported")

	initCmd.PersistentFlags().VarP(&initOptions.Extras.Envs, "env", "e", values.EnvsOptionsText)
	initCmd.PersistentFlags().Var(&initOptions.Extras.Headers, "header", values.HeadersOptionsText)

	initCmd.PersistentFlags().SortFlags = false
	initCmd.Flags().SortFlags = false
}

//go:embed README.md
var longDescription string

var initCmd = &cobra.Command{
	Use:     "init [PROFILE] [flags] [DIRECTORY]",
	GroupID: cmd.CommandGroupSubsystems,
	Short:   "Initialise a Geneos installation",
	Long:    longDescription,
	Example: strings.ReplaceAll(`
geneos init
`, "|", "`"),
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:       "false",
		cmd.CmdRequireHome:  "false",
		cmd.CmdAuditCommand: "always",
		cmd.CmdAuditActions: "always",
	},

	// initialise a geneos installation
	//
	// if no directory given and not running as root and the last component of the user's
	// home directory is NOT "geneos" then create a directory "geneos", else
	//
	// TODO: Call any registered initializer funcs from components
	RunE: func(command *cobra.Command, argsInput []string) (err error) {
		if _, err = geneos.ParseJRE(initOptions.JRE); err != nil {
			return err
		}
		log := log.With("command", "init")

		if command.Flag("restore").Changed && initOptions.Restore == "" {
			return fmt.Errorf("--restore must not be empty")
		}
		if command.Flag("archive").Changed && initOptions.Archive == "" {
			return fmt.Errorf("--archive must not be empty")
		}
		ct, args, params, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}

		// none of the arguments can be a reserved type
		if ct != nil {
			log.Error(ct.String(), slog.Any("error", geneos.ErrInvalidArgs))
			return geneos.ErrInvalidArgs
		}
		if command.Flag("site").Changed {
			if err := geneos.SetInitialSite(initOptions.Site); err != nil {
				return err
			}
			profile.SetExpandOptions(geneos.LOCAL, profile.Profiles, profile.PflagSetToMap(command.Flags(), profile.IncludeFlags...), argsInput)
		}

		// find an absolute path in args, set it as root and remove it
		// from args. if more that one is found, the last one takes
		// precedence. if none found, the Initialise function will
		// determine the root directory.
		var root string
		params = slices.DeleteFunc(params, func(a string) bool {
			if strings.Contains(a, "=") {
				return false
			}
			if filepath.IsAbs(a) {
				root = a
				return true
			}
			return false
		})

		initOptions.Extras.Params = params

		if initOptions.Restore != "" && initOptions.SigningBundle == "" && !initOptions.Insecure {
			msg := "Restoring without the original signing bundle.\n\n" +
				"Backups deliberately do not include the user-wide root or signing certificate\n" +
				"and private keys. Restored instance certificates can continue to be used, but a new\n" +
				"local signing chain will not be trusted to renew them by other Geneos servers.\n\n" +
				"To retain the existing trust chain, run `geneos tls export` on the original or\n" +
				"central server, then provide the exported bundle with `--signing-bundle` (use `-`\n" +
				"to paste a PEM bundle on stdin).\n\n" +
				"Alternatively, import the bundle after restore with `geneos tls import --force`,\n" +
				"replacing the local signing chain created now, then use `geneos tls renew --force`\n" +
				"on this server to replace the restored instance certificates.\n\n" +
				"If the signing bundle is unavailable, use `geneos tls create` on the central/original\n" +
				"server to create replacement instance bundles, then import each one on this server."
			cmd.WriteWarningMarkdown(os.Stderr, msg)
			if term.IsTerminal(int(os.Stdin.Fd())) {
				response, err := config.ReadUserInputLine("Continue the restore without a signing bundle? (y/N): ")
				if err != nil || strings.ToLower(strings.TrimSpace(response)) != "y" {
					return fmt.Errorf("restore cancelled")
				}
			}
		}

		// Endpoint profile warnings must also precede Initialise, which creates
		// local signing material and may initialise profile components.
		if initOptions.Restore == "" && initOptions.SigningBundle == "" && !initOptions.Insecure {
			for _, p := range args {
				pf, profileErr := profile.ConfigForSource(config.Get[string](profile.Profiles, p, config.NoExpand()), profile.Profiles)
				if profileErr != nil || pf == nil ||
					!config.Get[bool](pf, config.Join(p, "_endpoint")) {
					continue
				}

				msg := fmt.Sprintf("Deploying endpoint profile %q to a fresh installation without a certificate bundle (`--signing-bundle`).\n\n"+
					"Remote connections will not be verifiable without suitable certificates.\n\n"+
					"Endpoints require proper certificates and cannot use `tls.verify=false`.\n\n"+
					"To enable local certificate creation:\n\n"+
					"- On your central server, use `geneos tls export` to export a signing bundle for use by this instance.\n"+
					"- Supply it here with `--signing-bundle` (or paste PEM with `--signing-bundle -`).",
					p)
				cmd.WriteWarningMarkdown(os.Stderr, msg)
				if term.IsTerminal(int(os.Stdin.Fd())) {
					response, readErr := config.ReadUserInputLine("Do you want to continue? (y/N): ")
					if readErr != nil || strings.ToLower(strings.TrimSpace(response)) != "y" {
						return fmt.Errorf("deployment cancelled")
					}
				}
			}
		}

		// the installation directory is initialised once, so that a
		// directory with an installation is only an error before any
		// profile has been deployed, and not for each of the profiles
		initialiseOptions := []geneos.GeneosOption{
			geneos.UseRoot(root),
			geneos.RootDirPrompt(config.ReadUserInputLine),
			geneos.Override(initOptions.Force),

			geneos.Insecure(initOptions.Insecure),
			geneos.SigningBundle(initOptions.SigningBundle),
			geneos.SigningBundlePassword(initOptions.SigningBundlePassword),
			geneos.SigningBundlePrompt(config.ReadPasswordInput),
		}
		type restoredInstance struct {
			component *geneos.Component
			name      string
		}
		var restored []restoredInstance
		if initOptions.Restore != "" {
			initialiseOptions = append(initialiseOptions, geneos.BeforeComponentInit(func(h *geneos.Host) error {
				if err := restore.Restore(initOptions.Restore,
					restore.Host(h),
					restore.Shared(true),
					restore.ProgressTo(os.Stdout),
					restore.AfterRestore(func(i geneos.Instance) {
						restored = append(restored, restoredInstance{component: i.Type(), name: i.Name()})
					}),
					restore.BeforeRebuild(func() error {
						return geneos.InitialiseComponents(h, false)
					}),
				); err != nil {
					return fmt.Errorf("restore from %q: %w", initOptions.Restore, err)
				}
				return nil
			}))
		}
		if err = geneos.Initialise(command.CommandPath(), geneos.LOCAL, initialiseOptions...); err != nil {
			return err
		}
		if initOptions.Restore != "" && !initOptions.NoInstall {
			if err := initOptions.installRestoredReleases(geneos.LOCAL); err != nil {
				return err
			}
		}
		if profile.Initialise(cordial.ExecutableName()) {
			log.Debug("profiles configuration written")
		}

		if len(args) > 0 {
			// Initialise replaces the local host, so refresh anything that
			// holds on to the old one before using it
			profile.SetExpandOptions(geneos.LOCAL, profile.Profiles, profile.PflagSetToMap(command.Flags(), profile.IncludeFlags...), argsInput)

			// treat args as profile names, and carry on after a failure
			for _, p := range args {
				if deployErr := profile.DeployProfile(geneos.LOCAL, p,
					profile.WithValues(initOptions.Extras),
					profile.WithFlags(command.Flags()),
					profile.WithInsecure(initOptions.Insecure),
					profile.WithArchive(initOptions.Archive),
					profile.WithNexus(initOptions.Nexus),
					profile.WithSnapshot(initOptions.Snapshot),
					profile.WithVersion(initOptions.Version),
					profile.WithJRE(initOptions.JRE),
					profile.WithUsername(initOptions.DLUsername),
					profile.WithStartAfterAdd(true),
				); deployErr != nil {
					if len(args) == 1 {
						return deployErr
					}
					err = cmd.ReportFailure(p, deployErr)
				}
			}
		}

		// wait a moment to allow processes to start and then run ps
		time.Sleep(time.Second * 2)
		if psErr := pscmd.CommandPS(command, nil, nil, nil); psErr != nil {
			err = psErr
		}
		if err != nil {
			return err
		}

		restoredInstances := make([]geneos.Instance, 0, len(restored))
		for _, restored := range restored {
			i, loadErr := instance.GetWithHost(geneos.LOCAL, restored.component, restored.name)
			if loadErr != nil {
				return fmt.Errorf("load restored instance %s %s: %w", restored.component, restored.name, loadErr)
			}
			restoredInstances = append(restoredInstances, i)
		}
		if initOptions.Start || initOptions.Logs {
			for _, i := range restoredInstances {
				if err := instance.Start(i); err != nil && !errors.Is(err, geneos.ErrRunning) && !errors.Is(err, os.ErrProcessDone) {
					return fmt.Errorf("start restored instance %s: %w", i, err)
				}
			}
		}
		if initOptions.Logs {
			instances := restoredInstances
			for _, p := range args {
				instances = append(instances, instance.Instances(geneos.LOCAL, nil,
					instance.MatchParameters(config.Join("config", "profile")+"="+p))...)
			}
			if len(instances) > 0 {
				instance.FollowInstanceLogs(instances, instance.WithStderr(true)) // never returns
			}
		}

		return err
	},
}

func (opts initCmdOptions) installRestoredReleases(h *geneos.Host) error {
	options := []geneos.GeneosOption{
		geneos.Version(opts.Version),
		geneos.JRE(opts.JRE),
		geneos.Source(opts.Archive),
		geneos.Override(opts.Force),
		geneos.UseNexus(opts.Nexus || opts.Snapshot),
		geneos.UseNexusSnapshots(opts.Snapshot),
		geneos.Headers(opts.Extras.Headers...),
	}
	needCredentials := opts.Archive == "" || geneos.IsURL(opts.Archive)

	var all *geneos.Component
	for ct := range all.OrList() {
		if len(instance.AllInstanceNames(h, ct)) == 0 {
			continue
		}
		if version, _ := geneos.CurrentVersion(h, ct, "active_prod"); version != "unknown" && (opts.Version == "latest" || version == opts.Version) {
			continue
		}
		if needCredentials {
			cf := config.Global()
			username := opts.DLUsername
			if username == "" {
				username = config.Get[string](cf, cf.Join("download", "username"))
			}
			if username != "" {
				password := config.Get[config.Secret](cf, cf.Join("download", "password"))
				if len(password) == 0 {
					var err error
					password, err = config.ReadPasswordInput(false, 0)
					if err != nil {
						return fmt.Errorf("download password for %s: %w", username, err)
					}
					defer clear(password)
				}
				options = append(options, geneos.Username(username), geneos.Password(password))
			}
			needCredentials = false
		}
		if err := geneos.Install(h, ct, options...); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("install %s after restore: %w", ct, err)
		}
	}
	return nil
}

// alias for old `geneos init tls` command
var initTLSCmd = &cobra.Command{
	Use:          "tls",
	Short:        "Initialise the TLS environment (alias)",
	Long:         "Alias for `geneos tls init`",
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:      "false",
		cmd.CmdRequireHome: "true",
		cmd.CmdReplacedBy:  "tls init",
	},
	Hidden:                true,
	DisableFlagParsing:    true,
	DisableFlagsInUseLine: true,
	Run:                   cmd.RunPlaceholder,
}
