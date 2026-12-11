# `geneos package uninstall`

The `package uninstall` commands removes installed Geneos releases and downloaded archive files. By default all releases that are not used by any enabled or running instance are removed with the exception of the "latest" release for each matching component.

To keep the downloaded archives (in `${GENEOS}/packages/download`) use the `--keep`/`-k` flag, otherwise the downloaded archives for the releases that are removed are also removed. If `--all` is given then all the archives for the component type are removed. Archives for other components are never removed.

If `TYPE` is given then only releases for that component are removed. Similarly, if `--version VERSION` is given then only that version is removed. `VERSION` must be an exact match and multiple versions or version wildcards are not yet supported.

Note that if `TYPE` is for a component type that uses a different underlying release, such as a `san` which could be a `netprobe` or `fa2` under the hood, you have to remove the main `TYPE`.

To remove releases that are in use by protected instances you must give the `--force`/`-F` flag.

To update releases in use by instances, whether running or not, use the `--update`/`-U` flag. Base links are only updated if this flag is given (and `--force` if any instance using it is marked protected) unless all matching instances are disabled. For each release being removed any running instances will first be stopped and base links will be updated to point to the "latest" version (unless the `--all` flag is used). Any instances stopped will be restarted after all other actions are complete.

If the `-all` flag is passed then all matching releases are removed and all running instances stopped and disabled. This can be used to force a "clean install" of a component or before removal of a Geneos installation on a specific host.

If a host is not selected with the `--host HOST` flags then the uninstall applies to all configured hosts. 

Use `geneos package list` to see which releases are installed.

## Usage

```text
geneos package uninstall [flags] [TYPE] [VERSION]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -b, --base BASE                 Remove the base link BASE for matching TYPEs if no instances reference it.
                                  This overrides other options below.
  -V, --version VERSION           Uninstall VERSION
  -A, --all[=true|false]          Uninstall all releases, stopping and disabling running instances
  -k, --keep[=true|false]         Keep cached downloads
  -U, --update[=true|false]       Update base links for instances to latest before restarting and removing
  -F, --force[=true|false]        Force uninstall, stopping protected instances first. Also requires --update
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
geneos uninstall netprobe
geneos uninstall --version 7.4.2

```

## SEE ALSO

* [geneos package](geneos_package.md)	 - Package Operations
