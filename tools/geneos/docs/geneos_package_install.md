# `geneos package install`

The `install` command will, with no other options, download and unarchive the latest releases of each currently installed Geneos component from the official ITRS download servers.

If given directories or file paths on the command line then the install command will only use these as the sources for installation and will not try to download any release, except with `--download`/`-D`, where a single directory is the destination for the downloads. Any values that are not directory paths have symlinks resolved before the underlying filename is checked for component type and version (see `--override` below). This allows, for example, a fixed symlink to the latest version of a local release.

Archive files, URLs and directories can also be supplied with `--archive`/`-A`. This option can be repeated, and its values are added to any positional sources on the command line. A local file or directory implies `--local`: the command does not fall back to downloading if no matching archive is found. A URL is fetched directly. A local `--archive` cannot be combined with `--download`.

If a component TYPE is given on the command line then installation is limited to that component type, otherwise all components types matching existing components are installed.

To install all component types use the `--all` flag. Its former `-A` shorthand now selects `--archive`, matching `deploy` and `init`. When no component type is given, such as with `--all`, a component that is not available from the download site, for example `md-gateway` and `tr-gateway` which are only on Nexus (use `--nexus`/`-N`), is skipped and listed at the end, and the others are still installed. Naming a component that is not available is an error.

Components with package variants, such as the exchange packages of `md-gateway` and `tr-gateway`, also accept `TYPE-VARIANT`, e.g. `md-gateway-EXCH` where `EXCH` is the exchange variant. Only archives, files and Nexus artifacts for that variant are then used. Only variants of these components are published to Nexus, so installing `md-gateway` or `tr-gateway` from Nexus without a variant fails. For example, `geneos package install -N md-gateway-EXCH --update`. See `geneos help md-gateway` for details.

💡 Downloads require an ITRS client login and credentials must be provided.

Download credentials can be from those stored locally by the `geneos login` command or those supplied on the command line with the --`username`|`-u` option, which will prompt for a password. In previous versions of cordial you may have also stored credentials in the `geneos` program's own configuration, which will still be used if available.

The deprecated `--pwfile`/`-P` option can be used to refer to a local file containing the password.

If you have already downloaded the release archives then you can use the `--local`/`-L` option to use local files. If you do not supply a file name or directory on the command line then the command will look in the `packages/downloads` directory under the Geneos installation directory.

Downloads are normally saved in the above directory but this can be disabled with the `--nosave`/`-n` option. This is the default if you install locally from a specific directory or file too.

With the `--update`/`-U` option the command will also update the active versions for base specified by `--base`/`-b` (default of `active_prod`) by stopping any instances that use that base name and starting them again after updating the links. Because links are potentially shared by many instances the install may succeed but the update fail if any instances are protected. To also update protected instances use the `--force`/`-F` flag. Note that all matching instances will be stopped, even those that may not be updated, as it is not wholly predictable what version may be installed and the instances must be stopped beforehand.

The `--force`/`-F` flags implies `--update`.

By default the latest version found will be the one installed, either from the download site or locally. To install a specific version from the use the `--version`/`-V` option with a version in the form `MAJOR.MINOR.PATCH` where omitting `PATCH` will get the latest patch release for `MAJOR.MINOR` and omitting `MINOR.PATCH` will get the latest version in the `MAJOR` set. Versions cannot be selected for remote `el8` archives because of a restriction in indexing releases. Specifying a version with either a local only or with a directory name on the command line will apply the same rules to all matching local files. This flag is ignored if specific archive files are given on the command line.

If you have downloaded a release but have changed the file name from the original then you must use the `--override`/`-O` option to inform the `install` command which component type and release version the archive contains, e.g. `-O gateway:5.12.1`. The command will not validate your option and will simply unarchive the file, if it can, in the directory that would be created for that component and version. This option requires a single file or URL, not a directory or multiple sources.

For internal ITRS users there are the `--nexus`/`-N` and `--snapshot`/`-S` options to download archives from the internal nexus server. The `--snapshot`/`-S` option implies `--nexus`/`-N`. You may need to supply different credentials for these downloads.

Installations can be limited to a specific host with the global `--host`/`-H` option otherwise the installation is done to all configured hosts.

Finally, if you just want to download releases and not install them - so you can put them on a shred drive for example - then you can use the `--download`/`-D` option. This will download the selected releases to the current directory, or if you give a single directory on the command line then to that directory, which is created if it does not exist. More than one directory is an error. Downloads come from the download site only, so `--archive`/`-A` cannot be used with this option. Note that this option makes no sense with a number of other command line options and will error if those are given, e.g. `--local/-L` and so on.

