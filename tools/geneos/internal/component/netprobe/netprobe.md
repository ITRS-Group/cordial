A `netprobe` component is an instance of a [Geneos Netprobe](https://docs.itrsgroup.com/docs/geneos/current/collection/netprobe/introduction/netprobe-overview/index.html), which is the primary agent used to collect data from monitored systems.

While there are other component types that represent specific flavours of Netprobe, e.g. `fa2` for the FIX Analyser Netprobe, `minimal` for the non-Collection Agent enabled Netprobe and so on, all of these kinds can also be configured as a normal `netprobe` component, to make overall management easier. On the other hand, the `san` and `floating` component types, while Netprobes, function differently and have different configuration parameters, so they must be configured using their own types.

## Installing and Updating

Install the package for the Netprobe component with `geneos package install netprobe` and move instances to the latest installed version with `geneos package update netprobe`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads. The `minimal` and `fa2` flavours have their own packages, installed with `geneos package install minimal` and `geneos package install fa2`.

## Configuration

The Netprobe instance configuration is stored in the instance configuration file `netprobe.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

An `fkm` directory is created in the instance working directory when the instance is created.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7036,7100-`, the default `logfile` is `netprobe.log` and the default `binary` is `netprobe.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`; for the `fa2` package type it is `fix-analyser2-netprobe`.

The parameters described below are specific to the Netprobe component.

* `pkgtype` (Default: `netprobe`)

  The package type for this instance. This is used to determine the kind of Netprobe. To select the `pkgtype` when creating a `netprobe` instance you name the instance with a prefix like this: `fa2:faProbe1` or `minimal:minProbe1`. The `pkgtype` is then set to the prefix, e.g. `fa2` or `minimal`, which are currently the only valid alternatives to `netprobe`. If there is no prefix in the instance name then the `pkgtype` is set to `netprobe`.

  It should not be changed after the instance is created.

* `calogfile` (Default: `collection-agent.log`)

  The file name of the Collection Agent log file, relative to the `home` directory or an absolute path. This is only used if the Collection Agent is enabled for the Netprobe. This parameter does not control the actual log file created by the Collection Agent, which is defined in a `logback.xml` file, but is used for the `geneos logs` command to locate and display the Collection Agent logs.

* `secureport` (Default: Unset)

  A separate port for TLS connections, passed to the Netprobe as `-secure-port`. When it is set, and the instance has a certificate (the `tls.certificate` parameter), the Netprobe listens for plain connections on `port` and for TLS connections on `secureport`, in the same process. This is for setups where some clients cannot use TLS, for example a Gateway that only connects with TLS and an integration that pushes data to an API sampler without TLS. Without `secureport` the certificate makes the `port` listener secure, using the legacy `-secure` option. The certificate is still managed with the `geneos tls` commands. `secureport` must be different from `port`. The `-secure-port` option is in Netprobe releases 7.12.0 and later. For an older release, or if the release cannot be determined, `secureport` is ignored, a warning is logged and `-secure` is used on `port` as before. It is also ignored if the instance has no certificate.

* `listenip` (Default: Unset)

  The IP address to listen on, which is passed to the Netprobe as `-listenip`. If not set then the Netprobe listens on all available interfaces.

* `hostname` (Default: The host name of the server)

  The `HOSTNAME` environment variable is set to this value when the Netprobe is started. If the host name is not known then `localhost` is used. It is required by the Collection Agent when self-monitoring is enabled.

## Auditing

Actions on `netprobe` instances are recorded in the instance audit log, `netprobe-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.
