# Geneos ServiceNow Integration v2

## Introduction

The Geneos ServiceNow integration (Version 2) connects your Gateways to ServiceNow to raise and manage incidents. The integration understands the environment set-up by Gateway Actions and Alert/Effects, transforming them into ServiceNow field values.

The integration is divided into two commands, each with its own configuration file:

* The _client_ (`servicenow2 client`), run by Geneos Gateways, reads `servicenow2.client.yaml`. It turns the environment variables set by Gateway Actions and Effects into incident fields, using its configuration, and sends them to the proxy. It has no direct link to the ServiceNow instance.

* The _proxy_ (`servicenow2 proxy`), a background process, reads `servicenow2.proxy.yaml`. It accepts the fields from clients, applies its own configuration to them, and creates or updates the incident in ServiceNow. It is the only part that connects to ServiceNow.

There is also a _query_ command, which uses the client configuration, to fetch incidents through the proxy.

Both configuration files support `${...}` expansion, but each program only expands its own file. The client expands its configuration when building the fields, for example `${_ROWNAME}`. The proxy expands its configuration, such as the `search` and `response` templates, but uses the field values it receives from clients exactly as they are.

>[!NOTE]
>Previous versions of this integration also required a wrapper script to perform the initial mapping of Gateway Action/Effect environment variables, but these functions have now all been incorporated into the client command. This version also uses two distinct configuration files for client and proxy.

>[!NOTE]
>This integration is replaced by the `ims-gateway` and the `geneos incident` commands, which support ServiceNow and ServiceDesk Plus. Use `ims-gateway migrate proxy` and `ims-gateway migrate client` to translate your configuration files. See the [IMS Gateway](../../tools/ims-gateway/README.md) documentation.

## Getting Started

The ServiceNow integration is delivered as a single binary. A command argument is used to select _client_, _proxy_ or _query_ modes. You will need to install the binary (**`servicenow2`**) in a suitable directory so that it can be executed by Geneos Gateways as a client and, if the same host is used to connect to your ServiceNow instance, run as a proxy.

If your ServiceNow instance can only be contacted from a specific network endpoint then you must also install the binary there and ensure you select a listening port that the Geneos Gateway's ServiceNow _client_ process can connect to.

The example configuration files provided with the integration should serve as a good starting point to get you up and running. You will need to, at minimum, edit the **`proxy`** configuration file with the details of your ServiceNow instance; the network address and authentication details. If your proxy process runs on a different endpoint to your client(s) then you will also need to modify the listening address, which defaults to localhost only (and also consider implementing TLS which requires a certificate and private key matching the host and domain name of the proxy endpoint).

### Getting Started - Run The Proxy

Copy the **`servicenow2`** binary to a suitable directory. If you are not sure where then use either `/usr/local/bin/` (if you have superuser privileges), or `${HOME}/bin/` if you are doing this as a normal user. If `${HOME}/bin` does not exist then create it with `mkdir ${HOME}/bin`. (Note: `${HOME}` is your user home directory and is automatically set by your Linux shell when you login). Check that the binary is executable using `ls -l` or just set it to executable by running `chmod +x [PATH]` where `[PATH]` is the full path to the binary, e.g. `${HOME}/bin/servicenow2`

Create a proxy configuration file using the example one provided with the binary. This configuration file should go in one of three locations that are checked on start-up (in the order given, first one found is used):

* `./servicenow2.proxy.yaml`

* `${HOME}/.config/geneos/servicenow2.proxy.yaml`

* `/etc/geneos/servicenow2.proxy.yaml`

In most cases you will select the first option (the current working directory) for a Gateway if there is a different configuration for each Gateway, or the second for the user running the Geneos Gateways on the server. You may need to create the user config directory with `mkdir -p ${HOME}/.config/geneos` first. So, for example:

```bash
mkdir -p ${HOME}/.config/geneos
cp servicenow2.proxy.example.yaml ${HOME}/.config/geneos/servicenow2.proxy.yaml
```

Edit the new proxy configuration file, following the suggestions in the comments. At minimum you will need to set the ServiceNow instance name and authentication details for the ServiceNow user that will be used to create and update incidents.

First, start by running the proxy in the foreground, so you can watch for any errors:

```bash
servicenow2 proxy
```

If the directory you installed the binary is not in your executable path (such as if you had just created the `${HOME}/bin` directory and not logged out and in again) then use the full path to the binary.

