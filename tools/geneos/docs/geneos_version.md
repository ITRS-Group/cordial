# `geneos version`

The `version` command shows program version details.

With the `--debug`/`-d` option it will also output build information which may be useful when reporting issues or to check for suspected problems in build dependencies.

## Usage

```text
geneos version
```

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
  -t, --toolkit[=true|false]      toolkit formatted CSV output
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
