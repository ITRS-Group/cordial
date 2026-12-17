# Profiles

Use a profile to deploy and configure a named group of Geneos instances. A profile can create instances, update existing instances, and build Self-Announcing Netprobe (SAN) managed entities from the components installed on a host.

The profile definition is YAML. The installed `profile` instance stores deployment options. It is not a monitoring process.

## Select the Profile File

On Linux, the normal user file is `~/.config/geneos/profiles.yaml`. If `XDG_CONFIG_HOME` is set, the user configuration directory follows that setting. The system configuration location is `/etc/geneos/profiles.yaml`. The command does not search the current directory for this file.

If no profile file is found, `geneos` uses embedded defaults. During initialisation, it writes the defaults to the user configuration directory if the file does not exist. It does not overwrite an existing file.

To select another file, use the global `--profiles` option:

```bash
geneos --profiles ~/config/profiles.yaml profile list
```

When you add or deploy a profile from a file, Geneos stores its absolute path as `config.profiles` on the installed profile instance. Later rebuilds and redeploys read that file again; you do not have to repeat `--profiles`. An explicit `--profiles` overrides the saved path for that command. A rebuild uses the override once, while a redeploy saves it. If there is no saved path, normal profile file lookup applies. If a saved file is missing or unreadable, Geneos reports an error instead of silently using another definition.

Use `geneos set profile NAME config.profiles=/path/to/custom.yaml` to change the saved source. Keep custom YAML outside the standard user configuration path: `geneos profile install` writes to the standard path by default, not to the saved source. Use `--output` to choose another destination explicitly.

The supplied configuration is [internal/profile/profiles.defaults.yaml](../../profile/profiles.defaults.yaml). Use it as an example. Put installation-specific changes in your selected profile file, not in the source file.

Supplied Gateway profiles use `${site}` for configuration include paths. Choose a site name representing the company, customer, or client using the deployment, rather than a region or environment. For example, for Acme Corp, `geneos config set site=acme` resolves `../../includes/${site}-config/${site}-config.layer1.server-health.xml` to `../../includes/acme-config/acme-config.layer1.server-health.xml`.

> [!NOTE]
> Please note the following when choosing and using a site name:
>
> - The site name is currently used for Gateway configuration include directories and filename prefixes, including paths in supplied profiles, but future releases may use it for other features.
>
> - Spaces become underscores in paths. The resulting name must be a safe single directory path component and cannot conflict with Gateway directories such as `config` or `includes`.
>
> - If no site name is set, the directory and prefix are `local`.
>
> - Only one site name is supported per installation.
>
> - Use the same site name on all Geneos servers for consistent paths.
>
> - Changing the site name later can have unforeseen effects: existing Gateway setups and user profile files are not rewritten. Review them, update literal legacy profile paths to use `${site}` if needed, and run `geneos includes install` to populate the new site directory.

## Use a Supplied Profile

### Inspect the Definitions

1. List the profiles in the selected file:

   ```bash
   geneos profile list
   ```

    The list includes each profile's description and its source file. Use `--format` (`-f`) to choose `column` (the default), `table`, `csv`, `json`, `pretty` (indented JSON), or `toolkit` output.

2. Read the help for a named profile:

   ```bash
   geneos help profile health-agent
   ```

3. Check its definition in your profile file. In particular, check ports, include paths, Gateway Types, and certificate requirements before deployment.

| Profile | Components and purpose |
| --- | --- |
| `all` | A Gateway named for the host with `options=-stats` and the Layer 0 to 2 best-practice includes and their site configuration includes (remove any you do not want), a Webserver named for the host, a Netprobe named `localhost`, and a License Daemon named `perm`. The License Daemon uses port `7041`. |
| `demo` | A Gateway named `Demo Gateway` with `options=-demo -stats`, a Netprobe, and a Webserver named `Demo Webserver`. The Gateway has all of the supplied versioned includes (Layer 0 and its authentication file, Layer 1, both Layer 2 includes and Layer 3) with their site configuration includes. The Webserver port is `8443`, or `8080` when `--insecure` is selected. |
| `health-agent` | A Monitoring Health SAN named `<hostname> Health`. It requests host monitoring and creates managed entities for installed Geneos components. |
| `health-gateway` | A Health Gateway named `<hostname> Health`, with best-practice includes and a Netprobe named `<hostname> Probe Health`. It is the receiving side of a Monitoring Health installation. |

