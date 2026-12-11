# `geneos tls import`

Import a certificate bundle. If no instance TYPE of NAMEs are provided then this is assumed to be a signer bundle containing the private key, signer certificate and root certificate in PEM format. If you specify a TYPE or NAMEs then the input is treated as an instance bundle instead, which must contains the private key, instance certificate and any intermediate certificates up to and including the trust root.

Note: Because a file name like `bundle.pem` can also be valid instance name it may be mistaken for one. To avoid this confusion it is recommended that you always give the file name using the `--file` (or `-f`) option, e.g. `geneos tls import netprobe myprobe --file bundle.pem`. The option can be repeated and takes glob patterns (quote them to stop your shell expanding them), and the resulting files are combined with any other arguments that are not instance names. Alternatively you can use a `./bundle.pem` style path to force it to be treated as a file name. Only one file can be imported at a time, except when using `--roots-only` described below.

In all cases the bundle must contain a verifiable trust chain from the most specific certificate (instance or signer) to the trust root. If this is not the case then the bundle will be rejected. The private key must also match the first certificate.

The input can be in either PEM or PFX/PKCS#12 format. If the input is in PFX/PKCS#12 format then you must provide the password to decrypt it using the `--password` option or you will be prompted for it. The private key is not stored with a password: the PFX/PKCS#12 file is only decrypted for the import, and the original file is not changed.

For use in scripts and automation, where prompting is not possible, the `--password` value can be in Cordial expandable format, so a password held in an environment variable can be passed with `--password '${env:NAME}'`, where `NAME` is the name of the variable. Quote the value so that your shell does not expand it, and avoid putting a plain text password on the command line, where it is visible in the shell history and the process list. An encoded value, for example `${enc:/path/to/keyfile.aes:env:ENCODED_PASSWORD}` using the output of `geneos aes password`, avoids keeping the password in plain text. Unlike `geneos init`, `geneos deploy` and `geneos add`, this command does not read the `ITRS_CERTS_PASSWORD` environment variable.

Any trust root certificates in the bundle will be added to the local trust store (the `ca-bundle` files) if they are not already present.

When importing an instance bundle, an existing instance certificate is only replaced if it was issued by the local root certificate (`rootCA.pem`) or by the same root as the imported certificate, for example a renewed certificate from the same corporate CA. Instances whose certificate was issued by a different root are skipped and reported. Use `--force` (`-F`) to replace them anyway. `geneos tls list -l` shows whether a certificate is local or external in the `Origin` column.

When importing a signing bundle, the local root certificate (`rootCA.pem`) is replaced by the root from the bundle. Unless you use `--force` (`-F`), the import is refused if there is a local root private key (`rootCA.key`), or if the bundle's root is different from the existing local root. Importing a new signing certificate from the same CA as before needs no `--force`. In all cases the existing signing certificate, its key, the root certificate and any root private key are kept with a `.old` suffix, for example `rootCA.key.old`.

### Importing only root certificates

If the input (without any instance TYPE or NAMEs) contains only root CA certificates, and no signer or intermediate certificates, then the root certificates are added to the `ca-bundle` files only. The local root CA (`rootCA.pem`) and signing certificate are not changed, no private key is required and any private key in the input is ignored.

To get the same behaviour from a file that also contains other certificates or private keys, use the `--roots-only` option (also accepted as `--root-only`). All certificates in the input that are not valid root CA certificates, and all private keys, are ignored and reported, and the import fails if no valid root CA certificates are found. The option can be used with PEM or PFX/PKCS#12 input. For PFX/PKCS#12 input the file can be either a private key and certificate bundle or a Java-style trust store containing only trusted certificates (as created by `keytool`). It cannot be combined with `--key` or with instance TYPE or NAMEs. This is the only mode that accepts more than one file, either by repeating `--file` or with a glob pattern, and the files are processed in order, stopping at the first error.

A root CA certificate must be self-signed, marked as a CA and be within its validity period. Any that are not are ignored.

## Usage

```text
geneos tls import [flags] [TYPE] [NAME...] [PATH]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
  -f, --file stringArray          Certificate or bundle file name or glob pattern to import.
                                  Can be repeated, and is combined with any file names given as
                                  arguments. Use this to avoid file names being mistaken for
                                  instance names. Multiple files are only accepted with --roots-only
  -p, --password SECRET           Password for PFX/PKCS#12 file decryption, which can be in
                                  Cordial expandable format, e.g. '${env:NAME}'.
                                  You will be prompted if not supplied as an argument.
                                  PFX/PKCS#12 files are identified by the .pfx or .p12
                                  file extension
  -k, --key file                  Private key file for certificate, PEM format only
      --roots-only[=true|false]   Only import root CA certificates, to the ca-bundle files, and
                                  ignore all other certificates and keys in the input.
                                  The local root CA and signing certificate are not changed.
                                  Also accepted as --root-only
  -F, --force[=true|false]        Replace an instance certificate that was not issued by the local
                                  root certificate even if the imported certificate has a different root.
                                  For a signing bundle, replace the local root and signing certificates
                                  even if there is a local root private key or the root is different
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
# Import a certificate bundle for the netprobe instance on localhost from a PEM file
geneos tls import netprobe localhost --file /path/to/file.pem
# Import a signer bundle from a PEM file
geneos tls import --file /path/to/file.pem
# Add only the root CA certificate(s) in one or more files to the ca-bundle files
geneos tls import --roots-only --file /path/to/root.pem --file '/path/to/more/*.crt'

```

## SEE ALSO

* [geneos tls](geneos_tls.md)	 - TLS Certificate Operations
