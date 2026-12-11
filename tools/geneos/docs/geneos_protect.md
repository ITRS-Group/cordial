# `geneos protect`

The `protect` command marks matching instances as protected. Various operations that affect the state or availability of an instance will be prevented if it is marked `protected`. These are `stop`, `restart`, `reset`, `delete`, `disable`, `revert`, `set`, `unset`, `rebuild`, `import`, `move`, `tls renew`, `tls import`, `aes new --update`, `aes set` and the `package` commands `install`, `update` and `uninstall` when they would stop or change protected instances.

To act on protected instances use the `--protected` option of those commands. For `stop`, `restart`, `reset`, `package update` and `package uninstall` the `--force`/`-F` option does the same. For `delete`, `disable` and `package install` the `--force` option also allows protected instances, but has other effects too, so `--protected` is the better choice.

To reverse this you must use the same command with the `-U` flag. There is no `unprotect` command. This is by design.

## Usage

```text
geneos protect [flags] [TYPE] [NAME...]
```

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
  -U, --unprotect[=true|false]    unprotect instances
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
