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

package pkgcmd

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/values"
)

var downloadCmdNexus, downloadCmdSnapshot, downloadCmdAllTypes bool
var downloadCmdVersion, downloadCmdUsername, downloadCmdJRE, downloadCmdFormat string
var downloadCmdPlatform, downloadCmdOS, downloadCmdArch string
var downloadCmdHeaders values.NameValues

func init() {
	packageCmd.AddCommand(downloadCmd)

	downloadCmd.Flags().StringVarP(&downloadCmdVersion, "version", "V", "latest", "Download this `VERSION`, defaults to latest")
	downloadCmd.Flags().StringVar(&downloadCmdFormat, "format", "archive", "Package `FORMAT`: archive (tar.gz, or zip for windows), rpm or setup.\nrpm (linux) and setup (windows setup.zip) are only for the netprobe\nand minimal types on amd64, and imply --os and --arch")
	downloadCmd.Flags().StringVarP(&downloadCmdPlatform, "platform", "P", "", "Fetch for platform `ID` (e.g. el8, el9) instead of the local host's.\nUse `none` for the generic release")
	downloadCmd.Flags().StringVarP(&downloadCmdOS, "os", "o", "", "Fetch for operating system `OS` (linux or windows) instead of the local host's")
	downloadCmd.Flags().StringVarP(&downloadCmdArch, "arch", "a", "", "Fetch for CPU architecture `ARCH` (amd64 or arm64) instead of the local host's")
	downloadCmd.Flags().StringVar(&downloadCmdJRE, "jre", "", "Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.\nValues are yes, no or auto; default for netprobe is yes and for minimal is no")
	downloadCmd.Flags().Lookup("jre").NoOptDefVal = "yes"
	downloadCmd.Flags().BoolVar(&downloadCmdAllTypes, "all", false, "Download all types available when no TYPE is given")

	downloadCmd.Flags().StringVarP(&downloadCmdUsername, "username", "u", "", "Username for downloads, defaults to configuration value in download.username")
	downloadCmd.Flags().BoolVarP(&downloadCmdNexus, "nexus", "N", false, "Download from nexus.itrsgroup.com. Requires auth.")
	downloadCmd.Flags().BoolVarP(&downloadCmdSnapshot, "snapshots", "S", false, "Download from nexus snapshots (pre-releases), not releases. Implies -N")
	downloadCmd.Flags().Var(&downloadCmdHeaders, "header", values.HeadersOptionsText)

	downloadCmd.Flags().SortFlags = false
}

//go:embed _docs/download.md
var downloadCmdDescription string

var downloadCmd = &cobra.Command{
	Use:   "download [flags] [TYPE] [DIRECTORY]",
	Short: "Download Geneos release packages without installing them",
	Long:  downloadCmdDescription,
	Example: strings.ReplaceAll(`
geneos package download gateway
geneos package download netprobe -V 7.13.0 -P el9 --format rpm /srv/archive
geneos package download minimal --jre --format rpm
geneos package download netprobe --format setup /srv/archive
geneos package download --all -P el9 /srv/archive
`, "|", "`"),
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:          "false",
		cmd.CmdRequireHome:     "false",
		cmd.CmdPackageVariants: "true",
	},
	RunE: func(command *cobra.Command, _ []string) (err error) {
		log := log.With("command", "package download")

		if err = checkDownloadFlags(); err != nil {
			return
		}

		// downloads are always to the local host
		cmd.Hostname = geneos.LOCALHOST

		ct, args, params, err := cmd.FetchArgs(command)
		if err != nil {
			return
		}
		variant := cmd.FetchVariant(command)

		params = append(args, params...)
		if len(params) > 1 {
			return errors.New("give at most one destination DIRECTORY")
		}
		dest := "."
		if len(params) == 1 {
			if params[0] == "" {
				return errors.New("destination directory must not be empty")
			}
			if strings.HasPrefix(params[0], "@") {
				return fmt.Errorf("the @HOST format is not valid here, downloads are always to the local host")
			}
			dest = params[0]
		}

		if ct == nil && !downloadCmdAllTypes {
			return errors.New("give a component TYPE to download, or --all for all types")
		}
		osname, arch := downloadCmdOS, downloadCmdArch
		if formatOS := geneos.PackageFormatOS(downloadCmdFormat); formatOS != "" {
			if !geneos.NetprobePackage(ct) {
				return fmt.Errorf("--format %s needs the TYPE netprobe or minimal, the only types published in that format", downloadCmdFormat)
			}
			// the format is only published for one OS and amd64
			if osname == "" {
				osname = formatOS
			}
			if arch == "" {
				arch = "amd64"
			}
		}

		username, password, prompted, err := downloadCredentials(downloadCmdUsername)
		if err != nil {
			return
		}
		if prompted {
			defer clear(password)
		}

		options := []geneos.GeneosOption{
			geneos.DownloadOnly(true),
			geneos.Source(dest),
			geneos.Version(downloadCmdVersion),
			geneos.Username(username),
			geneos.Password(password),
			geneos.Headers(downloadCmdHeaders...),
			geneos.UseNexus(downloadCmdNexus || downloadCmdSnapshot),
			geneos.UseNexusSnapshots(downloadCmdSnapshot),
			geneos.Variant(variant),
			geneos.JRE(downloadCmdJRE),
			geneos.PackageFormat(downloadCmdFormat),
			geneos.TargetPlatform(downloadCmdPlatform, osname, arch),
		}

		log.Debug("downloading", slog.String("version", downloadCmdVersion), slog.String("ct", ct.String()), slog.String("dest", dest), slog.String("format", downloadCmdFormat))
		return download(geneos.GetHost(cmd.Hostname), ct, options...)
	},
}

