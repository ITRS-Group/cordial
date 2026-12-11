# `geneos ac2`

An `ac2` component is an instance of the Geneos Active Console, the Geneos desktop application.

The Active Console is started in the installed package directory and uses the instance working directory as its AC user directory, where it writes its configuration and temporary files, through the default `options` below. The environment variables `DISPLAY`, `XAUTHORITY` and `TEMP` are passed to it, if they are set, as the Active Console on Linux does not work without them, and `_JAVA_OPTIONS` is set to `-Dawt.useSystemAAFontSettings=lcd`.

Active Console instances are not started by `geneos start` unless they are named, as `autostart` defaults to `false`; for example `geneos start ac2 NAME`. They can also be managed on Windows using `geneos.exe`. Active Console instances cannot be reloaded or rebuilt by `geneos`.

The Active Console reads its startup settings from the `ActiveConsole.gci` file in the installed package directory, so they apply to every instance that uses that package version. The Active Console documentation does not describe a way to select a different file for each instance, and so `geneos` does not provide one. See the "Startup settings" page of the Active Console documentation for the settings that the file can hold.

## Installing and Updating

Install the package for the Active Console component with `geneos package install ac2` and move instances to the latest installed version with `geneos package update ac2`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The Active Console instance configuration is stored in the instance configuration file `ac2.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7040-`, the default `logfile` is `ActiveConsole.log` and the default `binary` is `ActiveConsole`. On Windows the default `binary` is `ActiveConsole.exe`.

The parameters described below are specific to the Active Console component.

* `options` (Default: `-wsp` followed by the instance home directory)

  The command line options passed to the Active Console. The default, `-wsp`, sets the AC user directory to the instance working directory.

* `autostart` (Default: `false`)

  Active Console instances are not started by `geneos start` unless the type and name are given.

## Auditing

Actions on `ac2` instances are recorded in the instance audit log, `ac2-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos ac2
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
