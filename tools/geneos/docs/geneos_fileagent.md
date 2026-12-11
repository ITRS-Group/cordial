# `geneos fileagent`

A `fileagent` component is an instance of the File Agent used with Fix Analyser 2. The component can also be referred to as `fileagents` or `file-agent`.

The File Agent is a small agent used to relay files from one system to a Geneos Netprobe. Normally deployed with Fix Analyser 2, this allows high volume logs to be sent off-host for further processing with minimal impact on the main system, which tends to be sensitive to load.

TLS parameters are only passed to the File Agent for releases 6.6.0 and later.

## Installing and Updating

Install the package for the File Agent component with `geneos package install fileagent` and move instances to the latest installed version with `geneos package update fileagent`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The File Agent instance configuration is stored in the instance configuration file `fileagent.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7030,7100-`, the default `logfile` is `fileagent.log` and the default `binary` is `agent.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`.

The File Agent component has no parameters other than those applicable to all components.

## Auditing

Actions on `fileagent` instances are recorded in the instance audit log, `fileagent-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos fileagent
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
