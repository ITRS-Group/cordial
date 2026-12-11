# `geneos sso-agent`

An `sso-agent` component is an instance of the Geneos SSO Agent to provide Single-Sign On authentication to other Geneos components.

The sso-agent requires Java to be installed and by default looks for `/usr/bin/java`. To use a different Java runtime, set the `program` parameter for the instance using `geneos set sso-agent NAME program=/path/to/java` before starting the instance. This can also be set during the `add` and `deploy` commands.

If you already have a stand-alone instance of the SSO Agent and want to bring it under the control of the `geneos` program you can do something like this:

```bash
$ geneos deploy sso-agent --import /path/to/existing/sso-agent/conf --username email@example.com
Password:
```

This will download and install the latest SSO Agent install package from the ITRS download site using the credentials `email@example.com` and prompting you for your password. The `--import` option pulls in the existing configuration files (including the keystore/trust store) from the path given. Be careful to not end the path in a `/`.

Once this is done you can start the `sso-agent` instance and it should continue working like the original, but under the management of the `geneos` command.

To deploy a new `sso-agent` instance, use the same command but leave out the `--import ...` arguments. Then you have to edit the `conf/sso-agent.conf` file in the instance directory (`geneos ls` to see the paths or `geneos home sso-agent NAME` to get just the specific path) to set the correct listening port and other mandatory parameters. Use `geneos rebuild sso-agent NAME` to regenerate other files after editing `sso-agent.conf`.

>[!NOTE]
>Even though the commands above tell you it has added an instance with a specific port number, the actual listening port is set in the `conf/sso-agent.conf` file and must be updated by hand. `geneos` will not change the actual component configuration file automatically.

The sso-agent trust store and key store files (normally the same file) are initialised during deployment and if you have configured TLS then the instance certificate and private key are added to the files as well as a freshly created `ssokey` for the process to sign the authentication tokens.

With `--insecure`, no TLS certificate is created or required during rebuilds. The `ssokey` used to sign authentication tokens is still maintained.

If you change the `ssl_alias`, or the instance certificate or key, then any command that rebuilds the instance configuration will also update the keystore and truststore files, keeping any other entries they contain. An existing keystore or truststore that cannot be read, for example because the password in `conf/sso-agent.conf` does not match the file or the file is corrupt, is reported as an error and is never replaced; only a missing or empty file is created new. To change a password, change it in the files themselves (for example with `keytool -storepasswd`) as well as in `conf/sso-agent.conf`.

As documented in the official SSO Agent documentation, you can use environment variables instead of clear-text passwords in the `conf/sso-agent.conf` file. The `geneos` program will use the `ITRS_SSO_KEYSTORE_PW` and `ITRS_SSO_TRUSTSTORE_PW` environment variables if they are set in the instance configuration when building the keystore and truststore files, respectively. You can set AES256 encoded values in the instance configuration using `geneos set sso-agent NAME --secureenv ITRS_SSO_KEYSTORE_PW` (or `ITRS_SSO_TRUSTSTORE_PW`) and be prompted for the password. In this case you must comment out the `password` fields in the `conf/sso-agent.conf` file. Other supported variables are passed to the sso-agent in it's starting environment, but are not specially interpreted by `geneos`.

## Installing and Updating

Install the package for the SSO Agent component with `geneos package install sso-agent` and move instances to the latest installed version with `geneos package update sso-agent`. See `geneos help package install` and `geneos help package update` for the options, and the credentials needed, for downloads.

## Configuration

The SSO Agent instance configuration, as opposed to the runtime configuration of the SSO Agent, is stored in the instance configuration file `sso-agent.json` in the instance working directory, which is shown by `geneos list`. This file is created with the instance and updated when the `geneos set` and `geneos unset` commands are used to change parameters. It should not be edited directly, so use the `geneos set` and `geneos unset` commands to change the configuration parameters.

Note: In a future `cordial` release the configuration file may move to a YAML format for better readability but the JSON format would continue to be supported for backwards compatibility.

### Instance Parameters

For general instance parameters, applicable to all component types, please see the documentation for the `geneos set` command, i.e. `geneos help set`.

For this component the default `port` is the first free port in the range `1180-`, the default `logfile` is `sso-agent.log` and the default `binary` is `java`. The default `logdir` is `logs`, relative to the instance working directory, and the default `program` is `/usr/bin/java`.

The parameters described below are specific to the SSO Agent component.

* `port` (Default: First available from `1180-`)

  Only the default port is set by `geneos`. The port the SSO Agent actually listens on is set in the `conf/sso-agent.conf` file.

* `ssokeypath` (Default: `${config:home}/ssokey.pem`)

  The file that holds the key used to sign authentication tokens. It is created, and maintained, by `geneos` when the instance is rebuilt.

* `java-options` (Default: Empty)

  Additional Java options, separated by spaces, which are added to the command line.

## Auditing

Actions on `sso-agent` instances are recorded in the instance audit log, `sso-agent-audit.log` in the instance working directory, and in the global audit log. The records, and the `audit.file`, `audit.max-size`, `audit.max-age`, `audit.max-backups` and `audit.compression` settings that control the instance audit log, are described in `geneos help audit`.

## Usage

```text
geneos sso-agent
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
