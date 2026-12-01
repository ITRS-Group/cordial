# `ims-gateway migrate proxy`

Translate a `servicenow2 proxy` configuration file to an `ims-gateway` one.

With no FILE the default `servicenow2.proxy.yaml` is read.

## Usage

```text
ims-gateway migrate proxy [FILE] [flags]
```

### Options

```text
  -c, --conf string          override config file
  -F, --force[=true|false]   overwrite the output file if it exists
  -o, --output FILE          write the new configuration to FILE, '-' for standard output (default "-")
```

## SEE ALSO

* [ims-gateway migrate](ims-gateway_migrate.md)	 - Translate servicenow2 configuration files
