# `geneos md-gateway`

An `md-gateway` component is an instance of the ITRS Market Data Gateway, a Java application that `geneos` installs and manages. It can also be referred to as `mdgateway` or `mdgw`.

Two kinds of version are mentioned in this document and they are not related. A *package version* is the version of the `md-gateway` software itself, for example `1.0.0`, and is part of the package archive's name. A *Cordial version*, for example v1.30.1, is the version of the `geneos` program, and the rest of Cordial, that manages the instance.

The process is started using the JDK bundled in the package (`jdk/bin/java`) and the instance's own YAML configuration file. To use a different Java runtime, set `program`. Heap sizes are set with `xms` and `xmx` (both default to `512m`) and any other JVM options with `java-options`.

The listening port used by the application is defined in the YAML configuration file, not by `geneos`. The `port` parameter, which is allocated from the `md-gateway.ports` range (default `18000-`), is only used by `geneos` to keep instances unique and is the port shown by `geneos list`.

The application cannot be reloaded or rebuilt by `geneos`. After any change, restart the instance.

## Package Variants

md-gateway packages are built, and published to Nexus, as *package variants*. A variant is a short, lower-case name, typically the exchange that the package is built for, that is part of the name of every package archive and Nexus artifact:

```text
md-gateway-EXCH-1.0.0-linux-x64.tar.gz
```

In the examples in this document `EXCH` stands for the variant name. A variant name starts with a letter and only contains letters and digits; it is not case sensitive.

> [!IMPORTANT]
> Only variants are published to Nexus (`--nexus`/`-N`) and Nexus Snapshots (`--snapshots`/`-S`). Trying to install a package without a variant, for example `geneos package install -N md-gateway`, fails. Always give the type as `md-gateway-EXCH`.

To select a variant, give `geneos package install` and `geneos package update` the type `md-gateway-EXCH` instead of `md-gateway`:

```bash
# install the latest package version of the variant from Nexus, and make it the active_prod package
geneos package install -N md-gateway-EXCH --update

# the same, from Nexus Snapshots (pre-release packages), where -S implies -N
geneos package install -S md-gateway-EXCH --update

# install only the packages for the variant that are in a local directory
geneos package install md-gateway-EXCH ./downloads/

# make the latest installed package version of the variant the active_prod package
geneos package update md-gateway-EXCH
```

How variants are handled:

* A variant is only used by `geneos package install` and `geneos package update`. Instances are always `md-gateway` instances, whichever variant they run, and every other command uses `md-gateway`. This includes `geneos deploy` and `geneos init`, which cannot download a variant, so install the variant first, or give `deploy` a local package archive with `--archive`/`-A`.

* Only package archives, URLs and Nexus artifacts for the variant are used. Archives for other variants in the same directory are ignored, and the Nexus artifact is `md-gateway-EXCH`.

* A variant is installed in `packages/md-gateway/` with the variant added to the package version, for example `1.0.0+EXCH`, so variants with the same package version do not collide. Each distinct snapshot timestamp is installed as its own package version.

* `geneos package update md-gateway-EXCH`, and `geneos package install ... --update`, only consider the package versions of that variant when choosing the latest.

* If the type is given as `md-gateway` with no variant, a directory of local archives is searched without regard to variant and the last matching archive, in name order, is installed. This may be an archive for a different variant than the one you want, so always give the variant.

Variants require Cordial v1.30.1 or later (v1.30.0 was withdrawn). With earlier Cordial versions, rename the archive to put the variant after the package version, for example `md-gateway-1.0.0-EXCH-linux-x64.tar.gz`, which installs into the same `1.0.0+EXCH` directory. Later Cordial versions also accept the renamed archive.

## Installing and Updating Packages

The `md-gateway` package is not available from the ITRS download site. Install a variant from Nexus or a package archive from a local file or directory.

### From Nexus

```bash
geneos package install -N md-gateway-EXCH --update
```

Nexus requires credentials, which you can store with `geneos login` or supply with `--username`/`-u`. The download is always the `linux-x64` `tar.gz` archive. Use `--version`/`-V` to select a package version instead of the latest, and `-S` instead of `-N` to download pre-release packages from Nexus Snapshots.

With `--update` the `active_prod` base link, or the base link given with `--base`/`-b`, is changed to the new package version and every unprotected instance that uses it is stopped and started again. Without `--update` the package is installed and only a base link that does not yet exist is created.

