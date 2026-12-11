# `geneos snapshot`

The `snapshot` command fetches one or more dataviews using the Geneos Gateway REST Commands API. The TYPE, if given, must be `gateway`. One Gateway instance can be selected by name, or `--connect`/`-c` can select a URL or `HOST:PORT` directly without a configured Gateway. A snapshot execution can connect to at most one Gateway.

XPath names, managed-entity attributes, sampler types, and cell columns are parsed structurally. Other predicates are retained on their path component and sent to the Gateway unchanged, for example `//dataview[(param("Group")="Gateway Info")]`; the Gateway evaluates those predicates.

A `--connect` URL may include a path to replace the default `/rest` Commands API base path, for example `https://gateway.example/proxy/geneos`. An explicit `http://` or `https://` URL selects that connection mode. For `HOST:PORT`, snapshot tries HTTPS first and falls back to HTTP only if the server does not support TLS. TLS certificate-validation errors are not treated as an HTTP fallback.

Authentication to the Gateway is through a combination of command line flags, environment variables, and configuration parameters. Credentials given on the command line (`--username`/`-u`, `--password`/`-p`) take precedence over `ITRS_SNAPSHOT_USERNAME` and `ITRS_SNAPSHOT_PASSWORD`, and both take precedence over the Gateway's own `snapshot.username` and `snapshot.password` parameters. If neither is set then the global `snapshot.username` and `snapshot.password` values are used, followed by saved credentials when no username is otherwise available. An explicit username is never combined with a password from the Gateway instance or from the global configuration; if no password is given with it then you are prompted. An explicit password without a username is used with the username from the Gateway instance. The `--password`/`-p` flag and `ITRS_SNAPSHOT_PASSWORD` accept plaintext or `${enc:...}` values expanded by the configuration package. The user is only prompted for a password when a username is available but no password was found. As the Gateway may be configured to not require authentication, the absence of a username and password is valid and you will not be prompted for a username if one is not found.

The whole snapshot, including connecting to the Gateway, must complete within `--timeout`, which defaults to one minute. Use `--timeout 0` for no limit, or a longer duration such as `5m` for many dataviews.

When connecting over HTTPS the Gateway's certificate is verified against the system root certificates and the `geneos` ca-bundle.pem file on the machine running `geneos snapshot`, if there is one. A missing ca-bundle.pem is not an error. Connections to a Gateway instance that `geneos` manages do not verify the certificate; connections made with `--connect` always do.

For example, set the snapshot username for a Gateway with:

```text
geneos set gateway GATEWAY snapshot.username=alice
```

The default output is in JSON format as an array of dataviews, where each dataview is in the format defined in the Gateway documentation at

<https://docs.itrsgroup.com/docs/geneos/current/Gateway_Reference_Guide/geneos_commands_tr.html#fetch_dataviews>

Flags to select which properties of data items are available: `-V`, `-S`, `-Z`, `-U` for value, severity, snooze and user-assignment respectively. If none is given then the default is to fetch values only.

To output the results in a form suitable for consumption by a TOOLKIT sampler, use the `--format toolkit` option, which will return the first matching dataview in the special CSV format used by the TOOLKIT sampler.

For newer Netprobes that support multiple dataviews from TOOLKIT scripts, use the `--format toolkit-multi` option, which will return all matching dataviews in the special CSV format used by the TOOLKIT sampler. You must set the fixed number of dataviews expected in the TOOLKIT sampler configuration, which should be matched to the number given to the `--limit`/`-l` option.

The toolkit output formats only support cell/headline values and cannot be used to set the severity, snooze or user-assignment properties of the returned dataviews and so the options that control those are ignored.

In Toolkit and CSV output, common control characters are rendered as readable escapes such as `\n`, `\r`, and `\t`, backslashes are doubled, and other control characters are discarded.

Toolkit output includes a `samplingStatus` headline. Its value is `OK` on success, or the command error text when sampling fails.

To help capture diagnostic information the `-x` option can be used to capture matching xpaths without the dataview contents. `-l` can be used to limit the number of dataviews (or xpaths) but the limit is not applied in any defined order.

## Usage

```text
geneos snapshot [flags] [gateway] [NAME] XPATH...
```

### Options

```text
  -V, --value[=true|false]            Request cell values (default true)
  -S, --severity[=true|false]         Request cell severities
  -Z, --snooze[=true|false]           Request cell snooze info
  -U, --userassignment[=true|false]   Request cell user assignment info
  -u, --username string               Username
  -p, --password SECRET               Password (plaintext or ${enc:...})
  -c, --connect string                Connect to a URL or HOST:PORT instead of a configured Gateway
      --timeout duration              Time allowed for the whole snapshot, including connecting. Use 0 for no limit (default 1m0s)
  -f, --format string                 Output format (json, toolkit, toolkit-multi) (default "json")
  -l, --limit int                     limit matching items to display. default is unlimited. results unsorted.
  -x, --xpaths[=true|false]           just show matching xpaths
      --allow-root[=true|false]       allow running as root (not recommended)
                                      Can also be set with geneos config set allow-root=true
  -G, --config string                 config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME                 Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string               profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
