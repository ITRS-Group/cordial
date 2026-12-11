# `geneos tls create`

Creates a new TLS certificate bundle including a private key and trust chain. This can either be an instance bundle, suitable for use with remote Geneos components, for example Windows Netprobes, or a signing certificate bundle for use on other systems where `geneos` will be used.

The command can also be used to just create a private key without a certificate using the `--private-key`/`-K` option. In this case the file will be created with the name "private-key.pem" instead of being derived from the Common Name.

In both cases the key type can be specified using the `--key-type`/`-k` option. If not specified then the key type of the signing certificate will be used or a default if that cannot be determined. The default key type is currently ECDH but this may change in future releases. As certificates need a key that can sign, an "ecdh" key is created as an ECDSA key on the P-256 curve, which has the same format as an ECDH P-256 key.

By default the command will create a file containing a private key, certificate and trust chain in the current working directory using the local hostname as the Common Name (`CN`). You can specify a different Common Name using the `--cname`/`-c` option. If you want to include spaces please remember to quote the name. The resulting file has spaces in the Common Name replaced with dashes.

To change to output directory use the `--dest`/`-D` option. The name of the file is always derived from the common name, with spaces replaced by dashes, and a `.pem` extension. The only exception to this is when using an output destination of `-` which will write the output to standard output instead of a file.

The default expiry period is 365 days (from one minute in the past - this is to allow some overlap with system clock issues) unless you use the `--expiry`/`-E` option. This option is ignored when creating a signing certificate with the `--signer`/`-s` option, as signing certificates always have a fixed validity period of 5 years.

If the Geneos installation has not been initialised or the TLS sub-system not been initialised then an error will be returned. With the `--force`/`-F` flags a new root and intermediate certificate are created along with private keys in your user configuration directory unless they already exist. Beware that initialising the TLS subsystem will also result in any new instances you create having certificates automatically created and various options set to trigger the use of TLS by default.

You can add Subject Alternative Names (SANs) to the certificate using the `--san-dns`/`-s`, `--san-ip`/`-i`, `--san-email`/`-e` and `--san-url`/`-u` options respectively. These options can be repeated as required to add multiple SANs of each type. SANs are ignored when creating a signing certificate with the `--signer`/`-s` option. If no DNS SANs are specified then the Common Name will be added as a DNS SAN automatically.

If a certificate already exists for the specified Common Name then an error will be returned unless you use the `--force`/`-F` option to overwrite it.

## Usage

```text
geneos tls create [flags]
```

### Options

```text
  -o, --output directory           Write to directory. Files have the common name as the basename.
                                   For bundles use a dash '-' for stdout. (default ".")
  -c, --cname CNAME                Common Name for certificate. CNAME defaults to hostname except.
                                   Ignored for --signing.
  -S, --signing CNAME              Create a new signing certificate bundle using CNAME for the Common Name.
                                   If written to a directory the file will be called
                                   "geneos-signing-certificate-(CNAME).pem".
                                   Requires a root certificate ("rootCA.pem") and private key ("rootCA.key")
                                   to be present in the user configuration directory.
  -E, --expiry days                Certificate expiry duration in days. Ignored for --signing (default 365)
  -F, --force[=true|false]         Runs "tls init" (but do not replace existing root and signing)
                                   and overwrite any existing file in the 'out' directory
  -K, --private-key[=true|false]   Create a private key without a certificate. Ignored for --signing.
  -k, --key-type KeyType           Key type to use for new certificate and/or private key (rsa, ecdsa, ed25519
                                   or ecdh, which is an ECDSA P-256 key). Ignored for --signing. Defaults to the same type as
                                   the signing certificate key or a default type if that cannot be determined.
  -s, --san-dns VALUE              Subject-Alternative-Name DNS Name (repeat as required).
                                   Ignored for --signing.
  -i, --san-ip VALUE               Subject-Alternative-Name IP Address (repeat as required).
                                   Ignored for --signing.
  -e, --san-email VALUE            Subject-Alternative-Name Email Address (repeat as required).
                                   Ignored for --signing.
  -u, --san-url VALUE              Subject-Alternative-Name URL (repeat as required).
                                   Ignored for --signing.
      --allow-root[=true|false]    allow running as root (not recommended)
                                   Can also be set with geneos config set allow-root=true
  -G, --config string              config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME              Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string            profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos tls](geneos_tls.md)	 - TLS Certificate Operations
