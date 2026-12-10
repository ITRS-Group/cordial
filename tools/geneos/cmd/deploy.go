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
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/profile"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

var deployCmdTemplate, deployCmdBase, deployCmdKeyfileCRC string
var deployCmdGeneosHome, deployCmdUsername, deployCmdExtraOpts string
var deployCmdSite string
var deployCmdJRE string
var deployCmdStart, deployCmdLogs, deployCmdLocal, deployCmdNexus, deployCmdSnapshot, deployCmdNoSave bool
var deployCmdTLS, deployCmdInsecure bool
var deployCmdSigningBundle, deployCmdInstanceBundle string
var deployCmdPort uint16
var deployCmdArchive, deployCmdVersion, deployCmdOverride string
var deployCmdPassword, deployCmdBundlePassword config.Secret
var deployCmdImportFiles values.Filename
var deployCmdKeyfile string
var deployCmdExtras = values.Values{}

// TODO: Revisit unused declaration flags; restore it only when needed.
// var flags *pflag.FlagSet

func init() {
	Cmd.AddCommand(deployCmd)

	deployCmd.Flags().StringVarP(&deployCmdGeneosHome, "geneos", "D", "", "Installation directory. Prompted if not given and not found\nin existing user configuration or environment ${`GENEOS_HOME`}")
	deployCmd.Flags().StringVarP(&deployCmdSite, "site", "s", "", "Set the initial installation site name")
	deployCmd.Flags().BoolVarP(&deployCmdStart, "start", "S", false, "Start new instance after creation")
	deployCmd.Flags().BoolVarP(&deployCmdLogs, "log", "l", false, "Start created instance and follow logs.\n(Implies --start to start the instance)")

	deployCmd.Flags().StringVarP(&deployCmdExtraOpts, "extras", "x", "", "Extra args passed to initial start, split on spaces and quoting ignored\nUse this option for bootstrapping instances, such as with Centralised Config")

	deployCmd.Flags().Uint16VarP(&deployCmdPort, "port", "p", 0, "Override the default `port` selection")

	deployCmd.Flags().BoolVarP(&deployCmdNoSave, "nosave", "n", false, "Do not save a local copy of any downloads")

	deployCmd.Flags().BoolVarP(&deployCmdTLS, "tls", "T", false, "Initialise TLS subsystem if required.\nUse options below to import existing certificate bundles")
	deployCmd.Flags().MarkDeprecated("tls", "TLS is now enabled by default, use --insecure to disable")

	deployCmd.Flags().StringVarP(&deployCmdSigningBundle, "signing-bundle", "C", "", "signing certificate bundle file, in PEM or PFX/PKCS#12 format.\nUse a dash ('-') to be prompted for PEM from console.\nPFX/PKCS#12 must be files and are identified by the .pfx or .p12 file extension")

	deployCmd.Flags().StringVarP(&deployCmdInstanceBundle, "certs-bundle", "c", "", "Instance certificate bundle `file` in PEM or PFX/PKCS#12 format.\nUse a dash ('-') to be prompted for PEM from console.\nPFX/PKCS#12 must be files and are identified by the .pfx or .p12 file extension")

	// set a default from env, if available. can be in expandable format
	if p, ok := os.LookupEnv("ITRS_CERTS_PASSWORD"); ok {
		deployCmdBundlePassword = config.ExpandToPassword(p)
	}
	deployCmd.Flags().Var(&deployCmdBundlePassword, "certs-password", "Password for PFX/PKCS#12 signing or certificate bundle file.\nYou will be prompted if required and have not supplied one as an argument.\nThe default is taken from the ITRS_CERTS_PASSWORD environment variable, if set.\nThe password can be in cordial expandable format.")

	deployCmd.Flags().BoolVarP(&deployCmdInsecure, "insecure", "", false, "Do not initialise TLS subsystem.\nIgnored if --certs-bundle is given.")

	deployCmd.Flags().StringVar(&deployCmdKeyfile, "keyfile", "", "Keyfile `PATH` to use. Default is to create one\nfor TYPEs that support them")
	deployCmd.Flags().StringVar(&deployCmdKeyfileCRC, "keycrc", "", "`CRC` of key file in the component's shared \"keyfiles\" \ndirectory to use (extension optional)")

	deployCmd.Flags().StringVarP(&deployCmdUsername, "username", "u", "", "Username for downloads\nCredentials used if not given.")
	deployCmd.Flags().VarP(&deployCmdPassword, "password", "P", "Password for downloads\nPrompted if required and not given")

	deployCmd.Flags().StringVarP(&deployCmdBase, "base", "b", "active_prod", "Select the base version name for the instance.\nDefaults to 'active_prod' which is the default\nsymlink to the installed release.")
	deployCmd.Flags().StringVarP(&deployCmdVersion, "version", "V", "latest", "Use this `VERSION` of package\nDoesn't work for EL8/9/10 archives.")
	deployCmd.Flags().BoolVarP(&deployCmdLocal, "local", "L", false, "Install from local archives only")
	deployCmd.Flags().StringVarP(&deployCmdArchive, "archive", "A", "", "URL or file path to release archive\nor a directory to search for local release archives.\nLocal paths imply --local")
	deployCmd.Flags().StringVarP(&deployCmdOverride, "override", "O", "", "Override the `[TYPE:]VERSION` for archive\nfiles with non-standard names")

	deployCmd.Flags().StringVar(&deployCmdJRE, "jre", "", "Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.\nValues are yes, no or auto; default for netprobe is yes and for minimal is no")
	deployCmd.Flags().Lookup("jre").NoOptDefVal = "yes"
	deployCmd.Flags().BoolVar(&deployCmdNexus, "nexus", false, "Download from nexus.itrsgroup.com\nRequires ITRS internal credentials")
	deployCmd.Flags().BoolVar(&deployCmdSnapshot, "snapshots", false, "Download from nexus snapshots\nImplies --nexus")

	deployCmd.Flags().StringVar(&deployCmdTemplate, "template", "", "Template file to use (if supported for TYPE). `PATH|URL|-`")

	deployCmd.Flags().VarP(&deployCmdImportFiles, "import", "I", "import file(s) to instance. DEST defaults to the base\nname of the import source or if given it must be\nrelative to and below the instance directory\n(Repeat as required)")

	// deployCmd.Flags().StringVar(&deployCmdProfiles, "profiles", "", "Profile configuration file")

	deployCmd.Flags().VarP(&deployCmdExtras.Envs, "env", "e", values.EnvsOptionsText)
	deployCmd.Flags().VarP(&deployCmdExtras.Includes, "include", "i", values.IncludeValuesOptionsText)
	deployCmd.Flags().VarP(&deployCmdExtras.Gateways, "gateway", "g", values.GatewaysOptionstext)
	deployCmd.Flags().VarP(&deployCmdExtras.Attributes, "attribute", "a", values.AttributesOptionsText)
	deployCmd.Flags().VarP(&deployCmdExtras.Types, "type", "t", values.TypesOptionsText)
	deployCmd.Flags().VarP(&deployCmdExtras.Variables, "variable", "v", values.VarsOptionsText)

	deployCmd.Flags().Var(&deployCmdExtras.Headers, "header", values.HeadersOptionsText)

	deployCmd.Flags().SortFlags = false
}

