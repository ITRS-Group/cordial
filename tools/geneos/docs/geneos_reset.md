# `geneos reset`

The `reset` command removes files and directories in the matching instance working directory to a near-default state. Running instances are stopped and the directories cleaned. The instances are left stopped unless you use the `--restart`/`-R` option, which starts again those that were running. Because the command can have side-effects, to match all instances you must provide the `all` keyword as `geneos reset` will not match any instances by default.

For instances that are "protected" you must use the `--force`/`-F` option to reset the instance even if it is running.

The files and directories that are removed are based on the component type and the global settings using the `clean` and `purge` pattern lists.

## Usage

```text
geneos reset [flags] [TYPE] [NAME...]
```

### Options

```text
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
      --protected[=true|false]    Also act on instances marked protected
  -F, --force[=true|false]        Reset protected instances, stopping them if running
  -R, --restart[=true|false]      Start instances again that were stopped for the reset
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
# Stop all netprobes and remove all non-essential files from working
# directories, then start again the netprobes that were running
geneos reset netprobe --restart

```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
