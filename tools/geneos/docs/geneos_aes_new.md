# `geneos aes new`

The `aes new` command creates a new key file. By default, the contents are written to STDOUT.

To write to a specific file use the `--keyfile`/`-k` option. To write to your user's default key file location use the `--user`/`-u` flag. If both these options are used then the `--user`/`-u` flag takes precedence.

If the `--shared`/`-S` flag is set then the new key file is written to the shared `keyfiles` directory of component `TYPE`, using the base-name of its 8-hexadecimal digit checksum to distinguish it from other key files. In all examples the CRC is shown as `DEADBEEF` in honour of many generations of previous UNIX documentation. There is a very small chance of a checksum clash. If TYPE is not given then all components that support key files are used. When saving key files to shared component directories the contents of the key file are not written to STDOUT, but if combined with `--keyfile/-k` or `--user/-U` then the same key file is written to both places.

To update instances to use the new shared key file, use the `--update`/`-U` option.

An existing non-shared key file with the same name will be backed-up using the suffix given with the `--backup`/`-b` option which defaults to `-prev`. This is only likely to apply to key files being saved to explicit paths with the `--keyfile` or `--user` options. Shared key files use the CRC of the contents as the base name and so are not backed-up as they are very unlikely to clash name-wise.

## Usage

```text
geneos aes new [flags] [TYPE] [NAME...]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -k, --keyfile KEYFILE           Path to key file, defaults to STDOUT
      --user[=true|false]         Write to user key file (typically "${HOME}/.config/geneos/keyfile.aes")
  -b, --backup string             Backup existing keyfile with extension given (default "-prev")
  -F, --force[=true|false]        Force overwriting an existing key file
  -S, --shared[=true|false]       Write the keyfile to matching component shared directories
  -U, --update[=true|false]       Update keyfile settings on matching instances
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
geneos aes new
geneos aes new -F ~/keyfile.aes
geneos aes new -S gateway

```

## SEE ALSO

* [geneos aes](geneos_aes.md)	 - AES256 Key File Operations
