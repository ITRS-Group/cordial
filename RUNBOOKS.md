# Updating Your Runbooks for Cordial v1.32

A task-oriented guide for the people who run `geneos`, `gdna`, `servicenow2`, `ims-gateway` and `dv2email` day to day, and who maintain the scripts, runbooks and procedures around them.

The [UPDATENOTES](UPDATENOTES.md) are complete, but they are organised by component and version. This guide is organised by the **job you are doing**: renew a certificate, take a backup, restart a service. Each section shows what has changed in the command line and, where a new option lets you drop steps from an existing procedure, how.

It covers v1.32.1 and the releases back to v1.26.1, where the TLS rework landed. Where a change is older than v1.32.0 the section says which release introduced it, and changes in v1.32.1 are marked too.

This guide is a companion to, not a replacement for, the [UPDATENOTES](UPDATENOTES.md), [HIGHLIGHTS](HIGHLIGHTS.md) and [CHANGELOG](CHANGELOG.md). When in doubt, the generated command reference (`geneos help COMMAND`, or the `docs` directory for each program) is authoritative for flags.

## How to read this guide

Callouts mark the changes that need a decision from you, or something to do first:

> [!CAUTION]
> **Breaking change.** An existing command, script or configuration will fail or behave differently. Check your runbooks before upgrading.

> [!WARNING]
> **Behaviour change.** Nothing breaks outright, but the result of a familiar command differs, or a safety default now stops something that used to just happen.

> [!TIP]
> **Shortcut or new capability.** A new option that may replace several manual steps.

> [!IMPORTANT]
> **Precondition.** Something that must be true, or be done first, before the command is safe to run.

## At a glance

Scan these first. Each line is a command you may recognise from your own runbooks, and the comment says what changed. Lines marked `BREAKING` will fail or behave differently, `CHANGED` behave differently, and `NEW` are options or commands you might want to adopt. Every group links to the section with the detail.

### Commands you may be running

#### Safety options on most commands

```shell
geneos stop gateway 'prod-*' --dry-run             # NEW: --dry-run/-n lists what would be acted on (stop, restart, delete,
                                                   #      clean, reset, rebuild, set, unset, disable, tls renew/import/migrate)
geneos set gateway GW1 port=7100 --protected       # NEW: needed to change protected instances (set, unset, rebuild,
                                                   #      import, move, tls and aes commands)
```