When downloading you can fetch releases for a different type of server than the one you are running on with the `--platform`/`-P`, `--os`/`-o` and `--arch`/`-a` options. These are only valid with `--download`/`-D` and each overrides the value that would otherwise be taken from the local host. `--platform` takes a Linux platform ID such as `el8` or `el9`, or `none` for the generic release; `--os` is `linux` or `windows`; and `--arch` is `amd64` or `arm64`. For example, `geneos package install -D -P el8 gateway /srv/share` downloads the EL8 gateway release. The usual restrictions for platform-specific downloads still apply, e.g. specific versions cannot be selected for `el8` before 7.12. When `--os` is not `linux` and no platform is given then no platform is used.

From release 7.13.0 the Netprobe packages come in two forms: with a bundled Java runtime (JRE), such as `geneos-netprobe-standard-jre-7.13.0-linux-x64.tar.gz`, and without. Use the `--jre` option to choose between them for the `netprobe` and `minimal` types; the option is ignored for all other types. Values are `yes`, `no` or `auto`, and `--jre` on its own means `yes`. The default, `auto`, uses the package with a JRE for `netprobe`, the standard Netprobe with the Collection Agent, which needs a JRE for its Java-based plug-ins, and the package without a JRE for `minimal`. Releases before 7.13.0 have no JRE package, so the default installs the plain release for those. An explicit `yes` for a release with no JRE package is an error.

A package with a JRE is installed as version `VERSION+jre`, e.g. `7.13.0+jre`, so that both forms of the same release can be installed side by side. If both forms are installed then `package update` uses the same choice to select which one to link.

To use a proxy, when direct connectivity from your server may not be available, set the appropriate environment variables as detailed in the Go documentation: <https://pkg.go.dev/net/http#ProxyFromEnvironment>. The values of these variables are the same as for the industry-standard examples you will find on the web.

The default timeout for a single download is 60 seconds. This may be too short for larger downloads or if your network connection is slow. You can change this with the `download.timeout` configuration parameter, e.g. `geneos config set download.timeout=120s` to set it to 120 seconds. The value must be a valid Go duration string, e.g. `30s`, `1m`, `1h30m` and so on.

## Usage

```text
geneos package install [flags] [TYPE] [FILE|URL...]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -u, --username string           Username for downloads, defaults to configuration value in download.username
  -L, --local[=true|false]        Install from local files only.
                                  * Implied if files or directories are given on command line.
  -n, --nosave[=true|false]       Do not save a local copy of any downloads.
                                  * Implied if files or directories are given on command line.
  -D, --download[=true|false]     Download only, to the current directory or to a single DIRECTORY given on the command line.
                                  Cannot be combined with --nosave, --local or --archive
  -P, --platform ID               With --download, fetch for platform ID (e.g. el8, el9) instead of the local host's.
                                  Use `none` for the generic release
  -o, --os OS                     With --download, fetch for operating system OS (linux or windows) instead of the local host's
  -a, --arch ARCH                 With --download, fetch for CPU architecture ARCH (amd64 or arm64) instead of the local host's
  -U, --update[=true|false]       Update the base directory symlink, will restart unprotected instances
  -F, --force[=true|false]        Force restart of protected instances, implies --update
  -b, --base string               Override the base active_prod link name (default "active_prod")
  -V, --version string            Download this version, defaults to latest. Doesn't work for EL8 archives.
                                  Ignored if local file(s) - not directories - are given to install on command-line (default "latest")
  -O, --override string           Override the TYPE:VERSION for archive files with non-standard names
  -N, --nexus[=true|false]        Download from nexus.itrsgroup.com. Requires auth.
  -S, --snapshots[=true|false]    Download from nexus snapshots (pre-releases), not releases. Requires -N
      --jre string[="yes"]        Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.
                                  Values are yes, no or auto; default for netprobe is yes and for minimal is no
      --all[=true|false]          Install all types available, not just those types already installed
  -A, --archive stringArray       URL or file path to release archive
                                  or a directory to search for local release archives.
                                  Local paths imply --local; repeat as required
      --header NAME=VALUE         HTTP header in the format NAME=VALUE
                                  (Repeat as required)
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
geneos install gateway
geneos install fa2 -V 6.5 -U
geneos install netprobe -b active_dev -U
geneos package install -N md-gateway-EXCH --update

```

## SEE ALSO

* [geneos package](geneos_package.md)	 - Package Operations
