# `geneos list`

List details of matching instances. This command can also be run using the common alias of `ls`.

As for other commands if a `TYPE` is not given all `TYPE`s are included and if no `NAME` is given all instances for `TYPE` are included. Unless `NAME` is given in the format `NAME@HOST` then instances from all hosts are considered. The host can also be controlled using the `--host`/`-H` global option.

The default output is a table format intended for humans but this can be changed to CSV format using the `--csv`/`-c` flag or JSON with the `--json`/`-j` or `--pretty`/`-i` options, the latter option formatting the output over multiple, indented lines. There is also a `--toolkit/-t` output format which produces CSV formatted data suitable for consumption by a Geneos Toolkit plugin.

In plain, table output, format the Flags column contains:

  * `A` - Auto Start
  * `D` - Disabled
  * `P` - Protected
  * `R` - Running
  * `T` - TLS enabled

In other output formats each flag gets it's own column or field.

## Usage

```text
geneos list [flags] [TYPE] [NAME...]
```

### Options

```text
  -c, --csv[=true|false]          Output CSV
  -j, --json[=true|false]         Output JSON
  -i, --pretty[=true|false]       Output indented JSON
  -t, --toolkit[=true|false]      Output Toolkit formatted CSV
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