`all` is a starting example, not an inherited base profile. Profiles do not inherit settings from one another.

Monitoring Health was previously known as Monitor-Of-The-Monitors (MOTM); the supplied `motm` and `motm-gateway` profiles are now `health-agent` and `health-gateway`.

> [!IMPORTANT]
> Existing profile files, installed instances, saved options and Gateway references are not renamed automatically. Back up customised definitions and instance configurations, then update scripts, filters and references using the old names, `CATEGORY=MOTM` or `COMPONENT=MOTM-SAN`. Deploying the new profiles can create additional instances with new names; preserve the necessary options and validate the new setup before retiring the old one. `geneos profile install` backs up an existing destination file before replacing it with the embedded defaults, so merge any customisations back afterwards.

### Initialise a Demo Installation

Use `init` for a new installation. You need access to suitable release archives or an ITRS download account. The include files referenced by `demo` must be available at the configured paths.

1. Initialise and deploy the profile. Replace the account and absolute directory path:

   ```bash
   geneos init demo /opt/itrs/geneos --site acme --username user@example.com
   ```

   Enter the download password when prompted. Use `--archive /opt/itrs/releases` to use previously downloaded release archives without falling back to downloads if a matching archive is unavailable. An `--archive` URL is fetched directly. With `init`, `--minimal` selects the minimal Netprobe package for the supplied profiles.

2. Check the installed instances and their status:

   ```bash
   geneos list
   geneos ps
   ```

3. Check generated configuration and logs before you use the installation for monitoring.

`init` requests start-up for the profile instance. Do not assume that its monitoring processes are running: check `geneos ps` and use `geneos start profile demo` if required. For an existing installation, use `geneos deploy profile NAME` to deploy a profile, then use `geneos start profile NAME` to start its instances. See the [init command reference](../../../docs/geneos_init.md) and [deploy command reference](../../../docs/geneos_deploy.md) for installation and download options.

### Deploy a Monitoring Health endpoint

Use this procedure on an existing Geneos host. The receiving Gateway must have the Types requested by the profile. For TLS, both sides must trust the certificate chain.

1. Check the Gateway address and the Types in the `health-agent` definition.

2. Deploy the profile with an issued certificate bundle. The bundle must contain the SAN's certificate, private key, and certificate chain:

   ```bash
   geneos deploy profile health-agent \
     --gateway health-a.example.com:7038 \
     --gateway health-b.example.com:7038 \
     --attribute ENVIRONMENT=Production \
     --certs-bundle /opt/itrs/certs/health-san.pem
   ```

   Repeat `--gateway` and `--attribute` as required. For a password-protected PKCS#12 bundle, supply the password as described in the [deploy command reference](../../../docs/geneos_deploy.md). Do not put clear-text passwords in the profile file.

3. Start the instances in the profile:

   ```bash
   geneos start profile health-agent
   ```

4. Confirm that its managed entities appear on the receiving Gateway.

