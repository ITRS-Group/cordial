# `geneos router`

A `netprobe-router` component is an instance of the Geneos Netprobe Router. The component can also be referred to as `router` or `netproberouter`; the help for it is `geneos help router`.

The Netprobe Router is a Java application, started with the Java runtime given by `program`, which defaults to `/usr/bin/java`. It cannot be reloaded by `geneos`.

## Installing and Updating

Install the package for the Netprobe Router component with `geneos package install netprobe-router` and move instances to the latest installed version with `geneos package update netprobe-router`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads. The package is a `zip` archive. The type can also be given as `router`.

## Configuration

The Netprobe Router instance configuration, as opposed to the runtime configuration of the Netprobe Router, is stored in the instance configuration file `netprobe-router.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Initial Setup

The Netprobe Router is created with a default configuration file based on a template embedded in `geneos`. If you have upgraded `geneos` from an earlier release you can extract this template (and update others) using the `geneos init templates` command. The default template is derived from the example in the `one-to-one` directory of the Netprobe Router package. The `logback.xml` file from the same example is copied from the package into the instance working directory when the instance is created.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `4317,4319-`, the default `logfile` is `netprobe-router.log` and the default `binary` is `java`. The default `logdir` is `logs`, relative to the instance working directory, and the default `program` is `/usr/bin/java`.

The parameters described below are specific to the Netprobe Router component.

* `port` (Default: `4317`)

  The default port that the Netprobe Router listens on for incoming data streams. This is passed as the environment variable `COLLECTOR_PORT` and is used in the default template. In future releases this may be supported as a list of ports.

* `router-name` (Default: Instance Name)

  The Netprobe Router's name, which can be different to the instance name. This is used in the default templates and passed as an environment variable `APP`.

* `reporter-host` (Default: `localhost`)

* `reporter-port` (Default: `4318`)

  The host and port to which the Netprobe Router connects to for outgoing connections. These are passed as environment variables `REPORTER_HOST` and `REPORTER_PORT` and are used in the default template. In real world configurations, there may be multiple outgoing connections and support for this may be added in future releases of Cordial.

* `hostname` (Default: The host name of the server)

  The hostname that the Netprobe Router uses to report self-monitoring metrics if they are enabled in the configuration file. This is passed as an environment variable `HOSTNAME`. If the host name is not known then `localhost` is used.

* `setup` (Default: `${config:home}/router-config.yaml`)

  The Netprobe Router configuration file, which is passed to the Java main class. This is generated from the template file defined in `config.template`, see below.

* `plugins` (Default: `${config:install}/${config:version}/plugins`)

  The plugin directory, passed as the environment variable `PLUGIN_DIR`. The default is in the installed package.

* `logback` (Default: `${config:home}/logback.xml`)

  The logback configuration file, passed with `-Dlogback.configurationFile`.

* `main-class` (Default: `com.itrsgroup.collection.ca.Main`)

  The Java main class to run.

* `xms` (Default: `512m`)

* `xmx` (Default: `1024m`)

  The initial and maximum Java heap sizes. These parameters were previously named `minheap` and `maxheap`. A leading `-Xms` or `-Xmx` is allowed and is removed.

* `java-options` (Default: Empty)

  Additional Java options, separated by spaces, which are added after the options that `geneos` sets.

### Configuration Parameters for `geneos rebuild`

The following parameters control how, and if, the configuration file is rebuilt automatically and which template to use:

* `config.rebuild` (Default: `initial`)

  The `rebuild` parameter controls how the instance responds to the `geneos rebuild` command. With the default, `initial`, the file is only built when the instance is created. `always` rebuilds it every time and `never` stops it being rebuilt.

* `config.template` (Default: `router-config.yaml.gotmpl`)

  The `template` parameter controls which template file is used to build the configuration file.

## Auditing

Actions on `netprobe-router` instances are recorded in the instance audit log, `netprobe-router-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos router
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