In another terminal session test the proxy by issuing a `curl` command to query existing incidents. To do this you will need the plaintext value of the proxy's authentication token (`server.authentication.token` in the proxy configuration, which is the same as `proxy.authentication.token` in the client configuration). Then run:

```bash
curl -H 'Authorization: Bearer EXAMPLE' http://localhost:3000/snow/api/v2/incident
```

>[!NOTE]
> If you have changed the listening address or port or the API endpoint path then you must, of course, adjust the URL above to match.

Where `EXAMPLE` should be replaced by your token, in plaintext. You should see output in JSON format with the incidents found by the proxy's default query, which is `name=` followed by the proxy's ServiceNow `username`. A result with no incidents may be OK. The proxy logs a `request completed` entry for the request.

Any other results means you need to review the configuration, the ServiceNow user details and the connectivity to your ServiceNow instance.

### Running The Proxy In The Background

Once the proxy is working, run it in the background with the `--daemon` (or `-D`) flag, and a log file:

```bash
servicenow2 proxy --daemon --logfile /var/log/geneos/servicenow2.proxy.log
```

The command only returns once the proxy is listening, and prints its PID. If the proxy fails to start, for example if the configuration is invalid or the port is in use, then the command fails with a non-zero exit code and the reason is in the log file.

While it runs, the proxy holds a PID file, and a second proxy cannot be started with the same one. The file is the one given with `--pidfile`, or `server.pidfile` in the proxy configuration, or if neither a file in the `geneos` directory in your user cache directory. A path that starts with `~/` is relative to the home directory of the user running the proxy. If you run more than one proxy on a server then give each its own. The PID file also records how the proxy was started.

Use these sub-commands to control a proxy running in the background. Give them the same `--conf` or `--pidfile` options if you started the proxy with them, or if it uses a configuration file that is not in the default locations:

* `servicenow2 proxy status` - show whether the proxy is running. The exit code is zero only if it is.

* `servicenow2 proxy stop` - stop the proxy. It stops accepting requests and lets those in progress complete, for up to 15 seconds, before exiting. The command waits for this, and fails after `--timeout` unless `--force` is used, which kills the process.

* `servicenow2 proxy restart` - stop the proxy, as above, and start it again with the same arguments. Use this to run a new version of the program after an upgrade.

* `servicenow2 proxy reload` - make the proxy read its configuration again, without stopping.

`reload` checks the configuration first, and only tells the proxy to reload if it is valid, so a mistake in the file is reported straight away. The proxy checks it again, and if it fails the proxy carries on with the configuration it has and logs the error. A reload changes everything in the configuration that the proxy uses to handle requests, such as the authentication token, the ServiceNow connection details and the tables, and a changed TLS certificate and key. If the listening address is changed then the proxy listens on the new address before it stops listening on the old one. Requests that are in progress complete using the configuration that they started with, and all new requests use the new one. Changes to the logging, and turning TLS on or off, need a `restart`. You can also reload by sending the proxy process the `SIGUSR1` signal. Reload is not available on Windows.

### Getting Started - Configure The Client

Now that the proxy is running you can build the client configuration file and the Gateway Actions/Effects you want to use it.

Just like for the proxy functionality, the client looks for a configuration file in this order:

* `./servicenow2.client.yaml`

* `${HOME}/.config/geneos/servicenow2.client.yaml`

* `/etc/geneos/servicenow2.client.yaml`
  
If you want to use a different location or filename you can use the `--conf /path` (or `-c`) option on the command line. For typical use with a Gateway you can put the configuration file in the Gateway working directory (the first in the list above).

For the initial implementation you should start with the example configuration file packages with the binary and edit it as suggested by the comments.

## How It Works

When the Gateway runs an Action from a Rule or an Effect from an Alerting hierarchy, it sets environment variables for the external process to use as a context. The names and values varies slightly between the two and are documented in these sections of the reference manuals:

