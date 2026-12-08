# Incident Management System (IMS) Gateway

## Overview

The Incident Management System (IMS) Gateway is a component of the Geneos ecosystem that provides a flexible and extensible way to integrate with various incident management systems. It acts as a bridge between Geneos and the target IMS platforms, allowing you to create and update incidents based on alerts generated in Geneos. The IMS Gateway is designed to be highly configurable, allowing you to control the behaviour of the incident creation and update process through the use of special fields in the data that is sent to the IMS Gateway.

There are two sides, each with its own configuration file:

* The client, currently the `geneos incident raise` and `geneos incident query` commands, is run by Geneos Gateway Actions and Effects. It reads `ims.yaml`, which turns the environment variables set by the Gateway into incident fields, and sends them to the IMS Gateway. It has no direct link to the IMS platform. See the example `ims.example.yaml` and `geneos incident raise --help`.

* The IMS Gateway, `ims-gateway`, is a background process. It reads `ims-gateway.yaml`, which has the connection details for each IMS platform and the processing to apply to the fields it receives, and creates or updates the incident. It is the only part that connects to the IMS platform.

Both files are read from the working directory, `${HOME}/.config/geneos/` or `/etc/geneos/`, in that order, unless another file is given on the command line.

Both files support `${...}` expansion, but each program only expands its own file. The client expands its configuration when building the fields, for example `${_ROWNAME}`. The IMS Gateway expands its configuration, such as the ServiceNow `search` and the ServiceDesk Plus request templates, but uses the field values and queries it receives from clients exactly as they are.

Currently ServiceNow and ServiceDesk Plus are supported as target IMS platforms, but the IMS Gateway is designed to be extensible and can be easily extended to support additional platforms in the future. Each platform is served on its own path under `server.path`: `/snow/TABLE` for ServiceNow and `/sdp` for ServiceDesk Plus. The client adds these to its URL, using `ims-gateway.type` or the `--ims` flag.

## Running In The Background

Run the gateway in the foreground with `ims-gateway start`, or in the background with the `--daemon` (or `-D`) flag, and a log file:

```bash
ims-gateway start --daemon --logfile /var/log/geneos/ims-gateway.log
```

The command only returns once the gateway is listening, and prints its PID. If the gateway fails to start, for example if the configuration is invalid or the port is in use, then the command fails with a non-zero exit code and the reason is in the log file.

While it runs, the gateway holds a PID file, and a second gateway cannot be started with the same one. The file is the one given with `--pidfile`, or `server.pidfile` in the gateway configuration, or if neither a file in the `geneos` directory in your user cache directory. A path that starts with `~/` is relative to the home directory of the user running the gateway. If you run more than one gateway on a server then give each its own. The PID file also records how the gateway was started.

Use these commands to control a gateway running in the background. Give them the same `--conf` or `--pidfile` options if you started the gateway with them, or if it uses a configuration file that is not in the default locations:

* `ims-gateway status` - show whether the gateway is running. The exit code is zero only if it is.

* `ims-gateway stop` - stop the gateway. It stops accepting requests and lets those in progress complete, for up to 15 seconds, before exiting. The command waits for this, and fails after `--timeout` unless `--force` is used, which kills the process.

* `ims-gateway restart` - stop the gateway, as above, and start it again with the same arguments. Use this to run a new version of the program after an upgrade.

* `ims-gateway reload` - make the gateway read its configuration again, without stopping.

`reload` checks the configuration first, and only tells the gateway to reload if it is valid, so a mistake in the file is reported straight away. The gateway checks it again, and if it fails the gateway carries on with the configuration it has and logs the error. A reload changes everything in the configuration that the gateway uses to handle requests, such as the authentication token, the ServiceNow connection details and the tables, and a changed TLS certificate and key. If the listening address is changed then the gateway listens on the new address before it stops listening on the old one. Requests that are in progress complete using the configuration that they started with, and all new requests use the new one. Changes to the logging, and turning TLS on or off, need a `restart`. You can also reload by sending the gateway process the `SIGUSR1` signal. Reload is not available on Windows.

## ServiceDesk Plus Authentication

