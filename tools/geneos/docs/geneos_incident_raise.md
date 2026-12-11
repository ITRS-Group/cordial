# `geneos incident raise`

Raise or update an incident.

Used with the environment variables Geneos sets as part of an Alert or an Action, or defined on the command line as NAME=VALUE parameters, these key/value pairs are processed using the settings in the `${HOME}/.config/geneos/ims.yaml` file to build the fields of the incident. The fields are sent to the IMS Gateway (`ims-gateway`), which applies its own configuration to them and creates or updates the incident. This command does not connect to the IMS platform itself.

The `${...}` references in `ims.yaml`, such as `${_ROWNAME}`, are expanded by this command. The IMS Gateway does not expand the values it receives.

To set incident fields directly, use `--field field=value`, once for each field. These are applied after the configuration file and replace any value it sets. An empty value removes the field. For example, `--field __itrs_profile=infra` or `--field urgency=1`.

The values given with `--field` are used exactly as they are and are not expanded, as they often contain data from the alert. To build a field from environment variables, such as `${_ROWNAME}`, use `set` in the configuration file. To pass in another value for the configuration to use, give it as a `NAME=VALUE` parameter and refer to it as `${NAME}`.

The result from the IMS Gateway is written to standard output unless the `--quiet` flag is given.

To use a `servicenow2.client.yaml` file from the older `servicenow2` integration, translate it with `ims-gateway migrate client`.

## Usage

```text
geneos incident raise [FLAGS] [field=value ...] [flags]
```

### Options

```text
  -c, --config string             config file to use
  -i, --ims string                IMS type, e.g. snow or sdp. default taken from config file
  -p, --profile string            profile to use for field creation
  -t, --snow-table incident       ServiceNow table, typically incident
  -F, --field field=value         set incident field, as field=value, after the configuration is applied. An empty value removes the field. Repeat as required
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos incident](geneos_incident.md)	 - Commands for working with incidents