### From local archives

```bash
geneos package install md-gateway-EXCH ./md-gateway-EXCH-1.0.0-linux-x64.tar.gz
```

These archive names are recognised without `--override`, including Maven snapshots:

```text
md-gateway-1.0.0.tar.gz
md-gateway-1.0.0-SNAPSHOT-linux-x64.tar.gz
md-gateway-1.0.0-20260826.031023-95-linux-x64.tar.gz
md-gateway-EXCH-1.0.0-20261030.041812-1-linux-x64.tar.gz
```

Use `--override md-gateway:VERSION` only if the file name is not recognised. Limit installation to a remote host with `-H HOST`; the archive path is always local.

### Selecting the package for an instance

By default an instance uses the package that the `active_prod` base link points to. This link is shared by all variants, so on a host that runs more than one variant, give each variant its own base link and tie instances to that:

```bash
geneos package install -N md-gateway-EXCH --base active_EXCH --update
geneos deploy md-gateway NAME --base active_EXCH --import md-gateway.yaml=./NAME.yaml
```

The base link can be changed later with `geneos set md-gateway NAME version=active_EXCH`. To tie an instance to one exact package version, use that version instead, for example `geneos set md-gateway NAME version=1.0.0+EXCH`.

## Package Contents

Install the package archive as shipped, in `.tar.gz` or `.zip` format. A wrapping top-level directory is removed on installation. After installation the package contains:

```text
lib/md-gateway.jar
plugins/*.jar
jdk/bin/java
config/md-gateway.yaml
config/logback.xml
```

The package also contains `geneos/md-gateway-rules.xml`, for use as a Geneos Gateway include. It is not used by this component.

## Configuration

The instance configuration, as opposed to the YAML configuration of the application, is stored in the instance configuration file `md-gateway.json` in the instance working directory, which is shown by `geneos list`. This file should not be edited directly. Use the `geneos set` and `geneos unset` commands to change the configuration parameters.

### YAML Configuration File

Each instance uses the YAML file `md-gateway.yaml` in the instance working directory. If the file does not exist when the instance is created then it is copied from the package's `config/md-gateway.yaml`. To supply your own file, import it when creating the instance:

```bash
geneos add md-gateway prod1 --import md-gateway.yaml=./prod1.yaml --start
```

Or install a package and create the instance in one step:

```bash
geneos deploy md-gateway prod1 --archive ./md-gateway-EXCH-1.0.0-linux-x64.tar.gz --import md-gateway.yaml=./prod1.yaml --log
```

To replace the YAML file later, and use it:

```bash
geneos import md-gateway prod1 md-gateway.yaml=./prod1-v2.yaml
geneos restart md-gateway prod1
```

The previous file is kept in the instance working directory with a timestamp and a `.old` suffix. The application does not reload its YAML file on a signal, so restart the instance after every change.

### TLS Certificates

Unless you use `--insecure`, or supply an instance certificate bundle, `geneos add` and `geneos deploy` create a certificate and private key for the instance, as `md-gateway.pem` and `md-gateway.key` in the instance working directory, and set the parameters `tls.certificate`, `tls.privatekey` and `tls.ca-bundle`. These files are not passed to the application or written into its YAML configuration file, so refer to their paths in the YAML file where it needs them. Use the `geneos tls` commands to inspect, renew or replace the certificate.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

The parameters described below are specific to the MD Gateway component.

* `port` (Default: the first free port in the `md-gateway.ports` range, which is `18000-` unless changed with `geneos config set`)

  Only used to keep instances unique. The port the application listens on is set in the YAML configuration file.

* `setup` (Default: `${config:home}/md-gateway.yaml`)

  The path of the YAML configuration file, which is passed to the Java main class as its only argument.

* `jar` (Default: `lib/md-gateway.jar`)

  The path of the application jar, relative to the package directory in use.

* `main-class` (Default: `com.itrsgroup.mdgateway.Main`)

  The Java main class to run.

* `program` (Default: the bundled `jdk/bin/java` in the package in use)

  The Java runtime to use. The environment variable `JAVA_HOME` is set to the `jdk` directory in the package, whatever the value of `program`.

