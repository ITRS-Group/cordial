# `geneos init templates`

The `geneos init templates` command is used to write out the default template files for a Geneos installation. Existing template files will be overwritten. Use this command when you adopt a legacy installation or upgrade the `geneos` binary and want to ensure you have the latest default templates.

The `geneos` binary contains embedded template files that are normally written out during initialization of a new installation so that they can be customised if required.

This command will overwrite any files with the same name but will not delete other template files that may already exist.

Use this command if you get missing template errors using the `geneos add` or `geneos deploy` commands.

## Usage

```text
geneos init templates [TYPE] [flags]
```

### Options

```text
      --allow-root[=true|false]          allow running as root (not recommended)
                                         Can also be set with geneos config set allow-root=true
  -A, --archive string                   URL, file, or directory of releases for installation.
                                         Local paths use local archives only
  -G, --config string                    config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -e, --env NAME=VALUE                   Environment variable for instance start-up in the format NAME=VALUE
                                         (Repeat as required)
  -F, --force[=true|false]               Ignore existing directories and files and overwrite
      --header NAME=VALUE                HTTP header in the format NAME=VALUE
                                         (Repeat as required)
  -H, --host HOSTNAME                    Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --insecure[=true|false]            Do not create internal certificates for TLS support
      --jre string[="yes"]               Use release packages that bundle a Java runtime (from 7.13.0), for netprobe and minimal types, ignored for others.
                                         Values are yes, no or auto; default for netprobe is yes and for minimal is no
  -l, --log[=true|false]                 Follow logs after starting instance(s)
  -N, --nexus[=true|false]               Download from nexus.itrsgroup.com. Requires ITRS internal credentials
      --profiles string                  profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
  -C, --signing-bundle string            signing bundle in PEM or PFX/PKCS#12 format.
                                         Use a dash ('-') to be prompted for PEM from console.
                                         PFX/PKCS#12 must be files and are identified by the .pfx or .p12 file extension
      --signing-bundle-password SECRET   Password for PFX/PKCS#12 certificate file.
                                         You will be prompted if required and not supplied as an argument.
                                         The default is taken from the ITRS_CERTS_PASSWORD environment variable, if set.
                                         The password can be in cordial expandable format.
  -S, --snapshots[=true|false]           Download from nexus snapshots. Implies -N
  -u, --username string                  Username for downloads (password prompted)
  -V, --version VERSION                  Download matching VERSION, defaults to latest. Doesn't work for EL8 archives. (default "latest")
```

## SEE ALSO

* [geneos init](geneos_init.md)	 - Initialise a Geneos installation
