# `geneos migrate`

The `migrate` command will move instances from old director structures to current ones (e.g. sans from san/sans to netprobe/sans) and also convert legacy `.rc` format files to JSON and named the old file to end `.rc.orig`. The `revert` command can be used to restore these backup files. If you run a full clean (`geneos clean -F`) then it is likely these backup files will be removed.

The `--executables`/`-X` option instead creates symbolic links in the ${GENEOS_HOME}/bin directory for names that match the original `ctl` scripts pointing back to the `geneos` program.

## Usage

```text
geneos migrate [--executables|-X] | [TYPE] [NAME...]
```

### Options

```text
  -X, --executables[=true|false]   Migrate executables by symlinking to this binary
      --allow-root[=true|false]    allow running as root (not recommended)
                                   Can also be set with geneos config set allow-root=true
  -G, --config string              config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME              Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string            profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
