# `geneos rebuild`

The `rebuild` command will rebuild all matching instances whose TYPE supports templates for configuration file depending on the `config.rebuild` setting for each instance.

The values for the `config.rebuild` option are: `never`, `initial` and `always`. Gateways default to `initial`. Profiles, SANs, and Floating Netprobes default to `always`.

You can force a rebuild for an instance that has the `config.rebuild` set to `initial` by using the `--force`/`-F` option. Instances with a `never` setting are never rebuilt.

When rebuilding a profile, `--force` also reloads its members after a supported rebuild even if the generated configuration is unchanged. It does not override `config.rebuild=never`.

A profile rebuild reads `config.profiles` when set. An explicit `--profiles FILE` overrides it for that command without changing the saved path. A profile with `config.rebuild=never` is not reapplied, including on redeploy; this does not change the rebuild policies of its members when they are operated on independently.

Profile rebuilds report the actions taken for each member, including configuration writes, rebuilds, unchanged or skipped rebuilds, and reload results.

To change this use something like `geneos set gateway MyGateway config.rebuild=always`

Instances will not normally update their settings when the configuration file changes, although there are options for both Gateways and Netprobes to do this, so you can trigger a configuration reload with the `--reload`/`-r` option. This will send the appropriate signal to matching instances regardless of the underlying configuration being updated or not, except for instances with `config.rebuild=never`.

The templates used for each `TYPE` are stored in the `templates/` directory under each `TYPE` directory, e.g `[GENEOS]/gateway/templates`. If you do not have any templates because you are adopting an existing installation then the program will use internal defaults. Use the `geneos init template` command to write out the current templates based on the built-in ones. Only files with the extension `.gotmpl` are treated as templates and directories (and their contents) are ignored.

The rules for how the files are parsed and made available are those for the Go [template.ParseGlob](https://pkg.go.dev/text/template#ParseGlob) function.

## Usage

```text
geneos rebuild [flags] [TYPE] [NAME...]
```

### Options

```text
      --protected[=true|false]    Also act on instances marked protected
  -n, --dry-run[=true|false]      List the instances selected, without acting on them.
                                  Per-instance checks, such as protection or expiry, are not applied
  -F, --force[=true|false]        Force rebuild
  -r, --reload[=true|false]       Reload instances after rebuild
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
