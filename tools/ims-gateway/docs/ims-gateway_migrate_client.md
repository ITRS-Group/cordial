# `ims-gateway migrate client`

Translate a `servicenow2 client` configuration file to an `ims.yaml` for the `geneos incident` commands.

With no FILE the default `servicenow2.client.yaml` is read.

## Usage

```text
ims-gateway migrate client [FILE] [flags]
```

### Options

```text
  -c, --conf string          override config file
  -F, --force[=true|false]   overwrite the output file if it exists
  -o, --output FILE          write the new configuration to FILE, '-' for standard output (default "-")
```

## SEE ALSO

* [ims-gateway migrate](ims-gateway_migrate.md)	 - Translate servicenow2 configuration files
