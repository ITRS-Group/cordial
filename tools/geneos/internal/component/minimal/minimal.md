A `minimal` component is an instance of a Geneos Netprobe without a Collection Agent and the associated plugins. The component can also be referred to as `netprobe-mini`, `netprobe-minimal` or `mini-netprobe`.

If you will not be using the Collection Agent then this can save about 300MB per download of the release file as well as substantial disk space for the unarchived binaries.

An instance of this package can instead be created as a `netprobe`, `san` or `floating` component, by prefixing the instance name with `minimal:`. See `geneos help netprobe` for details.

## Installing and Updating

Install the package for the Minimal Netprobe component with `geneos package install minimal` and move instances to the latest installed version with `geneos package update minimal`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The Minimal Netprobe instance configuration is stored in the instance configuration file `minimal.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

An `fkm` directory is created in the instance working directory when the instance is created.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `7036,7100-`, the default `logfile` is `minimal.log` and the default `binary` is `netprobe.OS_64`. The `binary` has a `.exe` suffix on Windows, and `OS` is `linux` or `windows`.

The parameters described below are specific to the Minimal Netprobe component.

* `secureport` (Default: Unset)

  A separate port for TLS connections, passed to the Netprobe as `-secure-port`. When it is set, and the instance has a certificate (the `tls.certificate` parameter), the Netprobe listens for plain connections on `port` and for TLS connections on `secureport`, in the same process. This is for setups where some clients cannot use TLS, for example a Gateway that only connects with TLS and an integration that pushes data to an API sampler without TLS. Without `secureport` the certificate makes the `port` listener secure, using the legacy `-secure` option. The certificate is still managed with the `geneos tls` commands. `secureport` must be different from `port`. The `-secure-port` option is in Netprobe releases 7.12.0 and later. For an older release, or if the release cannot be determined, `secureport` is ignored, a warning is logged and `-secure` is used on `port` as before. It is also ignored if the instance has no certificate.

* `listenip` (Default: Unset)

  The IP address to listen on, which is passed to the Netprobe as `-listenip`. If not set then the Netprobe listens on all available interfaces.

## Auditing

Actions on `minimal` instances are recorded in the instance audit log, `minimal-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.
