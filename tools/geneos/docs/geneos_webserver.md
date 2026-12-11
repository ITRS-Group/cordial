# `geneos webserver`

A `webserver` component is an instance of the Geneos Web Dashboard Server.

A new `webserver` instance is created using local package configuration files, therefore the same package version must be installed locally as on any remote host.

`geneos` will manage TLS certificates for the webserver instance. When you create a new instance, assuming your Geneos installation has TLS initialised, a new certificate and private key will be created as for other component types but these will also then be added to the Java keystore referenced in the `config/security.properties` file. If you replace or renew the instance certificate or private key you should then use the `geneos rebuild webserver NAME` command to rebuild the keystore file. If you change the `security.properties` file you may need to manually delete the (old) keystore file before running `rebuild`.

If you use `geneos deploy webserver` you can also provide an externally generated certificate bundle without having to initialise TLS for other components.

With `--insecure`, certificate creation is skipped. When no instance certificate is configured, rebuilds skip TLS keystore and truststore updates, and the webserver can start over HTTP without a keystore.

The Web Dashboard Server is a Java application that is started using the Java runtime in the installed package, and it cannot be reloaded by `geneos`. When an instance is created its `config` directory, including a minimal `config.xml`, is copied from the package and a `webapps` directory is created in the instance working directory.

## Installing and Updating

Install the package for the Web Dashboard component with `geneos package install webserver` and move instances to the latest installed version with `geneos package update webserver`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The Web Dashboard instance configuration, as opposed to the runtime configuration of the Web Dashboard Server, is stored in the instance configuration file `webserver.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `8443,8080-`, the default `logfile` is `WebDashboard.log` and the default `binary` is `java`. The default `logdir` is `logs`, relative to the instance working directory, and the default `program` is the `JRE/bin/java` in the installed package.

The parameters described below are specific to the Web Dashboard component.

* `port` (Default: First available from `8443,8080-`)

  The port that the Web Dashboard Server listens on, which is passed with `-port` and is also written to the `port` setting in the `config/security.properties` file when the instance is rebuilt.

* `maxmem` (Default: `1024m`)

  The maximum Java heap size, passed as `-Xmx`.

* `valid-host-header` (Default: `.*`)

  A regular expression that the `Host` header of incoming requests must match, passed as `-Dvalid.host.header`. The default accepts any value.

* `java-options` (Default: Empty)

  Additional Java options, separated by spaces, which are added to the command line.

* `tls.truststore` (Default: The CA bundle as a Java trust store, in the `tls` directory of the Geneos installation)

  The trust store written to `config/security.properties` by `geneos rebuild`. The trust store password is `tls.truststore-password`, which defaults to `changeit`.

## Auditing

Actions on `webserver` instances are recorded in the instance audit log, `webserver-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos webserver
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
