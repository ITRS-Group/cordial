# `geneos tls migrate`

Migrate existing Geneos TLS certificates and related files to the updated layout and naming conventions.

IMPORTANT: This command modifies existing files and configurations and does not have a "revert" or roll-back option. It is strongly recommended to back up your existing TLS files before running this command. Use the `geneos backup` command to create a backup.

Without a component TYPE or instance NAMEs specified, this command will migrate all Geneos components with TLS configurations.

The following steps are performed during migration:

1. Existing instance certificate and chain files are loaded and merged into a single PEM file. The certificates must form a chain from the instance certificate to a trust root. If the files do not include the root then the local root certificate and the roots already in the host's `ca-bundle.pem` file are tried. If no root can be found the instance is not changed; for a certificate from another CA, add its root with `geneos tls import --roots-only` and run the migration again. The trust root is written to the global `ca-bundle.pem` file. The private key is not checked during this step.

2. For Java based `sso-adapter` and `web-server` components, Java KeyStores (JKS) and TrustStores are used as the primary source of certificates and private keys. These are then converted to PEM format for consistency with other components. Existing PEM files are ignored for these components.

3. The instance parameters are updates to use the new names and the old parameters are deleted.

The instance parameters are updated as follows:

| Old Parameter         | New Parameter              | Des                                                                     |
| --------------------- | -------------------------- | ----------------------------------------------------------------------- |
| `certificate`         | `tls.certificate`         | Path to the instance certificate file                                   |
| `privatekey`          | `tls.privatekey`          | Path to the instance private key file                                   |
| `certchain`           | `tls.ca-bundle`           | Path to the CA bundle file, defaults to the global `ca-bundle.pem` file |
| `usechain`            | `tls.verify`              | If set to false then no certificate verification is performed           |
| `truststore`          | `tls.truststore`          | Path to the truststore file (for webserver only)                        |
| `truststore-password` | `tls.truststore-password` | Password for the truststore file (for webserver only)                   |
| n/a                   | `tls.minimumversion`      | Sets the minimum TLS version for connections                            |

Each component type will use the above parameters as appropriate. For example, the `truststore` and `truststore-password` parameters are only applicable to the `webserver` component.

## Usage

```text
geneos tls migrate [TYPE] [NAME...] [flags]
```

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -c, --check[=true|false]        check if instance is already migrated
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
      --protected[=true|false]    Also act on instances marked protected
```

## SEE ALSO

* [geneos tls](geneos_tls.md)	 - TLS Certificate Operations
