Query for a list of incidents and their details, through the IMS Gateway (`ims-gateway`).

The command relies on a configuration file, normally `${HOME}/.config/geneos/ims.yaml`, for the connection details of the IMS Gateway. If the configuration file is not found or is invalid then an error is returned. You can give another configuration file with the `--config`/`-c` option.

What is returned is decided on both sides:

* For ServiceNow, this command sends an encoded query, from `--query` or `ims-gateway.snow.default-query`, and the table, from `--snow-table` or `ims-gateway.snow.default-table`, which defaults to `incident`. The IMS Gateway decides which fields are returned, from `query.fields` for the table in `ims-gateway.yaml`, and only answers for tables with `query.enabled` set.

* For ServiceDesk Plus, this command sends the JSON query from `--query` or `ims-gateway.sdp.default-query`, and the IMS Gateway passes it to ServiceDesk Plus exactly as it is. If there is no query, the IMS Gateway uses `sdp.requests.get` from its own configuration. The IMS Gateway decides the columns returned, from `sdp.requests.columns`.

Any `${...}` in a query is not expanded by the IMS Gateway. The output is a CSV table, suitable for Geneos Toolkit samplers, or JSON with `--format json`.