* [*Geneos Actions*](https://docs.itrsgroup.com/docs/geneos/current/processing/monitoring-and-alerts/geneos_rulesactionsalerts_tr/index.html#action-configuration)

* [*Geneos Effects*](https://docs.itrsgroup.com/docs/geneos/current/processing/monitoring-and-alerts/geneos_rulesactionsalerts_tr/index.html#effects)

In addition to environment variables that Actions or Effects set for specific data-items, variables for the values in each cell on the same row (where the Action/Effect is for a table cell) and also for each Managed Entity Attribute are set.

The servicenow2 client can use these environment variables both to set incident field values and also to test for conditions and set or remove fields driven by these tests.

### Data Flow

```mermaid
---
title: ITRS Geneos to ServiceNow
---
sequenceDiagram
    participant G as Geneos Gateway
    participant C as 'servicenow2 client' command
    participant R as 'servicenow2 proxy' daemon
    participant S as ServiceNow API

    G ->> C: Action/Effect Data<br/>(Environment Variables)
    C ->> R: Incident field updates

    R ->> S: cmdb_ci Lookup<br/>(if _cmdb_search is set)
    S ->> R: cmdb_ci sys_id returned,<br/> or use _cmdb_ci_default

    R ->> S: Lookup incident<br/>(using cmdb_ci and correlation_id)
    S ->> R: Incident sys_id<br/>(or none)

    alt No existing incident
    R ->> S: Create Incident<br/>(fields adjusted for "New Incident")
    else Update incident
    R ->> S: Update Incident<br/>(fields adjusted for "Update Incident")
    end

    R ->> C: Incident identifier<br/>(or error response)
    C ->> G: Return Status
```

### Query Command

There is also a `query` command that fetches incidents through the proxy. The output format can be JSON or a CSV table, suitable for Geneos Toolkit samplers.

The `query` command uses the `servicenow2.client.yaml` configuration file for the proxy connection details. What is fetched is decided on both sides:

* The client sends the ServiceNow encoded query, from `--query` (`-q`) or `proxy.default-query` in the client configuration, and the table, from `--table` (`-t`), which defaults to `incident`.

* The proxy decides which fields are returned, from `query.fields` for the table in the proxy configuration, and only answers for tables with `query.enabled` set. If the client sends no query, the proxy uses `name=` followed by its ServiceNow `username`.

### Exit Codes And Errors

The `client` and `query` commands only exit with a zero exit code if a proxy answered and reported success: the incident was created, updated or deliberately ignored (`_update_only`), or the query returned results. In all other cases an error is written to standard error and the exit code is non-zero. This includes:

* the client configuration file cannot be read or has no `proxy.url`

* no proxy can be reached, or the proxy rejects the request (for example, an invalid token)

* the proxy reports that ServiceNow failed the request, even if the HTTP status is successful

* the response is not one the proxy would send, for example from a web server or captive portal in the way

The one exception is the `exit` client action, which exits with the code given, without sending a request, when its conditions match.

If more than one `proxy.url` is configured then the next proxy is only tried if the previous one could not be reached (connection, TLS or timeout errors) or reported that it, or something in front of it, is unavailable (HTTP status 502, 503 or 504). A proxy that rejects the request is not retried. HTTP redirects are never followed.

The proxy logs every request, including rejected ones, at `info` for successful requests, `warn` for client errors and `error` for server and ServiceNow errors, with the error message in the `error` field. The proxy returns 502 if ServiceNow reports an error or cannot be reached and 504 if it does not respond within the `servicenow.timeout`.

## Client Configuration

The client configuration file, `servicenow2.client.yaml`, controls the transformation of Geneos Action/Effect environment variables to ServiceNow fields in the form of name/value pairs. The file is in YAML format and the client expands almost all values (right of the `:`) using Cordial's "expandable" format. See [Value Expansion](#value-expansion) below.

The configuration file is evaluated for each execution, so changes to the file will take effect on the next run.

### Geneos Environment Variables To ServiceNow Fields

All data values are passed from the Geneos Gateway to the integration as environment variables. These are then transformed into the name/value fields passed to the proxy process, which in turn will process them and pass them to ServiceNow to either create or update an incident.

The client configuration includes features to test, set and unset ServiceNow fields based on environment variables.

>[!NOTE]
>The configuration is in the YAML format, so it is important to use the correct indentation. Please pay attention to change you make to ensure these are correct.

This processing is done in two _sections_, `defaults` and a selected _profile_, which are in turn made up of _action groups_. First the [**`defaults`**](#defaults) section is evaluated and then the selected profile section. Each section is processed as an ordered list of groups of tests and actions.

Each _action group_ supports the following actions (more details [below](#actions-groups)):

* `if` - Continue processing this group if the value(s) evaluate to `true`. The default is to act as if `if: true` is used.

* `set` - A list of key/value pairs. Evaluates the right side and sets the named field, overwriting any previous value

* `unset` - Removes the field from the currently defined set

* `subgroup` - Starts a new, lower level, group which is then processed in order and recursively

* `break` - Stop further processing of the **_containing_** group

* `exit` - Stop further processing and exit the program immediately with the given exit code

The order that action are defined in a group is not important as they are always processed in the order above.

### ServiceNow Fields

All the fields built by the client are passed to the proxy, which processes them further using its own configuration, described in the [proxy configuration reference](#proxy-configuration-reference). All fields that start with an underscore (`_`) are internal to the integration: the proxy uses them during processing and then removes them, so they are never sent to ServiceNow. Some are used by the proxy itself, such as `_cmdb_search`. Others are only used if the proxy configuration refers to them, for example the `_subject` field is renamed to `short_description` when creating a new incident by the `rename` settings in the example proxy configuration.

The internal fields with special meanings are below. Each says which side uses it. The values given as "Example" are those set by the example client configuration, not built-in defaults.

* `_subject` - Example `Geneos Alert on ${select:_NETPROBE_HOST:Unknown} | ${select:_DATAVIEW:None} | ${_ROWNAME} | ${_COLUMN}${_HEADLINE} is ${_VALUE}`

  Used by the proxy only where its configuration refers to it. The example proxy configuration renames it to `short_description` when creating new incidents, and removes it otherwise.

* `_text` - Example is a multiline summary of the alert

  Used by the proxy only where its configuration refers to it. The example proxy configuration renames it to `description` for new incidents and to `work_notes` for incident updates.

* `_cmdb_ci_default` - No default

  Used by the proxy. The `sys_id` value of the configuration item to use if there is no `_cmdb_search`, or the search finds nothing. It can also be set in the `defaults` of the table in the proxy configuration. For example, defining a Managed Entity Attribute with a known `sys_id` and then using that like:

  ```yaml
  defaults:
    - set:
      _cmdb_ci_default: ${SNOW_SYS_ID}
  ```

* `_cmdb_search` - Example `name=${_NETPROBE_HOST}`

  Used by the proxy, if the client does not set `cmdb_ci` itself. The ServiceNow encoded query that the proxy uses to look up the `sys_id` of the configuration item. The supported format is documented across these pages:

  * <https://www.servicenow.com/docs/bundle/xanadu-platform-user-interface/page/use/using-lists/concept/c_EncodedQueryStrings.html>

  * <https://www.servicenow.com/docs/bundle/xanadu-platform-user-interface/page/use/common-ui-elements/reference/r_OpAvailableFiltersQueries.html>

* `_cmdb_table` - Default `cmdb_ci`

  Used by the proxy. The name of the table to search for the configuration item using `_cmdb_search` above. It must be the name of a table, which is letters, digits and underscores, and not a path, otherwise the proxy rejects the request.

* `_table` - Default `incident`

  Used by the client, to choose the proxy endpoint, and so the table in the proxy configuration, that the fields are sent to. This can be overridden by the command line `--table/-t` flags.

* `_profile` - Default `default`

  Used by the client. The name of the Action Group profile to use. This can be overridden by the command line `--profile/-p` flags.

* `_correlation_id` - Example `${_GATEWAY}${_NETPROBE_HOST}${_MANAGED_ENTITY}${_SAMPLER}${_DATAVIEW}${select:_ROWNAME+$_COLUMN:_HEADLINE:}`

  Used by the client. This is the text used to make the `correlation_id` field, which the proxy uses to search for an existing incident. The client sets `correlation_id` to the SHA1 hash of this text and does not send `_correlation_id` to the proxy. If a `correlation_id` field is set then this internal field is not used.

* `_update_only` - Default `false`

  Used by the proxy. If set to true, then incidents are only updated if they already exist. This can be useful where your monitoring should only update an existing incident, for example if a WARNING severity event is triggered that should only update an existing CRITICAL, but not raise it's own incident.

### Value Expansion

The client expands almost all the right-hand side values in its configuration file using the syntax below, when it builds the fields to send to the proxy. The proxy does not expand the values it receives. Expansion is nested, so that the value of a configuration item or the result of a function that itself contains an expansion is expanded in turn (to a depth of 10), but the values taken from the incident fields and from the environment are always used exactly as they are and are never expanded. Multiple expansion functions can be given in one entry and are concatenated as if they were all one string value, e.g.:

```yaml
    _subject: Geneos Alert on ${select:_NETPROBE_HOST:Unknown} | ${select:_DATAVIEW:None} | ${_ROWNAME} ${_COLUMN}
```

The standard _cordial_ expansion functions:

* `${env:ENV}` or `${ENV}`

  Return the value of the environment variable `ENV`. The second, shorter, format takes precedence of the config option below as `ENV` will very rarely contain a dot. In those very rare cases where environment variable names contain a dot character use the first format. If the environment variable does not exist then an empty string is substituted and no error is logged.

* `${config:ITEM.ITEM...}` or `${ITEM.ITEM...}`

  Return the value of the configuration item `ITEM.ITEM` etc. The second form only works when there is at least one dot separator in the configuration item path. This can be used to pull in the value of another configuration key (which can be done in native YAML, but this allows for clearer configurations). The item referred to is not expanded.

* `${file:/path/to/file}`

  Substitute the contents of the file given by the path. If the path starts `~/` then this is relative to the home directory of the user.

* `${http://example.com/path}` or `${https:///example.com/path}`

  Substitute the contents of the remote URL.

* `${enc:/path/to/aesfile:ENCRYPTED}`

  Decrypt the `ENCRYPTED` string using the AES file path given. Use this to embed credentials which cannot be decrypted without the AES file. To create a field of this format you can run `geneos aes password`.

Additional custom functions:

* `${match:ENV:PATTERN}` - evaluate PATTERN as a regular expression against the contents of `ENV` environment variable and return `true` or `false`. If ENV is zero-length - e.g. `${match::PATTERN}` (or not set) then `match` returns `false`

* `${nomatch:ENV:PATTERN}` - the opposite of `match`, returns `true` if the pattern does not match the value in the environment variable. If ENV is zero-length - e.g. `${nomatch::PATTERN}` (or not set) then `nomatch` returns `false`

* `${replace:ENV:/PATTERN/TEXT/}` - apply the regular expression `PATTERN` to the value in the `ENV` environment variable and replace **all** matches with `TEXT`. `PATTERN` and `TEXT` support the features provided by the Go `regexp` package. The forward slash (`/`) can be replaced with any character but must appear three times, beginning, middle and end. Special characters can be escaped with a backslash, including `}`, but you cannot escape the chosen delimiter, so instead replace it with something not in the pattern or replacement. Note that capture group references are not supported in the `TEXT` replacement.

  For example, to replace all spaces with underscores:

  * `${replace:_DATAVIEW:/ /_/}`

* `${select:ENV1:ENV2:...:DEFAULT}` - return the value of the first environment variable that is set (an empty string is seen as unset). The last field is a string returned as a default value if none of the environment variables are set. Remember to include the last colon directly followed by the closing `}` if the default value should be an empty string.

  Each ENVx field may also include multiple environment variable names separated by one of: `-`, ` `, `/`, `+` or `++`. A single plus (`+`) is a zero-width separator while a double plus (`++`) results in a single plus sign in the output. The other valid separators are included as-is. If any of the individual environment variables are set then this counts as if the whole field were set. This feature is useful for alternating between aggregate labels each as rowname and column versus headlines.

  For example:

  When `_ROWNAME` is `row`, `_COLUMN` is `data1` and `_HEADLINE` is `headline1` group:

  * `${select:_ROWNAME+_COLUMN:_HEADLINE:None}` becomes `rowdata1`

  * `${select:_ROWNAME/_COLUMN:_HEADLINE:None}` becomes `row/data1`

  And when `_ROWNAME` and `_COLUMN` are unset then:

  * `${select:_ROWNAME/_COLUMN:_HEADLINE:None}` becomes `headline1`

  Other separators are not valid and result in the field being ignored. Separators may appear before or after the environment variable names as well, but are not taken into account when checking if the values are set.

* `${field:FIELD1:FIELD2:...:DEFAULT}` - returns the current value of the first of the fields, as built so far by the client, that is set. As per `select` above, DEFAULT is a string that is returned if none of the fields are set.

### Client Actions Groups

Action Groups can contain one of each of the named entries below. The entries are evaluated in a specific order, as shown in the introduction above (and in the order of the sections below).

#### `if`

The `if` action evaluates either a single value or an array of values, which must all be true (and so an array of values acts like `AND`-ing the values together). If the test(s) are `true` then the rest of the group is actioned, if `false` then processing of the current group stops and any further groups are then evaluated.

Not providing an `if` is the same as using `if: true`.

The kinds of layout below are supported:

```yaml
defaults:
  # single TEST
  - if: TEST
    set: ...
  # list of TESTs
  - if:
    - TEST1
      TEST2
    set: ...
  # alternative list of TESTs
  - if: [ TEST1, TEST2 ]
    set: ... 
```

#### `set`

```yaml
set:
  key: value
  key: value
```

The `set` action, as the name suggests, sets the fields to the expanded values on the right.

#### `unset`

`unset` removes fields for the current set and can be one or more field names. `unset` only works on existing fields and will not affect further processing which results in the field being re-added.

```yaml
  if: ${match:_SEVERITY:\bok\b}
  unset: _text
```

#### `subgroup`

A `subgroup` introduces group(s) that contain further action group(s) as an array of YAML objects.

For example, these two `if` sections result in identical results:

```yaml
defaults:
  - if: TEST
    set: ...

  - if: TEST
    subgroup:
      - set: ...
```

Using `subgroup` is useful when further tests are required and these are also processed in top down order. For example, grouping together tests that all depends on a _parent_ value, such as testing a Managed Entity Attribute value. e.g.

```yaml
defaults:
  - if: ${match:ENVIRONMENT:\bPROD\b}$
    subgroup:
      - if: ${match:CATEGORY:\bDatabase\b}
        set:
          ...
```

See `break` below as a way of exiting a list of groups based on a test.

#### `break`

`break` evaluates the value(s) on the right, the same way as the `if` action, and terminates further processing of groups in the same parent group or section. Break is, however, evaluated last and so allows other actions to be processed in the same group and then (as the name suggests) break further processing below at the same level.

```yaml
  # long format
  - if: ${match:_SAMPLER:mySampler}
    break: true

  # combined
  - break: ${match:_SAMPLER:mySampler}

  # more actions
  - if: ${match:_SAMPLER:mySampler}
    set:
      _subject: Alert in ${_SAMPLER}
    break: true
```

#### `exit`

`exit` stops further processing and exits the program with the exit code given. The value is passed through expansion like other values.

### Client Configuration Sections

* `proxy`

  The first part of the configuration file is `proxy` and contains the settings on how to communicate with the proxy process.

  * `url`

    The URL of the proxy. This is normally of the form `https://HOSTNAME:PORT/snow/api/v2` where `HOSTNAME` is likely to be `localhost` and the default port is 3000. The port and path are `server.listen` and `server.path` in the proxy configuration, and if you are not responsible for configuring the proxy part of this integration then please obtain the correct value from the administrator.

  * `default-query` - No default

    The ServiceNow encoded query that the `query` command sends to the proxy if there is no `--query` flag. It is ignored by the `client` command. If neither is set, the proxy uses `name=` followed by its ServiceNow `username`, which is only useful for testing.

  * `authentication`

    The `authentication` section needs to match `server.authentication` in the proxy configuration. At this time only `token` is supported.

    * `token`

      A string which must match `server.authentication.token` in the proxy configuration. This value can be opaqued by using a _cordial_ AES encoded expansion value, such as that generated by `geneos aes password`.

  * `tls`

    If the `url` above uses a `https` scheme then the settings in this section take effect. They are ignored otherwise.

    * `skip-verify` - Default `false`

      By default the proxy certificate must both match the hostname portion or the URL and the certificate chain is also checked. If `true` then no certificate validation is done.

    * `chain`

      If set, `chain` is used to verify the proxy certificate. The chain should be one or more PEM encoded certificates and can either be given inline (for example as a multiline YAML value) or loaded from a file using `${file:/path/to/file.pem}` style expansion values.

      When no chain is given, then only the operating system PKI CA certificates are used for verification. Note that these are always used, even if a custom `chain` is set.

* `defaults`

  This section sets default values for fields. It is made up of a list of [Action Groups](#client-actions-groups) that are processed in the order given.

* `profiles`

  When the Geneos Gateway runs the integration client it can select a _profile_. If no profile is selected then a profile labelled `default` is used. Note that this is different to the top-level `defaults` above. Using profiles allows you to reduce the required nesting of tests  by categorising into related action groups, such a `opsview` or `infrastructure` and then using this name from different Geneos Actions or Alert/Effects in the Gateway.

  Each profile is made up of a list of [Action Groups](#client-actions-groups) and is processed in order.

## Proxy Configuration Reference

The proxy reads `servicenow2.proxy.yaml` from the same locations as above. The proxy expands the values in its own configuration file, using the standard functions in [Value Expansion](#value-expansion) (the client functions such as `match` and `select` are not available), but never the field values it receives from clients. Where a template, such as `search` or `response`, refers to a field, for example `${_subject}`, the value from the client is inserted exactly as it is.

### Proxy Configuration Sections

* `server`

  * `listen`

  * `path`

  * `tls`

    * `enabled`

    * `certificate`

    * `private-key`

  * `authentication`

    * `token`

* `servicenow`

  * `url`

  * `path`

  * `username`

  * `password`

  * `client-id`

  * `client-secret`

  The proxy authenticates to ServiceNow with HTTP Basic Auth using `username` and `password`, or, if `client-id` and `client-secret` are also set, with an OAuth password grant.

  Newer ServiceNow releases restrict Basic Auth for API access (the `glide.authenticate.basic_auth.restriction.enforce` system property). If it is enabled, the proxy's user must have the `snc_basic_auth_api_access` role (or be listed in `glide.authenticate.basic_auth.allowed_users`), otherwise every request is rejected with `401 User is not authenticated` even though the same user and password work in the web interface. The proxy reports this as a `502` and logs the ServiceNow error. The alternative is to use OAuth.

  * `timeout`

    The maximum time to wait for a response from ServiceNow, defaulting to `10s`.

* `servicenow.tables`

  Incidents can be applied to different tables, depending on the configuration. The example configures only the `incident` table. The `tables` section, under `servicenow`, is a list of tables, each containing the keys below. The client chooses the table with `_table` or `--table`, and the proxy rejects a request for a table that is not listed.

  * `name` - No default

    The name of the table in ServiceNow, e.g. `incident`

  * `search`

    `search` is the ServiceNow encoded query the proxy uses to look up an existing incident. `${cmdb_ci}` and `${correlation_id}` are replaced with the values from the request, exactly as received except that `^` is escaped so a value cannot add conditions. If not set, the proxy uses `active=true^cmdb_ci=${cmdb_ci}^correlation_id=${correlation_id}^ORDERBYDESCnumber`.

  * `response`

    This section defines the three messages, `created`, `updated` and `failed`, the proxy returns to the client, which the client prints. They can include the fields, by name, after all other processing is complete but before internal fields are removed, for example `${_subject}`, and `${_number}`, `${_timestamp}` and, for `failed`, `${_error}`, which the proxy sets. Field values are inserted exactly as they are received.

  * `defaults`

    The `defaults` section contains key/value pairs of field values that the proxy uses for any fields the client does not send.

  * `current-state`

    The proxy selects the block in `current-state` using the numeric state of the existing incident in ServiceNow, `0` if no existing incident is found, or `-1` for any state that has no block of its own. With no block for the state, the fields are sent as they are, less the internal fields.

    Each state-valued block can include the following (evaluated in the the order shown):

    * `defaults`

      `defaults` sets default values for the given current state. They only take effect for fields that are not already set, by the client or by the table `defaults` above.

    * `remove`

      A list of fields to remove.

      Note that all internal fields, those prefixed with an underscore (`_`), are removed after the evaluation done in `current-state`, whether or not there is a block for the state.

    * `rename`

      A list of old and new names for fields to rename. This is the configuration section where internal fields, like `_text` can be set to their final names, like `work_notes`

    * `must-include`

      A list of fields that must be present in the set at the point of evaluation, or an error is returned to the caller.

    * `exclude`

      If defined, a list of regular expressions. Fields that match any of them are removed.

    * `include` (or `filter`)

      If defined, a list of regular expressions. Fields that do not match at least one of them are removed. If there is no list then no filtering is performed. The expressions are not anchored, so `state` also matches `substate`; use `^state$` to match one field only. An invalid expression makes the proxy fail the request.

  * `query`

    The `query` section controls how the proxy answers the `query` command for this table.

    * `enabled` - Default `false`

      This should be set to `true` to enable the query endpoint.

    * `fields` - No default

      A list of fields names the proxy fetches and returns. The client cannot change these.

