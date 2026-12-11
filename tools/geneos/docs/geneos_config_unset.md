# `geneos config unset`

Unset removes the program configuration value for any arguments given on the command line.

No validation is done and there if you mistype a key name it is still considered valid to remove an non-existing key.

> [!WARNING]
> **Deprecated: the `::` key delimiter.** Releases before v1.30.1 used `::` as the delimiter for keys in a hierarchy, for example `config::rebuild`. Keys written this way are still accepted, as a temporary aid to moving scripts, and are treated as `config.rebuild`, but a warning is shown and support will be removed in a future release. Change them to use a dot (`.`).

## Usage

```text
geneos config unset [KEY...] [flags]
```

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos config](geneos_config.md)	 - Configure Command Behaviour
