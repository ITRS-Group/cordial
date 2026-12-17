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
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

var installCmdLocal, installCmdNoSave, installCmdUpdate, installCmdForce, installCmdNexus, installCmdSnapshot bool
var installCmdBase, installCmdOverride, installCmdVersion, installCmdUsername string
var installCmdDownloadOnly, installCmdAllTypes bool
var installCmdJRE string
var installCmdPlatform, installCmdOS, installCmdArch string
var installCmdPassword config.Secret
var installCmdHeaders values.NameValues
var installCmdArchives []string

func init() {
	packageCmd.AddCommand(installCmd)
	cmd.AddProtectedFlag(installCmd)

	installCmd.Flags().StringVarP(&installCmdUsername, "username", "u", "", "Username for downloads, defaults to configuration value in download.username")

	installCmd.Flags().BoolVarP(&installCmdLocal, "local", "L", false, "Install from local files only.\n* Implied if files or directories are given on command line.")
	installCmd.Flags().BoolVarP(&installCmdNoSave, "nosave", "n", false, "Do not save a local copy of any downloads.\n* Implied if files or directories are given on command line.")
	installCmd.Flags().BoolVarP(&installCmdDownloadOnly, "download", "D", false, "Download only, to the current directory or to a single DIRECTORY given on the command line.\nCannot be combined with --nosave, --local or --archive.\nPrefer the geneos package download command, which is also needed for RPM and Windows setup packages")

	// note that "local" and "nosave" together are fine. illogical, but fine.
	installCmd.MarkFlagsMutuallyExclusive("nosave", "download")
	installCmd.MarkFlagsMutuallyExclusive("local", "download")

	installCmd.Flags().StringVarP(&installCmdPlatform, "platform", "P", "", "With --download, fetch for platform `ID` (e.g. el8, el9) instead of the local host's.\nUse `none` for the generic release")
	installCmd.Flags().StringVarP(&installCmdOS, "os", "o", "", "With --download, fetch for operating system `OS` (linux or windows) instead of the local host's")
	installCmd.Flags().StringVarP(&installCmdArch, "arch", "a", "", "With --download, fetch for CPU architecture `ARCH` (amd64 or arm64) instead of the local host's")

	installCmd.Flags().BoolVarP(&installCmdUpdate, "update", "U", false, "Update the base directory symlink, will restart unprotected instances")
	installCmd.Flags().BoolVarP(&installCmdForce, "force", "F", false, "Force restart of protected instances, implies --update")

	installCmd.Flags().StringVarP(&installCmdBase, "base", "b", "active_prod", "Override the base active_prod link name")

	installCmd.Flags().StringVarP(&installCmdVersion, "version", "V", "latest", "Download this version, defaults to latest. Doesn't work for EL8 archives.\nIgnored if local file(s) - not directories - are given to install on command-line")
	installCmd.Flags().StringVarP(&installCmdOverride, "override", "O", "", "Override the TYPE:VERSION for archive files with non-standard names")
	installCmd.MarkFlagsMutuallyExclusive("version", "override")

	installCmd.Flags().BoolVarP(&installCmdNexus, "nexus", "N", false, "Download from nexus.itrsgroup.com. Requires auth.")
	installCmd.Flags().BoolVarP(&installCmdSnapshot, "snapshots", "S", false, "Download from nexus snapshots (pre-releases), not releases. Requires -N")

	installCmd.Flags().StringVar(&installCmdJRE, "jre", "", "Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.\nValues are yes, no or auto; default for netprobe is yes and for minimal is no")
	installCmd.Flags().Lookup("jre").NoOptDefVal = "yes"
	installCmd.Flags().BoolVar(&installCmdAllTypes, "all", false, "Install all types available, not just those types already installed")
	installCmd.Flags().StringArrayVarP(&installCmdArchives, "archive", "A", nil, "URL or file path to release archive\nor a directory to search for local release archives.\nLocal paths imply --local; repeat as required")

	installCmd.Flags().Var(&installCmdHeaders, "header", values.HeadersOptionsText)

	installCmd.Flags().SortFlags = false
}

//go:embed _docs/install.md
var installCmdDescription string