//go:embed _docs/deploy.md
var deployCmdDescription string

var deployCmd = &cobra.Command{
	Use:     "deploy [flags] TYPE [NAME] [KEY=VALUE...]",
	GroupID: CommandGroupConfig,
	Short:   "Deploy a new Geneos instance",
	Long:    deployCmdDescription,
	Example: `
`,
	SilenceUsage: true,
	Annotations: map[string]string{
		CmdGlobal:       "false",
		CmdRequireHome:  "false",
		CmdAuditCommand: "always",
		CmdAuditActions: "always",
	},
	PreRun: func(command *cobra.Command, args []string) {
		deployCmdStart = deployCmdStart || deployCmdLogs
		if deployCmdArchive != "" && !geneos.IsURL(deployCmdArchive) {
			deployCmdLocal = true
		}
	},
	RunE: func(command *cobra.Command, args []string) (err error) {
		if _, err = geneos.ParseJRE(deployCmdJRE); err != nil {
			return err
		}
		var name string

		if command.Flags().Changed("archive") && deployCmdArchive == "" {
			return fmt.Errorf("--archive must not be empty")
		}

		// GUARDRAIL 1: Check for conflicting GENEOS_HOME if -D is provided
		if command.Flag("geneos").Changed && deployCmdGeneosHome != "" {
			existingRoot := geneos.LocalRoot()
			if existingRoot != "" && existingRoot != deployCmdGeneosHome {
				msg := fmt.Sprintf("An existing GENEOS_HOME installation was found at %q, but this deployment targets %q.\n\nTo use a different installation, unset GENEOS_HOME or move/remove the existing installation.",
					existingRoot, deployCmdGeneosHome)
				WriteWarningMarkdown(os.Stderr, msg)
				if isTerminal := term.IsTerminal(int(os.Stdin.Fd())); isTerminal {
					response, err := config.ReadUserInputLine("Do you want to continue? (y/N): ")
					if err != nil || strings.ToLower(strings.TrimSpace(response)) != "y" {
						return fmt.Errorf("deployment cancelled")
					}
				}
			}
		}

		ct, names, params, err := FetchArgs(command)
		if err != nil {
			return err
		}

		if ct == nil {
			return fmt.Errorf("%w: component type must be given for a deployment", geneos.ErrInvalidArgs)
		}

		if len(names) > 0 {
			name = names[0]
		}

		if err = checkNameHost(name, defaultHost()); err != nil {
			return err
		}
		h, pkgct, local := instance.ParseName(name, defaultHost())

		if h == geneos.ALL {
			h = geneos.LOCAL
		}
		if command.Flag("site").Changed {
			if !h.IsLocalhost() {
				return fmt.Errorf("--site sets the local installation site and cannot be used for a remote deployment")
			}
			if err := geneos.SetInitialSite(deployCmdSite); err != nil {
				return err
			}
		}

		// expand profile settings for the target host, after any site change
		profile.SetExpandOptions(h, profile.Profiles, profile.PflagSetToMap(command.Flags(), profile.IncludeFlags...), args)

		// check profile requirements
		if ct.IsA("profile") {
			if pkgct != nil {
				return fmt.Errorf("profile deployments cannot have a package type specified")
			}
			if name == "" {
				return fmt.Errorf("profile deployments must have a name specified")
			}
		} else {
			// if no name is given, use the hostname
			if local == "" {
				local = h.Hostname()
			}

			if pkgct == nil {
				if ct.ParentType != nil && len(ct.PackageTypes) > 0 {
					pkgct = ct.ParentType
				} else {
					pkgct = ct
				}
			}

			name = fmt.Sprintf("%s:%s@%s", pkgct, local, h)
		}

		// Track if this is a fresh install (we're about to call Initialise)
		freshInstall := h.IsLocalhost() && geneos.LocalRoot() == ""

		// This guard must run before Initialise, which creates local signing
		// material and can prompt for the installation root.
		if freshInstall && !deployCmdInsecure &&
			deployCmdInstanceBundle == "" && deployCmdSigningBundle == "" {
			shouldWarn := !ct.IsA("profile")
			if ct.IsA("profile") {
				pf, profileErr := profile.ConfigForSource(config.Get[string](profile.Profiles, name, config.NoExpand()), profile.Profiles)
				shouldWarn = profileErr == nil && pf != nil &&
					config.Get[bool](pf, config.Join(name, "_endpoint"))
			}
			if shouldWarn {
				subject := ct.Name
				if ct.IsA("profile") {
					subject = fmt.Sprintf("endpoint profile %q", name)
				}
				msg := fmt.Sprintf("Deploying %s to a fresh installation without a certificate bundle (`--certs-bundle` or `--signing-bundle`).\n\n"+
					"Remote connections will not be verifiable without suitable certificates.\n\n", subject)
				if ct.IsA("profile") {
					msg += "Endpoints require proper certificates and cannot use `tls.verify=false`.\n\n" +
						"To enable local certificate creation:\n\n" +
						"- On your central server, use `geneos tls export` to export a signing bundle for use by this instance.\n" +
						"- Alternatively, use `geneos tls create` on the central server to create an instance bundle, then supply it here with `--certs-bundle`."
				} else {
					msg += "If this is a client component (such as a Netprobe or router), you can set `tls.verify=false` in its configuration.\n\n" +
						"For endpoints (such as a Gateway), enable local certificate creation:\n\n" +
						"- On your central server, use `geneos tls export` to export a signing bundle for local use.\n" +
						"- Alternatively, use `geneos tls create` on the central server to create an instance bundle, then supply it here with `--certs-bundle`."
				}
				WriteWarningMarkdown(os.Stderr, msg)
				if term.IsTerminal(int(os.Stdin.Fd())) {
					response, readErr := config.ReadUserInputLine("Do you want to continue? (y/N): ")
					if readErr != nil || strings.ToLower(strings.TrimSpace(response)) != "y" {
						return fmt.Errorf("deployment cancelled")
					}
				}
			}
		}

		// if no local root ...
		if freshInstall {
			err = geneos.Initialise(command.CommandPath(), h,
				// top-level options
				geneos.UseRoot(deployCmdGeneosHome),
				geneos.RootDirPrompt(config.ReadUserInputLine),
				geneos.Override(true), // deploy can be repeated on existing installs
				geneos.ForComponent(pkgct),
				geneos.ForComponent(ct),

				// TLS options
				geneos.Insecure(deployCmdInsecure),
				geneos.SigningBundle(deployCmdSigningBundle),
				geneos.SigningBundlePassword(deployCmdBundlePassword),
				geneos.SigningBundlePrompt(config.ReadPasswordInput),
			)
			if err != nil {
				return err
			}
			if profile.Initialise(cordial.ExecutableName()) {
				log.Debug("profiles configuration written")
			}

			// Initialise replaces the local host, so do not carry on
			// with the old one which does not have the new root directory
			h = geneos.LOCAL
			profile.SetExpandOptions(h, profile.Profiles, profile.PflagSetToMap(command.Flags(), profile.IncludeFlags...), args)
		}

		if ct.IsA("profile") {
			deployCmdExtras.Params = params

			return profile.DeployProfile(h, name,
				profile.WithArchive(deployCmdArchive),
				profile.WithBase(deployCmdBase),
				profile.WithCertBundle(deployCmdInstanceBundle),
				profile.WithCertBundlePassword(deployCmdBundlePassword),
				profile.WithValues(deployCmdExtras),
				profile.WithFlags(command.Flags()),
				profile.WithStartAfterAdd(deployCmdStart || deployCmdLogs),
				profile.WithFollowLogs(deployCmdLogs),
				profile.WithImportFiles(deployCmdImportFiles),
				profile.WithInsecure(deployCmdInsecure),
				profile.WithLocal(deployCmdLocal),
				profile.WithNexus(deployCmdNexus),
				profile.WithNoSave(deployCmdNoSave),
				profile.WithPassword(deployCmdPassword),
				profile.WithPort(deployCmdPort),
				profile.WithSnapshot(deployCmdSnapshot),
				profile.WithUsername(deployCmdUsername),
				profile.WithVersion(deployCmdVersion),
				profile.WithJRE(deployCmdJRE),
			)
		}

		// deploying an instance that exists is an error, unlike a
		// profile, which is applied again to update its members. This is
		// checked before anything is installed, now that there is a
		// root directory to look in
		if err = checkNotExisting(h, ct, name); err != nil {
			return err
		}

		// Package installation
		version, _ := geneos.CurrentVersion(h, pkgct, deployCmdBase)
		log.Debug("version", slog.String("version", version))
		if version == "unknown" || (deployCmdVersion != "latest" && deployCmdVersion != geneos.VersionOnly(version)) || !geneos.HasJRE(pkgct, version, deployCmdJRE) {
			if !deployCmdLocal && deployCmdUsername != "" && deployCmdPassword == nil {
				deployCmdPassword, err = config.ReadPasswordInput(false, 0)
				if err != nil {
					if errors.Is(err, config.ErrNotInteractive) {
						err = fmt.Errorf("%w and password required", err)
					}
					return
				}
				// ok to defer clear here as the options are used before returning to caller
				defer clear(deployCmdPassword)
			}

			if deployCmdSnapshot {
				deployCmdNexus = true
			}

			options := []geneos.GeneosOption{
				geneos.Version(deployCmdVersion),
				geneos.JRE(deployCmdJRE),
				geneos.Basename(deployCmdBase),
				geneos.UseRoot(config.Get[string](h.Config, cordial.ExecutableName())),
				geneos.LocalOnly(deployCmdLocal),
				geneos.NoSave(deployCmdNoSave || deployCmdLocal),
				geneos.OverrideVersion(deployCmdOverride),
				geneos.Password(deployCmdPassword),
				geneos.Username(deployCmdUsername),
				geneos.Headers(deployCmdExtras.Headers...),
				geneos.Source(deployCmdArchive),
				geneos.UseNexus(deployCmdNexus),
				geneos.UseNexusSnapshots(deployCmdSnapshot),
			}

			log.Debug("installing", slog.String("host", h.String()), slog.String("package", pkgct.String()))

			if err = geneos.Install(h, pkgct, options...); err != nil {
				if errors.Is(err, fs.ErrExist) {
					err = nil
				} else {
					return
				}
			}
		}

		deployCmdExtras.Params = params

		i, err := instance.Add(h, ct, name,
			instance.WithPort(deployCmdPort),
			instance.WithValues(deployCmdExtras),
			instance.WithTemplate(deployCmdTemplate),
			instance.Base(deployCmdBase),
			instance.Insecure(deployCmdInsecure),
			instance.WithCertBundle(deployCmdInstanceBundle),
			instance.WithCertBundlePassword(deployCmdBundlePassword),
			instance.WithKeyfile(deployCmdKeyfile),
			instance.KeyfileCRC(deployCmdKeyfileCRC),
			instance.WithImports(deployCmdImportFiles),
			instance.StartAfterAdd(deployCmdStart),
		)
		if err != nil {
			if errors.Is(err, geneos.ErrExists) {
				return existsError(name)
			}
			return err
		}

		if deployCmdLogs {
			// single instance log follow
			instance.FollowLog(i) // never returns
		}

		return
	},
}
