# `geneos config`

# `geneos config`

The config sub-system allow you to control the environment of the `geneos` program itself.

## General Configuration

* `/etc/geneos/geneos.json` - Global options
* `${HOME}/.config/geneos/geneos.json` - User options
* Environment variables ITRS_`option` - where `.` is replaced by `_`, e.g. `ITRS_DOWNLOAD_USERNAME`

General options are loaded from the global file first, then the user file and any environment variables override both files. The currently supported options are:

* `geneos`

  The home directory for all other commands.

  If set, the environment variable `GENEOS_HOME` overrides any settings in save configuration file. This is to maintain backward compatibility with older tools. This value is can also be set with the environment variables `ITRS_HOME` for legacy support.

* `download.url`

  The base URL for downloads for automating installations. Not yet used. If files are locally downloaded then this can either be a `file://` style URL or a directory path.

* `download.username` `download.password`

  These specify the username and password to use when downloading packages. They can also be set as the environment variables, but the environment variables are not subject to expansion and so cannot contain Geneos encoded passwords (see below):

  * `ITRS_DOWNLOAD_USERNAME`
  * `ITRS_DOWNLOAD_PASSWORD`

* `allow-root`

  Set to `true` to allow `geneos` to run as root without the `--allow-root` command line option, for example `geneos config set allow-root=true`. Without either, most commands refuse to run as root. Commands that are already allowed to run as root are not affected.

  The setting applies to every command run as root by anyone who reads the configuration file, so avoid it in the shared `/etc/geneos/geneos.json`. Running as root can create root-owned files that other users cannot then change.

* `snapshot.username` `snapshot.password`

  Similarly to the above, these specify the username and password to use when taking dataview snapshots. They can also be set as the environment variables, with the same restrictions as above:

  * `ITRS_SNAPSHOT_USERNAME`
  * `ITRS_SNAPSHOT_PASSWORD`

* `GatewayPortRange` & `NetprobePortRange` & `LicdPortRange`


## Commands

| Command | Description |
|-------|-------|
| [`geneos config import`](geneos_config_import.md)	 | import Instances |
| [`geneos config set`](geneos_config_set.md)	 | Set program configuration |
| [`geneos config show`](geneos_config_show.md)	 | Show program configuration |
| [`geneos config unset`](geneos_config_unset.md)	 | Unset a global program parameter |

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