var installCmd = &cobra.Command{
	Use:   "install [flags] [TYPE] [FILE|URL...]",
	Short: "Install Geneos releases",
	Long:  installCmdDescription,
	Example: strings.ReplaceAll(`
geneos install gateway
geneos install fa2 -V 6.5 -U
geneos install netprobe -b active_dev -U
geneos package install -N md-gateway-EXCH --update
`, "|", "`"),
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:          "false",
		cmd.CmdRequireHome:     "false",
		cmd.CmdPackageVariants: "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		log := log.With("command", "package install")
		if !installCmdDownloadOnly && (installCmdPlatform != "" || installCmdOS != "" || installCmdArch != "") {
			return errors.New("--platform/-P, --os/-o and --arch/-a require --download/-D")
		}
		if _, err = geneos.ParseJRE(installCmdJRE); err != nil {
			return err
		}
		if installCmdOS != "" && installCmdOS != "linux" && installCmdOS != "windows" {
			return fmt.Errorf("invalid --os %q, must be linux or windows", installCmdOS)
		}
		if installCmdArch != "" && !geneos.ValidArch(installCmdArch) {
			return fmt.Errorf("invalid --arch %q, must be amd64 or arm64", installCmdArch)
		}
		if installCmdDownloadOnly {
			if installCmdLocal || installCmdBase != "active_prod" || installCmdUpdate || installCmdNoSave || installCmdOverride != "" {
				return errors.New("flag --download/-D set with other incompatible options")
			}
			if len(installCmdArchives) > 0 {
				return errors.New("--archive/-A cannot be combined with --download")
			}
			// force localhost
			cmd.Hostname = geneos.LOCALHOST
		} else {
			if geneos.LocalRoot() == "" {
				command.SetUsageTemplate(" ")
				return cmd.GeneosUnsetError
			}
		}

		ct, args, params, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}
		variant := cmd.FetchVariant(command)

		log.Debug("args and params", slog.Any("args", args), slog.Any("params", params))
		params = append(args, params...)
		if installCmdDownloadOnly && len(params) > 1 {
			return errors.New("--download/-D accepts at most one destination directory")
		}
		params = append(params, installCmdArchives...)
		for _, p := range params {
			if p == "" {
				return fmt.Errorf("archive source must not be empty")
			}
			if strings.HasPrefix(p, "@") {
				return fmt.Errorf("the @HOST format is not valid here, perhaps you meant `-H HOST`?")
			}
		}

		h := geneos.GetHost(cmd.Hostname)

		// if params contains files and not directories then those
		// override/filter component types, so resolve those first
		//
		// if params contains directories then filter contents using
		// given ct, if version if given then filter on that
		if len(params) > 0 && !installCmdDownloadOnly {
			log.Debug("parameters found, local install only")
			if installCmdOverride != "" {
				if len(params) > 1 {
					return fmt.Errorf("`--override` is only valid with a single file parameter")
				}

				// Archives given on the command line are local paths, even
				// when installing onto a remote host (`-H`).
				if geneos.IsDir(params[0]) {
					return fmt.Errorf("%s is a directory: `--override` only valid with a single file parameter", params[0])
				}
				if !geneos.IsURL(params[0]) && !geneos.IsFile(params[0]) {
					return fmt.Errorf("%w: `--override` only valid with a single file parameter", fs.ErrNotExist)
				}
			}

			// use ct as a filter, if set

			// base options
			options := []geneos.GeneosOption{
				geneos.Basename(installCmdBase),
				geneos.DoUpdate(installCmdUpdate || installCmdForce),
				geneos.Override(installCmdForce),
				geneos.LocalOnly(true),
				geneos.NoSave(true),
				geneos.OverrideVersion(installCmdOverride),
				geneos.Variant(variant),
				geneos.JRE(installCmdJRE),
			}

			// every source that is not installed, other than because it
			// was filtered out by the type or variant, is a failure but
			// the remaining sources are still installed
			var installed bool
			var missing error
			var failures []error
			fail := func(source string, err error) {
				failures = append(failures, fmt.Errorf("%s: %w", source, err))
			}
			// work through command line params and try to install each
			// argument using the naming format of standard downloads
			for _, source := range params {
				nct := ct
				version := installCmdVersion

				if installCmdOverride != "" {
					nct, version, err = geneos.OverrideToComponentVersion(installCmdOverride)
					if err != nil {
						return fmt.Errorf("cannot use override: %w", err)
					}
				}

				switch {
				case geneos.IsURL(source):
					u, err := url.Parse(source)
					if err != nil {
						fail(source, err)
						continue
					}
					// just take the last part of the path
					p := path.Base(u.Path)
					if installCmdOverride == "" {
						var platform string
						nct, version, platform, _, err = geneos.FilenameToComponentVersion(ct, path.Base(p))
						if err != nil {
							fail(source, err)
							continue
						}
						if platform != "" {
							version += "+" + platform
						}
					}
					if installCmdOverride == "" && variant != "" && !geneos.ArchiveIsVariant(nct, p, variant) {
						log.Debug("URL is not the package variant, skipping", slog.String("variant", variant), slog.String("url", source))
						continue
					}
				case geneos.IsFile(source):
					p, err := filepath.EvalSymlinks(source)
					if err != nil {
						fail(source, err)
						continue
					}
					if installCmdOverride == "" {
						var platform string
						nct, version, platform, _, err = geneos.FilenameToComponentVersion(ct, path.Base(p))
						if err != nil {
							fail(source, err)
							continue
						}
						if platform != "" {
							version += "+" + platform
						}
					}

					if ct != nil && ct != nct {
						log.Debug("ct and file ct do not match, skipping", slog.String("ct", ct.String()), slog.String("file_ct", nct.String()))
						continue
					}
					if installCmdOverride == "" && variant != "" && !geneos.ArchiveIsVariant(nct, path.Base(p), variant) {
						log.Debug("file is not the package variant, skipping", slog.String("variant", variant), slog.String("filename", p))
						continue
					}
				case geneos.IsDir(source):
					// use as is
				default:
					// if none of the above it is not something that can be installed
					fail(source, fmt.Errorf("not a URL, file or directory: %w", fs.ErrNotExist))
					continue
				}

				options = append(options, geneos.Version(version))

				log.Debug("installing from source", slog.String("src", source), slog.String("version", version), slog.String("ct", ct.String()), slog.String("hostname", cmd.Hostname))
				if err = install(h, nct, true, append(options, geneos.Source(source))...); err != nil {
					// nothing in a directory that matches is not a failure
					// if something else is installed
					if errors.Is(err, fs.ErrNotExist) {
						missing = errors.Join(missing, err)
					} else {
						fail(source, err)
					}
					continue
				}
				installed = true
			}

			// a single failure is returned as the error, otherwise they are
			// all reported and the command fails
			switch len(failures) {
			case 0:
			case 1:
				return failures[0]
			default:
				for _, f := range failures {
					err = cmd.ReportFailure("", f)
				}
				return err
			}
			if !installed {
				if missing != nil {
					return fmt.Errorf("no matching archives found: %w", missing)
				}
				return fmt.Errorf("no matching archives found")
			}
			return nil
		}

		// don't look for credentials if we are only installing fom local sources
		if !installCmdLocal {
			var prompted bool
			if installCmdUsername, installCmdPassword, prompted, err = downloadCredentials(installCmdUsername); err != nil {
				return
			}
			if prompted {
				// ok to defer clear here as the options are used before returning to caller
				defer clear(installCmdPassword)
			}
		}

		if installCmdForce {
			installCmdUpdate = true
		}

		if installCmdSnapshot {
			installCmdNexus = true
		}

		// base options
		options := []geneos.GeneosOption{
			geneos.Basename(installCmdBase),
			geneos.DoUpdate(installCmdUpdate || installCmdForce),
			geneos.Override(installCmdForce),
			geneos.LocalOnly(installCmdLocal),
			geneos.NoSave(installCmdNoSave || installCmdLocal),
			geneos.Version(installCmdVersion),
			geneos.OverrideVersion(installCmdOverride),
			geneos.Password(installCmdPassword),
			geneos.Username(installCmdUsername),
			geneos.DownloadOnly(installCmdDownloadOnly),
			geneos.Headers(installCmdHeaders...),
			geneos.UseNexus(installCmdNexus),
			geneos.UseNexusSnapshots(installCmdSnapshot),
			geneos.Variant(variant),
			geneos.JRE(installCmdJRE),
		}

		if installCmdDownloadOnly {
			options = append(options, geneos.TargetPlatform(installCmdPlatform, installCmdOS, installCmdArch))
			archive := "."
			if len(params) > 0 {
				archive = params[0]
			}
			log.Debug("downloading", slog.String("version", installCmdVersion), slog.String("ct", ct.String()), slog.String("archive", archive))
			options = append(options, geneos.Source(archive))

			return Install(h, ct, options...)
		}

		if len(instance.Instances(h, ct, instance.MatchParameters("protected=true", "version="+installCmdBase))) > 0 && installCmdUpdate && !installCmdForce && !cmd.AllowProtected {
			return errors.New("there are one or more protected instances using the current version, use `--force` to override")
		}

		// record which instances to stop early. once we get to components, we don't know about instances
		if installCmdUpdate {
			instances := []geneos.Instance{}
			for ct := range ct.OrList() {
				for _, i := range instance.Instances(h, ct) {
					if config.Get[string](i.Config(), "version") != installCmdBase {
						continue
					}
					instances = append(instances, i)
				}
			}
			log.Debug("instances to restart", slog.Any("instances", instances))
			options = append(options,
				geneos.Restart(instances...),
				geneos.StartFunc(instance.Start),
				geneos.StopFunc(func(i geneos.Instance, _ ...any) error {
					return instance.Stop(i, instance.WithStopForce(installCmdForce || cmd.AllowProtected))
				}))
		}

		log.Debug("installing", slog.String("ct", ct.String()), slog.String("hostname", cmd.Hostname), slog.String("version", installCmdVersion))

		return Install(h, ct, options...)
	},
}

