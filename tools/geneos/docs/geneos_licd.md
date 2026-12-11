# `geneos licd`

A `licd` component is an instance of a Geneos License Daemon. There can only be one running `licd` per system.

## Installing and Updating

Install the package for the License Daemon component with `geneos package install licd` and move instances to the latest installed version with `geneos package update licd`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Licence File

When creating the `licd` instance you should import a valid licence file. This is normally supplied by the ITRS Support team named as `HOSTID.lic`, where `HOSTID` is the output of the `hostid` command on the system where the `licd` instance will be running. In the general case, the License Daemon would normally be installed on the standby servers for Geneos deployments where there are primary/standby Gateway configured. In larger environments, the `licd` instance may be installed on a dedicated server to manage licences for multiple Geneos deployments.

If you are using `geneos init all` for a new server that will host the `licd` instance, use the `--licence`/`-L` option with the path to the file and it will be copied into the instance directory with the correct `geneos.lic` file name. If you create the `licd` instance with either `geneos deploy` or `geneos add` then you should use the `--import`/`-I` option but you must specify the destination file name like this: `geneos deploy ... --import geneos.lic=/path/to/HOSTID.lic` or `geneos add ... --import geneos.lic=/path/to/HOSTID.lic`. The `geneos.lic` file is the only licence file that the `licd` instance will use.

To update the licence file for an instance, use the `geneos import` command similar to the above but without the flag, e.g. `geneos import geneos.lic=/path/to/HOSTID.lic`. The `geneos.lic` file will be replaced with the new file but the `licd` instance will not be restarted automatically, so you must also `geneos restart licd` to complete to update.

## Configuration

The License Daemon instance configuration is stored in the instance configuration file `licd.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7041,7100-`, the default `logfile` is `licd.log` and the default `binary` is `licd.linux_64`.

The License Daemon component has no parameters other than those applicable to all components.

## Auditing

Actions on `licd` instances are recorded in the instance audit log, `licd-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos licd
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
