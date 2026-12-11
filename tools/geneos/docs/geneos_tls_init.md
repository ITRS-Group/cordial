# `geneos tls init`

Initialise the TLS environment by creating a self-signed root certificate to act as a CA and a signing certificate signed by the root. Any instances will have certificates created for them but configurations will not be rebuilt.

To recreate the root and signing certificates and keys use the `--force`/`-F` option. The existing files are kept with a `.old` suffix, for example `rootCA.key.old`. Certificates already issued to instances by the old root are then reported as `external` by `geneos tls list -l` and are not renewed without `--force`. If what you want to do is to update the signer certificate then use the `geneos tls renew --signing` command instead.

All certificates are created with corresponding private keys. These keys are in ECDH format by default but this can be overridden using the `--keytype`/`-K` option which supports the following formats: "ecdh", "ecdsa", "ed25519" and "rsa". As certificates need a key that can sign, an "ecdh" key is created as an ECDSA key on the P-256 curve, which has the same format as an ECDH P-256 key. Once set for the root CA, all subsequent certificates will be created using the same key type. You should avoid "ed25519" as this is not supported by normal web browsers and will make it impossible to use the ORB diagnostic interfaces of Geneos.

## Usage

```text
geneos tls init
```

### Options

```text
  -K, --keytype KeyType           Key type for root. One of ecdh (an ECDSA P-256 key), ecdsa,
                                  ed25519 or rsa (default ecdh)
  -F, --force[=true|false]        Overwrite any existing root and signing certificates
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos tls](geneos_tls.md)	 - TLS Certificate Operations