// Install installs the given component type on the given host, using the
// given options. If ct is nil, then all component types are installed.
func Install(h *geneos.Host, ct *geneos.Component, options ...geneos.GeneosOption) (err error) {
	return install(h, ct, false, options...)
}

func install(h *geneos.Host, ct *geneos.Component, explicitSource bool, options ...geneos.GeneosOption) (err error) {
	installed := 0
	var skipped []string
	ctSet := ct != nil

	for h := range h.OrList() {
		for ct := range ct.OrList() {
			// each instance of ct may use a different package type
			// ("pkgtype"), so we have to collect them and loop the
			// install over all the actuall package types
			cts := make(map[string]struct{})

			if !ctSet && !installCmdAllTypes {
				// check for existing packages of type ct or, if this is
				// a new installation, then instances that may not have
				// anything installed yet

				// first get all packages for the instances that match
				instances := instance.Instances(h, ct)
				if len(instances) == 0 {
					continue
				}
				for _, i := range instances {
					if pct, found := config.Lookup[string](i.Config(), "pkgtype"); found {
						cts[pct] = struct{}{}
					} else {
						cts[ct.String()] = struct{}{}
					}
				}
			} else {
				cts[ct.String()] = struct{}{}
			}

			// at this point cts is a slice of all required components,
			// which may be more than the one in the original loop
			for c := range cts {
				ct := geneos.ParseComponent(c)

				if err = ct.MakeDirs(h); err != nil {
					return err
				}
				if err = geneos.Install(h, ct, options...); err != nil {
					if errors.Is(err, fs.ErrExist) {
						err = nil
						installed++
						continue
					}
					if errors.Is(err, fs.ErrNotExist) && explicitSource && !ctSet {
						err = nil
						continue
					}
					if errors.Is(err, fs.ErrNotExist) && !ctSet && !explicitSource {
						// no component type was given, so this is
						// every type of the selection (e.g. `--all`).
						// Carry on past any that are not available,
						// such as md-gateway or tr-gateway which are
						// only on Nexus, and report them at the end.
						skipped = append(skipped, ct.String())
						err = nil
						continue
					}
					if errors.Is(err, fs.ErrNotExist) && installCmdVersion != "latest" && !explicitSource {
						err = nil
						installed++
						continue
					}
					return err
				}
				installed++
			}
		}
	}
	if len(skipped) > 0 {
		slices.Sort(skipped)
		fmt.Fprintf(os.Stderr, "not available, skipped: %s\n", strings.Join(slices.Compact(skipped), ", "))
	}
	if installed == 0 {
		if explicitSource {
			return fmt.Errorf("no matching release installed: %w", fs.ErrNotExist)
		}
		return fmt.Errorf("no matching release installed")
	}
	return
}

// downloadCredentials returns the username and password for downloads.
// The username is the one given, or else the `download.username`
// setting, and the password is the `download.password` setting. If
// there is a username but no password then the password is read from
// the terminal and prompted is true, so the caller can clear it after
// use.
func downloadCredentials(username string) (user string, password config.Secret, prompted bool, err error) {
	cf := config.Global()
	user = username
	if user == "" {
		user = config.Get[string](cf, cf.Join("download", "username"))
	}

	password = config.Get[config.Secret](cf, cf.Join("download", "password"))

	if user != "" && len(password) == 0 {
		password, err = config.ReadPasswordInput(false, 0)
		if err != nil {
			if errors.Is(err, config.ErrNotInteractive) {
				err = fmt.Errorf("%w and password required", err)
			}
			return
		}
		prompted = true
	}
	return
}
