# `geneos host delete`

Delete the local configuration referring to a remote host. By default only the details used to connect to the host are removed and the instances on the host are not changed.

Use `--stop`/`-S` to stop all the instances on the host first, and `--instances`/`-R` to also delete them, which implies `--stop`. Instances are only deleted if they are disabled, unless you also use `--force`/`-F`. The `--instances` option was previously called `--all`, which is still accepted.

## Usage

```text
geneos host delete [flags] NAME...
```

### Options

```text
  -F, --force[=true|false]        Delete instances without checking if disabled
  -R, --instances[=true|false]    Also delete all instances on the host before removing the host config
  -S, --stop[=true|false]         Stop all instances on the host before deleting the local entry
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos host](geneos_host.md)	 - Remote Host Operations