Details: [Preview with `--dry-run`](#preview-with---dry-run), [Protect instances properly](#protect-instances-properly).

#### Installing, deploying and packages

```shell
geneos init all --site acme                        # NEW: --site/-s sets the site name (default "local")
geneos init all --signing-bundle bundle.pem        # CHANGED: warns if a fresh install has no signing bundle
geneos package install gateway -A a.tgz -A b.tgz   # BREAKING: --archive/-A (repeatable); -A used to mean --all
geneos package install --all                       # was: package install -A (--all has no short form now)
geneos package download netprobe -P el9 --format rpm DIR  # NEW (v1.32.1): download only; RPMs for netprobe/minimal
geneos package download netprobe --format setup DIR       # NEW (v1.32.1): Windows Netprobe .setup.zip (installer)
geneos deploy profile P1                           # CHANGED (v1.32.1): members start on the profile's port=, deploy fails if it is taken
geneos deploy profile P1                           # NEW (v1.32.1): component.imports puts shared files (e.g. gateway/includes) in place
```

Details: [Initialising a new installation](#initialising-a-new-installation), [Deploying into a fresh installation](#deploying-into-a-fresh-installation), [Packages and releases](#packages-and-releases), [Profiles and Monitoring Health](#profiles-and-monitoring-health).

#### Start, stop, reset and import

```shell
geneos reset netprobe --restart                    # BREAKING: reset now leaves instances stopped, --restart/-R starts them
geneos clean --full                                # BREAKING: now fails, use geneos reset
geneos import all ./file                           # BREAKING: needs TYPE, NAMEs or all (was: geneos import ./file)
sudo -E geneos start netprobe N1 --allow-root      # NEW (v1.32.0): other users now see it in ps, and reset refuses to touch it;
                                                   #      writes netprobe.pid, which reset removes and backup skips
geneos config set allow-root=true                  # CHANGED (v1.32.0): now works, as an alternative to --allow-root every time
```

Details: [`reset` replaces `clean --full`](#reset-replaces-clean---full), [Other behaviour you may notice](#other-behaviour-you-may-notice).

#### Changing configuration

```shell
geneos set gateway GW1 config.rebuild=never        # BREAKING: nested keys use "." (was config::rebuild, still accepted
                                                   #           for now with a warning, will be removed)
geneos set gw1 gw2 port=7100                       # BREAKING: "gw1,gw2" is rejected, anything not a name or KEY=VALUE fails
geneos set gateway GW1 port=7100 --rebuild         # NEW: reload even if nothing changed, --force/-F also regenerates "initial" setups
geneos host delete HOST --instances                # was: --all (still accepted)
```

Details: [Set already rebuilds and reloads](#set-already-rebuilds-and-reloads), [Stricter `set` and `unset`](#stricter-set-and-unset), [Remote hosts](#remote-hosts).

#### TLS certificate commands

```shell
geneos tls import --roots-only --file root.crt     # NEW: add root certificates to the trust store only
geneos tls import netprobe NP1 --file bundle.pem   # NEW: --file/-f avoids a file being mistaken for an instance name
                                                   # BREAKING: skips certificates from a different root unless --force
geneos tls import --file signing.pem               # BREAKING: refused if there is a local root key or a different root,
                                                   #           unless --force
geneos tls renew                                   # BREAKING: only local-CA certificates expiring within 30 days
geneos tls renew --within 60                       # NEW: change the window
geneos tls renew gateway GW1 --force               # NEW: renew regardless (also --signing)
geneos tls list --long                             # CHANGED: new Origin column (local or external)
geneos tls info --long                             # BREAKING: first column is now named Source
geneos tls migrate                                 # CHANGED (v1.32.1): names missing files, reports a missing chain or key
geneos tls init                                    # CHANGED (v1.32.1): prints a message when there is nothing to do
geneos set netprobe NP1 secureport=7037            # NEW (v1.32.1): plain on port, TLS on secureport (Netprobe 7.12.0+)
```

Details: [TLS certificates](#tls-certificates), starting at [Add a root certificate](#add-a-root-certificate-to-the-trust-store).

#### Backup and restore commands

```shell
geneos backup gateway GW1 --shared --aes --tls     # CHANGED: an existing archive is renamed with a timestamp, not overwritten
geneos init --restore backup.tgz --start           # CHANGED: warns unless you supply the original signing bundle
```

Details: [Backup and restore](#backup-and-restore).

#### Gateway include commands

```shell
geneos includes install                            # NEW: extract is now an alias
geneos includes update --prefix holidays           # NEW: includes have sources, ITRS is the default
geneos includes delete 'itrs-v1.30.*'              # NEW: prunes unused versions, refuses referenced ones
geneos includes fix --dry-run                      # NEW: repairs include references in Gateway setups
geneos includes list --prefix '*'                  # BREAKING: list and delete now default to the ITRS source only
geneos includes update --force                     # BREAKING: --force removed from extract and update
```

Details: [Gateway includes, sites and profiles](#gateway-includes-sites-and-profiles).

#### Diagnostics and dashboards

```shell
geneos snapshot --connect https://gw:8443 -u alice --timeout 5m XPATH
                                                   # NEW: --connect. BREAKING: --username/-u and --password/-p now override the instance's credentials
                                                   #      and the whole snapshot stops after 1 minute by default
geneos adb edit --wwwpage 'replace:#^http://#https://#' dash.adb
                                                   # NEW: edit alias, --wwwpage and --filter-url rewrite dashboard URLs
geneos adb clean --verbose --log clean.log dash.adb
                                                   # NEW: --verbose/-v and --log/-l
```

Details: [Dataview snapshots](#dataview-snapshots), [Active Dashboard files](#active-dashboard-files).

#### Incident integration commands

```shell
ims-gateway migrate proxy servicenow2.proxy.yaml -o ims-gateway.yaml    # NEW: translate your servicenow2 proxy config
ims-gateway migrate client servicenow2.client.yaml -o ims.yaml          # NEW: and the client config
geneos incident raise --snow-table incident --field short_description="Disk full"
                                                   # replaces: servicenow2 client --table incident short_description=...
ims-gateway start --daemon --pidfile /var/run/ims-gateway.pid
                                                   # CHANGED: waits until listening, exits non-zero on failure, holds the PID file
                                                   # BREAKING: will not start without server.authentication.token
servicenow2 proxy --daemon --pidfile /var/run/snow-proxy.pid
                                                   # as above, and the proxy also needs server.listen
ims-gateway status; ims-gateway reload; ims-gateway restart; ims-gateway stop --timeout 60s
                                                   # NEW: and the same for servicenow2 proxy (servicenow2 proxy stop, ...)
```

Details: [Moving from `servicenow2` to `ims-gateway`](#moving-from-servicenow2-to-ims-gateway), [Tighten security before you start](#tighten-security-before-you-start), [Running services in the background](#running-services-in-the-background).

#### Background services and GDNA

```shell
gdna start --daemon --pidfile /var/run/gdna.pid    # CHANGED: waits until running, exits non-zero on failure, holds the PID file
gdna status; gdna reload; gdna restart; gdna stop --timeout 60s
                                                   # NEW: stop waits up to --timeout, --force kills it
                                                   #      (the same commands exist for ims-gateway and servicenow2 proxy)
gdna start -l -                                    # BREAKING: gdna start no longer logs to the console, containers need -l -
gdna report --adhoc --source URL --zip -o out.zip  # v1.24: one-off report with no database or configuration file
```

Details: [Running services in the background](#running-services-in-the-background), [GDNA](#gdna).

#### Older additions worth knowing about

```shell
geneos set netprobe NP1 cpus=0-3,5                 # v1.28: CPU affinity on Linux
geneos aes decode --raw ...                        # v1.27: --raw/-r prints only the value
geneos package list --instances                    # v1.27: --instances/-I (Toolkit output) shows the instances using each package
geneos package uninstall --base active_dev         # v1.27: --base/-b removes unused base links
dv2email --subject 'Disk full'                    # v1.24.1: --subject/-s overrides the configured subject
```

### Changes that are not command line options

These do not show up in a command, so check them against what you run and rely on.

- **Exit status:** `geneos` exits non-zero if any requested item fails, so scripts that ignored errors will now see them. [More details...](#scripting-and-exit-status)

- **TLS is on by default** for new `init` and `deploy` installations, since v1.26.1. [More details...](#tls-is-on-by-default-v1261)

- **Monitoring Health:** the `motm` profiles are now `health-agent` and `health-gateway`, and `level` is now `layer` in include names, attributes, GDNA and dashboards. [More details...](#profiles-and-monitoring-health)

- **Profiles:** `set` and `unset` on a profile now change its saved options and reapply it, and a saved `insecure` option is followed on reapply. [More details...](#profiles-and-monitoring-health)

- **Include file locations:** configuration includes move to `gateway/includes/<site>-config/<site>-config.*.xml`. [More details...](#site-layout-for-configuration-templates)

- **Incident proxy and gateway** will not start without an authentication token, require a `correlation_id` on every request, and return errors the clients now act on. [More details...](#tighten-security-before-you-start)

- **Incident clients** exit non-zero when an incident is not accepted. [More details...](#failures-now-fail)

- **GDNA:** licence source names include the URL port, a failed report withholds the email, and log retention defaults to 14 days. [More details...](#sources-reports-and-filters)

- **`dv2email` output:** filters, output filenames, numbering and Gateway timeouts changed. [More details...](#dv2email)

- **Email and Teams webhooks:** stricter SMTP authentication and ports, Microsoft-only HTTPS Teams URLs, and redirected webhooks no longer count as sent. [More details...](#email-and-webhooks-from-geneos-actions)

- **Audit logs** now rotate and expire as configured, by default after 30 days. [More details...](#logs)

- **Remote commands over SSH** quote `$`, backticks and backslashes literally instead of expanding them. [More details...](#remote-hosts)

- **No longer shipped:** the original `servicenow`, `pagerduty` and `san-config`, and the `/etc/geneos/includes` directory in the main archive. [More details...](#what-is-no-longer-shipped)

## Scripting and exit status

> [!CAUTION]
> **Breaking change (v1.31.0): non-zero exit status on any failure.** Previously many `geneos` commands reported an error and still exited `0`. Now a command exits non-zero if any requested instance, host, file or other item fails. Other items are still processed where the command supports it, so a failure part-way through a list no longer hides the items after it.

What this means for your runbooks:

- Scripts with `set -e`, and Geneos Actions that check the exit code, will now stop or alert where before they carried on. That is the intent, but expect a first round of surprises from errors that were always there.

- An explicitly named instance that does not exist is a failure. A pattern that matches nothing, or a component type with no instances, is not.

- These are **not** failures: starting something already running, stopping something already stopped, an action that does not apply to a component, and disabled instances skipped by a "start all".

- Commands that validate all names first (for example `set`) still fail *before* changing anything.

- The legacy `ctl` command emulation behaves the same way.

> [!WARNING]
> **Unknown names are rejected rather than ignored.** An unknown host is an error, never "all hosts". `add` and `deploy` refuse to overwrite an existing instance, although `deploy` and `init` still reapply existing profiles. An undefined profile is an error.

> [!TIP]
> **JSON output** for an empty result is now `[]` rather than `null`, so a `jq` or script test for "no results" should check for an empty array.

## Previewing and protecting changes

These two features change how you should write the "safe" version of many procedures.

### Preview with `--dry-run`

> [!TIP]
> **New in v1.31.0.** `--dry-run` (`-n`) lists the instances a command would act on, without acting on them. It is available on `stop`, `restart`, `delete`, `clean`, `reset`, `rebuild`, `set`, `unset`, `disable`, `tls renew`, `tls import` and `tls migrate`, and on `includes fix`.

Put it in front of any command that takes a pattern or `all`:

```bash
geneos stop gateway 'prod-*' --dry-run
geneos tls renew --within 60 --dry-run
```

The preview shows the *selection*. Per-instance checks, such as protection or certificate expiry, are applied when the command really runs, so a real run can act on fewer items than the preview lists.

### Protect instances properly

`geneos protect` has long marked instances that should not be stopped or deleted. In v1.31.0 protection is enforced by many more commands.

> [!WARNING]
> **Behaviour change (v1.31.0).** Protected instances are now also protected from `set`, `unset`, `rebuild`, `import`, `move`, `tls new` (when it would create a certificate), `tls migrate`, `tls renew`, `tls import`, `aes new --update` and `aes set`.

To act on a protected instance, add `--protected`:

```bash
geneos set gateway GW1 port=7100 --protected
```

Commands that already honoured protection (`stop`, `restart`, `reset`, `package update` and `package uninstall`) also accept `--protected`, and still accept `--force`. For `delete`, `disable` and `package install`, `--force` has other effects, so use `--protected` to override *only* the protection.

If you have a runbook that edits production Gateways in place, protecting them and adding `--protected` to the one command that is meant to change them is a cheap safeguard against the wrong command being pasted in the wrong window.

## Building and rebuilding installations

### Initialising a new installation

```bash
geneos init all --site acme
```

> [!TIP]
> **Site names (v1.31.0).** `geneos init`, a local `geneos deploy`, or `geneos config set site=acme` set the installation's *site* name. The default is `local`. Use the same site name on every Geneos server. At present it only decides where configuration include files are installed (see [Gateway includes, sites and profiles](#gateway-includes-sites-and-profiles)), but expect it to be used more widely.

> [!WARNING]
> **`init` keeps your existing root and signing certificates (v1.31.0).** `geneos init`, including `--force`, now creates only the user-wide root and signing certificates that are missing. Before, `--force` could replace them, which would break trust for every instance already issued from them. To replace them deliberately, run `geneos tls init --force`; the old files are kept with a `.old` suffix.

### Deploying into a fresh installation

> [!WARNING]
> **New warnings (v1.31.0).** `geneos init` and `geneos deploy` now warn, **before** initialising TLS, downloading or installing packages, when you deploy into a fresh installation without certificate bundles. For `init` supply `--signing-bundle`; for `deploy`, `--signing-bundle` and/or `--certs-bundle`. The warnings are interactive in a terminal and never block a non-interactive run.

They also warn if `geneos deploy -D /dir` targets a directory different from the configured `GENEOS_HOME`.

For an automated pipeline the practical advice is: supply the signing bundle explicitly, on every deployment, so that every server shares one trust chain rather than each inventing its own.

Related changes if you script `init` or `deploy`:

- PFX/PKCS#12 bundles are accepted for `init all` and `deploy` (since v1.28.1), and the bundle password can come from the `ITRS_CERTS_PASSWORD` environment variable (since v1.30.1) instead of a prompt or an argument.

- `--header NAME=VALUE` adds HTTP headers for downloads, and URLs are accepted anywhere a PEM bundle file is (since v1.23.0).

- Ports you choose are kept. Conventional Gateway (7038/7039) and Web Dashboard (8443/8080, 443/80) ports flip between their secure and insecure pair only when the *other* port is free. If it is not, the configured port is kept and `geneos` tells you which port it wanted.

- TLS-enabled instances always get a minimum TLS version, defaulting to `1.2`.

### TLS is on by default (v1.26.1)

> [!CAUTION]
> **Breaking change (v1.26.1).** New installations from `init` and `deploy` have TLS enabled unless you pass `--insecure`. Scripts that assumed plain connections to a freshly built Gateway or Netprobe need `--insecure` or updated client settings. Existing installations are unaffected, but use `geneos tls migrate` to adopt the new certificate and trust-chain layout; it is **not reversible**, so back up instance configurations first.

### Rebuilding after a change

`geneos rebuild` regenerates configuration files from templates.

> [!WARNING]
> **Behaviour change (v1.31.0).** Profile reloads now reach all members, and a forced profile rebuild reloads even when the generated files are unchanged. Rebuild-driven reloads skip instances with `config.rebuild=never`.

Run `geneos init templates` after upgrading to pick up new Gateway and Self-Announcing Netprobe templates (needed since v1.27.0 and v1.30.1). Back up and compare any customised templates first. From v1.32.1 a default template that has not been changed is replaced automatically the next time it is used, with the earlier file kept as `.old`, so this is only needed for customised templates.

## Packages and releases

```bash
geneos package install gateway --archive /path/to/geneos-gateway-7.2.0.tar.gz
```

> [!CAUTION]
> **Breaking change (v1.31.0): `-A` is now `--archive`, not `--all`.** A script with `geneos package install -A` that meant "all component types" now tries to read an archive. Spell it `--all`. This matches `init` and `deploy`.

New and changed behaviour:

- **`--archive`/`-A` can be repeated.** Install several local archives, directories or URLs in one command instead of a loop. A local `--archive` implies `--local`, so it never silently falls back to a download. No `--archive` can be combined with `--download` (v1.32.0); to download into a directory, give it as the last argument.

- **Downloads have stall timeouts, not total timeouts.** A slow but progressing download is no longer cut off; a connection that stalls or never starts is. Non-file ZIP input is staged locally and capped at 8 GiB by default (`download.max-archive-size`).

- **Redirects no longer leak headers.** A custom `--header` (such as a token) is only sent to the host, port and scheme you asked for, not to wherever a redirect leads. If a download service relied on a redirect forwarding your header to a storage host, it will now fail and you will need to address the storage host directly.

- **`package list --instances` (`-I`, since v1.27.0)** shows which instances use each package in Toolkit output, which is what the self-monitoring include uses. It replaces any script that cross-referenced `ps` and `package list`.

- **`package uninstall --base` (`-b`, since v1.27.0)** removes unused base links such as `active_dev`, so old links no longer need manual `rm`.

- `package upgrade` is an alias of `package update` (since v1.26.1).

- **`package download` (v1.32.1)** downloads packages without installing them, like `package install --download`, with only the options that select a package. `--format rpm` fetches the Netprobe and Minimal Netprobe RPM packages for Linux `amd64`, for example `geneos package download netprobe -V 7.13.0 -P el9 --format rpm /srv/archive`, which replaces a manual download from the portal. A full version can be combined with `--platform` for an RPM. There is no `el8` RPM after 7.11.1: use `-P none` for the generic RPM, which supports RHEL 8. The RPMs are unsigned, so check them with a checksum. `--format setup` fetches the Windows Netprobe setup package (`.setup.zip`, containing the installer), from 7.13.0, which is a different file from the `.zip` release archive. `geneos` never installs an RPM or a setup package.

Older changes still worth checking in install scripts:

- `package uninstall` uses `-F`, not `-f`, for `--force`, and `package update` no longer has `--install` (v1.17.0).

- `package install` defaults to component types already present; give a type or `--all` for others (v1.18.0).

- RHEL 8 / UBI 8 downloads of 7.12 and later no longer need the `-el8` suffix (v1.30.1).

## Starting, stopping and resetting instances

### `reset` replaces `clean --full`

> [!CAUTION]
> **Breaking change (v1.31.0).** `geneos clean --full` (`-F`) now **fails** with a message pointing you at `geneos reset`. Plain `clean` never stops instances. And `geneos reset` now leaves the instances it stopped **stopped**.

Before:

```bash
geneos clean --full netprobe     # stopped, cleaned, restarted
```

Now:

```bash
geneos reset netprobe --restart  # -R: start them again afterwards
```

`reset` matches nothing unless you name instances or use `all`, which is deliberate: `geneos reset all` is the only way to act on every instance. Add `--dry-run` to see what that would be.

### Stopping and restarting

```bash
geneos stop gateway GW1 --dry-run
geneos restart gateway GW1
```

- Starting something already running and stopping something already stopped are not errors, so scripts do not need `|| true` for those cases.

- Protected instances need `--protected` or, for `stop`, `restart` and `reset`, `--force` (see [Previewing and protecting changes](#previewing-and-protecting-changes)).

- Remote process detection now only sees processes owned by the configured user (v1.27.0). A process owned by someone else may not be listed by `ps`, or found by `start` and `stop`. On the local host, processes started as root are an exception: see [Instances started as root](#instances-started-as-root-v1320).

### Instances started as root (v1.32.0)

Some instances are started as root on purpose, for example `sudo -E geneos start my_special_probe --allow-root`.

> [!WARNING]
> **Behaviour change (v1.32.0).** Before, a `geneos` run by an ordinary user could not see such an instance, because only the owner of a process can read its `/proc/PID/exe` link. `ps` showed it as stopped, a second `start` could clash with its ports, and `reset` could delete its logs while it ran. Now it is found, so those commands behave as they do for any running instance.

What to expect when you run the commands as an ordinary user:

```bash
geneos ps netprobe my_special_probe        # shows it running; working directory, open files and sockets are not available to you
geneos stop netprobe my_special_probe      # fails with a permission error, as only root can signal it
geneos reset netprobe my_special_probe     # fails the same way, before anything is removed
sudo -E geneos stop netprobe my_special_probe --allow-root   # stop it as root instead
```

- **How it is found.** `geneos` takes the program name from the command line, which every user can read. It also writes a PID file, `COMPONENT.pid` such as `netprobe.pid`, in the instance directory when it starts the instance, and checks it only if scanning `/proc` finds nothing. This covers systems where `/proc` is mounted with `hidepid`.

- **The PID file is readable by everyone.** It is always mode `0644`, whatever the umask of the user that started the instance, and records only the PID, start time, program, and the boot and start time that identify the process. It has no arguments or environment, so it holds nothing secret.

- **A stale file is harmless.** A file whose process has gone, or whose PID now belongs to another program or another boot, is ignored and removed if possible. If root created the instance directory, an ordinary user cannot remove it, so it stays and is ignored.

- **Housekeeping.** `*.pid` is in the default `purge` list: `geneos reset` removes it, `geneos backup` leaves it out and a plain `geneos clean` leaves it alone. `geneos stop` removes it.

- **Local host only.** The file is not used for instances on remote hosts over SSH.

- **Always allowing root.** Instead of `--allow-root` on every command, set it once with `geneos config set allow-root=true`. This applies to every command run as root by anyone who reads that configuration file, so do not set it in a shared `/etc/geneos/geneos.json`.

### CPU affinity and core files

- Set CPU affinity on Linux with `geneos set INSTANCE cpus=0-3,5` (since v1.28.0), and see the running affinity in `geneos ps --long`. Before this change you needed your own `taskset` wrapper to do this.

- Instances that crash can now write core files (since v1.27.0), subject to your OS limits and settings. Check disk space and core-dump policy for Gateways.

## Changing instance configuration

### Set already rebuilds and reloads

`geneos set` and `unset` save the change, rebuild the instance's generated files according to its `config.rebuild` setting, and send a reload if the rebuild changed anything. That is not new, so a runbook step that follows `set` with `geneos rebuild` or `geneos reload` is usually redundant. What actually gets rebuilt depends on the component:

- Self-Announcing and Floating Netprobes default to `config.rebuild=always`, so their configuration is regenerated on every `set`.

- Gateways default to `initial`. The small `instance.setup.xml` is always regenerated, but the main setup file is only generated when the instance is created. Setting `config.rebuild=always` on a Gateway is rarely what you want.

- `config.rebuild=never` stops all of this for that instance.

> [!TIP]
> **New in v1.31.0.** Two options for the cases the automatic behaviour does not cover.
>
> - `--rebuild` (`-r`, also spelled `--reload`) rebuilds and reloads after saving **even when nothing changed**. Use it to push out a change made some other way, such as a hand-edited template or a profile, without inventing a dummy setting.
>
> - `--force` (`-F`) implies `--rebuild` and also regenerates files for instances set to `initial`, such as a Gateway's main setup file.
>
> Neither overrides `config.rebuild=never`.
>
> ```bash
> geneos set gateway GW1 port=7100 --rebuild
> geneos unset gateway GW1 -e OLD_VAR --force
> ```

> [!WARNING]
> `--force` on a Gateway regenerates its setup file from the template, so check that you have no hand edits in it that you want to keep. Use `--dry-run` first on anything broad.

### Stricter `set` and `unset`

> [!CAUTION]
> **Breaking change (v1.31.0).** `geneos set` fails *before changing anything* if an argument is neither an instance name nor a `KEY=VALUE` pair. Before, `geneos set gw1,gw2 port=7100` passed both names to every instance and each one failed. Write `geneos set gw1 gw2 port=7100`. `aes new --update` likewise rejects arguments that are not instance names.

The check applies only to the plain arguments after the command. Values you give with options for structured settings, such as `-a` (attributes), `-i` (includes), `-t` (types), `-v` (variables), `-e` and `-E` (environment), `-g` (gateways) and `-s` (secure parameters), are not part of it and do not need to be `KEY=VALUE`. They are not counted as "settings" for it either, so `geneos set gateway GW1 -i '100:/path/to/include.xml'` is fine with no `KEY=VALUE` at all. `geneos unset` takes no plain settings, so it does not use this check, but it still fails with "nothing to unset" if you give it none of its options.

> [!CAUTION]
> **Breaking change (v1.30.1), softened in v1.31.0: nested keys use `.`, not `::`.** If you came from any release before v1.30.1, your runbooks probably use `::` in `geneos set`, `geneos unset -k`, `geneos config set` and saved configuration, for example `config::rebuild`, `config::template`, `download::timeout`, `TYPE::ports` and `tls::verify`. Change them to `config.rebuild`, `config.template`, `download.timeout`, `TYPE.ports` and `tls.verify`.
>
> In v1.30.1 nothing warned you. For example, `geneos config set 'download::timeout=5s'` exited `0` and saved a literal key named `download::timeout` beside the real `download` settings, and the setting you meant had no effect.
>
> v1.31.0 accepts `::` again in `geneos set`, `unset -k`, `config set`, `config unset` and `config show`, treats it as `.`, and prints a warning. **This is a temporary compatibility aid and will be removed in a future release**, so use the warnings as your list of runbooks to fix. It does not repair a key that was already saved with `::` in a configuration file, so search your saved configuration for stray keys containing it (see [Finding affected scripts](#finding-affected-scripts)).
>
> The exceptions are remote host and credential keys named by domain name or IP address, which keep `::` because the names contain dots.

> [!CAUTION]
> **Breaking change (v1.30.1): SAN and Floating Netprobe `gateways`.** The setting is now an array. When you add or remove a gateway with `geneos set` or `unset`, supply the *whole* list, because the existing list is replaced.

### Include groups and multiple entities (v1.30.1)

Gateway includes can be given a group hierarchy with pipes, and SAN instances can have several managed entities, using the updated templates:

```bash
geneos set gateway EXAMPLE -i '100:Top-Level Group | Sub-Group | /path/to/include.xml'
geneos set san EXAMPLE -a 'Entity1/ATTRIBUTE=VALUE' -t 'Entity1/Layer 2 - Application Baseline'
```

An entity only appears in the generated SAN configuration if it has at least one type.

### Other behaviour you may notice

- `geneos config set`, `unset` and `show` now use the file named by `--config`/`-G`.

- `geneos import` needs a TYPE, instance NAMEs or `all` unless you use `--common`. See below.

> [!CAUTION]
> **Breaking change (v1.31.0): `geneos import`.** `geneos import ./file` used to copy the file into **every** instance of every type. Now it needs a target. Use `geneos import all ./file` if you really did want that, or name a type or instances.

- `geneos set` and `unset` no longer decode or expand existing values (v1.30.1), so encoded secrets stay encoded and expanded paths stay intact.

- On a Gateway, secure variables and `secret` variables are written to `instance.setup.xml` as Geneos `stdAESPassword` variables using the Gateway's key file (v1.27.0), so they can be used in Gateway configuration.

## TLS certificates

This is the area with the most new options. The aim of the v1.31.0 changes is that a command run across the whole installation can no longer replace a certificate you did not mean to touch.

### Add a root certificate to the trust store

Before, importing a root meant treating it like a bundle and arranging for the command to accept it. Now:

```bash
geneos tls import --roots-only --file root.crt
```

> [!TIP]
> **New in v1.31.0.** `--roots-only` limits the import to root CA certificates and adds them only to the `ca-bundle` files. Everything else in the input, including any private keys, is ignored and reported, and the import fails if no valid root is found. The local root CA and signing certificate are not changed. `--root-only` is accepted as an alias.
>
> The new `-f` (`--file`) option names a file unambiguously. A file called `bundle.pem` could be mistaken for an instance name, which caused confusion in the past, and the old workaround was to write `./bundle.pem`. `--file` can be repeated and takes quoted glob patterns, and `--roots-only` is the one mode that accepts several files:
>
> ```bash
> geneos tls import --roots-only --file root1.pem --file '/etc/pki/extra/*.crt'
> ```

Input can be PEM or PFX/PKCS#12 (`--password`), including Java-style trust stores created by `keytool`. A root must be self-signed, marked as a CA and in date; others are ignored.

### Import an instance certificate

```bash
geneos tls import netprobe myprobe --file bundle.pem
```

> [!WARNING]
> **Behaviour change (v1.31.0).** An existing instance certificate is only replaced if it was issued by the local root, or by the same root as the one you are importing (for example a renewed certificate from the same corporate CA). A certificate with a different root is skipped and reported. Add `--force` (`-F`) to replace it anyway.

### Import a signing bundle

```bash
geneos tls import --file signing-bundle.pem
```

> [!CAUTION]
> **Breaking change (v1.31.0).** The import is **refused** if the installation has a local root private key (`rootCA.key`) or if the bundle's root differs from the local root, unless you use `--force`. Before, it silently replaced the root and signing certificates and deleted `rootCA.key`. Now the previous signing certificate and key, `rootCA.pem` and `rootCA.key` are all kept with a `.old` suffix. A new signing certificate from the *same* CA needs no `--force`.
>
> `geneos init --signing-bundle` applies the same check and its `--force` does **not** override it. Import the bundle with `geneos tls import --force` instead.

### Renew certificates

```bash
geneos tls renew                     # only certificates due soon, only local ones
geneos tls renew --within 60         # widen the window
geneos tls renew gateway GW1 --force # this one, regardless
```

> [!CAUTION]
> **Breaking change (v1.31.0).** `geneos tls renew` now only renews certificates that **expire within 30 days** and were **issued by the local root** (`rootCA.pem`). Others are skipped and the reason is reported. Before, it replaced *every* instance certificate, including ones from a corporate CA, with a new local one.
>
> If your runbook ran `geneos tls renew` on a schedule and expected everything to be replaced each time, add `--force`, or better, leave the default and add `--within DAYS` to match your policy.

More v1.31.0 behaviour:

- **Expired certificates are renewed.** They used to fail with "does not exist".

- **A certificate never outlives its signer.** `--expiry` beyond the signing certificate's expiry is reduced to it and reported. Renew the signing certificate first if you want the full period.

- **Certificates from an earlier signing certificate** of the same root count as local.

- **`tls renew --signing`** applies the same `--within` and `--force` checks. With the default five-year signing certificate you will normally need `--force`.

- **Old files are kept.** A renewal keeps the previous certificate and key with a `.old` suffix, so `--unroll` can restore them. `--roll` refuses a staged certificate that has expired or does not match its key.

Private keys are always replaced with new ones on renewal (since v1.26.1).

#### Staged renewal for maintenance windows

This split exists to let you do the risky work outside the window:

```bash
# any time: stage the new certificate and key
geneos tls renew gateway GW1 --prepare

# in the window: promote and restart
geneos tls renew gateway GW1 --roll
geneos restart gateway GW1

# if it goes wrong: put the old files back and restart again
geneos tls renew gateway GW1 --unroll
geneos restart gateway GW1
```

`--roll` and `--unroll` replace files but do **not** restart the instance, so the running process keeps its current certificate until you restart it.

> [!IMPORTANT]
> `geneos tls renew` runs the TLS migration step before any renewal mode. On an instance that has not been migrated to the current TLS layout, run `geneos tls migrate` and validate it separately first.

### Inspecting certificates

```bash
geneos tls list --long
geneos tls info --long --format csv
```

> [!CAUTION]
> **Breaking change (v1.31.0): output columns.** Update anything that parses these by position or by name.
>
> - `tls list --long` has a new **`Origin`** column (`local` or `external`) after `Issuer`, in all formats. Use it to see at a glance which certificates `tls renew` would leave alone.
>
> - `tls info` names its first column **`Source`** in all formats, replacing `FileAndIndex` or `PathAndIndex`. With `--leaf-only`, numeric indexes are omitted but keystore aliases stay.
>
> - `tls list` reports each certificate's `remaining` time as a duration.

Earlier output changes (v1.27.0) already reordered and renamed `tls info` columns, and added more verification options and Toolkit output for monitoring certificate expiry.

### Other TLS commands

- `geneos tls migrate` and `tls new` respect protection, `tls migrate` accepts `--dry-run`, and `tls migrate` completes external chains from roots already in the ca-bundle rather than failing (v1.31.0).

- `geneos tls init --force` keeps the replaced files with a `.old` suffix. Without `--force`, `tls init` now says when the certificates already exist and nothing is done (v1.32.1).

- `geneos tls migrate` names each missing certificate, key, keystore, truststore or configuration file, and the setting that refers to it, and reports a missing certificate chain or private key file instead of skipping it silently (v1.32.1). Scripts that match its old error messages need updating.

> [!TIP]
> **New in v1.32.1: plain and TLS on one Netprobe.** For a Netprobe that must accept TLS from a Gateway and plain connections from a client that cannot use TLS, set `secureport` instead of moving the certificate options into `options`. With Netprobe 7.12.0 or later, `geneos set netprobe NP1 secureport=7037` and a restart start it with `-port` plain and `-secure-port 7037` for TLS, and the certificate stays in `geneos tls list` and `tls renew`. A Gateway that connected with TLS to `port` must then use `secureport`. On older releases `secureport` is ignored with a warning in the log.

> [!WARNING]
> **Behaviour change (v1.32.0): `geneos tls export -o FILE`.** Before, a file that already existed was overwritten in place and kept its old mode, for example `0644`, even though it held a private key. Now the new file is always `0600`, and an existing file is first renamed by adding its modification time, for example `FILE-20261207093000.pem`, with its group and other access removed. A script that exports repeatedly to the same name will accumulate the old files, so add your own pruning.

- Certificates and URLs given to `tls import` as `https` are not followed through a redirect to `http` and are limited to 16 MiB.

Further reading: the v1.26 TLS rework introduced custom trust chains, `tls migrate`, and `tls export` for sharing signing material between installations. Read [TLS](tools/geneos/TLS.md) if you manage more than one server.

## Passwords and AES key files

- **`aes set`** reads a key file from STDIN only when neither `--keyfile` nor `--crc` is given. `--crc` cannot be combined with `--keyfile` or `--shared`, so a script that passed an ignored `--crc` alongside a key file will now be told.

- **`aes set --keyfile URL`** has a 30-second limit, rejects an HTTP error status and refuses a key file over 1 MiB, rather than handing an error page to the parser.

- **`aes decode --raw` (`-r`, since v1.27.0)** prints just the decoded value, with no prefix or newline. Use it in scripts instead of `cut` or `sed`.

- `aes new --update`, `aes set` and `aes import` follow protection (v1.31.0). `aes import` does not update instance key files unless you pass `--update` (since v1.10.4).

- Key file and credentials directories are created `0700`, and credentials files `0600`.

## Backup and restore

### Backups no longer overwrite

> [!WARNING]
> **Behaviour change (v1.31.0).** `geneos backup` renames an existing archive of the same name by adding its modification time, in the `--datetime` format, instead of overwriting it, for example `geneos-gateway-GW1-20261202093000.tar.gz`. A scheduled backup to a fixed filename will now accumulate old copies; add your own pruning.

### What a backup does and does not hold

- Instance certificates, private keys and AES files are **not** in a backup unless you add `--tls` or `--aes`. Use `geneos backup --shared --aes --tls` for a complete rollback point (the CHANGELOG recommends this after a major upgrade).

- The user-wide root and signing certificates and keys are **never** backed up. The `tls/` directory with public trust roots always is.

- PID files (`*.pid`, v1.32.0) are not backed up, as they are in the `purge` list with logs.

- `--shared` now preserves shared-directory symlinks, including Gateway include links, without following them. Absolute targets inside the installation become portable relative links, and a target outside the installation is an error. Recreate older backups if you need include links that were previously omitted. For Gateways, `--shared` includes the site configuration directory under `gateway/includes`.

### Restoring

```bash
geneos init --restore backup.tar.gz --start
```

> [!WARNING]
> **Behaviour change (v1.31.0): restore needs your signing bundle.** `init --restore` now warns when you do not supply the original signing bundle, because continuing creates a *different* local signing chain from the one the backed-up certificates were issued under. For a proper restore:
>
> 1. Export the signer on the original or central server (`geneos tls export`) and import it on the new one before or with the restore.
>
> 2. After the restore, run `geneos tls import --force` and then `geneos tls renew --force` to replace the new local chain and the restored instance certificates.
>
> 3. If the signer is not available, create replacement instance bundles on the original server with `geneos tls create` and import them for each instance.

Other restore changes:

- `restore` needs a recognisable archive extension, or an explicit decompression type for STDIN, and refuses terminal input. `restore --list` writes and rebuilds nothing.

- `init --restore --start` starts the restored instances, and `--no-install` (`-X`) skips installing missing releases.

- Archive files win over bundled files during `init --restore`, even with `--force`, and restored includes are not upgraded to the bundled version. Run `geneos includes update` when you want that.

- Symlinks in ZIP archives are skipped, or rejected if they escape the destination.

## Gateway includes, sites and profiles

**Preview:** the includes subsystem may still change. It is where most of the new operational vocabulary is.

### Installing, updating and cleaning up includes

```bash
geneos includes install              # install the embedded ITRS corpus
geneos includes update               # point the top-level links at it
geneos includes list --gateway --long
geneos includes fix --dry-run        # repair broken references
geneos includes delete               # prune unused versions
```

> [!TIP]
> **New in v1.31.0.** `includes install`, `delete` (alias `remove`) and `fix` are new. `extract` is now an alias for `install`.
>
> - `install` replaces the extract-then-update dance: missing links are created automatically, and `--update` (`-U`) moves existing links to the new version.
>
> - `delete` removes unused version directories and their links in one step, and **refuses** to remove any version a Gateway still references.
>
> - `fix` repairs include references in Gateway setups that have a single unambiguous same-name replacement, and edits only the text of the changed `location` elements, leaving comments and element order alone.
>
> - Standard includes are versioned independently of the Cordial release, so you no longer need a new Cordial to get new includes.

### Sources and `--prefix`

Include directories now carry a **source** prefix, for example `itrs-v<version>`, so that ITRS includes, optional holiday calendars and your own include sets can coexist without one pruning another's links. `list`, `update`, `install` and `delete` take `--prefix`, defaulting to `itrs`.

> [!CAUTION]
> **Breaking change (v1.31.0): `list` and `delete` default to ITRS only.** If your runbook used `geneos includes list` or `delete` to see or clear *everything*, add `--prefix '*'`.

> [!CAUTION]
> **Breaking change (v1.31.0): `--force`/`-F` is removed from `includes extract` and `update`.** Re-extraction no longer needs it. Existing top-level files and links are replaced only with `--update`, and existing configuration templates are never replaced. Remove `--force` from scripts.

Also:

- Pass the **full source-prefixed name** to `includes update --version`, and include it in `delete` patterns, for example `geneos includes delete 'itrs-v1.30.*'`. Older, unprefixed directories keep working as the ITRS source and are not renamed.

- `update` and `delete` check Gateway references before removing a link. A referenced link with no same-name replacement blocks the update, so migrate the Gateway reference first (`includes fix` can do this).

- **Optional holiday calendars.** `geneos-holiday-includes-vYYYY.MM.DD.tar.gz` is installed explicitly with `geneos includes install ARCHIVE` and updated with `includes update --prefix holidays`. Calendars with any Low-confidence data are distributed disabled. Copy one into your own setup, verify it, and enable the copy.

### Site layout for configuration templates

> [!WARNING]
> **Behaviour change (v1.31.0).** Configuration includes (the files you edit, as opposed to the read-only functional includes) move to `gateway/includes/<site>-config/<site>-config.*.xml`, replacing the preview location. Anyone who used the v1.30.1 preview should take care: site files in `gateway/<site>/<site>-config.*.xml` are not migrated, so move them by hand, then run `geneos includes fix` to repair Gateway setup references by file name, and check any user profile paths yourself. Existing Gateway setups and user profiles are **not rewritten**; check their paths by hand.


### Profiles and Monitoring Health

> [!CAUTION]
> **Breaking change (v1.31.0): `motm` is now Monitoring Health.**
>
> - Profiles `motm` and `motm-gateway` are now **`health-agent`** and **`health-gateway`**. Instance names and the `CATEGORY=MOTM` and `COMPONENT=MOTM-SAN` attributes change with them.
>
> - Supplied profiles use `SUBCATEGORY=Health Monitoring` or `SUBCATEGORY=Components`, with `COMPONENT` naming the monitored component instead of `SUBCOMPONENT`.
>
> - Include and site file names, Gateway types and other identifiers use **`layer`**, not `level`. This includes GDNA configuration keys, report identifiers, Dataviews and dashboard bindings.
>
> Nothing is migrated automatically. Review dashboards, filters and groupings that used the old attribute hierarchy, and see the [profile guidance](tools/geneos/internal/component/profile/profile.md#use-a-supplied-profile), the [include guidance](pkg/includes/README.md#install-with-the-geneos-command) and the [GDNA guidance](gdna/README.md#upgrading-from-level-based-names).

Changing a profile:

> [!WARNING]
> **Behaviour change (v1.31.0).** `set profile` and `unset profile` now change the profile's *saved options* and **reapply the profile**, instead of modifying members directly. For a lasting change to members, edit the profile YAML or its saved options. Reapplying also removes environment entries the profile no longer defines.
>
> Reapplying follows the saved `insecure` option, including for existing members. A saved insecure profile removes TLS parameters from members even if you enabled TLS by hand (certificate files are kept, and a Web Dashboard keystore gets a `.disabled` suffix). A secure profile needs a usable signing certificate. Review saved options before a deploy, rebuild or set.

> [!WARNING]
> **Behaviour change (v1.32.1): `deploy profile` ports.** A member whose profile entry sets `port=` is now created on that port, and the `added, port N` message shows it. If another instance already uses the port, that member fails to deploy with `port N is already in use`, where before it was created and then moved onto the same port. Check the ports in your profiles are free on each host.

> **New in v1.32.1: shared files from a profile.** A profile entry can list files to import into a subdirectory of the component directory, for example the include files a Gateway refers to as `../../includes/...`:
>
> ```yaml
> gateway:
>   - name: ${hostname}
>     component:
>       imports:
>         - includes/=https://example.com/includes/itrs.layer0.foundation.xml
> ```
>
> This replaces a separate `geneos import gateway --common includes ...` step. A destination directory is required, and a directory of instances such as `gateway/gateways` is refused. The files are imported each time the profile is applied. A changed file is replaced and the old one kept with a `.old` suffix, so take care if another profile, or a manual import, manages the same file. Two entries in one profile that give one destination different sources are an error, and nothing is imported. See [Component Files](tools/geneos/internal/component/profile/profile.md#component-files).

`geneos profile install` writes the embedded default profiles. An existing profile file is backed up first, and nothing changes if it already matches.

## Diagnostics and inspection

### Seeing what is running

- **`geneos ps`** shows the version actually running (v1.7.0), open files with `--files` and network connections with `--network`, which are mutually exclusive (v1.30.1). `-n` means `--network`, not "no lookup" (v1.21.0). `--long` adds CPU affinity, and managed Collection Agent processes show as `netprobe/ca` (v1.27.0). An instance started as root is shown as running to other users (v1.32.0), but its working directory, open files and sockets are not available to them.

- **Toolkit output** is available for `ps`, `list`, `package list`, `tls list`, `tls info` and `version`, so these can feed a Toolkit sampler directly instead of a wrapper script.

- `geneos list` separates the base symlink name from the package version in CSV, JSON and Toolkit output (v1.30.1).

### Logs

```bash
geneos logs -g 'ERROR' gateway 'prod-*'
```

The `--match`/`-g` and `--ignore`/`-v` options filter the lines shown, which makes searches across many instances easy. Each log file's lines follow a header line starting with `===>`, so filter those out if you pipe the output. There is also an `--audit`/`-A` option to show the audit logs instead of the instance logs.

> [!WARNING]
> **Audit retention now takes effect (v1.31.0).** Previously ignored rotation settings are honoured: 10 MiB per file, 30 days, 5 backups, gzip compression. If your procedures or compliance rely on older audit logs, set instance or global `audit` settings to retain them longer.

Audit logs for global and per-instance events, with sensitive values redacted, arrived in v1.30.1.

### Dataview snapshots

```bash
geneos snapshot --connect https://gw.example:8443 --format toolkit \
  -u alice XPATH
```

- **Toolkit output** (`--format toolkit`, or `toolkit-multi` with `--limit`) lets you import a Gateway's data into another Gateway through a Netprobe, without Gateway Sharing (v1.30.1).

- **`--connect` (`-c`)** takes a URL or `HOST:PORT`, so no configured Gateway instance is needed. Over HTTPS the certificate is verified against the system roots and the `geneos` `ca-bundle.pem`, so Gateways with certificates from your local Geneos CA now work.

> [!CAUTION]
> **Breaking change (v1.31.0): credentials.** `--username`/`-u`, `--password`/`-p`, `ITRS_SNAPSHOT_USERNAME` and `ITRS_SNAPSHOT_PASSWORD` now **override** the `snapshot.username` and `snapshot.password` on the Gateway instance. Before, the instance values always won and the command line was ignored. For example, `geneos snapshot -u alice GATEWAY ...` used to connect as the instance's snapshot user. Now it connects as `alice` and prompts for the password unless `-p` is given, because the instance password belongs to another user.

> [!CAUTION]
> **Breaking change (v1.31.0): one-minute time limit.** The whole snapshot, including connecting, now stops after one minute. Use `--timeout 5m` for large snapshots, or `--timeout 0` for no limit.

### Showing configuration

- `geneos show` has restored readable setup output and valid JSON for multiple values. `show --raw` no longer re-expands variables (v1.27.1).

- `geneos show --setup` and `--merge` show the instance setup and the merged Gateway configuration, and `--validate` gives JSON validation output.

## Active Dashboard files

`geneos adb info` and `geneos adb clean` (also reachable as `geneos dashboard`) arrived in v1.30.1. Since then:

```bash
geneos adb info --show-urls --show-xpaths dashboard.adb
geneos adb edit --wwwpage 'replace:#^http://#https://#' dashboard.adb
geneos adb clean --verbose --log clean.log -o /tmp/clean dashboard.adb
```

- **`adb edit`** is an alias of `adb clean` with preserve-by-default behaviour: it keeps Gateway, Probe, Managed Entity and Type values and retains startup data. Use it for targeted edits, and `clean` for the full scrub.

- **URL editing:** `--wwwpage 'replace:#PATTERN#REPLACEMENT#'` rewrites URLs inside `wwwpage(...)` targets, optionally limited by `--filter-url REGEXP`. This replaces hand-editing or `sed` over exported dashboards when a web host moves.

- **`--show-urls`, `--show-xpaths` and `--show-all`** on `adb info` list what a dashboard references.

- **`--verbose` (`-v`)** reports each before-and-after change, and **`--log FILE` (`-l`)** appends reports to a file. `--output`/`-o` still names the directory for cleaned files. Logs contain dashboard names and URLs, so treat them accordingly.

## Remote hosts

> [!CAUTION]
> **Breaking change (v1.31.0): `geneos host delete --all` is now `--instances` (`-R`).** `--all` still works. As before, without it only the local connection details are removed, and the instances on the host are untouched. `--stop` (`-S`) stops them first, and they are only deleted if disabled, unless `--force` is used.

- **SSH commands are quoted literally** (v1.31.0). `$`, backticks and backslashes in arguments, environment values and working directories no longer expand implicitly on the remote shell. A procedure that relied on `$HOME` or similar expanding remotely needs rewriting. Remote processes use the *remote* home, not the local `HOME`.

- Remote Windows `start`, `run` and `uname` return "unsupported" rather than trying Unix commands.

- Remote hosts named by IP address are `A-B-C-D` (since v1.4.2), and SSH private keys are supported (v1.20.0).

## Incident management: `geneos incident`, `ims-gateway` and `servicenow2`

### Tighten security before you start

> [!CAUTION]
> **Breaking change (v1.31.0): authentication is mandatory.** The `servicenow2 proxy` and `ims-gateway` **refuse to start** without `server.authentication.token`, and the proxy also requires `server.listen`. The gateway previously accepted requests with no `Authorization` header when the token was empty. Make sure every client sends the token, and set it in a secrets mechanism rather than in plain text.

> [!CAUTION]
> **Breaking change (v1.31.0): `correlation_id` is required.** Both the proxy and the gateway return `400` for a request with no `correlation_id`, because without it the "find the existing incident" query could match any active incident for the same configuration item.
>
> - For `servicenow2`, set `correlation_id` or `_correlation_id` in the client configuration.
>
> - For `geneos incident raise`, `correlation_id` now comes from `__incident_correlation`, as well as the older `__snow_correlation`. If your `ims.yaml` sets `__incident_correlation`, incidents raised by earlier versions have **no** correlation ID and will not be updated by newer ones.
>
> - Correlation hashes are now lowercase hexadecimal. Records created with an older uppercase hash will not be found automatically.

### Failures now fail

> [!CAUTION]
> **Breaking change (v1.31.0).** `servicenow2 client`, `geneos incident raise` and `geneos incident query` exit **non-zero**, with a message, where they used to exit `0`: a missing or invalid configuration file, no proxy or gateway URL, or a response that did not report success. Review Geneos Actions that checked the exit code. The proxy and gateway return `502` (or `504` on a timeout) when ServiceNow is unreachable or errors.
>
> Only an unreachable proxy or gateway, or a `502`, `503` or `504`, results in the next configured URL being tried, and `geneos incident raise` sends to only the **first** that accepts the incident.

> [!WARNING]
> **Mixed versions.** An older `servicenow2 client` still works with the new proxy, but it ignores every `4xx` and `5xx` response and exits `0` as before. Upgrade the clients as well as the proxy to be told when an incident was not created.

### Moving from `servicenow2` to `ims-gateway`

> [!TIP]
> **New in v1.31.0.** Two commands translate your existing files, keeping comments and correlation IDs, and list anything left to check by hand (also added as a comment at the top of each new file):
>
> ```bash
> ims-gateway migrate proxy servicenow2.proxy.yaml --output ims-gateway.yaml
> ims-gateway migrate client servicenow2.client.yaml --output ims.yaml
> ```

Migrate the proxy and **all** its clients together. Internal fields now have a `__` prefix (`_subject` becomes `__incident_subject`), so a `servicenow2 client` cannot talk to an `ims-gateway`, and a field left with a single `_` prefix would be sent to ServiceNow. The default path changes from `/snow/api/v2` to `/ims-gateway/api/v1`, and both files are changed to match.

In Geneos Actions and Effects:

Before:

```bash
servicenow2 client --table incident short_description="Disk full" _subject="..."
```

Now:

```bash
geneos incident raise --snow-table incident --field short_description="Disk full" --field __incident_subject="..."
```

- `--table` is now `--snow-table`.

- `field=value` arguments are now `--field field=value`, which are applied after the configuration file and are **not expanded**, so alert data cannot inject configuration.

- `--quiet` is honoured.

You can keep running `servicenow2`. It remains in releases, and the changes above (authentication, correlation, failure handling) apply to it too. Migration is optional but the IMS Gateway also supports ServiceDesk Plus.

### Other things to check in `ims.yaml` and gateway configuration

- **Impact and urgency.** Old examples set `__itrs_impact` and `__itrs_urgency`, which the gateway never used, so ServiceNow incidents only had table defaults. The example now uses `__snow_impact` and `__snow_urgency`, and unsets those on a clear. Make the same change if you copied the example. The example's `tls.ca-certs` is now `tls.chain`.

- **Response messages.** `${_number}` and `${_error}` become `${__number}` and `${__error}`. The old names expand to nothing.

- **`__snow_` fields** are always sent to ServiceNow with the prefix removed, even when no transformation applies to the incident state. Rename any you did not mean to send, for example to `__my_`.

- **`__` fields** are never sent to ServiceNow when there is no transformation, and the gateway's own `__snow_cmdb_*` and `__snow_table` fields are never sent.

- **Renames** in a transformation now use the fields as they were before any rename, so the result is the same every time. To move a field more than once, rename it straight to its final name.

- **Invalid `include`, `exclude` or `filter` patterns** fail the request with `500` instead of being silently ignored. A pattern such as `"*_notes"` is invalid; use `".*_notes"`.

- **CMDB table** defaults to `cmdb_ci` and accepts only letters, digits and underscores.

- **Queries from a client are not expanded by the gateway.** If your client `ims.yaml` has `value: ${env:SDP_TECHNICIAN}`, the gateway now passes that text through unchanged. Put the real value in the client query, or move the query to the gateway's `sdp.requests.get`.

- **Redirects.** Clients no longer follow redirects, so configure the final API URL. ServiceDesk Plus tokens are read only from the user configuration directory.

- **Timeouts.** Set `servicenow.timeout` for the `servicenow2` proxy (the old `proxy.timeout` was read from the wrong place) and `snow.timeout` for the IMS Gateway.

- **Proxy request logs** are now structured text (`INFO: request completed { ... }`) rather than the earlier format. Update any log parser or monitoring rule that matched the old lines.

- **ServiceNow Basic Auth restriction.** If `glide.authenticate.basic_auth.restriction.enforce` is on, the ServiceNow user needs the `snc_basic_auth_api_access` role, or you must use OAuth. Otherwise you get `401 User is not authenticated` even though the same credentials work in the web interface.

## Running services in the background

`servicenow2 proxy`, `ims-gateway` and `gdna` now share one lifecycle model. This replaces `ps | grep`, `pkill` and hand-written wrapper scripts.

```bash
gdna start --daemon --pidfile /var/run/gdna.pid
gdna status
gdna reload
gdna restart
gdna stop --timeout 60s

ims-gateway start --daemon --pidfile /var/run/ims-gateway.pid
servicenow2 proxy --daemon
servicenow2 proxy stop
```

> [!TIP]
> **New in v1.31.0.** Each of the three has `stop`, `restart`, `reload` and `status`.
>
> - `--daemon` now waits until the service is listening (or `gdna` is running its schedules), exits non-zero if it could not start, and holds a **PID file** that prevents a second copy starting.
>
> - `status` exits `0` only if the service is running, so it works directly as a health check.
>
> - `stop` asks for a clean shutdown and waits (default 30 seconds) for work in progress; `--force` kills it if it does not stop in time. `gdna stop` and CTRL+C also cancel a fetch or report that is running.
>
> - `reload` (or the `SIGUSR1` signal) re-reads the configuration without interrupting work in progress, and checks the file first so that a broken configuration is not loaded. The log shows the result.
>
> - `gdna restart`, which previously did nothing, now works, and starts the process the same way it was started.

> [!WARNING]
> **Things to do when you adopt this.**
>
> - **Give each service its own PID file** if you run more than one on a server (`--pidfile`, `server.pidfile`, or `gdna.pidfile`). The default is in the user's cache directory.
>
> - **Give `stop`, `restart`, `reload` and `status` the same `--config` or `--pidfile`** the running process uses, because that is how they find it.
>
> - **A `gdna` started by an earlier version has no PID file**, so `gdna stop` will not find it. Stop it with `kill` once, before starting the new version.
>
> - **Database, logging and PID-file changes need a `restart`**, not a `reload`.
>
> - **Windows has no `reload` or `SIGUSR1`**. Use `restart`.

## GDNA

### Container and service changes

> [!CAUTION]
> **Breaking change (v1.31.0): `gdna start` logs to a file, not the console.** It writes to the file given by `--logfile`/`-l` or `gdna.log.filename` (default `./gdna.log`). Anything that relied on logging to STDOUT/STDERR, such as a container, must now pass `-l -`.
>
> The supplied Docker image already does this in its entrypoint, so `docker logs` still works. **If you have your own image or entrypoint, or override the entrypoint in a compose file, add `-l -` to `gdna start`.** Logging to the console is not possible with `--daemon`.

> [!CAUTION]
> **Breaking change (v1.31.0): `--config` must be readable.** `gdna` exits with an error if the file given with `--config`/`-f` cannot be read, instead of silently using defaults. Check scripts and container commands that pass a file that may not exist.

### Options that now work

- `--hostname`/`-H` (on `gdna start` and `gdna report`) and `--tls`/`-T` (on `gdna report`) were ignored in favour of the configuration. They now take effect, so check scripts that pass values different from your configuration.

- `gdna.log.max-age` now takes effect and defaults to **14 days**, not the previous hard-coded 30. Set it to `30` to keep the old behaviour.

- SMTP uses `email.timeout` (default `10s`), with the legacy `_smtp_timeout` still honoured.

### Sources, reports and filters

> [!WARNING]
> **Source names change (v1.31.0).** HTTP and HTTPS licence source names now include an explicit URL port, for example `http:server:7041`. Existing database source names and `source` include, exclude or group patterns using the old name will **not match**. Update them. URLs without a port are unchanged.

- An unreadable filters file (other than a missing one), or a failure loading filters, groups or allocations, fails the run. Report errors fail the run too, and an **email is withheld if any report in it fails**, rather than going out incomplete.

- Split reports require `split-values-query`. Reports run in name order, so a single-report output uses the first match by name.

- XLSX email attachments honour `email.scramble`, which defaults to enabled.

- A failed fetch no longer leaves partial source data, and a failed run no longer stops scheduled processing.

### Ad-hoc reporting (v1.24.0 and v1.24.1)

You can now report from a licence source without a configuration file or persistent database:

```bash
gdna report --adhoc --source https://licd.example:7041 --format csv --zip -o gdna.zip
```

- `--adhoc` (`-A`) runs a single fetch and report using an in-memory database. `--source` (`-L`, repeatable) overrides configured sources, and `--zip` (`-Z`) compresses table, HTML, Markdown and CSV output into one archive.

- To use an HTTPS source with a self-signed certificate and no configuration file, set `GDNA_GDNA_LICD_SKIP_VERIFY=true`.

- Sources can be `licd` binary summary files (v1.24.1), and the License Daemon 7.8.0 and later protected endpoints are supported with extra configuration (v1.26.1).

> [!CAUTION]
> **Breaking changes in report output (v1.24.0).** The `csv` format is now standard CSV, separate from `toolkit`, with no headline additions. Plugin lists changed from `name(N)` to `name:N` separated by spaces. Update report consumers.

> [!CAUTION]
> **Breaking change (v1.24.1).** CSV output no longer begins with the report title line. Update spreadsheet imports and scripts that skipped it.

`gdna.exe` works on Windows again (v1.24.0, after a database library change), and `--scramble` (`-S`) also obscures the username and hostname in `gdna-summary`.

## `dv2email`

`dv2email` is the Geneos Action/Effect program that emails a Dataview. The changes are smaller than in `geneos`, but several alter output.

- **`--subject`/`-s` (v1.24.1)** sets the subject from the command line, overriding the XML configuration. A Geneos Action can now vary the subject per Effect without separate configuration files.

- **Gateway timeout (v1.31.0).** All requests to the Gateway stop after one minute by default. Set `timeout` under `gateway` in `dv2email.yaml`, for example `gateway: {timeout: 5m}`, or `0` for no limit.

> [!CAUTION]
> **Breaking changes in output (v1.31.0).**
>
> - Filter lists keep items matching **any** pattern, not every pattern. If you combined patterns expecting an AND, the output grows.
>
> - An **explicit output filename no longer gains a timestamp**. Only `auto` names do. If you relied on unique filenames from a fixed name, switch to `auto`, or add your own timestamp.
>
> - Serial numbering starts at 1, and entity-split output is ordered by entity name.
>
> - The unused `--inline-css` option is hidden and ignored.

- **Report formatting:** reporters sort by the first column only, keeping input order for ties. Scrambling, headlines and writer options that were previously ineffective now apply. XLSX updates replace the table instead of appending, and duplicate first-column values no longer discard rows.

- `dv2email export` writes Dataviews to local files, and XLSX and text-table attachments have been available since v1.11.0.

## Email and webhooks from Geneos actions

These apply to `dv2email`, `libemail` and `libalert`.

> [!CAUTION]
> **Breaking change (v1.31.0): SMTP.** The strongest authentication mechanism the server offers is selected unless `_smtp_auth` says otherwise. Unencrypted authentication with `_smtp_tls=none` requires an explicit `plain-noenc` or `login-noenc`. Port 465 selects implicit TLS unless TLS is disabled. A failed custom-port connection no longer falls back to port 25 without TLS, an explicit port 25 is no longer changed to 587, and invalid sender addresses fail.

> [!CAUTION]
> **Breaking change (v1.31.0): Microsoft Teams webhooks.** `libalert` and `libemail` accept only HTTPS URLs whose entire host is a supported Microsoft host. Look-alike or non-HTTPS URLs that used to work are rejected. `libalert` takes `_TIMEOUT` in milliseconds, as `libemail` does, and no accepted webhook now means **failure**, not success.

> [!WARNING]
> **Redirected webhooks are not "sent" (v1.31.0).** A webhook that answers with a 301, 302 or 303 redirect is logged, for example `ERR: MsTeams (target https://…) redirected the message to "https://…" (status 302), which would not deliver it, so it was not sent`, and the alert fails if no webhook accepts it. Before, the redirect turned the POST into a GET, nothing was delivered, and a `200` from the target was reported as success. 307 and 308 redirects are still followed. If you have been "successfully" sending to a redirected URL, update it to the final one.

Microsoft Teams webhooks were first added to `libemail` in v1.27.0.

## What is no longer shipped

> [!CAUTION]
> **Removed from release archives (v1.31.0).** The original `servicenow` integration, `pagerduty` and `san-config`, with their configurations and documentation, are no longer distributed. Use the v1.30.1 versions, or build from source, if you still depend on them. For ServiceNow, move to `servicenow2` or `ims-gateway`. `gateway-reporter` was retired from builds in v1.29.0 in favour of the Gateway's built-in reporting.

> [!WARNING]
> **`/etc/geneos/includes` is gone from the main archive.** Includes ship as a separate versioned `geneos-includes` archive, or as the embedded files managed by `geneos includes`. Update any packaging or deployment scripts that copied the old directory.

Also worth knowing for anyone running your own build or release pipeline: release binaries are no longer UPX-compressed (v1.27.0), which makes them larger but avoids false positives in antivirus software.

## Finding affected scripts

A starting point for finding procedures that need review. These patterns are deliberately broad, so expect some false positives.

```bash
# commands whose meaning or defaults changed
grep -rnE 'geneos +(reset|import|tls +(renew|import)|clean +(-F|--full)|host +delete)' /path/to/runbooks

# package install -A, and set with comma-separated names
grep -rnE 'package +install.* -A|geneos +set +[a-z]+ +[^ ]+,[^ ]+' /path/to/runbooks

# old nested-key syntax, old profile and layer names
grep -rnE '[a-z]+::[a-z]+|motm|[Ll]evel[0-9]|\.level[0-9]' /path/to/runbooks

# snapshots and dv2email without explicit timeouts, gdna in containers
grep -rnE 'geneos +snapshot|dv2email|gdna +start' /path/to/runbooks /path/to/compose
```

Then, in a **test** installation:

1. Run each destructive command with `--dry-run` first, and compare the selection with what the runbook expects.

2. Check the exit status of every scripted step (`echo $?`), because failures that were hidden now surface.

3. Run `geneos tls list --long` and confirm every certificate has the `Origin` you expect, before you schedule `tls renew` again.

4. Take `geneos backup --shared --aes --tls` of the installation before upgrading production, for a rollback point.
