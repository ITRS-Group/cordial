# `geneos aes set`

The `aes set` command imports a key file and sets parameters on matching instances.

To create a key file with new contents use the `aes new` command.

If the `--shared`/`-s` flag is set then the provided key file is imported to matching component shared key file directories and matching instances have their key file parameters set to point to the new location.

If neither `--keyfile`/`-k` or `--crc`/`-c` is given then the key file contents are read from STDIN. If `--crc CRC`/`-c CRC` is given then the 8 hex-digit CRC is used to look up an existing key file in the component's shared key file directory and if found then the matching instances are updated to use this. In this case no key files are changed and it is an error if the key file does not exist. The `--crc` option cannot be combined with `--keyfile` or `--shared`.

Depending on the `--no-roll`/`-N` flag, any matching instances may have their `prevkeyfile` parameter updated to reference any original key file and, if a new key file is written in a non-shared location the previous file is also renamed using the suffix in the `--backup`/`-b` flag.

Key files are only set on components that support them.

## Usage

```text
geneos aes set [flags] [TYPE] [NAME...]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -k, --keyfile PATH|URL|-        Key file to use. PATH|URL|-
                                  Path to a local file, a URL or a dash for STDIN.
                                  The default, unless --crc is given, is to read from STDIN.
  -c, --crc CRC                   CRC of an existing shared keyfile to use
  -b, --backup string             Backup any existing keyfile with extension given (default "-prev")
  -N, --no-roll[=true|false]      Do not roll any existing keyfile to previous keyfile setting
  -s, --shared[=true|false]       Set as a shared keyfile, using the CRC as the file name prefix
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos aes](geneos_aes.md)	 - AES256 Key File Operations
