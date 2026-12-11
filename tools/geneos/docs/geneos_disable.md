# `geneos disable`

Mark any matching instances as disabled. The instances are also stopped.

If called with no arguments `disable` will take no action. If you do want to match all instances then you must use the explicit instance wildcard `all`.

## Usage

```text
geneos disable [TYPE] [NAME...] [flags]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
  -S, --stop[=true|false]         Stop instances
  -F, --force[=true|false]        Force disable instances
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
