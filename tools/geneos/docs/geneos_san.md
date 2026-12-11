# `geneos san`

A `san` component is an instance of a [Geneos Netprobe](https://docs.itrsgroup.com/docs/geneos/current/collection/netprobe/introduction/netprobe-overview/index.html), which is a configuration of the primary agent used to collect data from monitored systems, running in a Self-Announcing mode.

Other component types that represent specific flavours of Netprobe, e.g. `fa2` for the FIX Analyser Netprobe, `minimal` for the non-Collection Agent enabled Netprobe etc., can also be configured as a `san` component. Do this when adding a `san` component by prefixing the instance name with the package type, e.g. `fa2:faSAN1` or `minimal:minSAN1`. The `pkgtype` (see below) is then set to the prefix, e.g. `fa2` or `minimal`, which are currently the only valid alternatives to `netprobe`, the default.

## Installing and Updating

Install the package for the SAN component with `geneos package install netprobe` and move instances to the latest installed version with `geneos package update netprobe`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads. The `san` component uses the standard Netprobe package, or the `minimal` or `fa2` packages, depending on `pkgtype`.

## Configuration

The SAN instance configuration, as opposed to the runtime configuration of the Netprobe, is stored in the instance configuration file `san.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

An `fkm` directory is created in the instance working directory when the instance is created.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7036,7100-`, the default `logfile` is `san.log` and the default `binary` is `netprobe.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`; for an `fa2` package type it is `fix-analyser2-netprobe`.

The parameters described below are specific to the SAN component.

* `pkgtype` (Default: `netprobe`)

  The package type for this instance. This is used to determine the kind of Netprobe. To select the `pkgtype` when creating a `san` instance you name the instance with a prefix like this: `fa2:faSAN1` or `minimal:minSAN1`. The `pkgtype` is then set to the prefix, e.g. `fa2` or `minimal`, which are currently the only valid alternatives to `netprobe`, which is the default.

  It should not be changed after the instance is created.

* `sanname` (Default: Instance Name)

  The name that the SAN announces to the Gateway. This is used in the default template as the probe name and as the name of the default managed entity.

* `setup` (Default: `${config:home}/netprobe.setup.xml`)

  The SAN setup file. This is generated from the template file defined in `config.template` when `geneos rebuild` is run, and when `geneos set` changes a parameter. It can be edited manually but any changes will be lost the next time it is rebuilt. Either set `config.rebuild` to `never` or change the template file or use the `geneos set` command to change configuration parameters that are used in the template file.

* `calogfile` (Default: Unset)

  The file name of the Collection Agent log file, relative to the `home` directory or an absolute path. This is only used by the `geneos logs` command, to locate and display the Collection Agent log. It does not control the actual log file created by the Collection Agent, which is defined in a `logback.xml` file. It is not set by default for a SAN, and so no Collection Agent log is shown.

* `listenip` (Default: `none`)

  The IP address for the SAN process to listen on. Normally a SAN does not listen for incoming connections and so the default is `none` to stop the process from opening a listening port. It may be necessary to enable the listening port, for example to enable an API endpoint, but then the `listenip` could be set to `localhost` or a specific IP address to limit which interfaces the SAN listens on.

* `hostname` (Default: The host name of the server)

  The `HOSTNAME` environment variable is set to this value when the SAN is started. If the host name is not known then `localhost` is used. It is required by the Collection Agent when self-monitoring is enabled.

### Configuration Parameters for `geneos rebuild`

When creating a new SAN a new setup file (`netprobe.setup.xml`) is created in the instance directory and the `setup` parameter is set to point to this file.

The following parameters control how, and if, this file is rebuilt automatically and which template to use:

* `config.rebuild` (Default: `always`)

  The `rebuild` parameter controls how the instance responds to the `geneos rebuild` command, and to changes made with `geneos set` and `geneos unset`. With the default, `always`, the setup file is rebuilt every time. `initial` only builds the file when the instance is created and `never` stops the file being rebuilt.

* `config.template` (Default: `san.setup.xml.gotmpl`)

  The `template` parameter controls which template file is used to build the SAN setup file when `geneos rebuild` is run. The default template is in the `netprobe/templates` directory and is written there by `geneos init templates`.

The following structured parameters are used in the default `san.setup.xml.gotmpl` template and so can be set to control the content of the generated setup file. If you change the template then these parameters may not be used.

* `gateways` (Default: Empty)

  The list of Gateway instances that this SAN will attempt to connect to. When setting these values the format is `HOSTNAME:PORT`. If the SAN is configured to support TLS then the connection to the Gateway(s) will be set to use if any of the following are true:

  * A `tls.secure` parameter is set to `true`.

  * A `tls.ca-bundle` is specified.

  * A `tls.verify` parameter is set to `true`.

  * A `certchain` is specified.
  
* `attributes` (Default: Empty)

  Attributes are set using `--attribute`/`-a` with a value in the form `NAME=VALUE`. Note that the `NAME` is case-sensitive, unlike basic parameters. To remove an attribute use `geneos unset -a NAME`.

* `types` (Default: Empty)

  Types are set using `--type`/`-t` and are just the `NAME` of the type. The `NAME` is case-sensitive. To remove a type use `geneos unset -t NAME`.

* `variables` (Default: Empty)

  Geneos User Variables are set using `--variable`/`-v` and have the format `[TYPE]:NAME=VALUE`, where `TYPE` in this case is the type of content the variable stores. The supported variable `TYPEs` are: (`string`, `integer`, `double`, `boolean`, `activeTime`, `externalConfigFile` and `secret`). These `TYPE` names are case sensitive and so, for example, `String` is not a valid variable `TYPE`. Other types may be supported in the future. Variable `NAME` must be unique and setting a variable with the name of an existing one will overwrite not just the `VALUE` but also the `TYPE`.

  The `secret` type is specific to cordial and is used to store secrets in an encoded form. If you do not set a `VALUE` then you will be prompted for one, if you are running `geneos` from a terminal. If the `VALUE` is already encoded in expandable for, e.g. from `geneos aes password` then that will be used without change. Any other `VALUE` will be encoded using your user keyfile and later converted, for Gateway templates, to a Geneos style `stdAESPassword` using the Gateway keyfile. The `secret` type is not valid for other component types.

  Note that in all cases `NAME` is case-sensitive, unlike basic parameters. To remove a variable use `geneos unset -v NAME`.

## Auditing

Actions on `san` instances are recorded in the instance audit log, `san-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos san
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
