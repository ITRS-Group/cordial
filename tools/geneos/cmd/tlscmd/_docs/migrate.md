Migrate existing Geneos TLS certificates and related files to the updated layout and naming conventions.

IMPORTANT: This command modifies existing files and configurations and does not have a "revert" or roll-back option. It is strongly recommended to back up your existing TLS files before running this command. Use the `geneos backup` command to create a backup.

Without a component TYPE or instance NAMEs specified, this command will migrate all Geneos components with TLS configurations.

The following steps are performed during migration:

1. Existing instance certificate and chain files are loaded and merged into a single PEM file. The certificates must form a chain from the instance certificate to a trust root. If the files do not include the root then the local root certificate and the roots already in the host's `ca-bundle.pem` file are tried. If no root can be found the instance is not changed; for a certificate from another CA, add its root with `geneos tls import --roots-only` and run the migration again. The trust root is written to the global `ca-bundle.pem` file. The private key is not checked during this step.

2. For Java based `sso-adapter` and `web-server` components, Java KeyStores (JKS) and TrustStores are used as the primary source of certificates and private keys. These are then converted to PEM format for consistency with other components. Existing PEM files are ignored for these components.

3. The instance parameters are updates to use the new names and the old parameters are deleted.

If a file that the migration needs is missing, the instance is not changed and the message names the file, relative to the instance directory where possible, and the setting that refers to it. This applies to the instance certificate, the `config/security.properties` or `conf/sso-agent.conf` file, and a keystore or truststore. A keystore or truststore that exists but cannot be read, for example because of a wrong password, is reported separately. If the instance has no certificate, create one with `geneos tls new` or import one with `geneos tls import`.

A missing certificate chain file (`certchain`) or private key file does not stop the migration, but it is reported in the output. An instance without its private key cannot use its certificate as a TLS server until a new certificate and key are created.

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
