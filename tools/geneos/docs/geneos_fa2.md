# `geneos fa2`

An `fa2` component is an instance of the Geneos Fix Analyser 2 Netprobe, the flavour of Netprobe used to monitor FIX messages with Fix Analyser 2. It uses its own package and the `fix-analyser2-netprobe` program. The component can also be referred to as `fixanalyser` or `fixanalyzer`.

An instance of this package can instead be created as a `netprobe` component, by prefixing the instance name with `fa2:`, which makes it easier to manage together with other Netprobes. See `geneos help netprobe` for details. The File Agent used with Fix Analyser 2 is the separate `fileagent` component.

## Installing and Updating

Install the package for the Fix Analyser 2 Netprobe component with `geneos package install fa2` and move instances to the latest installed version with `geneos package update fa2`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The Fix Analyser 2 Netprobe instance configuration is stored in the instance configuration file `fa2.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7030,7100-`, the default `logfile` is `fa2.log` and the default `binary` is `fix-analyser2-netprobe.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`.

The Fix Analyser 2 Netprobe component has no parameters other than those applicable to all components.

## Auditing

Actions on `fa2` instances are recorded in the instance audit log, `fa2-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos fa2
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

* [geneos](geneos.md)	 - Take control of your Geneos environments
