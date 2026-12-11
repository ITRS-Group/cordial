# `geneos tls renew`

Renew certificates for matching instances, or renew the local signing certificate with `--signing`. Instance renewal preserves the existing certificate's subject alternative names and defaults to a 365-day lifetime (`--expiry`/`-E`). Instances without an existing certificate are skipped; use [`geneos tls new`](geneos_tls_new.md) to create one.

A renewed certificate never expires after the signing certificate. If `--expiry` asks for a later date then the signing certificate's expiry is used instead and this is reported; renew the signing certificate first to get the full lifetime.

### Which certificates are renewed

To protect certificates when you run `geneos tls renew` for many instances at once, an instance certificate is skipped, and the reason reported, if:

- It does not expire within the number of days given by `--within` (`-W`), which defaults to 30.

- It was not issued by the local root certificate (`rootCA.pem`), for example a certificate from a corporate CA imported with [`geneos tls import`](geneos_tls_import.md). Certificates issued by an earlier signing certificate from the same root are treated as local. `geneos tls list -l` shows this in the `Origin` column.

Use `--force` (`-F`) to renew a certificate regardless. This replaces an external certificate with a local one that has the same subject alternative names.

```bash
# Renew local certificates that expire in the next 60 days
geneos tls renew --within 60

# Renew one instance now, whatever its expiry or issuer
geneos tls renew gateway mygateway --force
```

These checks apply to the default mode and to `--prepare`.

The instance renewal modes are mutually exclusive:

- By default, write the renewed certificate and key to the active paths and update the instance configuration. The previous files are kept with a `-old` suffix, so `--unroll` can restore them.

- `--prepare` (`-P`) writes the new certificate and key with a `-new` suffix without replacing the active files or restarting the instance. Check that the staged files are present before continuing.

- `--roll` (`-R`) promotes the staged files and keeps the previous active files with a `-old` suffix. The staged certificate must still be valid and match the staged key, otherwise nothing is changed and you should run `--prepare` again.

- `--unroll` (`-U`) restores the previous files from the `-old` suffix and leaves the renewed files staged with the `-new` suffix.

`--roll` and `--unroll` replace files but do not restart the instance. The running process continues to use its currently loaded certificate until it is restarted. This lets you stage certificates during active monitoring and schedule activation and restart for a maintenance window.

> [!IMPORTANT]
> Before using staged renewal on an instance that has not been migrated to the current TLS layout, migrate and validate it separately. `geneos tls renew` runs the TLS migration step before applying any renewal mode, and that step can update the instance files and configuration.

Use `--signing` to renew the local signing certificate instead of instance certificates. This requires the local root certificate and private key; `--expiry` does not apply to signing certificates. The same `--within` and `--force` checks apply: the signing certificate is only renewed if it expires within `--within` days and was issued by the local root, unless `--force` is given. A signing certificate never expires after the root certificate, and this is reported if it limits the new expiry. The previous signing certificate and key are kept with a `.old` suffix.

### Staged renewal workflow

```bash
# During normal operation, stage the new certificate and key
geneos tls renew gateway mygateway --prepare

# During a maintenance window, activate them and restart the Gateway
geneos tls renew gateway mygateway --roll
geneos restart gateway mygateway

# If validation fails, restore the previous files and restart again
geneos tls renew gateway mygateway --unroll
geneos restart gateway mygateway
```

`--unroll` restores the saved files; restarting afterward makes the Gateway load them. Confirm the Gateway is healthy before ending the maintenance window.

### Renew the signing certificate

```bash
# Renew the local signing certificate if it expires in the next 90 days
geneos tls renew --signing --within 90

# Renew it now
geneos tls renew --signing --force
```

## Usage

```text
geneos tls renew [TYPE] [NAME...] [flags]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
      --signing[=true|false]      Renew the signing certificate instead of instance certificates
  -E, --expiry int                Instance certificate expiry duration in days.
                                  (No effect with --signing) (default 365)
  -W, --within DAYS               Only renew certificates that expire within DAYS (default 30)
  -F, --force[=true|false]        Renew certificates even if they do not expire within --within days
                                  or were not issued by the local root certificate
  -P, --prepare[=true|false]      Prepare renewal without overwriting existing certificates
  -R, --roll[=true|false]         Roll previously prepared certificates and backup existing ones
  -U, --unroll[=true|false]       Unroll previously rolled certificates to restore backups
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos tls](geneos_tls.md)	 - TLS Certificate Operations
