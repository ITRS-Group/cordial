# `geneos config show`

The show command outputs the current configuration for the `geneos` program in JSON format. By default it shows the processed values from the on-disk copy of your program configuration and not the final configuration that the running program uses, which includes many built-in defaults.

Using the `--all`/`-a` options then the output is the full running configuration from loading and merging all configuration files that apply, including internal and external defaults.

If any arguments are given then they are treated as a list of keys to limit the output to just those keys that match and have a non-nil value.

> [!WARNING]
> **Deprecated: the `::` key delimiter.** Releases before v1.30.1 used `::` as the delimiter for keys in a hierarchy, for example `config::rebuild`. Keys written this way are still accepted, as a temporary aid to moving scripts, and are treated as `config.rebuild`, but a warning is shown and support will be removed in a future release. Change them to use a dot (`.`).

No values that are encrypted are shown decrypted.

## Usage

```text
geneos config show [KEY...] [flags]
```

### Options

```text
  -a, --all[=true|false]          Show all the parameters including all defaults
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos config](geneos_config.md)	 - Configure Command Behaviour
