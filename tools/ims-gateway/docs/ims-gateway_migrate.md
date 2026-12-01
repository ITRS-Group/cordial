# `ims-gateway migrate`

Translate the configuration files of the `servicenow2` integration for use with `ims-gateway` and the `geneos incident` commands.

Use `migrate proxy` for a `servicenow2.proxy.yaml` file, which becomes an `ims-gateway.yaml`, and `migrate client` for a `servicenow2.client.yaml` file, which becomes an `ims.yaml` for `geneos incident raise` and `geneos incident query`.

The new configuration is written to standard output, or to the file given with `--output`. A list of what was changed, and of anything to check by hand, is written to standard error. The items to check are also added as a comment at the top of the new file.

Translate both files. A `servicenow2 client` cannot send incidents to an `ims-gateway`, because the internal fields passed between them have new names.

The translation makes these changes:

* The `servicenow` section is now `snow` and the client `proxy` section is now `ims-gateway`, with `type: snow`.

* Internal fields with a single underscore prefix now have a double underscore prefix, and the common ones are grouped by use. For example, `_subject` is now `__incident_subject`, `_correlation_id` is now `__incident_correlation`, `_gateway` is now `__itrs_gateway` and `_cmdb_search` is now `__snow_cmdb_search`. Other internal fields, such as `_myfield`, become `__myfield`. A field with a single underscore prefix is no longer internal and would be sent to ServiceNow.

* `server.path` and the client URL are changed from the old default, `/snow/api/v2`, to the new default, `/ims-gateway/api/v1`. Any other path is kept.

* `server.log` is now `server.logs`, and `filter` in a `current-state` transformation is now `include`.

ServiceNow fields without an underscore prefix, references to environment variables such as `${_GATEWAY}` and the correlation IDs are not changed, so updates still find the incidents raised before the migration.

Comments are kept but are not changed and may still refer to the old names.

## Usage

```text
ims-gateway migrate [flags]
```

## Commands

| Command | Description |
|-------|-------|
| [`ims-gateway migrate client`](ims-gateway_migrate_client.md)	 | Translate a servicenow2 client configuration to geneos incident |
| [`ims-gateway migrate proxy`](ims-gateway_migrate_proxy.md)	 | Translate a servicenow2 proxy configuration to ims-gateway |

### Options

```text
  -c, --conf string          override config file
  -F, --force[=true|false]   overwrite the output file if it exists
  -o, --output FILE          write the new configuration to FILE, '-' for standard output (default "-")
```

## SEE ALSO

* [ims-gateway](ims-gateway.md)	 - ITRS IMS Gateway
