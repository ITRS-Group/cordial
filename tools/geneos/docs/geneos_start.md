# `geneos start`

The `start` command starts the matching instances unless they are already running (or marked as `disabled`). Use the `restart --all` command to restart all instances regardless of their current state.

The start-up command and environment can be seen using the `geneos command` command.

Any matching instances that are marked as `disabled` are not started. This is an error, and the exit status is non-zero, if the instance was given by name, but not if it was selected because it is set to start automatically, as when starting all instances. If an instance has a parameter `autostart` set to `false` then this is only started if the name is given explicitly on the command line, e.g. `geneos start gateway Example` but not `geneos start gateway` or `geneos start all`. This allows you to have instances that are not started by default but can be started when needed without having to change the configuration.

With the `--log`/`-l` option the command will follow the logs of all instances started, including the STDERR logs as these are good sources of start-up issues. This also applies to instances selected using `--port`/`-p`, which are started regardless of their `autostart` setting.

The options `--extras`/`-x` and `--env`/`-e` can be used to add one-off extra command line parameters and environment variables to the start-up of the process. This can be useful when you may need to run a Gateway with an option like `-skip-cache` after rotating key-files, e.g. `geneos start gateway Example -x -skip-cache`.

## Usage

```text
geneos start [flags] [TYPE] [NAME...]
```

### Options

```text
  -p, --port uint16               Start instance matching port (overrides TYPE and NAME)
  -x, --extras string             Extra args passed to process, split on spaces and quoting ignored
  -e, --env NAME=VALUE            Extra environment variable (Repeat as required)
  -l, --log[=true|false]          Follow logs after starting instance
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
