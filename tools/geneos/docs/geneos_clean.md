# `geneos clean`

Clean the working directory for matching instances.

The default behaviour is to leave the instance running and only remove files known to be old or inactive.

The `--full`/`-F` option has been replaced by the `reset` command and now fails with a message saying so. Use `geneos reset`, with `--restart` to start the instances again afterwards.

**Note**: Files removed by `geneos clean` are defined in the geneos main configuration file `geneos.json` as `[TYPE].clean`. Files also removed by `geneos reset` are defined in the geneos main configuration file `geneos.json` as `[TYPE].purge`. Both these lists are formatted as a PathListSeparator (typically a colon) separated list of file pattern globs (not regular expressions).

## Usage

```text
geneos clean [flags] [TYPE] [NAME...]
```

### Options

```text
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
# Delete old logs and config file backups without affecting the running
# instance
geneos clean gateway Gateway1

```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
