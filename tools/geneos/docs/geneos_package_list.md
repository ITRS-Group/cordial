# `geneos package list`

List the packages for the matching TYPE or all component types if no TYPE is given. The `-H` flags restricts the check to a specific remote host.

All timestamps are displayed in UTC to avoid filesystem confusion between local summer/winter times in some locales.

Versions are listed in descending order for each component type, i.e. `latest` is always the first entry for each component.

## Usage

```text
geneos package list [flags] [TYPE]
```

### Options

```text
  -j, --json[=true|false]         Output JSON
  -i, --pretty[=true|false]       Output indented JSON
  -c, --csv[=true|false]          Output CSV
  -t, --toolkit[=true|false]      Output Toolkit formatted CSV
  -I, --instances[=true|false]    Show instances using each version in toolkit mode, using '#' as a separator
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos package](geneos_package.md)	 - Package Operations
