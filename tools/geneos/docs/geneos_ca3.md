# `geneos ca3`

A `ca3` component is an instance of an unmanaged Collection Agent, which is a Collection Agent that is not run as part of a Netprobe. It is a Java application that uses the standard Netprobe installation package and needs Java 17 installed. Netprobe releases after 7.1 require Java 21. The component can also be referred to as `collection-agent`, `ca3s` or `collector`.

A new `ca3` instance is created using the package configuration files, `collection-agent.yml` and `logback.xml`, from the `collection_agent` directory of the installed package on the instance's host. These files are not replaced if they are changed, so edit them in the instance working directory and restart the instance. `geneos` cannot reload or rebuild a Collection Agent.

## Installing and Updating

Install the package for the Collection Agent component with `geneos package install netprobe` and move instances to the latest installed version with `geneos package update netprobe`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads. The `ca3` component uses the standard Netprobe package.

## Configuration

The Collection Agent instance configuration, as opposed to the runtime configuration of the Collection Agent, is stored in the instance configuration file `ca3.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `9137-`, the default `logfile` is `collection-agent.log` and the default `binary` is `java`. The default `program` is `/usr/bin/java` and the default `logdir` is the instance working directory.

The parameters described below are specific to the Collection Agent component.

* `port` (Default: First available from `9137-`)

  The TCP reporter port, unless `tcp-reporter-port` is set. It is passed to the Collection Agent as the environment variable `TCP_REPORTER_PORT`.

* `tcp-reporter-port` (Default: The value of `port`)

  Overrides the TCP reporter port, which is otherwise the instance `port`.

* `health-check-port` (Default: `9136`)

  The health check port, passed to the Collection Agent as `HEALTH_CHECK_PORT`. Set a different value for each instance on a host.

* `setup` (Default: `${config:home}/collection-agent.yml`)

  The Collection Agent configuration file, which is passed to the Java main class. This parameter was previously named `config`.

* `plugins` (Default: `${config:install}/${config:version}/collection_agent/plugins`)

  The Collection Agent plugin directory, passed as `CA_PLUGIN_DIR`. The default is in the installed package and not in the instance working directory.

* `hostname` (Default: The host name of the server)

  The `HOSTNAME` environment variable is set to this value when the Collection Agent is started. If the host name is not known then `localhost` is used.

* `xms` and `xmx` (Default: `512m`)

  The initial and maximum Java heap sizes. These parameters were previously named `minheap` and `maxheap`. A leading `-Xms` or `-Xmx` is allowed and is removed.

## Auditing

Actions on `ca3` instances are recorded in the instance audit log, `ca3-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos ca3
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
