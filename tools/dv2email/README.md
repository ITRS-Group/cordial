# dv2email - Dataview To EMail

`dv2email` is a lightweight program to capture and transform Geneos Dataviews to HTML or XLSX for sending as email.

You can also write the same data to local files using the `dv2email export` command.

## Requirements

The `dv2email` program is self-contained and needs external packages or libraries installed. You have to enable the REST Command API on your Geneos Gateways, for the dataview snapshots, and have the details for you SMTP EMail relay, including authentication details.

All credentials, both for the REST connection to the Gateway and the SMTP connection, can be stored encrypted in the configuration file or in a `cordial` credentials file.

The emails that `dv2email` sends can have a variety of attachment formations including:

* `text+html` - A standard HTML Email with a text alternative (for accessibility and more)
* `xlsx` - An XLSX spreadsheet
* `html` - Self-contained HTML from the HTML template
* `texttable` - Text-only formatted tables

Local files can be any combination of the above, except `text+html`, which is an email specific structure.

## Getting Started

### Configure Your Gateways

You have to enable the REST Command API in your Gateways. You should have a user account on the Gateways that support password authentication and is limited to `data` permissions, i.e. a read-only account. How to do this can be found in the following documentation:

* [REST Service 🔗](https://docs.itrsgroup.com/docs/geneos/current/processing/monitoring-and-alerts/geneos_commands_tr/index.html#rest-service)
* [Authentication 🔗](https://docs.itrsgroup.com/docs/geneos/current/security/access-controls/geneos_authentication_tr/index.html)

For the examples in this documentation we will use the `readonly` account name, but you can use any valid Genoes user name.

### Install `dv2email`

Install `dv2email` and, optionally, `geneos` by downloading and copying them to somewhere in your execution path (or you will have to use the full path to where they are installed). Note that `geneos` may be a existing directory name on your system, so it's wise to create a temporary directory for the download, like this:

```bash
mkdir /tmp/cordial
cd /tmp/cordial
curl -OL https://github.com/ITRS-Group/cordial/releases/latest/download/dv2email
curl -OL https://github.com/ITRS-Group/cordial/releases/latest/download/geneos
chmod +x dv2email geneos
sudo mv dv2email geneos /usr/local/bin
```

### Configure `dv2email`

Now create `dv2email.yaml` configuration file(s). You will need at least one file for the program to locate your Gateway and SMTP servers.

The release archive includes an `etc/geneos/dv2email/` directory containing `dv2email.defaults.yaml`, a copy of the
documented built-in defaults, as a reference when creating your configuration, along with the example templates described in [Example Templates](#example-templates) below.

In normal operation you should use these files:

* `${HOME}/.config/geneos/dv2email.yaml` - where `${HOME}` is the home directory of the user running the Gateway(s)

  This configuration file should contain common configuration that applies across all Gateways and also shared email server configurations and credentials.

* `dv2email.yaml` in the working directory (e.g. `geneos home gateway MyGateway`) of each Gateway

  This configuration file (see details below) should contain all customisations for the Gateway and the format of the emails you want to send. The contents of this file are merged with the file above, if it exists. Settings in this file take precedence.

If either file contains credentials, even when AES256 encrypted, they should be only readable by the Gateway user; that is `chmod 0400 dv2email.yaml`.

A very basic configuration file would look like this:

```yaml
gateway:
  host: localhost
  port: 7038
  use-tls: true
  allow-insecure: true
  name: GATEWAYEXAMPLE

email:
  smtp: smtp.example.com
  port: 465
  # default values, overridden by environment variables (`_TO`, etc.)
  # when running from a Gateway Action or Effect, or by command line
  # values - see below
  from: geneos@example.com
  to: alerts@example.com
  cc: cc@example.com
  bcc: bcc@example.com
  subject: Geneos Alert

  contents: [ text+html, images, xlsx ]

files: [ xlsx ]
```

There are many more configuration options, see further below for a complete reference.

### Store Credentials (optional)

Next, you can store credentials using the `geneos` program in the user's `credentials.yaml` file using `geneos login`. This is not necessary if you embed credentials in the `dv2email.yaml` files. There are two kinds of credential you can store, one set for the Gateway REST Command API and one for the SMTP server:

* `geneos login gateway:GATEWAYNAME -u READONLYUSER` or `geneos login gateway -u READONLYUSER`

  This will store credentials either for the gateway `GATEWAYNAME` or for all gateways and for the user `READONLYUSER`. You will be prompted to enter the password, twice.

* `geneos login smtp.example.com -u USERNAME`

  This will store credentials for your SMTP server for user `USERNAME`. You will be prompted for the password twice.

If you do not store your credentials this way then you must provide them directly in the `dv2email.yaml` configuration file.

### Test `dv2email`

You should now be able to test your configuration. You can do this by simulating a minimal alert on the command line, writing to a local file:

```bash
$ cd $(geneos home MyGateway)
$ _VARIABLEPATH='//dataview[(@name="DATAVIEWNAME")]' dv2email export
written dataviews-20231123112233.txt
written dataviews-20231123112233.xlsx
```

> ❕ Replace `DATAVIEWNAME` above with the name of a Dataview on your Gateway that is likely to match exactly one Dataview. If it matches more than one Dataview then `dv2email` will fetch and process each one.

You should see a list of file(s) written, or appropriate errors if there were problems connecting to the Gateway or locating the desired dataview. You should address any errors and try again before moving on to the next test.

Now, try the same but send the simulated alert as an email - which is the same but without the `export` command name:

```bash
$ cd $(geneos home MyGateway)
$ _VARIABLEPATH='//dataview[(@name="SOMEDATAVIEWNAME")]' dv2email
```

If the program returns with no output then it has succeeded in sending an email, otherwise review the errors and resolve them. Most issues will be related to authentication, either to the Gateways or to the email server.

### Update Templates

Update your templates to suite your needs. The built-in template produces output which state clearly that they are for testing and should be edited for local requirements. The templates (there is both an HTML and a plain text template) embedded into the binary are identical to the ones in the example configuration file included alongside the binary. See the `text-template` and `html-template` settings below.

Ready-made alternatives are included in the release archive, see [Example Templates](#example-templates) below.

#### Example Templates

The release archive contains these templates in the `etc/geneos/dv2email/` directory. Each style has a matching pair of HTML and plain text templates:

* `ac2-style.html.gotmpl` and `ac2-style.text.gotmpl`

  A close approximation of an Active Console 2 dataview: a title and sample line, the headlines, and a grey striped table with severity coloured cells.

* `material.html.gotmpl` and `material.text.gotmpl`

  A Material Design look with cards, a coloured alert bar, headline chips and tinted severity cells.

Both styles show a heading for the alert, starting with the `_MANAGED_ENTITY` so it is clear which entity the email is about, followed by a path built from `_GATEWAY`, `_PROBE`, `_MANAGED_ENTITY`, `_SAMPLER`, `_DATAVIEW` and the headline or row and column. The alert type, severity, value and, when set, the repeat count, creation, clear, suspend, resume and delete details are included. A trailing section lists the rule and the Knowledge Base Article URLs from `_KBA_URLS`, each as a link. Anything the Gateway has not set, for example when run from an Action rather than an Alert, is left out.

The dataview cell or headline that triggered the email, identified by `_ROWNAME` and `_COLUMN` or by `_HEADLINE`, is outlined in blue. All CSS is inside the HTML templates, so there are no other files to deploy.

To use them, copy the files to a location the user running the Gateway can read and refer to them from your `dv2email.yaml`:

```yaml
html:
  template: ${file:/path/to/material.html.gotmpl}

text:
  template: ${file:/path/to/material.text.gotmpl}
```

Templates can use a `split` function, which splits a string on a separator and drops any blank items. This is used to turn the newline separated `_KBA_URLS` into a list:

```gotmpl
{{range split .Env._KBA_URLS "\n"}}<a href="{{.}}">{{.}}</a><br>{{end}}
```

> 💡 Not all email clients support all CSS. The outline on the triggering cell, rounded corners, shadows and alternate row shading in particular may not be shown in clients such as Outlook for Windows, which renders HTML using Word. The severity colours are widely supported. Test with the clients you need to support.

### Set-up For Gateway Use

If you are happy with the results of your testing then you should be able to create and Action or Effect that is simply the program, like this:

```bash
/PATH-TO/dv2email
```

Replace `PATH-TO` with the installation directory, or if you have put the binary in the Gateway working directory then just use `./dv2email`

While there are some command line flags, you will not need to use them in normal operation as all the details are either in the configuration file(s) and the environment variables set by Geneos for Actions and Effects.

### Many Gateways On One Server

When a server runs many Gateways as the same user you do not need a `dv2email.yaml` in each Gateway's working directory. Use one shared configuration file, store the credentials once, and let `geneos` pass each Gateway's port to `dv2email` through the environment.

1. Put the settings that are the same for every Gateway in `${HOME}/.config/geneos/dv2email.yaml`, leaving out `gateway.port`:

   ```yaml
   gateway:
     host: localhost
     use-tls: true
     allow-insecure: true

   email:
     smtp: smtp.example.com
     from: geneos@example.com
     subject: Geneos Alert
   ```

2. Store the Gateway and SMTP credentials once, as the user that runs the Gateways:

   ```bash
   geneos login gateway -u readonly
   geneos login smtp.example.com -u USERNAME
   ```

   Use plain `gateway`, not `gateway:*`. With no `gateway.name` set, `dv2email` looks up `gateway`, which `gateway:*` does not match. The SMTP credential must be stored under the same string as `email.smtp`, so if `email.smtp` is an IPv4 address then use that address in `geneos login`. IPv6 addresses cannot be used as credential names.

3. Pass each Gateway's own port to `dv2email` using an environment variable that `geneos` sets when it starts the Gateway:

   ```bash
   geneos set gateway -e 'DV2EMAIL_GATEWAY_PORT=${config:port}'
   ```

   Use single quotes so that your shell does not expand `${config:port}`. The value is stored as given and `geneos` expands it with each Gateway's own `port` when it starts the Gateway. Without instance names the setting applies to every Gateway. You can check the result with `geneos command gateway`, which shows the environment for each Gateway.

   Restart the Gateways to pick up the new environment. `dv2email` inherits it when run from an Action or Effect. The `env` setting is not used for Gateways on Windows hosts.

4. If each Gateway has its own REST user, also pass the Gateway name and store one credential for each Gateway:

   ```bash
   geneos set gateway -e 'DV2EMAIL_GATEWAY_NAME=${config:name}'
   geneos login gateway:MyGateway -u readonly
   ```

   `dv2email` then looks up `gateway:MyGateway` and falls back to a plain `gateway` credential if there is none.

> [!CAUTION]
>
> The environment from step 3 is only passed to Actions and Effects that run on the Gateway host. A script Action with `runLocation` set to `netprobe` runs under the Netprobe, so it sees the Netprobe's environment instead and `dv2email` will not get the Gateway's port or name. Use `runLocation` `gateway`, which is the default, for `dv2email` Actions and Effects.

You can still put a `dv2email.yaml` in any Gateway's working directory to change settings, such as templates, for that Gateway only. It is merged over the shared file. The `DV2EMAIL_` environment variables override both files.

#### Environment Variables For Settings

Any setting can be given as an environment variable. Take the setting name, replace `.` and `-` with `_`, and add the `DV2EMAIL_` prefix. Case does not matter. For example:

| Setting                  | Environment Variable              |
| ------------------------ | --------------------------------- |
| `gateway.host`           | `DV2EMAIL_GATEWAY_HOST`           |
| `gateway.port`           | `DV2EMAIL_GATEWAY_PORT`           |
| `gateway.name`           | `DV2EMAIL_GATEWAY_NAME`           |
| `gateway.use-tls`        | `DV2EMAIL_GATEWAY_USE_TLS`        |
| `gateway.allow-insecure` | `DV2EMAIL_GATEWAY_ALLOW_INSECURE` |

These override all the configuration files. Other environment variables, without the prefix, are also copied into the configuration for use in `${...}` expansion and templates, but only as top-level names, so `GATEWAY_PORT` does not change `gateway.port`.

The SMTP connection can also be set with the `_SMTP_SERVER`, `_SMTP_PORT`, `_SMTP_USERNAME` and `_SMTP_PASSWORD` environment variables, which override both the configuration files and stored credentials. Avoid setting `_SMTP_PASSWORD` with `geneos set gateway -e`, as it is then stored as plain text in each Gateway's configuration.

#### How Credentials Are Matched

`dv2email` only looks for stored credentials when no `username` is set in its configuration. Stored credentials are matched against a search string: `gateway:NAME` (or `gateway` if no name is set) for the Gateway, and the `email.smtp` value for the SMTP server. A credential matches if its name is contained anywhere in the search string, or matches it as a wildcard pattern. If more than one matches, the longest name wins. This has some side effects:

* A credential for `gateway` is used for every Gateway that does not have its own `gateway:NAME` credential.

* A credential for `gateway:g1` also matches `gateway:g10` if `gateway:g10` has no credential of its own.

* A credential for `10.1.2.3` also matches the SMTP servers `10.1.2.30` and `110.1.2.3`.

* A domain credential such as `itrsgroup.com`, used for downloads, matches the SMTP server `smtp.itrsgroup.com` unless a longer name, for example `smtp.itrsgroup.com` itself, is stored.

* A `gateway` credential also matches any download URL that contains `gateway` when `geneos package` looks for credentials, unless a longer name such as `itrsgroup.com` matches first. If this is a concern, store `gateway:*` instead and set `DV2EMAIL_GATEWAY_NAME` as in step 4 above.

## How It Works

The program has been designed to primarily run from a Geneos Gateway Action or Effect and work with the environment variables that the Gateway sets when running an Action from a Rule or an Effect from an Alert.

To control the source, destinations and subject of the email `dv2email` looks for the following environment variables, which are normally set by Geneos when running from an Alert and Effect:

| Environment Variable | Description                                                                                                |
| -------------------- | ---------------------------------------------------------------------------------------------------------- |
| `_TO`                | The email address(es) to send to, as comma-separated values, also a command line flag `--to`               |
| `_CC`                | The email address(es) to send a copy to, as comma-separated values, also a command line flag `--cc`        |
| `_BCC`               | The email address(es) to send a blind copy to, as comma-separated values, also a command line flag `--bcc` |
| `_FROM`              | The email address to send from                                                                             |
| `_SUBJECT`           | The subject of the email, also a command line flag `--subject`                                             |

Note that the `_FROM` address is the *envelope* sender and is not directly related to the username of the authentication used for connecting to the SMTP server.

If any of these are set on the command line they override environment variables, which in turn override the configuration file settings. See [Order Of Precedence](#order-of-precedence) for the full order and the [Command Line Reference](#command-line-reference) for all flags.

The primary difference for `dv2email` is that when running from an `Alert` and `Effect` some of the email headers are automatically set based on the Notification set-up. `dv2email` will recognise these and process them as expected. For `Actions` the `To`, `From`, `Subject` items must be set. You can define defaults in the configuration files and override them using `userdata` functions in the Rule, e.g. (in the Geneos configuration):

```text
if value < 1 then
    userdata "_TO" "manager@example.com"
    userdata "_SUBJECT" "ALERT! System ABC is Broken!"
    run "dv2email Action"
else
...
```

The full list of environment variables and their values differ slightly based on which trigger is used and also the data item that the Action or Effect is run against. Full details are documented here:

* [`Actions` 🔗](https://docs.itrsgroup.com/docs/geneos/current/processing/monitoring-and-alerts/geneos_rulesactionsalerts_tr/index.html#action-configuration)
* [`Effects` 🔗](https://docs.itrsgroup.com/docs/geneos/7.9.0/processing/monitoring-and-alerts/geneos_rulesactionsalerts_tr/index.html#variables-passed-to-effect)

The contents of the email are assembled from the two templates (text and HTML), any image attachments and a dynamically created XLSX file.

> 💡 The HTML is sent as generated by the template and CSS is **not** inlined into the tags. Many email clients (GMail and others) only support a simple HTML5/CSS3 subset, so keep the template styling simple and test with the clients you need to support. The `--inline-css` flag is deprecated and has no effect.

### Running As A Geneos Command

To run the `dv2email` program as a right-click style command, allowing users to email dataviews, you have to use command line arguments to extract the XPath components from the command target. These command line arguments are:

```text
  -E, --entity NAME          entity name
  -S, --sampler NAME         sampler name
  -T, --type NAME            sampler type name
  -D, --dataview NAME        dataview name

  -t, --to "ADDR, ..."       To as comma-separated emails
  -c, --cc "ADDR, ..."       Cc as comma-separated emails
  -b, --bcc "ADDR, ..."      Bcc as comma-separated emails
  -s, --subject "TEXT"       Subject of the email
```

See the [Command Line Reference](#command-line-reference) for details of all flags.

A typical command (XML below) would be set-up like this. Remember to set the path to the program correctly!

![Send Dataview Command](screenshots/dv2email-1.png)

```xml

<command name="Send Dataview">
    <targets>
        <target>//dataview</target>
    </targets>
    <userCommand>
        <type>script</type>
        <runLocation>gateway</runLocation>
        <args>
            <arg>
                <static>./dv2email</static>
            </arg>
            <arg>
                <static>-E</static>
            </arg>
            <arg>
                <xpath>ancestor::managedEntity</xpath>
            </arg>
            <arg>
                <static>-S</static>
            </arg>
            <arg>
                <xpath>ancestor::sampler</xpath>
            </arg>
            <arg>
                <static>-T</static>
            </arg>
            <arg>
                <xpath>ancestor::sampler/@type</xpath>
            </arg>
            <arg>
                <static>-D</static>
            </arg>
            <arg>
                <xpath>ancestor-or-self::dataview</xpath>
            </arg>
            <arg>
                <static>-t</static>
            </arg>
            <arg>
                <userInput>
                    <description>To</description>
                    <singleLineString>user@example.com</singleLineString>
                    <requiredArgument>true</requiredArgument>
                </userInput>
            </arg>
        </args>
    </userCommand>
</command>
```

### Exporting to Local Files

The other mode of operation is to write the Dataview(s) to local files. To do this use the `dv2email export` sub-command.

The `dv2email export` command will accept the same environment variables settings for Dataview selection, allowing it to be run as an Action or Effect, or you can also set additional parameters for headline/row/column selection and ordering through command line flags, as below. Unlike sending an email, `export` does not read the `__HEADLINES`, `__ROWS`, `__COLUMNS`, `__ROWORDER` or `_FIRSTCOLUMN` environment variables. See [Flags For `export`](#flags-for-export) for details.

```text
Flags:
      --dir directory      destination directory, defaults to current
  -N, --rowname name       set row name
  -H, --headlines string   order and filter headlines, comma-separated
  -R, --rows string        filter rows, comma-separated
  -O, --order string       order rows, comma-separated column names with optional '+'/'-' suffixes
  -C, --columns string     order and filter columns, comma-separated

Global Flags:
  -f, --config string     config file (default is $HOME/.config/geneos/dv2email.yaml)
  -D, --dataview string   dataview name, ignored if _VARIABLEPATH set in environment
  -E, --entity string     entity name, ignored if _VARIABLEPATH set in environment
  -S, --sampler string    sampler name, ignored if _VARIABLEPATH set in environment
  -T, --type string       type name, ignored if _VARIABLEPATH set in environment
                          To explicitly select empty/no type use --type/-T ""
```

The list of file formats written is set through the top-level `files` option in the configuration file, see below.

## Command Line Reference

```text
dv2email [FLAGS]
dv2email export [FLAGS]
dv2email help [COMMAND]
```

With no command, `dv2email` fetches the selected Dataview(s) and sends them as an email. The `export` command writes them to local files instead. Use `-h` or `--help` with any command to see its flags.

### Order Of Precedence

When the same item can be set in more than one place, `dv2email` uses the first of these that is set:

1. Command line flags.

2. Environment variables, including those set by the Gateway for Actions and Effects, such as `_SUBJECT` or `_VARIABLEPATH`.

3. `DV2EMAIL_` prefixed environment variables, see [Environment Variables For Settings](#environment-variables-for-settings).

4. Configuration files, see [File locations](#file-locations).

5. Built-in defaults.

There are two exceptions:

* `_VARIABLEPATH` overrides the Dataview selection flags `--entity`, `--sampler`, `--type` and `--dataview`, which are ignored when it is set.

* The `export` command does not read the `_FIRSTCOLUMN`, `__HEADLINES`, `__ROWS`, `__COLUMNS` or `__ROWORDER` environment variables. It uses its own flags, then the configuration file settings.

An empty flag value is treated as not set, so `--subject ""` does not clear a subject set in the environment or configuration. The exception is `--type ""`, see below.

### Flags For All Commands

These flags can be used with `dv2email` and with `dv2email export`.

| Flag                | Description |
| ------------------- | ----------- |
| `-f`, `--config FILE` | Read only `FILE`, instead of searching for `dv2email.yaml` in the usual [File locations](#file-locations). |
| `-E`, `--entity NAME` | Select Dataviews on the Managed Entity `NAME`. |
| `-S`, `--sampler NAME` | Select Dataviews in the Sampler `NAME`. |
| `-T`, `--type NAME` | Select Dataviews in Samplers of type `NAME`. Only used together with `--sampler`. Use `--type ""` to select Samplers that have no type. If `--type` is not given then Samplers with any type, or no type, are selected. |
| `-D`, `--dataview NAME` | Select Dataviews called `NAME`. |
| `-h`, `--help` | Show the help for the command and exit. |

The four selection flags build a path of the form `//managedEntity[(@name="ENTITY")]/sampler[(@name="SAMPLER")][(@type="TYPE")]/dataview[(@name="DATAVIEW")]`. A flag that is not given leaves that part of the path unrestricted, so each matching Dataview on the Gateway is processed.

> ⚠️ If `_VARIABLEPATH` is not set and none of the selection flags are given then every Dataview on the Gateway is selected.

These selection flags are ignored if the `_VARIABLEPATH` environment variable is set, which the Gateway does for every Action and Effect. Unset it, or run `dv2email` as a Command, to select Dataviews with flags.

### Flags For Sending Email

These flags are only accepted by `dv2email` when sending an email, not by `export`.

| Flag                    | Environment Variable | Description |
| ----------------------- | -------------------- | ----------- |
| `-t`, `--to "ADDR, ..."`  | `_TO`      | Recipients, as a comma-separated list of email addresses. |
| `-c`, `--cc "ADDR, ..."`  | `_CC`      | Copy recipients, as a comma-separated list of email addresses. |
| `-b`, `--bcc "ADDR, ..."` | `_BCC`     | Blind copy recipients, as a comma-separated list of email addresses. |
| `-s`, `--subject "TEXT"`  | `_SUBJECT` | The subject of the email. |
| `-v`, `--version`         |            | Show the version and exit. |
| `-i`, `--inline-css`      |            | Deprecated and has no effect. It is accepted so that existing command lines still work. |

Each flag overrides the environment variable in the same row, which in turn overrides the `email.to`, `email.cc`, `email.bcc` and `email.subject` configuration settings. For example, an Action or Effect can use its own subject instead of the one the Gateway passes in `_SUBJECT`:

```bash
dv2email --subject "Disk space is running low"
```

There is no flag for the sender. Use the `_FROM` environment variable or the `email.from` setting.

The headline, row and column filters and the first column name come from the `__HEADLINES`, `__ROWS`, `__COLUMNS`, `__ROWORDER` and `_FIRSTCOLUMN` environment variables, each a comma-separated list, and then from the configuration file. There are no flags for them when sending email. See [Filters, Ordering and First Column](#filters-ordering-and-first-column).

### Flags For `export`

These flags are only accepted by `dv2email export`. Each one applies to every selected Dataview and replaces the matching configuration file setting.

| Flag                     | Configuration Setting | Description |
| ------------------------ | --------------------- | ----------- |
| `--dir DIRECTORY`        |                       | Write files to `DIRECTORY`, which is created if needed. Defaults to the current directory. |
| `-N`, `--rowname NAME`   | `first-column`        | Use `NAME` as the name of the first column, instead of `rowname`. |
| `-H`, `--headlines LIST` | `headline-filter`     | Keep only the headlines that match one of the comma-separated patterns. Headlines are not reordered. |
| `-R`, `--rows LIST`      | `row-filter`          | Keep only the rows whose name matches one of the comma-separated patterns. |
| `-O`, `--order COLUMN[+\|-]` | `row-order`       | Sort rows by the values in `COLUMN`, ascending with `+` (the default) or descending with `-`. Use the first column name, or `rowname`, to sort by row name. Only the first column given is used. |
| `-C`, `--columns LIST`   | `column-filter`       | Keep only the columns that match one of the comma-separated patterns. The first column is always kept. Columns are not reordered, use the `column-order` setting for that. |

Patterns are shell-style wildcards, as described in [Filters, Ordering and First Column](#filters-ordering-and-first-column). The file formats written are set by the `files` setting.

For example, to write the CPU Dataview from one Managed Entity, sorted by highest utilisation first, into `/tmp/reports`:

```bash
dv2email export -E server1 -S CPU -D CPU --order "percentUtilisation-" --dir /tmp/reports
```

### Hidden Flags

* `-d`, `--debug` turns on debug logging. It is not shown in the help output.

## Configuration Reference

### File locations

The `dv2email` program will look in three locations for a `dv2email.yaml` file and merge the contents in the following order (later versions of a value overrides previous ones):

1. `/etc/geneos` - a global configuration directory for `geneos`. These are general, global settings and in many instances this file is not used.

2. `${HOME}/.config/geneos` - the user's `geneos` configuration directory. This is the user running the program, which again will be typically the Gateway user.

3. `${PWD}` - Working directory of process - i.e. where you are when you run it, not the installation directory (`pwd`). This is normally the same as the working directory of the Gateway running it.

If the `--config`/`-f` flag is given then only that file is read, instead of the three above. Settings in `DV2EMAIL_` environment variables override all files, see [Environment Variables For Settings](#environment-variables-for-settings).

Additionally there is support for "defaults" files for all the above. You can have `dv2email.defaults.yaml` files in any of the above directories and these are read before the main configurations but after built-in defaults. They make a good option for complex templates that would otherwise pollute the visibility of other configuration options.

Note: If the program is renamed then the base name of the files above are also changed. e.g. if you rename the program `dv2mailserver` then the configuration files that the program searches for will be `dv2mailserver.yaml` and so on.

### Configuration Options

The configuration is in three parts; Gateway connectivity, EMail server connectivity and everything else. These are described below along with their defaults - a full copy of the default settings is at the end of this file, including the text and HTML templates:

* `gateway`

  This section is for the connectivity to the Gateway REST API. If `dv2email` is running alongside the Gateway then you probably only need to configure the username and password.

  * `host` - default `localhost`

    The hostname or IP address of the Gateway.

  * `port` - default `7038`

    The port that the Gateway accepts REST Commands on. The default is 7038 regardless of the `use-tls` setting below. This is intentional as the REST Command API will normally only accept commands on a secure port.

  * `use-tls` - default `true`

    Use a secure connection. This is the default for the REST Command API when enabled.

  * `allow-insecure` - default `true`

    This setting controls the checking of the Gateways server certificate and default to `true` as most Gateways will use private certificates.

    In a future release the program may be able to automatically check against the certificate chain created and maintained by the `geneos` program.

  * `timeout` - default `60s`

    The time allowed for all of the requests to the Gateway, from connecting to fetching the last dataview, as a duration such as `90s` or `2m`. Use `0` for no limit.

  * `username` - no default
  * `password` - no default

    The username and password used to authenticate to the Gateway REST Command API. The password should normally be AES256 encrypted using Geneos formatted secure passwords but enclosed in `cordial` expandable format. These can be generated using `geneos aes password`.

  * `name` - no default

    If no username and password are configured then the program tries to locate credentials using the value of `name` - typically the gateway name - that have been created and stored using `geneos login`. The credential used must be prefixed with `gateway:` to the login command. e.g.

    ```bash
    geneos login gateway:MyGateway -u readonly
    ```

    If there is no credential for `gateway:MyGateway` then a credential stored for plain `gateway` is used. If `name` is not set then only a `gateway` credential is looked for. See [How Credentials Are Matched](#how-credentials-are-matched).

* `email`

  * `smtp` - default `localhost`

    The hostname or IP of the SMTP server.

  * `port` - automatically selected unless set

    With `use-tls: default` or `force`, the client uses port `587`; `default` falls back to unencrypted port `25` if port 587 cannot be reached. With `use-tls: none`, it uses port `25`. With `use-tls: ssl`, it uses implicit TLS on port `465`. If `port` is set, that port is used without fallback. Port `465` uses implicit TLS unless `use-tls` is `none`.

  * `use-tls` - default `default`

    `default` uses STARTTLS when offered and otherwise allows clear-text SMTP, `force` requires STARTTLS, `none` disables TLS, and `ssl` enables implicit TLS. The `implicit` value is an alias for `ssl`.

  * `tls-skip-verify` - default `false`

    Set to `true` to skip SMTP server certificate verification. This is not recommended except for a trusted network and a server with a certificate that cannot otherwise be validated.

  * `username` - no default
  * `password` - no default

    The username and password to use for the SMTP connection. The password should be AES256 encrypted as for the Gateway password above.

    If `username` is not set, `dv2email` looks up credentials for the SMTP hostname in the Geneos credentials store. If no credentials are found, it attempts to connect without authentication. If `username` is set, `password` is used as given (and may be empty).

  * `_smtp_auth` - default `auto`

    When a username is configured, the strongest mechanism offered by the server is selected by default. This environment variable can select a different mechanism; supported values and the security implications of plaintext mechanisms are documented in the [`pkg/email` README](../../pkg/email/README.md).

  * `_smtp_timeout` - default `10` seconds

    Optionally set the SMTP timeout in seconds through the environment. It must be positive.

  * `contents` - default `[ text+html, images ]`

    This setting controls which content formats are sent in the resulting email. Future releases should add support for `text` and `html` attachments as files and perhaps textual tables.
    
    💡 A plain text body is **always** included and built from the `text-template`. The currently supported formats are:

    * `text+html`

      A MIME `multipart/alternative` HTML attachment is built from the `html-template`. Modern email clients will present only the HTML part, but the text body should match and is there to provide for accessibility and machine processing.

    * `images`

      Images are attached for reference from the HTML template above. They are defined in the separate `images` configuration section and are referred to in the HTML template using `cid` image references. See the default template for an example.

    * `xlsx`

      An XLSX format spreadsheet is attached and, depending on the configuration further below, will contain a worksheet (tab) for each Dataview which in turn will contain three tables of data; Metadata about the source of the Dataview, the Headings and the main data table.

  * `from` - no default
  * `to` - no default
  * `subject` - default `Geneos Alert`

* `files`- default `[ xlsx, html ]`

  A list of file formats to write using the `dv2email export` command. The available formats are: `texttable`, `html`, `xlsx`. There is no plain `text` or `text+html` formats as these are specific to email.

  File names are controlled by the respective format settings, see [Output Formats](#output-formats) below and have the same names as attachments in emails would. The destination directory is controlled through the `--dir` command line flag and cannot be set in the configuration file; the default is the current working directory.

#### Filters, Ordering and First Column

* `headline-filter` - default from Environment Variable `__HEADLINES` (note: two underscores)
* `column-filter` - default from Environment Variable `__COLUMNS` (note: two underscores)
* `column-order` - order of columns, defaults to the matching order above if not given
* `row-filter` - default from Environment Variable `__ROWS` (note: two underscores)
* `row-order` - default first column ascending
* `first-column` - default from Environment Variable `_FIRSTCOLUMN` (note: one underscore)

  These six configuration settings influence the way that Dataview cells are passed into the templates.
  
  The three `filter` items all work the same way but have some differences depending on the dimension of data they apply to. The configuration formats all follow the same pattern:

  ```yaml
  column-filter:
    pattern1: [ item1, item2, item3 ]
    pattern2: [ item4, item5, item6 ]
    '*': [ other, values ]
  ```

  The pattern on the left is matched against the Dataview name and for all the patterns that match the longest match is selected. This means you can have specific configuration for one Dataview and then more general defaults for others. The pattern matching is not a regular expression but the simpler shell style file patterns known as `globbing`. The supported patterns are documented in the Go [path.Match 🔗](https://pkg.go.dev/path#Match) docs. The final pattern above, the catch-all wildcard must be enclosed in quotes for YAML to be valid.

  Once the list of items is matched they are then applied to the data set in the following ways:

  * headlines
  
    Headline cells are kept if their name matches any of the items, applied as patterns to `path.Match`. Headlines cannot be ordered. e.g.

    ```yaml
    headline-filter:
      'SOMEDATAVIEW': [ 'Headline1', 'Headline2', 'another*' ]
      '*': [ 'Headline*' ]
    ```

  * columns
  
    Columns are kept if their name matches any of the items listed, with the exception of the first column which is the special row name and is never filtered or re-ordered. `column-filter` does not change the order of the columns, which is the order in the Dataview unless a `column-order` is also specified.

    The first column, the literal `rowname`, is special and is always included. If the program is called from the Gateway on a Dataview table cell then the environment variable `_FIRSTCOLUMN` is set and this is used instead of the literal `rowname`. The configuration item `first-column` can be used, with the same syntax as for the filters above, to define the name on a per-Dataview basis.

    ```yaml
    column-filter:
      'SOMEDATAVIEW': [ 'Column1', 'Column2', 'another*' ]
      '*': [ 'Column*' ]
    column-order:
      'SOMEDATAVIEW': [ 'Column2', 'Column1', 'another*' ]
      '*': [ 'Column*' ]
    ```

  * rows - each item is matched against the rowname using the same `globbing` rules as above and a row is kept if it matches any item. The total set of rows matched is passed to the template in the `Rows` slice. The order of `Rows` is further refined by the `row-order` item (see below).



  Rows can be ordered by one column, including the name of the first column (or `rowname` if none is defined) using a similar pattern match to the filters above. Only the first item is used and it must be an exact match for a column name followed by an option '+' or '-' to indicate ascending or descending order, respectively.

#### Output Formats

Settings for each type of email attachment.

For all the settings in this section, lookup tables are dynamically built for each dataview processed and can be referenced in "expandable" format, e.g. `${gateway}`.

From the XPath to the Dataview:

| Name | Description |
|------|-------|
| `${gateway}` | The Gateway name |
| `${probe}` | The Probe name |
| `${entity}` | The Managed Enitity name |
| `${sampler}` | The Sampler name |
| `${type}` | The Type name (can be empty) |
| `${dataview}` | The Dataview Name |

Time and date, for use to distinguish values, all in the local timezone:

| Name | Description |
|------|-------|
| `${date}` | The date in the format `YYYYMMDD` |
| `${time}` | The time in the format `HHMMSS` |
| `${datetime}` | The time in ISO8601 format |

* `text`

  * `filename` - default `dataviews-${date}${time}.txt`

  When a text attachment is also used, not yet implemented, this is the name of the attachment.

  * `template` - default `${config:text-template}`
  
  The contents of the text template, see [Templates](#templates) below. 

  * `type` - default `single`
  
  The type of text attachments and their content. The default `single` produces a single text block which aggregates all the Dataviews matched by the XPath or command line arguments. Not yet implemented, but a `multiple` value would result in one text attachment per Dataview. The main body of the EMail in this mode is yet to be defined.

* `html`

  * `filename` - default `dataviews-${date}${time}.html`

    When an HTML attachment is also used, not yet implemented, this is the name of the attachment.

  * `template` - default `${config:html-template}`

    The contents of the HTML template, see [Templates](#templates) below.

  * `type` - default `single`

    The type of HTML attachments and their content. The default `single` produces a single HTML block which aggregates all the Dataviews matched by the XPath or command line arguments. Not yet implemented, but a `multiple` value would result in one HTML attachment per Dataview.

* `xlsx`

  * `filename` - default `dataviews-${date}${time}.xlsx`

    The name of the attachment.

  * `sheetname` - default `auto`

    This setting controls how sheets (worksheets) in each XLSX file are named. The default `auto` setting applies the following rules:

    | Dataviews | Entities | Naming |
    |-----------|----------|--------|
    | Single | Single | The worksheet is named for the Dataview, truncated to a maximum of 31 characters |
    | Multiple | Single | Each worksheet is named for the Dataview, truncated to 31 characters |
    | Multiple | Multiple | Each worksheet is named `${entity}-${dataview}`, truncated to 31 characters |

    Any other value is used to name each worksheet, but names are limited to 31 characters.

  * `type` - default `single` # / multiple (per dataview)

    The type of XLSX attachments and their content. The default `single` produces a single XLSX attachment with one worksheet per Dataview, named as above. Not yet implemented, but a `multiple` value would result in one XLSX attachment per Dataview.

  * `password` - no default

    If defined then each XLSX attachment is protected with the password given. This can be used to protect confidential information in the Dataview from unintentional sharing or accidental viewing by unauthorised recipients. The encryption used is AES-256 as per the Open XML standards.

  * `column-width` - default `20.0`

    The default column is fixed at 20.0, but if set to 0 (zero) then the `dv2email` program tries to set each column width based on the widest content over the Headline and the columns of the main data table. As columns are shared by three tables per worksheet this can result in difficult to view results.

  * `style` - default `TableStyleMedium2`
  
    The style for the data table part of the worksheet. These follow the standard name for XLSX Tables, as list can be seen here: <https://xuri.me/excelize/en/utils.html#AddTable>

  * `row-stripes` - default `true`

    If set to `true` then rows in the main data table are striped light and dark, depending on the `style` chosen above.

  * `column-stripes` - default `false`

    If set to `true` then columns in the main data table are striped light and dark, depending on the `style` chosen above.

* `images`

  A map of image files to embed into the resulting email. The name on the left is used as the `cid` value. When `images` is included in `email.contents` (the default), a built-in Geneos logo is embedded as `logo.png`; configuring `logo.png` overrides it. Other configured images are added alongside it. For example:

  ```yaml
  images:
    logo1.png: /path/to/my/logo.png
    alert.png: ~/images/another/image.png
  ```

  The path to the images should be an absolute path, or start with `~/`, which `dv2email` replaces with the home directory of the user running it. Other relative paths may not evaluate as expected, depending on the working directory when `dv2email` is executed.

  💡 In future releases it may be possible to refer to images using URLs or other "expandable" formats.

#### Templates

The two templates below are used to build the text body and, by default, a MIME `multipart/alternative` HTML message. You should ensure that changes in one template are correctly reflected in the other as normally both are used and an unchanged text template, for example, may expose data that is not rendered in an updated HTML template and visa versa.

💡 The two top-level configuration names below are not used directly bu instead are referenced from `attachments.text.template` and `attachments.html.template` (see above). This can be used to defined multiple templates in a defaults configuration file and then reference different templates in Gateway specific `dv2email.yaml` files without having to duplicate the template contents.

The templates are passed the following data structure:

```go
type DV2EMailData struct {
  // Dataviews is a slice of each Dataview's data, including Columns
  // and Rows which are ordered names for the columns and rows
  // respectively, suitable for range loops. See
  // https://pkg.go.dev/github.com/itrs-group/cordial/pkg/geneos/commands#Dataview
  // for details
  Dataviews []*commands.Dataview

  // Env is a map of environment variable, names to values
  Env       map[string]string
}
```

* `text-template`

  A template in [text/template](https://pkg.go.dev/text/template) format to be used to generate the plain text to be used as the `text/plain` alternative part in the email. This part of the email is not normally visible in modern email clients but it is used for assistive text readers and other accessibility tools and should be used to describe the contents of the email.

  The default, embedded text template is very simple:

  ```gotmpl
  This email has been generated by the ITRS Geneos system using the
  dv2email program. If you did not expect to received this email then
  please contact the sender.

  Environment Variables:
  {{range $key, $value := .Env}}
  * {{$key}}={{$value -}}
  {{end}}
  ```

* `html-template`

  A template in [html/template](https://pkg.go.dev/html/template) format to be used to generate the HTML to be used as the `text/html` alternative part of the email.

  The data available to the template (and the text template above) is detailed in the `dv2email.yaml` file.

  For both template types it is possible to include the contents of a file or a URL using "expandable" syntax, like this:

  ```yaml
  text
    template: ${https://myserver.example.com/files/txt.gotmpl}
  
  html
    template: ${file:/path/to/template.gotmpl}
  ```

  The default, embedded HTML template is:

  ```gotmpl
  <html>
  <head>
    <style>
      .CRITICAL {
        background-color: crimson;
        color: white;
      }

      .WARNING {
        background-color: gold;
        color: black;
      }

      .OK {
        background-color: limegreen;
        color: white;
      }

      .UNDEFINED {
        background-color: lightgrey;
        color: black;
      }

      table, th, td {
        table-layout: fixed;
        font-family: Lucida Console, monospace;
        border: 1px solid black;
        border-collapse: collapse;
        padding: 5px;
        text-align: left;
        vertical-align: top;
      }

      td {
        word-wrap: break-word;
      }

      .envname {
        width: 25%;
      }

      dt {
        font-weight: bold;
      }

      .dataview {
        /* border: 1px solid black; */
        padding: 5px;
      }

      .headlines {
        border: 1px solid white;
      }

      .rows {
        font-size: 0.8em;
      }

      .target {
        border: 3px solid blue;
      }
    </style>
  </head>
  <body>
    <a href="https://www.itrsgroup.com/products/geneos"><img src="cid:logo.png"/></a>

    <h1>ITRS Geneos DV2EMAIL Default Template</h1>

    <p>This content has been generated by the default template built
    into the dv2email program from the ITRS <a
    href="https://github.com/ITRS-Group/cordial">cordial</a> tool set.
    It is normally only seen when testing. If you did not expect to
    receive this please contact the sender and let them know.</p>

    <h2>Dataviews</h2>

    <p>These Dataviews matched the input <b>_VARIABLEPATH</b>:
    <code>{{.Env._VARIABLEPATH}}</code></p>

    <p></p>

    {{range $index, $dataview := .Dataviews}}

    <table class="dataview">
      <tbody>
        <tr><th>Dataview</th><td>{{.Name}}</td></tr>
        <tr><th>XPath</th><td>{{.XPath}}</td></tr>
        <tr><th>Last Sample</th><td>{{.SampleTime}}</td></tr>
        <tr>
          <th>Headlines</th>
          <td>
            <table class="headlines">
              <tbody>
                {{range $headline, $values := .Headlines}}<tr>
                  <th class="headlines">{{$headline}}</th>
                  <td class="headlines {{.Severity}} {{if and (eq $.Env._HEADLINE $headline)}} target{{end}}">{{$values.Value}}</td>
                </tr>
                {{end}}
              </tbody>
            </table>
          </td>
        </tr>
        <tr>
          <th>Rows</th>
          <td>
            <table class="rows">
              <thead>
                {{range .ColumnOrder}}<th>{{.}}</th>{{end}}
              </thead>
              <tbody>
                {{range $row := .RowOrder}}
                <tr>
                  <th>{{$row}}</th>
                  {{range $i, $column := $dataview.ColumnOrder}}
                      {{if ne $i 0}}
                        {{with (index $dataview.Table $row $column)}}
                          <td class="cells {{.Severity}}{{if and (eq $.Env._ROWNAME $row) (eq $.Env._COLUMN $column)}} target{{end}}">{{.Value}}</td>
                        {{end}}
                      {{end}}
                  {{end}}
                </tr>
                {{end}}
              </tbody>
            </table>
          </td>
        </tr>
      </tbody>
    </table>

    <hr>

    {{end}}

    <h2>Environment Variables</h2>
    <table style="width: 100%;">
      <thead>
        <th class="envname">Name</th>
        <th>Value</th>
      </thead>
      <tbody>
        {{range $key, $value := .Env}}<tr>
          <th class="envname">{{$key}}</th>
          <td style="word-wrap: break-word;">{{$value}}</td>
        </tr>{{end}}
      </tbody>
    </table>
  </body>
  </html>
  ```
