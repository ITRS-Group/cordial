# `geneos delete`

Delete matching instances.

Instances that are marked `protected` are not deleted without the `--force`/`-F` option, or they can be unprotected using `geneos protect -U` first.

Instances that are running are not removed unless the `--stop`/`-S` option is given.

The instance directory is removed without being backed-up. The user running the command must have the appropriate permissions and a partial deletion cannot be protected against.

If called with no arguments `delete` will take no action. If you do want to match all instances then you must use the explicit instance wildcard `all`.

## Usage

```text
geneos delete [flags] [TYPE] [NAME...]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
  -S, --stop[=true|false]         Stop instances first
  -F, --force[=true|false]        Force delete of protected instances
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