The IMS Gateway authenticates to ServiceDesk Plus with OAuth2. You create a Self Client in the Zoho API console, put its `client-id` and `client-secret` in the `sdp` section of `ims-gateway.yaml`, generate a grant code and run `ims-gateway sdp-auth` with it. This stores the access and refresh tokens in the configuration directory of the user that runs it, so run it as the same user, and on the same host, as the IMS Gateway. The clients are not involved. The IMS Gateway will automatically handle token refreshes as needed, so you don't have to worry about manually refreshing tokens. For more details on how to set up and use ServiceDesk Plus authentication, please refer to the [ServiceDesk Plus OAuth2 Authentication](SDP-AUTH.md) documentation.

## Migrating From The `servicenow2` Integration

The `ims-gateway migrate` commands translate the configuration files of the `servicenow2` integration. `ims-gateway migrate proxy` turns a `servicenow2.proxy.yaml` into an `ims-gateway.yaml`, and `ims-gateway migrate client` turns a `servicenow2.client.yaml` into an `ims.yaml` for the `geneos incident raise` and `geneos incident query` commands. For example:

```bash
ims-gateway migrate proxy ~/.config/geneos/servicenow2.proxy.yaml -o ~/.config/geneos/ims-gateway.yaml
ims-gateway migrate client ~/.config/geneos/servicenow2.client.yaml -o ~/.config/geneos/ims.yaml
```

Migrate both files together. The internal fields passed between client and gateway now have a double underscore prefix, for example `_subject` is now `__incident_subject`, so a `servicenow2 client` cannot use an `ims-gateway` and `geneos incident raise` cannot use a `servicenow2 proxy`. The correlation IDs are made in the same way, so updates find incidents raised before the migration.

The commands write a list of the changes made, and of anything to check by hand, to standard error. In Geneos, replace `servicenow2 client` in Actions and Effects with `geneos incident raise`. Its `--table` flag is now `--snow-table`, and fields given on the command line as `field=value` are now given as `--field field=value`.

## Fields

The fields are built by the client from its configuration and the Geneos environment. The IMS Gateway then processes them using its configuration.

Any fields passed by clients to the IMS Gateway that have a prefix of two underscores (`__`) will be treated as special fields and will be used to control the behaviour of the IMS Gateway or as general metadata that can be converted to platform specific values. Once the IMS Gateway has processed the incoming data, these fields will be removed from the data that is sent to the target system to avoid any potential conflicts with reserved field names in the target system. They are still available, with the other fields of the request, to the configuration of the messages that are returned to the caller and, for ServiceDesk Plus, to the templates of the requests that are sent.

The IMS Gateway uses the values of the fields exactly as it receives them. It never expands them, so a value that looks like `${env:HOME}` or `${file:/etc/hostname}` is just text. Expansion happens in the client, such as `geneos incident raise`, which expands its own configuration, for example `${_ROWNAME}`, before sending the fields.

After the prefix an additional identifier can be used to highlight the functional group of the field. For example, `__snow_` and `__sdp_` are used to identify fields that are specific to ServiceNow and ServiceDesk Plus respectively.

## Reserved Field Names

### Incident

The fields with the prefix `__incident_` carry the content of the incident in a way that does not depend on the platform. They are set in the client configuration. Except where noted, the IMS Gateway only uses them where its configuration refers to them: for ServiceNow, by the `rename` settings in `current-state`, for example from `__incident_subject` to `short_description`, and for ServiceDesk Plus, in the request templates, for example `subject: ${__incident_subject}`.

* `__incident_subject`

    The subject of the incident.

* `__incident_body_text`

    The body of the incident in plain text format.

* `__incident_body_html`

    The body of the incident in HTML format. This can be used to provide a richer format for the incident description, including tables and other formatting for those IMS platforms that support it. There should always be a plain text version of the body provided in `__incident_body_text` as well for platforms that do not support HTML or for use in notifications and other contexts where a plain text version is required.

* `__incident_correlation`

    A value that is used to match existing incidents in the target system. This can be used to link related incidents together or to update an existing incident instead of creating a new one. The exact behaviour will depend on the target system and how it handles correlation values. The correlation value should be unique enough to avoid collisions with unrelated incidents but consistent enough to ensure that related incidents are linked together.

    The text is hashed to make the `correlation_id` field, which is what the IMS Gateway uses to find an existing incident. The hash is SHA-1, as a 40 character lower case hexadecimal string, the same as the `servicenow2` client makes, so incidents raised by either are found. Where this is done depends on the client and the platform:

    * `geneos incident raise` always does it on the client side, if `correlation_id` is not already set, and does not send `__incident_correlation`.

    * For ServiceDesk Plus, the IMS Gateway does it for clients that send `__incident_correlation` and no `correlation_id`.

    * For ServiceNow, the IMS Gateway does not, and needs `correlation_id`.

    A request must have one or the other, and it must not be empty, as otherwise a request that is not related would be found and updated.

