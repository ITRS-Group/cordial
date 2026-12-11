# `geneos floating`

A `floating` component is an instance of a [Geneos Netprobe](https://docs.itrsgroup.com/docs/geneos/current/collection/netprobe/introduction/netprobe-overview/index.html) running as a Floating Netprobe, which connects out to one or more Gateways instead of waiting for a Gateway to connect to it. The component can also be referred to as `float`.

Other component types that represent specific flavours of Netprobe, e.g. `fa2` for the FIX Analyser Netprobe or `minimal` for the non-Collection Agent enabled Netprobe, can also be configured as a `floating` component. Do this when adding a `floating` component by prefixing the instance name with the package type, e.g. `fa2:faFloat1` or `minimal:minFloat1`. The `pkgtype` (see below) is then set to the prefix.

## Installing and Updating

Install the package for the Floating Netprobe component with `geneos package install netprobe` and move instances to the latest installed version with `geneos package update netprobe`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads. The `floating` component uses the standard Netprobe package, or the `minimal` or `fa2` packages, depending on `pkgtype`.

## Configuration

The Floating Netprobe instance configuration, as opposed to the runtime configuration of the Netprobe, is stored in the instance configuration file `floating.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

When the instance is created an `fkm` directory is created in the instance working directory and a Netprobe setup file, `netprobe.setup.xml`, is built from a template. By default the file is rebuilt, by `geneos rebuild` and when `geneos set` changes a parameter, and so should not be edited by hand.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7036,7100-`, the default `logfile` is `floating.log` and the default `binary` is `netprobe.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`; for an `fa2` package type it is `fix-analyser2-netprobe`.

The parameters described below are specific to the Floating Netprobe component.

* `pkgtype` (Default: `netprobe`)

  The package type for this instance. This is used to determine the kind of Netprobe. To select the `pkgtype` when creating a `floating` instance you name the instance with a prefix like this: `fa2:faFloat1` or `minimal:minFloat1`. The `pkgtype` is then set to the prefix, e.g. `fa2` or `minimal`, which are currently the only valid alternatives to `netprobe`, which is the default.

  It should not be changed after the instance is created.

* `floatingname` (Default: Instance Name)

  The name that the Floating Netprobe presents to the Gateway. This is used in the default template as the probe name.

* `setup` (Default: `${config:home}/netprobe.setup.xml`)

  The Floating Netprobe setup file, which is passed to the Netprobe with `-setup`. This is generated from the template file defined in `config.template` when `geneos rebuild` is run. It can be edited manually but any changes will be lost the next time it is rebuilt. Either set `config.rebuild` to `never`, change the template, or use the `geneos set` command to change configuration parameters that are used in the template.

* `listenip` (Default: `none`)

  The IP address for the Floating Netprobe to listen on, passed to the Netprobe as `-listenip`. Normally a Floating Netprobe does not listen for incoming connections, so the default is `none` to stop the process from opening a listening port.

### Configuration Parameters for `geneos rebuild`

The following parameters control how, and if, the setup file is rebuilt automatically and which template to use:

* `config.rebuild` (Default: `always`)

  The `rebuild` parameter controls how the instance responds to the `geneos rebuild` command, and to changes made with `geneos set` and `geneos unset`. With the default, `always`, the setup file is rebuilt every time. `initial` only builds the file when the instance is created and `never` stops the file being rebuilt.

* `config.template` (Default: `floating.setup.xml.gotmpl`)

  The `template` parameter controls which template file is used to build the setup file. The default template is in the `netprobe/templates` directory and is written there by `geneos init templates`.

The following structured parameter is used in the default `floating.setup.xml.gotmpl` template and so can be set to control the content of the generated setup file. If you change the template then it may not be used.

* `gateways` (Default: Empty)

  The list of Gateway instances that this Floating Netprobe will attempt to connect to. When setting these values the format is `HOSTNAME:PORT`. If the Floating Netprobe is configured to support TLS then the connection to the Gateway(s) will be set to use if any of the following are true:

  * A `tls.secure` parameter is set to `true`.

  * A `tls.ca-bundle` is specified.

  * A `tls.verify` parameter is set to `true`.

  * A `certchain` is specified.
  

## Auditing

Actions on `floating` instances are recorded in the instance audit log, `floating-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos floating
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