After you add or remove a monitored component, [rebuild the profile](#apply-changes) to update the managed entities.

## Create a Profile

The top-level `profiles` key maps unique profile names to definitions. Each definition contains metadata and component entries.

Use canonical component names where possible. The profile application handlers support `gateway`, `licd`, `netprobe`, `minimal`, `webserver`, `san`, and `floating`. Registered aliases, such as `gateways` and `netprobes`, are also accepted. Do not assume that every component supported by `geneos` has a profile application handler.

Use a YAML list for component instances. A single mapping is also accepted, as shown by the supplied `demo` and `health-agent` profiles. The list form makes it easier to add another instance.

1. Add this definition to the `profiles` mapping in your selected file. Do not add a second top-level `profiles` key:

   ```yaml
   profiles:
     application:
       _short: Application monitoring
       _description: |
         Deploy an application Gateway and Netprobe.
       gateway:
         - name: application-gateway
           params:
             - gatewayname=Application Gateway

             - port=7100
       netprobe:
         - name: application-probe
           params:
             - port=7105
   ```

2. Confirm that `geneos` can read the file:

   ```bash
   geneos --profiles ~/config/profiles.yaml profile list
   ```

   This lists definitions. It does not validate include files, ports, Types, or certificates.

3. Deploy the profile into your configured installation:

   ```bash
   geneos --profiles ~/config/profiles.yaml deploy profile application
   ```

4. Inspect the resulting configuration:

   ```bash
   geneos show gateway application-gateway
   geneos show netprobe application-probe
   ```

5. Start the profile's instances when the configuration is correct:

   ```bash
   geneos --profiles ~/config/profiles.yaml start profile application
   ```

Choose ports that are free on the host. The Gateway's internal name, `gatewayname`, can differ from the instance name used in commands.

## Common Configuration

### Profile Metadata

| Key | Meaning |
| --- | --- |
| `_short` | Description shown by `geneos profile list`. |
| `_description` | Markdown description shown by `geneos profile --help NAME`. |

Keys that start with `_` are not treated as component entries. The top-level `version` in the supplied file identifies that configuration example; it does not select the software release to install. Use deployment options for release selection.

### Instance Keys

| Key | Format and use |
| --- | --- |
| `name` | Required, non-empty instance name. Supports expansion. Use a unique name within the component type. A package prefix, such as `minimal:probe1`, selects an alternative package where supported. |
| `env` | List of `NAME=VALUE` strings. Sets the process environment for the instance. |
| `params` | List of `KEY=VALUE` strings. Sets instance configuration parameters, such as `port`, `gatewayname`, or `logfile`. The available parameters depend on the component. |
| `imports` | List of `[DEST=]PATH\|URL` strings. Imports files into the instance directory. `DEST` must be relative to, and below, that directory. Without `DEST`, the source file name is used. |
| `component` | Settings for the component directory shared by all instances of the type, rather than for the instance. See [Component Files](#component-files). |
| `jre` | `yes`, `no` or `auto`. For `netprobe` and `minimal` entries, selects the release package that bundles a Java runtime (`yes`) or not (`no`) when the package is installed by `deploy` or `init`. The default, `auto`, is `yes` for `netprobe` and `no` for `minimal`. The `--jre` command-line option overrides this. Ignored for other components and for releases before 7.13.0. |
| `cert-bundle` | Certificate bundle source: a file path or PEM data. Used to import instance certificates. |
| `cert-bundle-password` | Password for a password-protected certificate bundle. Supports cordial secret expansion. |

Example instance entry:

```yaml
netprobe:
  - name: application-probe
    env:
      - JAVA_HOME=/usr/lib/jvm/java-17
    params:
      - port=7105
    imports:
      - application.conf=/opt/itrs/config/application.conf
```

### Component Files

The `imports` list under `component` imports files into a subdirectory of the component directory, the directory two levels above each instance's working directory. For example, the component directory is `gateway` for a Gateway and `netprobe` for a Netprobe or a Minimal Netprobe. It works like `geneos import TYPE --common`, so a profile can put in place the include files and other shared files that its instances use.

Each entry has the form `DEST=PATH|URL` and supports the same expansion as the instance `imports`. Unlike the instance `imports`, `DEST` is required:

* `DEST` must name a subdirectory of the component directory, either as `DIR/`, to use the source file name in that directory, or as `DIR/FILE`. A file can't be written to the component directory itself.

* `DEST` must be relative to, and below, the component directory.

* `DEST` must not be in a directory of instances, such as `gateway/gateways` or `netprobe/minimals`, so that a profile can't change the files of an instance this way.

Give the file name in `DEST` for a URL, because the file name sent by the web server can differ from the last part of the URL.

```yaml
gateway:
  - name: ${hostname}
    component:
      imports:
        - includes/=https://example.com/includes/itrs.layer0.foundation.xml
        - includes/${site}-config/=/opt/itrs/includes/${site}-config.layer0.foundation.xml
    includes:
      10000: ../../includes/itrs.layer0.foundation.xml
      500: ../../includes/${site}-config/${site}-config.layer0.foundation.xml
```

The files are imported each time the profile is applied, before its instances are created, changed or rebuilt:

* A destination with the same contents is left alone.

* A destination with different contents is replaced, and the old file is kept with a timestamped `.old` suffix.

The files are shared, so take care when more than one profile, or something other than a profile, manages the same file. A profile cannot import two different sources to the same file. All the entries in the profile are checked before any file is imported, and if two entries give the same destination with different sources then nothing is imported and an error names both entries. Entries that repeat both the destination and the source are imported once.

For component parameters, see the [show command reference](../../../docs/geneos_show.md) and [set command reference](../../../docs/geneos_set.md). Profiles record their name in each applied instance's `config.profile` setting.

## Value Expansion

Expansion replaces `${...}` text when the profile is applied. Use it in instance names, common string values, SAN Gateway lists, SAN Types and attributes, SAN managed-entity names, and SAN variable values. Do not assume that every YAML key is expanded in the same context.

| Form | Result |
| --- | --- |
| `${hostname}` | Host name supplied by the profile lookup table. |
| `${execpath}` | Absolute path to the running `geneos` executable, with symlinks resolved. |
| `${site}` | Site name with spaces replaced by underscores, or `local` when unset. |
| `${env:NAME}` | Environment variable from the `geneos` process. An unset variable produces an empty value. |
| `${option:EXPRESSION}` | Result of a `goval` expression using selected command options and `NAME=VALUE` arguments. |
| `${config:KEY}` | Value from the current configuration. In a SAN `for-each` entry, this is the matched instance's configuration. |
| `${type}` | Component type of the matched instance in a SAN managed-entity entry with `for-each` (for example, `gateway`). Available in `name`, `types`, `attributes`, and `variables`. |
| `${expr:EXPRESSION}` | Result of a `goval` expression using current configuration values. Process environment variables are available through the `env` map. |
| `${select:KEY1:KEY2:DEFAULT}` | First non-empty string configuration value, or the final literal default. Use an empty final field to return an empty string. |
| `${replace:KEY1:KEY2:/PATTERN/TEXT/}` | Regular-expression replacement on the first non-empty string configuration value. The final delimiter must match the other delimiters. A delimiter other than `/` is allowed, but not `:`. |
| `${joinpath:KEY:"literal":KEY}` | Resolves unquoted segments from configuration items, then the active lookup table; double-quoted segments are literal. The joined path is then cleaned using slash-based path rules. |

For example, `${joinpath:home:"logs":logfile}` joins the `home` and `logfile` configuration values with the literal `logs` directory.

Examples from the supplied profiles:

```yaml
name: ${option:minimal?"minimal:":""}localhost
params:
  - port=${option:insecure?8080:8443}
```

Examples within a SAN `for-each` entry:

```yaml
name: ${replace:gatewayname:name:/ /_/} Gateway
variables:
  - name: logfile
    type: string
    value: ${config:home}/${config:logfile}
```

The option names supplied from flags are `attribute`, `base`, `env`, `gateway`, `include`, `insecure`, `licence`, `minimal`, `name`, `type`, and `variable`, where the command defines them. Flag defaults are included. This is not a list of flags accepted by every command. In particular, `--minimal` and `--licence` are `init` options, not `deploy` options.

Additional command arguments in `NAME=VALUE` form can supply option values. For example, a profile can use `name: ${option:site}` and be deployed with:

```bash
geneos deploy profile application site=application-gateway
```

These arguments are saved with the profile options. They are not automatically applied as parameters to every component. Likewise, use `${option:gateway}` or `${option:attribute}` in a definition when you want those command options to control its SAN configuration.

Use `geneos set profile NAME -g HOST:PORT` to update saved Gateway options, or `geneos set profile NAME site=VALUE` to update an option used as `${option:site}`. Repeatable options are merged by name. `geneos unset profile NAME -g HOST` removes a saved Gateway option, and `geneos unset profile NAME -k site` removes a named option. Both commands reapply the profile rather than setting or removing the values directly on every member.

For either command, add `--rebuild`/`-r` (also named `--reload`) to reload members even when their generated configuration is unchanged. Add `--force`/`-F` to also force rebuilding members with `config.rebuild=initial`; this implies `--rebuild`. Members with `config.rebuild=never` are not reloaded by these options. These action flags are not saved as profile options.

The `--secure`/`-s` and `--secureenv`/`-E` options of `geneos set profile` encode values with the selected keyfile before saving them in the profile options. Secret variables supplied with `--variable secret:NAME=VALUE` are also encoded before saving. Keep the referenced keyfile available when using these values.

Use `${option:...}`, not `${flag:...}`. Arbitrary flags are not available to option expressions. The `insecure` and `minimal` options are booleans, so use them as conditions, for example `${option:insecure?8080:8443}`; the options saved with a profile keep their types when it is rebuilt.

External lookup expansion is disabled: `${file:...}` and `${https://...}` do not read external content. This does not prevent `imports` or `component.imports` from using a path or URL. Expansion errors can produce empty values; inspect the applied configuration before start-up.

## Gateway Configuration

Gateway entries accept the common keys, plus `includes` and `variables`.

### Includes

`includes` maps a unique integer priority to an include path. To place an include in groups, put the group names before the path and separate each field with `|`:

```yaml
gateway:
  - name: application-gateway
    includes:
      500: Configuration | /opt/itrs/includes/application-config.xml
      1000: Applications | Production | /opt/itrs/includes/application.xml
```

Lower numbers have higher priority. The main setup file normally has priority `1`. Spaces around `|` are removed. Includes with the same group path are placed in those groups by the Gateway template.

An include entry references a file; it does not import that file. Use `imports` if you need to copy a file into the instance directory, or `component.imports` to copy it into the `gateway` directory for all Gateways. Relative paths are interpreted by the Gateway in its runtime setup context, not relative to the profile YAML file. Check the generated setup file and make sure the paths are accessible.

### Variables

`variables` defines Operating Environment variables in the generated Gateway runtime setup file:

```yaml
variables:
  - name: environment
    type: string
    value: Production
  - name: retryCount
    type: integer
    value: "3"
```

Each item has `name`, `type`, and `value`. If `type` is omitted, it defaults to `string`. Use string values in YAML, including quoted numbers and booleans.

The variable types are `string`, `integer`, `double`, `boolean`, `activeTime`, `externalConfigFile`, and `secret`. A `secret` requires an instance AES key file. It is encrypted and stored as a string variable.

### Gateway Name and Licensing

Use the `gateway-name`, `licd-host`, `licd-port`, and `licd-secure` keys, or `params`, for these settings:

```yaml
gateway-name: Application Gateway
licd-host: licence.example.com
licd-port: 7041
licd-secure: true
```

is the same as:

```yaml
params:
  - gatewayname=Application Gateway

  - licdhost=licence.example.com

  - licdport=7041

  - licdsecure=true
```

The licence daemon settings are cleared and set again whenever the profile is applied. Variable values in a Gateway entry can use `${config:KEY}` to refer to the instance's own settings, for example `${config:home}`.

### Gateway Ports

A TLS capable Gateway on the conventional insecure port 7039 is moved to the TLS port 7038, and a Gateway without TLS on 7038 is moved to 7039, but only if the other port is free. If it is in use, by another instance or any other process, the Gateway keeps its configured port and the `geneos` command reports which port was wanted and that it was in use. Any other port is never changed.

## Changing TLS when a Profile Is Applied Again

The `insecure` option is saved with the profile. When the profile is applied again, for example by `geneos deploy` with the profile name or by `geneos rebuild profile`, the TLS state of each existing instance is compared with the saved option and changed to match, and the instance is then rebuilt so that the port conventions above follow:

* If the option is not `insecure` and the instance is not TLS capable, the certificate and key kept from an earlier secure state are used again if they are still valid, otherwise a new instance certificate is created as `geneos add` does. If a certificate bundle is given in the profile it is imported first and used. If no signing certificate is available the update fails with an error, rather than leaving the instance insecure; run `geneos tls init` or use `--insecure`.

* If the option is `insecure` and the instance has TLS parameters, they are removed from the instance configuration only. The certificate and key files are never deleted. A certificate bundle given in the profile takes precedence over `insecure`, as it does when an instance is created.

* If the state already matches, or the profile has no saved `insecure` option, nothing is changed.

A Web Dashboard server is only started with HTTPS if its keystore exists, so when its TLS is removed the keystore is set aside by renaming it with a `.disabled` suffix, and it is built again when TLS is enabled. The keystore and truststore of an `sso-agent` are not changed, because it always has a keystore for its signing key and its use of TLS is set in `conf/sso-agent.conf`. Instances are reported as `updated` and an audit event is recorded.

## SAN Configuration

A `san` entry accepts common keys and the following keys:

| Key | Format and use |
| --- | --- |
| `gateways` | List of `HOST:PORT` strings. `${option:gateway}` accepts repeated `--gateway` values. |
| `types` | List of Gateway Type names for the primary managed entity. The Types must exist on the receiving Gateway. |
| `attributes` | List of `NAME=VALUE` strings for the primary managed entity. Later values replace earlier values with the same name. |
| `variables` | List of `name`, `type`, and `value` mappings. Uses the [variable format](#variables) described above. |
| `managed-entities-common` | Shared values added to each additional entity. Entity-specific attributes and variables override common values with the same name; types stack with duplicates removed. |
| `managed-entities` | List of additional managed entity definitions. Each can be fixed or generated from installed instances. |

The primary entity uses the SAN's configured `sanname`. The default template emits an entity only if it has at least one Type. Attributes and variables alone do not create an entity.

With no configured Gateways, the default template connects to `localhost:7038` for TLS, or `localhost:7039` without TLS. Certificate and TLS settings determine whether connections are secure; the port number alone does not enable TLS.

### Additional Managed Entities

Declare `managed-entities-common` beside `managed-entities` in a `san` entry to supply shared fields. Entity-specific attributes and variables override by name, while types from both sections are combined without duplicates.

```yaml
san:
  - name: ${hostname}-application-san
    managed-entities-common:
      types:
        - Layer 2 - Application Baseline
      attributes:
        - APPLICATION=Geneos

        - CATEGORY=Application
      variables:
        - name: application
          type: string
          value: shared
    managed-entities:
      - for-each: gateway
        types:
          - Layer 3 - Geneos Gateway
        attributes:
          - COMPONENT=Gateway
```

| Key | Format and use |
| --- | --- |
| `name` | Name of the additional managed entity. Keep generated names unique. |
| `for-each` | Component type whose installed local instances supply the entity configuration. Omit it for a fixed entity. |
| `match` | List of instance-name glob patterns. With `for-each`, the default is `*`. An instance that matches any pattern is selected. |
| `ignore` | List of instance-name glob patterns applied after `match`. A matching instance is excluded. |
| `types`, `attributes`, `variables` | Same formats as the primary entity. Under `for-each`, expansion uses each matched instance's configuration. |

Patterns use glob syntax, not regular expressions. For example, `prod-*` selects names that start with `prod-`; `?` matches one character. Define explicit values for fixed entities. Use `for-each` when values must come from installed component configuration.

### Generate Entities for Selected Gateways

Add this SAN to a profile. It creates one additional entity for each Gateway whose name starts with `prod-`, except names that start with `prod-test`:

```yaml
san:
  - name: ${hostname}-application-san
    gateways:
      - ${option:gateway}
    types:
      - Layer 1 - Server Health
    attributes:
      - ${option:attribute}
    managed-entities:
      - for-each: gateway
        match:
          - prod-*
        ignore:
          - prod-test*
        name: ${config:name} Gateway
        types:
          - Layer 2 - Geneos Gateway
        attributes:
          - ${option:attribute}

          - COMPONENT=Gateway

          - GATEWAY=${config:name}
        variables:
          - name: gatewayName
            type: string
            value: ${config:gatewayname}
          - name: logfile
            type: string
            value: ${config:home}/${config:logfile}
```

1. Install the Gateway instances to monitor before you apply this profile.

2. Deploy the profile with `--gateway HOST:PORT` and any required `--attribute` options.

3. Inspect the SAN setup file. Confirm the selected names, Types, and file paths.

4. Start or restart the named profile and check the receiving Gateway.

`for-each` examines installed instances when the profile is applied. It does not detect later installation changes automatically.

For `for-each` entries, `${type}` expands to the matched instances' component type and can be used to build the entity name or its values:

```yaml
managed-entities:
  - for-each: gateway
    name: ${config:name} ${type}
    attributes:
      - COMPONENT=${type}
```

## Floating Netprobe Configuration

A `floating` entry accepts common keys and `gateways`. It does not accept the SAN-specific `types`, `attributes`, `variables`, or `managed-entities` keys.

```yaml
floating:
  - name: floating-probe
    gateways:
      - ${option:gateway}
```

Supply repeated `--gateway HOST:PORT` options at deployment. The generated configuration uses the instance's TLS settings. Configure the corresponding Floating Netprobe on the receiving Gateways.

## Apply Changes

A rebuild reads the selected YAML definition again and reuses the options saved with the installed profile instance. It applies the definition to its component instances. It does not download software releases.

1. Edit the profile in the same file used for deployment.

2. Apply the definition again:

   ```bash
   geneos rebuild profile application
   ```

3. Check the affected instances with `geneos show`. For a SAN, check the generated managed entities.

4. If a Gateway's generated files must change, rebuild that Gateway explicitly:

   ```bash
   geneos rebuild gateway application-gateway --force
   ```

5. Restart the profile's instances if required:

   ```bash
   geneos --profiles ~/config/profiles.yaml restart profile application
   ```

A profile instance defaults to `config.rebuild=always`. Set `geneos set profile NAME config.rebuild=never` to prevent applying the profile, even on a forced rebuild or redeploy. Members keep their own rebuild policies when operated on independently.

Each member's `config.rebuild` setting controls its generated files. The normal Gateway setting is `initial`; SAN and Floating Netprobe use `always`. `--force` permits a rebuild for `initial`, but not for `never`. A profile rebuild reloads members whose generated configuration changes; `--force` also reloads members after an unchanged supported rebuild. Use `--reload`/`-r` to request member reloads regardless of changes. Members with `config.rebuild=never` are not reloaded by a rebuild. A rebuild does not restart processes. See the [rebuild command reference](../../../docs/geneos_rebuild.md).

To change a saved option and force a rebuild and reload in one command:

```bash
geneos set profile health-agent -g health-c.example.com:7038 --force
```

Use `geneos show profile health-agent` to inspect the saved options. Passing new SAN flags to `rebuild` is not a substitute for changing those saved values.

Profile application updates the first matching instance of each component and name, or creates it if absent. On existing instances, it clears selected settings before it applies the new values:

| Component | Settings cleared before application |
| --- | --- |
| Gateway | `licdsecure`, `licdport`, includes, variables, and environment. |
| SAN | Gateways, attributes, Types, variables, environment, and additional managed entities. |
| Floating Netprobe | Gateways and environment. |
| Common-only handlers | No predefined clearing list. |

Thus, an omitted list can remove existing settings. Conversely, removing an arbitrary parameter from `params` does not necessarily remove its old value. Back up configuration before you apply a profile to existing instances. An instance with `protected=true` rejects profile application.

## Limits and Fault Isolation

| Symptom or requirement | Check or action |
| --- | --- |
| Profile is not found | Check its name and the selected `--profiles` file. `profile list` lists available definitions; `geneos list profile` lists installed profile instances. |
| Expanded value is empty | Check the option name, process environment, or matched instance parameter. Option-expression errors can produce empty strings. |
| Include file is not found | Check the path from the Gateway runtime setup context. An `includes` entry does not copy a file. |
| SAN entity is absent | Check that it has Types. For generated entities, also check installed instance names, `match`, and `ignore`. |
| A newly installed component is absent from Monitoring Health | Rebuild the `health-agent` profile, then use `geneos restart profile health-agent` if required. |
| Gateway setup file does not change | Check `config.rebuild`; explicitly rebuild the Gateway with `--force` if its setting is `initial`. |
| TLS connection fails | Check the trust chain and TLS settings at both ends. Use an instance certificate bundle from the intended trust chain. |

Current implementation limits:

- Use profile application on the local host. Although deployment accepts host selection, the application handlers and SAN `for-each` processing use `geneos.LOCAL`. Do not rely on remote profile deployment to configure the selected host correctly.

- Component entries are processed without a defined dependency order. Install components before a SAN profile that discovers them, then rebuild that profile after installation changes.

- `deploy --signing-bundle` is used when it initialises a local installation. It is not passed through to profile deployment in an existing installation. Use `--certs-bundle` for issued instance certificates there.

- Application is not transactional. An error can leave some instances updated and others unchanged. Check the result before retrying.

- Removing an instance from the YAML does not delete the installed instance. Renaming an entry can create a new instance and leave the old one in place.

- [`geneos profile install`](geneos_profile_install.md) (aliases `extract` and `update`) writes the embedded defaults to the standard user profiles file. Use `--output` to select an existing directory or a `.yaml` or `.yml` file. Different destination files are backed up before replacement; matching files are left unchanged. `--profiles` does not select the destination.