* `__incident_update_only`

    Used by the IMS Gateway, for both platforms. If set to `true`, the IMS Gateway only updates an existing incident that matches `correlation_id`, and never creates a new one. Set this, for example, when an alert clears, so that the incident is resolved if there is one, without raising a new one. If there is no incident to update, the IMS Gateway reports the request as `Ignored`, which `geneos incident raise` treats as success.

### ITRS

The fields with the prefix `__itrs_` carry details of the alert from the ITRS product that raised it. They are not specific to Geneos and could also be set from Opsview and other ITRS products.

The IMS Gateway does not set or use them itself. They are set in the client configuration, and the IMS Gateway configuration can refer to them, for example in the `response` messages or the ServiceDesk Plus request templates. The example `ims.example.yaml` sets these:

* `__itrs_gateway`, `__itrs_probe`, `__itrs_entity`, `__itrs_sampler`, `__itrs_dataview`: where the alert came from, from `_GATEWAY`, `_PROBE`, `_MANAGED_ENTITY`, `_SAMPLER` and `_DATAVIEW`.

* `__itrs_row`, `__itrs_column`, `__itrs_headline`, `__itrs_value`, `__itrs_severity`: the data item and its state.

* `__itrs_category`, `__itrs_subcategory`: from the `CATEGORY` and `SUBCATEGORY` Managed Entity attributes, used by the example ServiceDesk Plus templates.

One is used by the client: `__itrs_profile` selects the client profile, if `--profile` is not given.

### ServiceNow

Any other field with the `__snow_` prefix is sent to ServiceNow without the prefix, so `__snow_impact` sets `impact`, replacing any default in the table configuration. Use this for ServiceNow fields, such as `impact`, `urgency` and `state`, so that the same client configuration can also be used with ServiceDesk Plus, which ignores them.

The fields below are never sent to ServiceNow:

* `__snow_cmdb_search`

    Used by the IMS Gateway, if the client does not set `cmdb_ci` itself. The ServiceNow encoded query that the IMS Gateway uses to look up the `sys_id` of the configuration item, for example `name=${_NETPROBE_HOST}` in the client configuration.

* `__snow_cmdb_table`

    Used by the IMS Gateway. The table to search with `__snow_cmdb_search`, which is `cmdb_ci` if not set. It must be the name of a table, which is letters, digits and underscores, and cannot be a path, otherwise the request is rejected.

* `__snow_cmdb_ci_default`

    Used by the IMS Gateway. The `sys_id` of the configuration item to use if there is no `__snow_cmdb_search`, or the search finds nothing. It can also be set in the `defaults` of the table in `ims-gateway.yaml`.

* `__snow_table`

    Used by the client, `geneos incident raise`, to choose the table, and so the IMS Gateway endpoint, `/snow/TABLE`, that the fields are sent to, if `--snow-table` is not given. The IMS Gateway only accepts tables listed in `snow.tables`. The default is `incident`.

* `__snow_correlation`

    Used by the client. An older name for `__incident_correlation`.

To skip the configuration item lookup, set the ServiceNow `cmdb_ci` field itself, without a prefix, to the `sys_id`.

### ServiceDesk Plus

The IMS Gateway does not use any `__sdp_` field itself. They are set in the client configuration, and used where the `sdp` request templates in `ims-gateway.yaml` refer to them. If `sdp.requests.transform` is set, it also removes the `__sdp_` prefix from them, as for `__snow_` fields.

* `__sdp_status`

    The status of the request in ServiceDesk Plus, set in the example client configuration to `Open`, or `Resolved` when an alert clears. The example `ims-gateway.yaml` uses it in `update.edit_request` as `status: name: ${__sdp_status}`. The values that are accepted depend on the configuration of the ServiceDesk Plus instance, but common values include `Open`, `In Progress`, `Resolved`, and `Closed`.