* `logback` (Default: the package's `config/logback.xml`)

  The logback configuration file, passed to the application with `-Dlogback.configurationFile`. If it is set to an empty string then the option is not passed.

* `logfile` (Default: `md-gateway.log`)

  The application's log file, which is the file followed by `geneos logs`, relative to the instance working directory.

* `xms` and `xmx` (Default: `512m`)

  The initial and maximum JVM heap sizes. A leading `-Xms` or `-Xmx` is allowed and is removed.

* `java-options` (Default: Empty)

  Additional JVM options, separated by spaces, which are added after the options that `geneos` always sets: `--enable-native-access=ALL-UNNAMED`, `-Djava.net.preferIPv4Stack=true`, `-XX:+UseG1GC` and `-Dapp.home=` with the instance working directory.

* `version` (Default: `active_prod`)

  The base link, or exact package version, to use. See "Selecting the package for an instance", above.

## Auditing

`geneos` records actions on an instance in an audit log, as JSON with one record on each line. These records are written by `geneos` and not by the application, which writes its own log. Use `geneos logs --audit`/`-A` to show the audit log, instead of the application's log.

A local instance writes to its own audit log, `md-gateway-audit.log` in the instance working directory. A remote instance does not write an instance audit log and is only recorded in the global audit log (default `${GENEOS_HOME}/audit/audit.log`).

The audit log is rotated and managed using these parameters, each of which defaults to the global setting of the same name, if set, and then to the value shown:

* `audit.file` (Default: `md-gateway-audit.log`)

  The path of the audit log, relative to the instance working directory.

* `audit.max-size` (Default: `10`)

  The size, in MiB, at which the log is rotated.

* `audit.max-age` (Default: `30`)

  The number of days to keep rotated logs.

* `audit.max-backups` (Default: `5`)

  The number of rotated logs to keep.

* `audit.compression` (Default: `gzip`)

  The compression of rotated logs, one of `gzip`, `zstd` or `none`.

Every record has a `timestamp`, an `action`, a `command_id`, which is the same for all the records written by one run of a `geneos` command, the `username` that ran the command and an `instance` with the `component`, `name` and `host` of the instance. If the login name is different to the username, for example when using `sudo`, then it is recorded as `login`. The `result` is `success` or the error. Sensitive values are redacted. The other fields depend on the action:

| Action | Other fields |
| ------ | ------------ |
| `add` | `port`. Also preceded by an `import` record if the YAML file was copied from the package. |
| `import` | `source` and `file`, only when the file is the instance's YAML file. `file` alone when the file is copied from the package. |
| `set` | The names, never the values, of what was set, in `params`, `secure`, `envs`, `secureenvs`, `attributes`, `gateways`, `types`, `includes` and `variables`. |
| `start` | `commandline` and `pid`. |
| `stop` | `pid`. Only recorded if the instance was running. |
| `restart` | `oldPid` and `newPid`. |
| `update` | `version` and `base`. Only recorded for instances that were running and were restarted by `geneos package install --update` or `geneos package update`. |
| `enable`, `disable` | None. |

Some commands also write a record with the command, for example `geneos set`, as the `action` and no other fields, in addition to any record above.

```json
{"timestamp":"2026-12-03T13:34:35+11:00","action":"import","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","file":"md-gateway.yaml"}
{"timestamp":"2026-12-03T13:34:35+11:00","action":"add","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","port":18000}
{"timestamp":"2026-12-03T13:34:48+11:00","action":"set","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","params":["xms","xmx"]}
{"timestamp":"2026-12-03T13:34:48+11:00","action":"geneos set","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success"}
{"timestamp":"2026-12-03T13:40:00+11:00","action":"start","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","commandline":"/path/to/java ...","pid":12345}
{"timestamp":"2026-12-03T13:46:00+11:00","action":"restart","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","oldPid":12345,"newPid":12346}
{"timestamp":"2026-12-03T14:00:00+11:00","action":"update","command_id":"<uuid>","username":"jenkins","instance":{"component":"md-gateway","name":"prod1","host":"server1"},"result":"success","version":"1.0.0+EXCH","base":"active_EXCH"}
```

Filter records using `jq` on the `action` field, for example `jq 'select(.action == "start")' /path/to/instance/md-gateway-audit.log`, where the instance working directory is shown by `geneos list`.

## Usage

```text
geneos md-gateway
```

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