// checkDownloadFlags validates the flags of the download command that
// do not depend on the arguments.
func checkDownloadFlags() error {
	if _, err := geneos.ParseJRE(downloadCmdJRE); err != nil {
		return err
	}
	if downloadCmdOS != "" && downloadCmdOS != "linux" && downloadCmdOS != "windows" {
		return fmt.Errorf("invalid --os %q, must be linux or windows", downloadCmdOS)
	}
	if downloadCmdArch != "" && !geneos.ValidArch(downloadCmdArch) {
		return fmt.Errorf("invalid --arch %q, must be amd64 or arm64", downloadCmdArch)
	}
	switch downloadCmdFormat {
	case "archive", "tar.gz", "zip":
		return nil
	}
	formatOS := geneos.PackageFormatOS(downloadCmdFormat)
	if formatOS == "" {
		return fmt.Errorf("invalid --format %q, must be archive, %s", downloadCmdFormat, strings.Join(geneos.PackageFormats(), " or "))
	}
	if downloadCmdNexus || downloadCmdSnapshot {
		return fmt.Errorf("--format %s cannot be used with --nexus or --snapshots, these packages are only on the ITRS download site", downloadCmdFormat)
	}
	if downloadCmdOS != "" && downloadCmdOS != formatOS {
		return fmt.Errorf("--format %s is only for --os %s", downloadCmdFormat, formatOS)
	}
	if downloadCmdArch != "" && downloadCmdArch != "amd64" && downloadCmdArch != "x86_64" && downloadCmdArch != "x64" {
		return fmt.Errorf("--format %s is only for --arch amd64, there are no packages in that format for %s", downloadCmdFormat, downloadCmdArch)
	}
	return nil
}

// download fetches the release packages for ct, or for every
// component type if ct is nil, on host h. Types that are not available
// when no type is given are skipped and listed at the end.
func download(h *geneos.Host, ct *geneos.Component, options ...geneos.GeneosOption) (err error) {
	var skipped []string
	var downloaded int
	for ct := range ct.OrList() {
		if err = geneos.Install(h, ct, options...); err != nil {
			if errors.Is(err, fs.ErrExist) {
				downloaded++
				err = nil
				continue
			}
			if errors.Is(err, fs.ErrNotExist) && downloadCmdAllTypes {
				skipped = append(skipped, ct.String())
				err = nil
				continue
			}
			return
		}
		downloaded++
	}
	if len(skipped) > 0 {
		slices.Sort(skipped)
		fmt.Fprintf(os.Stderr, "not available, skipped: %s\n", strings.Join(slices.Compact(skipped), ", "))
	}
	if downloaded == 0 {
		return fmt.Errorf("no matching release downloaded")
	}
	return
}
