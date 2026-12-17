# Update Notes

This records breaking and other upgrade-sensitive changes in Cordial. When updating across multiple versions, review every relevant section between your installed version and the version you are installing. Versions without selected update notes are omitted; their omission does not guarantee that an update needs no attention. See the [CHANGELOG](CHANGELOG.md) for notable changes and fixes, and [HIGHLIGHTS](HIGHLIGHTS.md) for release highlights.

## [v1.32.1](CHANGELOG.md#version-v1321)

> [!NOTE]
> Built with Go 1.27.5.

### `geneos deploy profile` ports

* **Members are created on the profile port:** A member instance whose profile entry sets `port=` is now created on that port, not on the default port first. If another instance already uses the port, the deploy of that member now fails with `port N is already in use`. Before, the member was created on a free port and then moved to the profile port, which could give two instances the same port. Check that the ports in your profiles are free on each host, or give `--port` for a profile with one component.

### `geneos tls` output

* **`tls init` prints a message when it does nothing:** When the root and signing certificates already exist, or the root certificate has no private key, `geneos tls init` now writes a message to standard output instead of nothing. The exit status is unchanged. A script that treats any output from `tls init` as a change needs updating.

* **`tls migrate` error text:** The errors for missing or unreadable certificates, keys, keystores, truststores and configuration files are reworded, and a missing certificate chain or private key file is now reported in the output. A script that matches the old messages, such as `no valid instance certificate found` or `keystore: ...`, needs updating.

### `geneos` default templates

* **Unchanged default templates are replaced:** A default template in an installation's `templates` directories, such as `netprobe/templates/floating.setup.xml.gotmpl`, that is an unchanged copy of one written by an earlier version is now replaced with the current default the next time it is used, and the earlier file is kept with a timestamped `.old` suffix. The configuration files built from it, such as `netprobe.setup.xml`, can change on the next rebuild. A template that you have changed is not replaced; if it stops working, compare it with the new default and update it, or run `geneos init templates`.

### `geneos` Netprobe `secureport`

* **New `secureport` parameter:** `secureport` on a `netprobe` or `minimal` instance changes how the Netprobe is started only if it is set, the instance has a certificate, and the Netprobe release is 7.12.0 or later. Then `-secure-port N` is used instead of `-secure`, so `port` becomes a plain listener and a Gateway that connected to it with TLS must use `secureport` instead. Otherwise nothing changes. If you used the workaround of removing the `tls.*` settings and passing `-secure-port` and the certificate options in `options`, remove those `options`, set `secureport` and run `geneos tls new` for the instance to restore its TLS settings.

* **Port allocation:** A port set as `secureport` on any instance is now treated as in use, so it is not given to a new instance.

## [v1.32.0](CHANGELOG.md#version-v1320)

> [!NOTE]
> Built with Go 1.27.5.

### `geneos` Netprobe packages with a JRE

* **The default `netprobe` package now has a bundled JRE:** The ITRS download site returns the package with a bundled Java 21 runtime first, for release 7.13.0 and later, so `geneos package install netprobe` now installs `geneos-netprobe-standard-jre-7.13.0-...` where before it installed the package without one. The package is installed as version `7.13.0+jre`, not `7.13.0`, and a `package update` or `deploy` of a `netprobe` or a `san` or `floating` Netprobe selects that version. For the `minimal` type the default is unchanged: the package without a JRE, installed as `7.13.0`. A Netprobe now prefers a `jre` folder next to it, or one set with `-java-home`, over `JAVA_HOME`, so a Netprobe on a `+jre` package no longer uses the `JAVA_HOME` of the instance. If you want the earlier behaviour use `--jre=no`, or `jre: no` in a profile entry. Releases before 7.13.0 have no JRE package and are installed as before.

* **Version names:** An installed package with a JRE has `+jre` added to the version, and `.jre` after any platform, for example `7.13.0+el9.jre`. Scripts that compare the `version` of an instance, or the `active_prod` link, with a plain `7.13.0` need to allow for this. Installing the other form of a release that is already installed creates a second directory and does not change the base link until you run `package update`, with `--jre` if you want to choose.

### `geneos` instances started as root

* **Instances started as root are now found by other users:** The program name used to find an instance came from the `/proc/PID/exe` link, which only the owner of a process (or root) can read. An instance started as root, for example with `sudo -E geneos start NAME --allow-root`, was therefore invisible to a `geneos` command run by any other user. Before, `geneos ps` reported such an instance as stopped, `geneos start` could try to start it a second time, and `geneos reset` could remove its log and text files while it was still running. Now, `geneos` takes the program name from the process command line, which every user can read, and also checks a PID file (below). `ps`, `stop`, `restart` and `reset` run by another user see the instance as running. Because that user is not allowed to signal a root process, `stop` and `restart` fail with a permission error, and `reset` stops before it removes anything. Run those commands as root, using `sudo -E geneos ... --allow-root`, or as the owner of the process. Details of the process, such as its working directory, open files and sockets, remain unavailable to another user.

* **New PID file:** `geneos start` now writes a PID file named `COMPONENT.pid`, for example `netprobe.pid` or `gateway.pid`, in the instance directory. The file is always created with mode `0644`, whatever the umask of the user that starts the instance, so a user other than the one that started it can read it. It records the PID, the start time, the program, and the boot and process start time that identify the process, and nothing else: no arguments and no environment. The `geneos` that looks for an instance checks the file only if scanning `/proc` does not find it, which is the case for a root process when `/proc` is mounted with `hidepid`. The process is accepted only if it still exists, the host has not rebooted since the file was written, and its start time and program still match. A file for a process that has gone, or whose PID has been reused, is ignored and removed if possible. The file is used on the local host only, not over SSH.

* **PID file housekeeping:** `*.pid` is added to the default `purge` list for all component types, so `geneos reset` removes the file and `geneos backup` does not include it. A plain `geneos clean` leaves it, and `geneos stop` removes it. Files that match `*.pid` in your own instance directories are also now removed by `reset` and left out of backups. If you keep a file of your own in an instance directory with that name, rename it.

### `geneos` package downloads

* **`package install --all` skips unavailable components:** Before, when no component type was given, the first component not found on the download site, such as `md-gateway` or `tr-gateway`, which are only on Nexus, stopped the command. Now it is skipped and listed at the end, and the others are installed or downloaded. Check the output, not only the exit status, if a script depends on every component arriving. Naming a component that is not available is still an error.

* **New `--download` options:** `--platform`/`-P`, `--os`/`-o` and `--arch`/`-a` fetch a release for a different server type and are only valid with `--download`. `-P none` selects the generic release.

### Gateway includes v2.1.0

* **Logs sampler trigger mode:** The `fkm` sampler in `itrs.layer2.programs-and-logs` now uses `MULTIPLE` instead of `MULTIPLE_GROUPED_TRIGGER`. Before, several matching lines in one sample were combined into one grouped trigger. Now each match triggers separately, so rules and actions that count or group triggers can fire more often. Review them, then run `geneos includes update`.

* **`LOCATION` in the Layer 0 severity views:** `itrs.layer0.foundation` adds `LOCATION` after `ENVIRONMENT` in the Severity Count view paths and the Severity Data attribute columns. After the include is updated, those dataviews appear under a different path, so dashboards, rules and reports that refer to the old path need the extra level. The Attribute Validation example now uses `ENVIRONMENT`, `LOCATION` and `CATEGORY`, as `APPLICATION` is not set for infrastructure entities.

### Holiday calendars v2026.12.11

* **South Africa public holidays are now enabled:** The `Holidays - ZA - Public` active time in `holidays.layer0.af.xml` was supplied disabled, with Low confidence, because the JSE market notices could not be read. They can be read now, so the calendar is Medium confidence and is supplied enabled. A Gateway that includes the file and uses this active time now applies its closures, including the one-off public holiday on 4 November 2026. Before you install the new holiday archive, check whether any rule, active time or Gateway setup refers to this calendar, and whether you want its closures applied. To keep the old behavior, copy the calendar into a site include under another name and use that, or add `disabled="true"` to the active time in a local override. The China SSE, Malaysia, Philippines and South Korea calendars stay disabled, as Low confidence.

* **Hesse 2027 dates:** `Holidays - DE Hesse - Public` now has the 2027 public holidays, from 26 March 2027. Before, it had 2026 only.

* **Machine-collected dates:** The holiday calendars are collected by an LLM-assisted process, and people have not validated the dates. Check each calendar that you enable. The snapshot version is the date of the latest source fetch.

### `geneos` global settings and options

* **The `allow-root` setting is now used:** The root guard documented a global `allow-root` configuration option, but only checked the `--allow-root` flag. Before, `geneos config set allow-root=true` had no effect and every command run as root still failed. Now, the setting has the same effect as the flag. The setting applies to every command run as root by anyone who reads that configuration file, so avoid setting it in a shared `/etc/geneos/geneos.json`. The error message now names both the flag and the setting. Commands that were already allowed to run as root, such as `ls`, are unchanged.

* **`geneos tls export -o` file permissions:** Before, the output file was created with mode `0600` only if it did not already exist, so an existing file was overwritten in place and kept its old mode, for example `0644`, which exposed a private key. Now, the new file is always `0600`, whatever the umask. If the file already exists, it is first renamed by adding its modification time to the name, for example `file-20261207093000.pem`, and the new name is printed. Group and other access is removed from the renamed file, as it can contain a private key, if you own it. Output to something that is not a regular file, such as `/dev/stdout`, is unchanged. A script that repeated `tls export -o file.pem` will now leave the earlier files beside the new one, so remove them if you do not want them.

* **`~/` in file paths:** A leading `~/` is now expanded in more file path settings (see the CHANGELOG for the list). Before, it was used as a directory name relative to the current directory, so a setting that worked by accident that way now points at the home directory instead. A `gateway-reporter` output format that starts with `~/` is now absolute and ignores `output.directory`.

* **`geneos package install --download`:** Before, `--download` used the first positional argument as the destination directory but the help said it downloaded to the current directory, and a `--archive`/`-A` value was used as the destination if there was no directory, which created a directory named after the URL. Now, the help and documentation describe the destination, which is the current directory or a single directory given on the command line, and which is created if it does not exist. `--archive`/`-A` is rejected with `--download`, whether it is a local path or a URL, and more than one destination directory is an error. For example, `geneos package install --download gateway /srv/geneos/releases` is unchanged.

## [v1.31.0](CHANGELOG.md#version-v1310)

> [!NOTE]
> Built with Go 1.27.4.

### `geneos` automation and configuration

* **Breaking change - exit status:** Commands now exit with a non-zero status if any requested instance, host, file or other item fails, rather than reporting failures and exiting successfully. Other items are still processed where supported. Explicit names that do not exist are failures; unmatched patterns or component types with no instances are not. Commands that validate all names first still fail before acting. Already-running starts, stopped-instance stops/restarts/reloads, unsupported actions and disabled instances skipped by a start-all are not failures. Review scripts and Geneos actions that relied on a zero exit status after an error; this also applies to legacy `ctl` commands.

* **Stricter validation:** Unknown hosts are rejected, never treated as all hosts. `add` and `deploy` reject existing instances, although `deploy` and `init` still reapply existing profiles. Undefined profiles and unsupported multi-component profile port overrides are errors. Failures previously only logged by package, TLS, restore, host, AES and configuration commands now fail the command.

* **Configuration files and output:** `geneos config set`, `unset` and `show` use the file selected with `--config`/`-G`. Empty JSON results are `[]`, not `null`, and `tls list` reports instance certificate `remaining` as a duration. Check output consumers.

* **Deprecated `::` key delimiter:** v1.30.1 changed the delimiter for nested keys from `::` to `.`, but a key such as `config::rebuild` given to `geneos set`, `unset -k`, `config set`, `config unset` or `config show` created or looked up a literal key of that name, which did nothing, without an error. v1.31.0 accepts `::` again for these as a temporary aid: the key is treated as `config.rebuild` and a warning is shown. This does not apply to remote host and credential keys, which still use `::` because their names contain dots, and it does not change a key already saved with `::` in a configuration file. Change scripts and runbooks to use `.` now, as support for `::` will be removed in a future release.

* **Initialization and trust:** `geneos init`, including with `--force`, keeps existing user-wide root and signing certificates and creates only missing ones. Use `geneos tls init --force` to replace them deliberately; the replaced files are kept with a `.old` suffix. Root certificates that are expired or not valid root CAs are rejected by commands that read them.

* **Profile updates:** `set profile` and `unset profile` now change saved options and reapply the profile, rather than modifying members directly. Update the profile YAML or saved options for lasting member changes. Reapplying a profile also removes environment entries no longer defined by it, for all component types.

* **Profile TLS settings:** Reapplying a profile follows its saved `insecure` option, including for existing members. A saved insecure profile removes member TLS parameters even if TLS was enabled by hand; certificate files are kept, and a Web Dashboard keystore is renamed with a `.disabled` suffix. A secure profile requires a usable signing certificate. Profiles without a saved `insecure` option are unaffected. Review saved options before a deploy, rebuild or set.

* **Deployment and restore guardrails:** `geneos init` and `geneos deploy` now warn before TLS initialization, downloads or package installation when deploying to a fresh installation without certificate bundles (using `--signing-bundle` for init, or `--signing-bundle`/`--certs-bundle` for deploy). The warnings are interactive in a terminal and do not block non-interactive deployments. `init --restore` warns before initialization when no original signing bundle is supplied: backups deliberately omit the user-wide root and signing certificates and private keys, so continuing creates a different local signing chain. Export the signer on the original or central server and import it here; after a restore, `geneos tls import --force` followed by `geneos tls renew --force` replaces the new local signing chain and the restored instance certificates. If the signer is unavailable, create replacement instance bundles on the central/original server with `geneos tls create` and import them for each instance. Additionally, `geneos deploy -D /dir` warns if a different GENEOS_HOME is configured, and profiles marked with `_endpoint: true` receive the certificate warning through both init and deploy.

* **Ports and TLS defaults:** Custom ports are preserved. Conventional Gateway (7038/7039) and Web Dashboard (8443/8080, 443/80) ports change to match the TLS configuration only when the other port of the pair is free. If it is in use, by another instance or any other process, the configured port is kept and `geneos` says which port was wanted; an occupied target port is no longer replaced by an arbitrary free port, which would break the connections of clients using the configured port. SAN and floating Netprobe gateway ports change only for the conventional 7038/7039 pair. TLS-enabled instances now always receive the instance or global minimum TLS version, defaulting to `1.2`.

* **Rebuild and reload:** Profile reloads now reach members, and forced profile rebuilds reload even when generated files are unchanged. Rebuild-driven reloads skip `config.rebuild=never`. `set` and `unset` still rebuild according to `config.rebuild` and reload when the rebuild changes something, as before. The new `--rebuild` option on them also reloads when nothing changed, and `--force` also rebuilds a Gateway setup file whose setting is `initial`; neither overrides `never`. Review automation that previously depended on these operations having no effect.

* **Archive and download handling:** Download timeouts now detect connection delays and stalled transfers, not total transfer duration. Non-file ZIP inputs are staged locally and limited to 8 GiB by default; change `download.max-archive-size` or `ITRS_DOWNLOAD_MAX_ARCHIVE_SIZE` if necessary. ZIP symlinks are skipped, or rejected if they escape the destination. `restore` requires a recognizable archive extension or an explicit decompression type for STDIN, refuses terminal input, and `--list` no longer writes or rebuilds anything.

* **Audit retention:** Previously ignored rotation settings now take effect, including the default 10 MiB size, 30 days, 5 backups and gzip compression. Set instance or global `audit` settings if older logs must be retained longer.

* **AES options:** `aes set` reads a keyfile from STDIN only without `--keyfile` or `--crc`. `--crc` cannot be combined with `--keyfile` or `--shared`. Check scripts relying on the previously ignored CRC option.

* **Dashboard cleaning reports:** `geneos adb clean` (also `edit`) adds `--verbose`/`-v` for individual before-and-after changes and `--log FILE`/`-l FILE` to append reports and diagnostics to a file rather than the console. `--output`/`-o` still selects the cleaned-dashboard directory. Logs can contain dashboard names and URLs.

* **`geneos snapshot` credentials and certificates:** Credentials given with `--username`/`-u`, `--password`/`-p`, `ITRS_SNAPSHOT_USERNAME` or `ITRS_SNAPSHOT_PASSWORD` now override the `snapshot.username` and `snapshot.password` set on a Gateway instance; previously the instance values always won and the command line was ignored. For example, before: `geneos snapshot -u alice GATEWAY ...` still connected as the instance's snapshot user. Now: it connects as `alice` and prompts for the password if `-p` is not also given, because the instance password belongs to a different user. Check scripts that set both the instance parameters and the flags or environment variables. Separately, with `--connect` over HTTPS, `geneos` now verifies the Gateway certificate against the `geneos` ca-bundle.pem as well as the system root certificates, so Gateways using certificates from the local Geneos CA no longer fail with "certificate signed by unknown authority". Connections to a Gateway instance that `geneos` manages still do not verify the certificate.

* **Gateway request time limits:** `geneos snapshot` now stops after one minute for the whole snapshot, including connecting to the Gateway; before, a Gateway that did not respond, or a very large snapshot, could take any length of time. Use `--timeout` with a longer duration, e.g. `--timeout 5m`, or `--timeout 0` for no limit. `dv2email` has the same default, for all of its requests to the Gateway, which is set with `timeout` under `gateway` in its configuration, e.g. `gateway: {timeout: 5m}`, and `0` for no limit.

* **TLS inventory output:** `geneos tls info` now names its first column `Source` in all output formats, replacing `FileAndIndex` or `PathAndIndex`. With `--leaf-only`, numeric certificate indexes are omitted, but keystore aliases are retained. Update CSV, Toolkit and other output consumers.

* **Log headers option:** `geneos logs --no-headers`/`-X` is removed. It was added in v1.27.0 but has had no effect since v1.30.0, when the log code moved to a shared package, so the file header lines were always shown. Remove it from scripts, where it is now an error. Each file's lines follow a header line that starts with `===>`, which you can filter out when piping the output.

### `geneos` guardrails

These changes stop commands that act on many instances, such as a `geneos tls renew` with no names, from changing more than intended. Scripts that relied on the previous behaviour need the options shown.

* **Certificate renewal:** `geneos tls renew` only renews certificates that expire within 30 days and were issued by the local root certificate (`rootCA.pem`); others are skipped and the reason reported. Before, `geneos tls renew` replaced every instance certificate, including those from a corporate CA, with a new local one. Now use `--within DAYS` to change the period or `--force` to renew regardless. Certificates issued by an earlier signing certificate from the same root count as local. Expired certificates, which previously failed with a "does not exist" error, are now renewed. A renewal keeps the previous certificate and key with a `.old` suffix, so `--unroll` can restore them, and `--roll` refuses a prepared certificate that has expired or does not match its key. `geneos tls renew --signing` applies the same `--within` and `--force` checks to the signing certificate, so with the default 5-year signing certificate you will usually need `--force`.

* **Certificate expiry:** A new certificate never expires after the certificate that signs it. `--expiry` values beyond the signing certificate's expiry are reduced to it and this is reported; renew the signing certificate first for the full period. A renewed signing certificate likewise never outlives the root.

* **Instance certificate import:** `geneos tls import TYPE NAME` replaces an existing certificate only if it was issued by the local root, or by the same root as the imported certificate, such as a renewed certificate from the same corporate CA. A certificate with a different root is skipped unless you use `--force`.

* **Signing bundle import:** `geneos tls import` of a signing bundle is refused if there is a local root private key (`rootCA.key`) or the bundle's root differs from the local one, unless you use `--force`. Before, it replaced the root and signing certificates and deleted `rootCA.key`. Now the signing certificate and key, `rootCA.pem` and `rootCA.key` are all kept with a `.old` suffix. A new signing certificate from the same CA needs no `--force`. `geneos init --signing-bundle` applies the same check and its `--force` does not override it; import the bundle with `geneos tls import --force` instead. `geneos tls init --force` and `geneos tls renew --signing` also keep `.old` copies.

* **Certificate origin in `tls list`:** `geneos tls list --long` has a new `Origin` column, `local` or `external`, after `Issuer` in all formats. Update CSV and Toolkit consumers that read the later columns by position.

* **Protected instances:** Instances marked with `geneos protect` are now also protected from `set`, `unset`, `rebuild`, `import`, `move`, `tls new` (when it would create a certificate), `tls migrate`, `tls renew`, `tls import`, `aes new --update` and `aes set`. Use the new `--protected` option to act on them, for example `geneos set gateway GW1 port=7100 --protected`. Commands that already respected protection also accept `--protected`; `--force` still works for `stop`, `restart`, `reset`, `package update` and `package uninstall`, but for `delete`, `disable` and `package install`, where `--force` has other effects, use `--protected` to override only the protection. `geneos protect -U` does not need it.

* **`clean --full` and `reset`:** `geneos clean --full` (`-F`) now fails with a message to use `geneos reset`, and plain `clean` never stops instances. `geneos reset` leaves the instances it stops stopped; before, they were restarted. Add `--restart`/`-R` to start them again, for example `geneos reset netprobe --restart`.

* **File import:** `geneos import` needs a component TYPE, instance NAMEs or `all` unless `--common` is used. Before, `geneos import ./file` copied the file into every instance of every type; use `geneos import all ./file` if that is what you want.

* **Settings that are not settings:** `geneos set` fails before changing anything if an argument is neither an instance name nor a `KEY=VALUE` setting. Before, `geneos set gw1,gw2 port=7100` sent both items to every instance, each of which then failed. Only the plain arguments are checked: values given with options such as `-a`, `-i`, `-t`, `-v`, `-e`, `-E`, `-g` and `-s` are not, and do not need to be `KEY=VALUE`. `aes new --update` rejects arguments that are not instance names.

* **Backups:** `geneos backup` no longer overwrites an archive of the same name. The existing file is renamed with its modification time added in the `--datetime` format, for example `geneos-gateway-GW1-20261202093000.tar.gz`. Remove old archives yourself if disk space matters.

* **Host removal option:** `geneos host delete --all` is now `--instances`/`-R`; `--all` is still accepted. As before, without it only the local connection details for the host are removed.

### `geneos` sites, includes and packages

* **Site names:** You can set a site name with `geneos config set site=acme` or `--site`/`-s` when using `geneos init` or local `geneos deploy`. The default site name is `local`. You should use the same site name for all Geneos deployments.

  At this time the only function of the site name is to determine the location where configuration includes are installed, which is under `gateway/includes/<site>-config/<site>-config.*.xml`. The `-config` infix avoids duplicate basenames when a functional include source has the same name as the site. If you tried the includes preview in v1.30.1, take care: its site files in `gateway/<site>/<site>-config.*.xml` are not moved or copied, so move them into the new directory by hand, then run `geneos includes fix` to repair Gateway setup references to them (it matches by file name) and check any user profile paths yourself. This will likely expand in the future to offer further customization and control over site-specific configurations.

* **Gateway authentication:** The Gateway setup created by `geneos` no longer contains authentication settings, so a bare Gateway starts with the Geneos defaults and authentication off. The previous settings (user authentication on and a catch-all `generic` administrator) are now in `config.layer0.authentication.xml`, which the `all`, `demo` and `health-gateway` profiles add to their Gateways. Existing Gateway setups are not changed.

* **Include sources and versions:** New ITRS archive contents and embedded installs use `gateway/includes/itrs-v<version>` rather than `gateway/includes/v<version>`. The archive filename and `geneos-includes-v<version>` wrapper are unchanged. The prefix is the **source**; user-created archives can use another source, with matching `<source>.*.xml` files. Pass the full source-prefixed directory name to `includes update --version` and include it in `includes delete` patterns. Version columns retain this full name. Legacy unprefixed directories remain usable and count as the ITRS source; existing directories are not renamed. Updates clean obsolete links only for the selected source and reject replacement links owned by another source. Templates from all sources share the site directory and never overwrite existing destinations; choose distinct template basenames where separate configuration is required.

* **Independent include versions:** Standard includes are versioned by `pkg/includes/VERSION`, initially `v2.0.0`, independently of Cordial; the first packaged version is `v2.0.0` to distinguish it from earlier unpackaged releases. Embedded installation and default include updates target `itrs-v2.0.0`, not the Cordial release version. Holiday snapshots use `pkg/holidays/VERSION` in `vYYYY.MM.DD` format, initially `v2026.11.20`, recording when the source data was fetched. Month/day are zero-padded and dates are validated; rebuilding an archive does not advance its snapshot date. Release archives and checksums use each corpus's own version.

* **Optional holiday calendars:** A new optional holiday corpus is published as `geneos-holiday-includes-vYYYY.MM.DD.tar.gz`. Install with `geneos include install ARCHIVE`; initialization and no-argument include installs provide only standard ITRS includes. The holiday archive uses the installer-compatible `geneos-includes-vYYYY.MM.DD` wrapper with `holidays-vYYYY.MM.DD/holidays.*.xml` contents. Add the required `holidays.layer0.<region>.xml` links to Gateway setups to make the named calendars available. For subsequent holiday link upgrades, install its archive with `--update` or use `includes update --prefix holidays`, optionally with `--version vYYYY.MM.DD`. Source assets live in `pkg/includes` and `pkg/holidays`.

* **Include prefix selection:** `includes update`, `list` and `delete` now accept `--prefix`, defaulting to `itrs`. Without `--version`, ITRS updates select the embedded standard corpus version; other prefixes, including holidays, select their newest installed version. Use `--prefix holidays --version vYYYY.MM.DD` for a specific snapshot. Full source-version update names remain supported; an explicit conflicting prefix is rejected. **List and delete now default to ITRS only**: use `--prefix '*'` for the previous complete inventory or cross-source cleanup, including when supplying delete patterns. Install/extract still infer an archive's source unless `--prefix` is explicitly supplied to require a match; non-ITRS sources require an archive.

* **Holiday shell installation:** The holiday archive now includes `scripts/install-includes.sh`, shared with the standard includes. Run it from the extracted archive wrapper with the full destination include-directory path as its argument, rather than a Geneos home. It installs a fresh source-version directory and only missing links, leaving existing links, other sources and site files alone. Existing versions are rejected; use the CLI for managed updates. Archives without a `config/` directory no longer trigger shell-installer site configuration migration. Choose a destination reachable by a relative path from the Gateway working directory so a relocated Gateway keeps working without setup-file changes.

* **Low-confidence holiday calendars:** Active times containing any Low-confidence source data, including mixed-confidence calendars, are distributed disabled. Copy a calendar into your own writable Gateway setup or site include, verify its suitability, and edit dates manually if needed before enabling the reviewed local copy. Leave the distributed definition disabled.

* **Holiday collection process:** The holiday archive includes `docs/RUNBOOK.md` and its PDF version, explaining the monthly source-fetching, date-conversion, confidence-rating and validation workflow for maintainers, LLM agents and users. The calendars are built with AI/LLM assistance and have not been validated by humans, so users must verify the dates and suitability before operational use.

* **Minor breaking change — package installation:** `-A` now means `--archive`, not `--all`; use `--all` explicitly. Local archive sources do not fall back to downloads, and a local `--archive` cannot be combined with `--download`. Explicit URLs are still fetched.

* **Minor breaking change — includes commands:** Remove `--force`/`-F` from scripts using `geneos includes extract` or `update`; re-extraction no longer requires it. Existing top-level files and links are only replaced with `extract --update`, `install --update` or `update`. Existing configuration templates are never replaced.

* **Minor breaking change — include list output:** Update consumers of JSON, pretty, CSV and Toolkit output for separate status and boolean fields instead of compact flags. CSV and Toolkit headings use camelCase; column and table headings use NormalCase. Long version views name the second, previously duplicate `Version` column `TargetVersion` (`targetVersion` in machine output), so JSON no longer loses the directory's version label. Gateway-local entries use `gatewayLocal` and `G`, not `local` and `L`. Paths shown for some files have also changed; gateway-local references retain their configured paths, except the main local setup is relative to the instance.

* **Referenced include versions:** `update`, `delete` and `install --update` check Gateway references before removing obsolete links. A referenced link without a same-basename replacement blocks the update; migrate Gateway references and site overrides before removing renamed includes.

* **Shared include backups:** `geneos backup --shared` now preserves shared-directory symlinks without following them. Absolute targets within the installation are saved as portable relative links, and internal dangling links are retained. External targets cause an error. `restore --shared` and `init --restore` restore these links, keep existing destinations and reject writes through symlinked directories. Recreate older backups if they need include links that were previously omitted.

* **Initialization of existing includes:** Component initialization fills missing bundled files and links without replacing existing include files, site configuration files or links to other versions. During `init --restore`, archive files take precedence, including with `--force`; initialization does not upgrade restored includes to the bundled version. Use `geneos includes update` explicitly when an upgrade is intended.

### Monitoring Health and layer renaming

* **Monitoring Health:** The supplied `motm` and `motm-gateway` profiles are now `health-agent` and `health-gateway`. Instance names and the `CATEGORY=MOTM` and `COMPONENT=MOTM-SAN` attributes also change. Existing profiles, saved options and Gateway references are not migrated automatically; see the [profile migration guidance](tools/geneos/internal/component/profile/profile.md#use-a-supplied-profile).

* **Health profile attributes:** Supplied health profiles now use `SUBCATEGORY=Health Monitoring` or `SUBCATEGORY=Components`, with `COMPONENT` identifying the monitored component instead of `SUBCOMPONENT`. Review dashboards, filters and grouping based on the previous attribute hierarchy.

* **Monitoring layers:** Include and site filenames, Gateway types and other identifiers now use `layer` rather than `level`. Existing Gateway setups, SANs, profiles and site overrides must be migrated; see the [include upgrade guidance](pkg/includes/README.md#install-with-the-geneos-command).

* **GDNA layers:** Plugin configuration keys, report identifiers, Dataviews and dashboard bindings use layer names. Update customised configuration and dashboards as described in the [GDNA upgrade guidance](gdna/README.md#upgrading-from-level-based-names).

### `gdna` options

* **Minor breaking change — GDNA configuration file:** `gdna` now exits with an error if the file given with `--config`/`-f` cannot be read, instead of silently using the defaults. Check scripts and container commands that pass a file that may not exist.

* **GDNA log destination:** `gdna start` writes its log to the file set by `--logfile`/`-l` or `gdna.log.filename` (default `./gdna.log`), not to the console, and the `stop`, `restart`, `reload` and `status` commands no longer write to that file at all. Anything that relied on `gdna` logging to STDOUT/STDERR without options, such as a container, must now pass `-l -`. The supplied GDNA Docker image already does this in its entrypoint, so `docker logs` shows the logs; if you have your own image or entrypoint, or override the entrypoint in your compose file, add `-l -` to the `gdna start` command.

* **GDNA Netprobe options:** The `--hostname`/`-H` option of `gdna start` and `gdna report`, and the `--tls`/`-T` option of `gdna report`, were ignored in favour of the configuration and now take effect. Check scripts that pass them with values that differ from your configuration.

* **Source names:** HTTP/HTTPS licence source names now include an explicit URL port, for example `http:server:7041`. Existing database source names and `source` include, exclude or group patterns using the old name will not match; update them. URLs without a port are unchanged.

* **Retention and timeouts:** The documented `gdna.log.max-age` now takes effect, defaulting to 14 days rather than the previous hard-coded 30. Set it to `30` to retain the old behavior; an explicit legacy `gdna.log.stale-after` remains supported. SMTP uses the documented `email.timeout` (default `10s`), with legacy `_smtp_timeout` still honored when set.

* **Reports and filters:** An unreadable filters file, other than a missing file, or failed filter/group/allocation loading now fails the run. Report errors also fail the run, and an email is withheld if any report in it fails. Split reports require `split-values-query`. Reports run in name order, so a single-report output uses the first match by name; `${report-name}` and `${report-group}` now have their documented meanings. XLSX email attachments now honor `email.scramble`, which defaults to enabled.

### Running in the background

* **`--daemon` and PID files:** For `servicenow2 proxy`, `ims-gateway` and `gdna start`, `--daemon` now waits for the server to be listening, or `gdna` to be running its schedules, exits with a non-zero code if it fails to start, and holds a PID file, in the user's cache directory unless set with `--pidfile` or `server.pidfile` (`gdna.pidfile` for `gdna`), which prevents a second instance starting with the same file. If you run more than one on a server, give each its own PID file. The `stop`, `restart`, `reload` and `status` commands find the process using this file, so give them the same configuration file or `--pidfile` option that the process uses. `reload` and the `SIGUSR1` signal are not available on Windows; use `restart`.

* **GDNA background process:** `gdna` previously found its background process by name, so a process started by an earlier version has no PID file and `gdna stop` will not find it: stop it, for example with `kill`, before starting the new version. A foreground `gdna start` only holds a PID file if one is configured, and `--once` never does. `gdna restart`, which previously did nothing, now works, and `gdna stop` and CTRL+C cancel a fetch or report that is running.

### Incident integrations (`servicenow2`, `ims-gateway` and `geneos incident`)

* **Authentication and listening address:** The `servicenow2` proxy and `ims-gateway` refuse to start without `server.authentication.token`; the proxy also requires `server.listen`. The gateway previously accepted requests with no `Authorization` header if the token was empty.

* **Example gateway configuration:** If you copied the response messages from an earlier `ims-gateway.example.yaml`, replace `${_number}`, `${_error}` and similar with the `__` prefixed names, such as `${__number}`, which are the only ones the gateway supplies; the others expand to nothing.

* **Responses, logs and timeout:** The `servicenow2` proxy and IMS Gateway return `502`, or `504` on a timeout, when ServiceNow cannot be reached or reports an error; a create or update with no returned record also fails. The proxy request log now uses the `ims-gateway` field names, records every request, and is emitted in the shared server's structured text format (`INFO: request completed { ... }`) instead of the previous Echo-based format. Update parsers or monitoring that depend on the old log format. A response to a rejected token or a panic is now in the gateway's JSON format. Set the proxy's ServiceNow timeout with `servicenow.timeout`, as `proxy.timeout`, previously read from the wrong section, is only used if it is not set. The IMS Gateway uses `snow.timeout`. Update anything that depends on these.

* **Failures now fail:** `servicenow2 client`, `geneos incident raise` and `geneos incident query` now exit with a non-zero code, and an error message, in cases that previously exited with zero, such as a missing or invalid configuration file, no proxy or gateway URL, or a response that does not report success. Review Geneos actions and scripts that depend on the exit code. Only a proxy or gateway that cannot be reached, or reports `502`, `503` or `504`, results in the next configured URL being tried, and `geneos incident raise` now sends to only the first that accepts the incident.

* **Incident correlation:** The `servicenow2` proxy and `ims-gateway` now reject a request with no `correlation_id` (a `400` error), because the lookup for an existing incident would otherwise match any active incident for the configuration item. `geneos incident raise` now sets `correlation_id` from `__incident_correlation`, as documented, as well as the older `__snow_correlation`; if your `ims.yaml` sets `__incident_correlation`, incidents raised by earlier versions have no correlation ID and will not be updated by newer ones. For `servicenow2` set `correlation_id` or `_correlation_id` in the client configuration.

  ServiceDesk Plus also requires `correlation_id` or `__incident_correlation`. Correlation hashes from `ims.CorrelationID`, used by the IMS Gateway and `geneos incident`, are now lowercase hexadecimal, matching the ServiceNow clients. Records created with an older uppercase hash will not be found automatically.

* **CMDB tables:** The proxy's `_cmdb_table` and IMS Gateway's `__snow_cmdb_table` now default to `cmdb_ci` and accept only table names containing letters, digits and underscores. Values containing paths are rejected with `400`. Configure the intended table explicitly if you depended on the old missing-value behavior.

* **Proxy and gateway handling of requests and transformations:** Seven separate changes to how the `servicenow2` proxy and the IMS Gateway handle the fields and queries they receive. Check your configuration for the first, the fourth and the last two.

  * **A ServiceDesk Plus query from a client is no longer expanded.** When a client sends its own query, as `geneos incident query --ims sdp` does with `ims-gateway.sdp.default-query`, the IMS Gateway used to expand any `${...}` in it, using the gateway's own environment, files and configuration, before passing it to ServiceDesk Plus. For example, in the client's `ims.yaml`:

    ```yaml
    default-query:
      list_info:
        search_criteria:
          - field: technician.name
            condition: is
            value: ${env:SDP_TECHNICIAN}
    ```

    Before, the value sent to ServiceDesk Plus was the gateway's `SDP_TECHNICIAN` environment variable. Now it is the text `${env:SDP_TECHNICIAN}`, so nothing matches. This was changed because anybody with the token could send a query containing `${file:/etc/passwd}` or `${config:sdp.client-secret}` and have the gateway read it. Put the value itself in the client's query, or move the query to the gateway's `sdp.requests.get` setting, which is still expanded and is used when the client does not send a query.

  * **The proxy and gateway never expand the values they receive.** No change in behaviour. The client still expands its own configuration, so `short_description: "row is ${_ROWNAME}"` in `ims.yaml` or `servicenow2.client.yaml` sends `row is row1`, but what it inserts, such as the value of `_ROWNAME`, is used exactly as it is. The proxy and gateway use the values they receive exactly as they are too, so a request with `"short_description": "${file:/etc/passwd}"` creates an incident with that text. This release makes configuration expansion nested, so that a value found while expanding is itself expanded, and the values in requests and from the environment are protected from that. Otherwise text from a monitored system, such as a log line in `_VALUE`, could read files or secrets on the Geneos host or the gateway and send them to the IMS.

  * **`__` fields are not sent to ServiceNow when there is no transformation.** In the IMS Gateway, fields with a `__` prefix were only removed by a `current-state` transformation. For an incident in a state with no transformation, such as `3` in the example configuration, all of them were sent:

    ```json
    {"short_description": "Disk full", "__itrs_gateway": "GW1", "__incident_body_text": "Status Message: ..."}
    ```

    ServiceNow ignores fields that are not in the table, so this usually went unnoticed, but it sent data that was never meant for ServiceNow. Now only `short_description` is sent. The `__` fields are also now available to every `response` message. Before, a `failed` message after a transformation could not use them, so `from ${__itrs_gateway}` came out as `from `.

  * **`__snow_` fields always become ServiceNow fields.** In the IMS Gateway, a transformation removes the `__snow_` prefix, so `"__snow_impact": "1"` sets `impact` to `1`, replacing the table default. With no transformation for the state, the field used to be sent as `__snow_impact`, which ServiceNow ignored, so the incident kept the default impact. Now the prefix is always removed. If you set `__snow_` fields that you did not mean to reach ServiceNow, rename them with another prefix, such as `__my_`.

  * **The gateway's own `__snow_` fields are never sent.** Because of the rule above, a transformation used to send the fields the gateway uses to find the configuration item and the incident as ServiceNow fields, for example `"__snow_cmdb_search": "name=host1"` as `"cmdb_search": "name=host1"`. `__snow_cmdb_ci_default`, `__snow_cmdb_search`, `__snow_cmdb_table` and `__snow_table` are now never sent.

  * **Renames that depend on each other give the same result every time.** The renames in a transformation were done one at a time in a random order, so a rename that used the result of another one changed from request to request. For example:

    ```yaml
    rename:
      __incident_body_text: description
      description: work_notes
    ```

    Depending on the order, the body ended up in `work_notes` and the original `description` was lost, or the body ended up in `description` and the original `description` was in `work_notes`. Now every rename uses the fields as they were before any rename, so the result is always the second one. To move a field more than once, rename it straight to the final name.

  * **An invalid `include`, `exclude` or `filter` pattern is an error.** These are regular expressions, and a pattern that was not valid was ignored without a message. For example, `include: [ short_description, "*_notes" ]` is invalid, because `*` cannot come first, so only `short_description` was kept and every work note was dropped. With only invalid patterns in `include` or `filter`, every field was dropped. Now the request fails with a `500` error, such as `invalid include pattern: "*_notes"`, so correct the pattern, for example to `".*_notes"`.

* **Redirects and credentials:** ServiceNow/proxy clients no longer follow HTTP redirects; configure final API URLs directly. Other affected HTTP clients keep credentials and OAuth tokens on the original scheme, host and port and reject HTTPS-to-HTTP redirects. ServiceDesk Plus tokens are read only from the user configuration directory, not the working directory.

* **Older `servicenow2` clients:** An earlier `servicenow2 client` still works with the new proxy, as the requests and responses are unchanged, and a client that sets `correlation_id` or `_correlation_id` is unaffected by the correlation check. However, it does not have the new error handling: it ignores any `4xx`, `5xx` or other failure response from the proxy, including the new `400`, `502` and `504` errors, and exits with a zero code and no message, as it did before. Upgrade the clients, as well as the proxy, to be told when an incident could not be created or updated.

* **Impact and urgency in `ims.yaml`:** Earlier versions of the example `ims.yaml` set `__itrs_impact` and `__itrs_urgency`, which the IMS Gateway does not use, so ServiceNow incidents only had the table defaults. The example now sets `__snow_impact` and `__snow_urgency`, and unsets those, not `impact` and `urgency`, on a clear. Make the same change if you copied the example. The example's `tls.ca-certs` is also now `tls.chain`, which is the setting the client reads.

* **Moving from `servicenow2` to `ims-gateway`:** Use `ims-gateway migrate proxy` to translate a `servicenow2.proxy.yaml` into an `ims-gateway.yaml`, and `ims-gateway migrate client` to translate a `servicenow2.client.yaml` into the `ims.yaml` for `geneos incident`. Migrate the proxy and its clients together: internal fields now have a `__` prefix, for example `_subject` is now `__incident_subject`, so a `servicenow2 client` cannot use an `ims-gateway`, and fields with a single `_` prefix would be sent to ServiceNow. The default path changes from `/snow/api/v2` to `/ims-gateway/api/v1`, and both files are changed to match; a custom path is kept. In Geneos Actions and Effects replace `servicenow2 client` with `geneos incident raise`; `--table` is now `--snow-table`, `field=value` arguments are now `--field field=value`, and internal field names given on the command line must use the new names. Correlation IDs are made in the same way, so existing incidents are still updated. Check the list of items to review that the commands print and add to the top of each new file.

* **ServiceNow Basic Auth restriction:** Instances where ServiceNow's Basic Auth restriction is enabled (`glide.authenticate.basic_auth.restriction.enforce`) reject the proxy and gateway with `401 User is not authenticated` unless their ServiceNow user has the `snc_basic_auth_api_access` role, even though the same user and password work in the web interface. Grant the role or use OAuth.

### Release contents

* **Removed from releases:** The original `servicenow` integration, `pagerduty` and `san-config`, together with their configurations and documentation, are no longer shipped. Use the versions in v1.30.1 or build them from source. For ServiceNow, consider moving to `servicenow2` or `ims-gateway`; both remain in releases.

* **Release archive includes:** The main archive no longer contains `/etc/geneos/includes`. Use the separate versioned `geneos-includes` archive or the embedded files managed by `geneos includes` instead.

* **Documentation location:** `README`, `CHANGELOG`, `HIGHLIGHTS`, `UPDATENOTES` and the new `RUNBOOKS` guide, each as `.md` and `.pdf`, are now at the top of the release archive and beside the programs in the release directory, and are no longer in `docs/`. Update any scripts or links that read them from `docs/`.

### Email, webhooks and exported reports

* **SMTP authentication and ports:** SMTP selects the strongest offered authentication mechanism unless `_smtp_auth` selects one. Unencrypted authentication with `_smtp_tls=none` requires an explicit `plain-noenc` or `login-noenc`. Port 465 selects implicit TLS unless TLS is disabled. A failed custom-port connection no longer falls back to port 25 without TLS, and an explicit port 25 is no longer changed to 587. Invalid sender addresses fail.

* **Teams webhooks:** `libalert` and `libemail` require HTTPS URLs whose entire host is a supported Microsoft host; previously accepted lookalike or non-HTTPS URLs are rejected. `libalert` uses milliseconds for `_TIMEOUT`, matching `libemail`, and alert values are no longer expanded as configuration. No accepted webhook now means failure rather than success.

* **Webhook redirects:** `libalert` and `libemail` no longer count a message as sent when the webhook answers with a 301, 302 or 303 redirect. The standard library turns the POST into a GET for those statuses, so the message was not delivered, but a `200` from the redirect target was reported as success. Now the redirect is logged, for example `ERR: MsTeams (target https://…) redirected the message to "https://…" (status 302), which would not deliver it, so it was not sent`, and the webhook does not count towards the number sent, so the alert fails if no webhook accepts it. A 307 or 308 redirect, which repeats the POST, is still followed.

* **`dv2email`:** Filter lists keep items matching any pattern rather than requiring every pattern. Explicit output filenames no longer gain timestamps; only `auto` names do. The unused `--inline-css` option is hidden and ignored, serial numbering starts at 1, and entity-split output is ordered by entity name. Review consumers relying on the previous output.

* **Report formatting:** Formatted reporters sort by the first column only, keeping input order for ties. Previously ineffective scrambling, headlines and writer options now apply. XLSX updates replace the table rather than append, and duplicate first-column values no longer discard rows.

### Configuration, remote execution and Go libraries

* **Configuration expansion:** Values from lookups, environment, files, URLs, expressions and decoded secrets are inserted literally, without a second expansion pass. Configuration references and `Prefix` results still expand recursively, up to `Loop` (default 10); use `PrefixVerbatim` for untrusted prefix results. `$${` now escapes a literal `${`, lookup tables take precedence for all names, and self-references remain unexpanded instead of looping. Rewrite configurations that depended on the old expansion order or re-expanding external values.

* **Defaults and key/value parsing:** `UseDefaults(false)` disables all defaults, including `WithDefaults` and `DefaultsFrom`. Precedence is explicit settings and environment, main file, defaults files, embedded defaults, then `DefaultsFrom`. `SetKeyValuePairs` now interprets `key==value` as the value `=value` instead of ignoring it. Review callers relying on the old behavior.

* **File permissions and saved settings:** Credentials files and their new directories use `0600`/`0700`, and keyfile directories use `0700`. Ordinary configuration writes still include defaults and environment-derived settings unless filtered; they retain `0644`/`0775` defaults, configurable with `FileMode`/`DirMode`. Unreadable or corrupt existing keyfiles now fail rather than appearing usable.

* **Remote commands:** SSH arguments, environment and working directories are now quoted literally, so shell expansion of `$`, backticks and backslashes no longer happens implicitly. Remote processes use the remote home rather than inheriting local `HOME`/`USERPROFILE`. Remote Windows `Start`, `Run` and `Uname` return unsupported errors rather than trying Unix commands. Review commands that relied on shell expansion or local environment values.

* **Certificate APIs:** The `ecdh` key-type name now generates an ECDSA P-256 signing key, parsed as `ecdsa`. Private-key readers and writers normalize PKCS#1 and SEC1 keys to PKCS#8; malformed and encrypted PEM keys are rejected or skipped by `DecodePEM`. Invalid root CAs are rejected, unreadable nonempty stores are never replaced, and `ChangePassword` fails if a key cannot be decrypted. `Template` returns `nil` for invalid options instead of dropping them; use `NewTemplate` for an error.

* **Gateway Hub API:** `gwhub.EntitiesMetricsRows` now takes `EntitiesMetricsRowsRequest` and returns `EntitiesMetricsRowsResponse`; use the deprecated `EntitiesMetricsRowsLegacy` temporarily if needed. `FormatDuration(0)` returns `PT0S`, and `ParseDuration` rejects years, months and empty durations such as `P`.

* **Geneos XML model:** `fkm.File.Alias` is now `*SingleLineStringVar`, `sqltoolkit.DBConnection.Password` is `*Value`, and the processes plugin's `Parameter` uses `Name` for element text and no longer has `Value`. `StringList.UnmarshalText` and `NameValueList.UnmarshalText` reject nonempty text; `common.NewValue` joins slice elements with commas and returns `nil` for `nil`. Update Go callers constructing these types.

* **Network APIs:** `streams.RESTStream` now verifies HTTPS certificates; self-signed endpoints require a trusted certificate or explicit `streams.SkipVerify(true)`. Requests default to a 30-second timeout, and XML-RPC API responses to 60 seconds, configurable through their timeout options. REST non-2xx responses return typed `HTTPError`; redirected POST/PUT requests return `RedirectError`. Unimplemented Geneos REST methods return unsupported errors instead of success.

* **Streams API (`pkg/geneos/streams`):** `RESTStream` now sends through `pkg/rest`. A write trims leading and trailing whitespace, as the XML-RPC `Stream` does, and sends `Content-Type: text/plain`; before, `Write([]byte("hi\n"))` sent `hi\n` and now sends `hi`, and still returns 3. An HTTP error status wraps both `ErrServerError` and a `*rest.HTTPError` (use `errors.As` for the status code), and a redirect that would re-send the PUT as a GET is a `*rest.RedirectError` where before it was reported as success. New `BasicAuth` and `Header` options supply credentials, which `Close` clears, and `WriteContext` takes a context. `NewRESTStream` now returns an error for an empty name or one containing a slash. `Open` returns a nil `*Stream` with its error, `Stream` has a `Close`, and `Stream` no longer embeds `io.Writer` and `io.StringWriter`.

* **XML-RPC contexts (`pkg/geneos/xmlrpc`):** `Client`, `Sampler` and `Dataview` have a `WithContext(ctx)` method that returns a copy whose requests use `ctx`, so a deadline or cancellation ends a request in progress; before, only the client `Timeout` option could, e.g. `dv := sampler.WithContext(ctx).Dataview("g", "v")`. Existing calls are unchanged and use `context.Background()`. `Dataview` and `Sampler` methods that return an error now return the real error, such as the context error, if the check that the dataview or sampler exists fails, where before they reported it as not existing. `streams.Stream` has `WriteContext`. Requests to a Netprobe now have a default limit of 30 seconds (`xmlrpc.DefaultTimeout`), which applies to the `plugins`, `samplers` and `streams` packages as well as to the `xmlrpc` client; before, there was none, so a Netprobe that stopped answering held the caller indefinitely. Use `xmlrpc.Timeout(0)` for no limit or another value to change it. The API reporter (`pkg/reporter`) also limits each operation, such as publishing a whole table, to `reporter.DefaultAPITimeout` (30 seconds, plus any `DataviewCreateDelay`), changed with the new `reporter.APITimeout` option, and a failure reports the deadline error.

* **REST client (`pkg/rest`):** The default `http.Client` no longer has a 30-second timeout, so limit a request with a context deadline. Before, `c.Get(context.Background(), ...)` gave up after 30 seconds; now it waits as long as the server does, so use `ctx, cancel := context.WithTimeout(ctx, 30*time.Second)`. A client you supply with `rest.HTTPClient` keeps its own `Timeout`. `icp.Login` now takes a `context.Context` as its first argument. Requests that decode a response send an `Accept` header, a response larger than 256 MiB (change with `rest.MaxResponseSize`) returns `rest.ErrResponseTooLarge`, data after a JSON document is an error, and a response argument that is not a non-nil pointer is rejected before the request is sent, not after.

* **Redirects and credentials:** Package downloads (`geneos package install`, `--header NAME=VALUE`) and the `san-config` inventory fetch no longer send the headers you supply, such as a token, or an `Authorization` header to a different host, port or scheme than the one requested after a redirect; before, the Go standard library forwarded any header other than `Authorization` and cookies to wherever the server redirected. For example, `--header "X-Token=abc"` to a server that redirects to a storage host sent `X-Token` to the storage host, and now does not, so a storage host that needs the header will now return an error. A redirect from `https` to `http` is refused, and so is a redirect to another host that would resend a request body, such as the download login, which holds the username and password (a 301, 302 or 303 redirect, which the ITRS download service uses, becomes a `GET` without the body and is unaffected). `rest.SameOriginRedirects`, `rest.RefuseBodyRedirects` and `rest.SameOrigin` are new, and `ims.SameOriginRedirects` and `ims.ErrInsecureRedirect` now use them with the same behaviour.

* **Remote fetch limits:** Fetching a key file from a URL (`geneos aes set --keyfile URL`) now has a 30 second limit, rejects an HTTP error status with an error such as `cannot fetch key file from "https://…": 404 Not Found` and a key file over 1 MiB; before, it had no time limit, and an error page was passed to the key file parser. Values fetched from a URL by `config` expansion are limited to 16 MiB, gateway setup files read by `geneos.ReadGatewayContext` and `gateway-reporter` to 512 MiB, and a larger one is an error rather than being read into memory. `rest.LimitReader` is new.

* **URL sources:** A `${https://…}` expansion, or a certificate or key given to `geneos tls import` as an `https` URL, is no longer followed through a redirect to `http`, and fails with `refusing to follow a redirect from https to http`; the `http` content could have been altered or read on the way. Such a URL, and a PEM URL, are limited to 16 MiB. A gateway setup file given as a URL, read by commands such as `geneos include list` and `geneos san` profiles, now has a 60 second limit (`geneos.WithGatewayTimeout(0)` for none) where before there was no limit, and the check of each remote include in `geneos include list` waits at most 15 seconds, shown as an error for that include, instead of waiting for as long as the server did.

* **Process and logging APIs:** `process.PID` requires all specified arguments and returns the lowest matching PID. `SignalProcess` rejects nonpositive PIDs. Background `Start` returns the PID, foreground starts return zero, and `Batch` returns the channel used to stop child reaping. `logger.RedactSlice` no longer changes its input, and `Init` no longer sets global `color.NoColor`; use the handler's `Color` option. Rebuild downstream Go consumers and review these changed contracts.

## [v1.30.1](CHANGELOG.md#version-v1301)

> [!NOTE]
> Built with Go 1.27.3.

v1.30.1 replaces v1.30.0.

* **Configuration keys:** Change nested-key references from `::` to `.`, for example `tls::verify` to `tls.verify`, in configurations and scripts. From v1.31.0 the old form is accepted again by the `geneos` set, unset and config commands, with a warning, but this is temporary; see the v1.31.0 notes. Special cases include domain-name and IP keys in remote-host configuration.

* **SAN and Floating Netprobe gateways:** The `gateways` configuration changed from an object to an array. Review and manually update affected instance configurations; when adding or removing gateways with `geneos set` or `unset`, supply the complete gateway list because the original list is replaced entirely on change.

* **Templates:** Run `geneos init templates` after upgrading to use the new SAN and Gateway template features. Back up and compare any customised templates first.

* **Java truststores:** Special support for external command-line truststores was removed for `webserver` and `sso-agent`. Configure additional truststores through instance `options`; component-specific configuration is unaffected.

* **Automation and configuration:** `geneos list` separates the base symlink and package version in programmatic output. Configuration expansion can now repeat, which can affect configurations relying on single-pass expansion. `geneos ps --files` and `--network` are mutually exclusive.

## [v1.29.0](CHANGELOG.md#version-v1290)

> [!NOTE]
> Built with Go 1.27.1.

This release was withdrawn; use v1.29.1 or later instead. `gateway-reporter` was retired from builds in favour of the Gateway's built-in reporting features.

## [v1.27.0](CHANGELOG.md#version-v1270)

* Back up customised templates and compare them with the updated Gateway and Netprobe templates. For existing installations, run `geneos init template` after upgrading. The CHANGELOG also recommends `geneos backup --shared --aes --tls` for a rollback option.

* `geneos tls info` columns, names and ordering changed; update output consumers. Remote process checks now only see processes owned by the configured user, which can affect detection by `ps`, `start` and `stop`.

## [v1.26.1](CHANGELOG.md#version-v1261)

> [!NOTE]
> Built with Go 1.26.2.

v1.26.0 was withdrawn. The v1.26 series contains significant TLS changes:

* Existing TLS configurations continue to work, but using the new certificate and trust-chain features requires instance configuration changes. Read the [TLS changes](tools/geneos/TLS.md) and back up instance configurations before `geneos tls migrate`: migration is not reversible. TLS is enabled by default for new `init` and `deploy` installations unless disabled.

* Most `geneos` commands refuse to run as root without `--allow-root`; the global `allow-root=true` override is available but not recommended.

* To apply the corrected `listenip=none` default to existing SAN and Floating Netprobes, use `geneos set san listenip=none` and `geneos set floating listenip=none` for the affected instances.

* The `pkg/config` API has been refactored; external Go consumers must review removed and changed methods before updating their dependencies.

## [v1.24.1](CHANGELOG.md#version-v1241)

CSV reports no longer include the report title as their first line. Check consumers that depend on the previous output layout.

## [v1.24.0](CHANGELOG.md#version-v1240)

GDNA's `csv` format is now standard CSV, separate from `toolkit` output. Plugin lists in reports changed from `name(N)` to `name:N`, with spaces between plugins. Update report consumers as needed.

## [v1.22.0](CHANGELOG.md#version-v1220)

> [!NOTE]
> Built with Go 1.24.5.

The `cordial-geneos.xml` include was renamed to `itrs.level0.geneos-cordial.xml`; check references and diagnostics consumers. Previously deprecated command flags were removed. The reported local hostname changed from `localhost` to the real hostname, although both remain aliases.

## [v1.21.0](CHANGELOG.md#version-v1210)

> [!NOTE]
> Built with Go 1.24.3.

* `geneos ps` no longer has `--nolookup`/`-n`; `-n` now means `--network`. Port-list separators and table formatting also changed.

* Probe instances have a new `listenip` parameter. Remove any custom `-listenip` from an instance's `options` for the parameter to take effect.

## [v1.20.0](CHANGELOG.md#version-v1200---codename-leo)

Upgrade the GDNA binary before using the new Monitoring Coverage and Version dashboards. The old dashboard works with the new binary.

## [v1.18.0](CHANGELOG.md#version-v1180)

> [!NOTE]
> Built with Go 1.23.2.

* GDNA deprecated the original external filtering files; import their data using the new filter commands. Some YAML report options moved, including `enable-for-dataview` and `enable-for-xlsx`; update affected configurations. `gdna list` now uses subcommands such as `gdna list reports`.

* `geneos package install` defaults to component types already present; specify a type or `--all` to install others.

## [v1.17.1](CHANGELOG.md#version-v1171)

The Gateway `insecureport` parameter requires an updated `gateway-instance.setup.xml.gotmpl`; update it manually or use `geneos init templates`, taking care with customised templates.

## [v1.17.0](CHANGELOG.md#version-v1170)

`geneos package uninstall` uses `-F`, not `-f`, for `--force`, and `geneos package update` no longer supports `--install`. Local archive file paths now ignore `--version`; review installation scripts.

## [v1.15.1](CHANGELOG.md#v1151-changes)

Saved global configuration defaults may need to be removed manually to pick up new defaults. `geneos set x+="y"` now inserts a space only when the appended value begins with `-`. `geneos init san` and `init floating` were deprecated in favour of `geneos deploy san` and `deploy floating`.

## [v1.14.0](CHANGELOG.md#v1140-changes)

> [!NOTE]
> Built with Go 1.22.4.

The `geneos deploy` shorthand `-n` was repurposed for `--nosave`; review scripts using it for `--name`.

## [v1.13.2](CHANGELOG.md#version-v1132)

> [!NOTE]
> Built with Go 1.22.3.

v1.13.2 replaces v1.13.0 and v1.13.1. Review the [full breaking changes](CHANGELOG.md#v1132-breaking-changes):

* TLS flags in `init` and `deploy` changed: `--tls`/`-T` enables TLS, `--signing-bundle`/`-C` supplies signing material, and `--instance-bundle`/`-c` supplies instance material. The old long forms `--secure` and `--makecerts` remain aliases; `--importkey` was deprecated. Check existing scripts, especially their `-C` and `-c` usage.

* The shorthand for `--override` changed to `-O` in commands supporting it. The behaviour and flags of `aes new`, `aes import` and `aes set` changed; review their help before reuse.

* `package uninstall` requires `--update`/`-U` to update instances using older releases; without it, referenced releases are protected.

## [v1.12.0](CHANGELOG.md#version-v1120)

Go consumers of `pkg/config` should review the changed `LookupTable()` options; `LookupTables()` was deprecated.

## [v1.10.4](CHANGELOG.md#version-v1104)

`geneos aes import` no longer automatically updates instance key files; pass `--update` when that behaviour is intended.

## [v1.10.0](CHANGELOG.md#version-v1100)

`pkg/config` no longer embeds Viper; it is now named `Viper`, and not all previously promoted Viper methods are available. Review dependent Go code and use the package's mutex-protected wrappers where available. `Sub()` now returns an empty Config rather than `nil` for a missing key.

## [v1.8.0](CHANGELOG.md#version-v180)

* `geneos tls import` syntax and functionality changed; review existing scripts.

* External key files are enabled by default for new Gateways on GA5.14 and later. Existing Gateways are unaffected by the new default. Before changing key-file use for a Gateway that has already started and created a cache, follow the [Gateway key-file instructions](https://docs.itrsgroup.com/docs/geneos/current/Gateway_Reference_Guide/gateway_secure_passwords.htm#How_to_change_the_key_file_of_your_Gateway).

## [v1.7.0](CHANGELOG.md#version-v170)

`help` now shows the long description and usage; `--help`/`-h` shows the short description and usage. `pkg/config` also had API changes; Go consumers should review the CHANGELOG.

## [v1.6.4](CHANGELOG.md#version-v164)

Go code using `config.Plaintext` should review the change to `*config.Plaintext`.

## [v1.6.1](CHANGELOG.md#version-v161)

Gateway configuration output structures in `pkg/geneos` were renamed with an `Out` suffix down to `SamplerOut`; update dependent Go code.

## [v1.6.0](CHANGELOG.md#version-v160)

* Netprobe types moved under `netprobe/`. Existing installations should continue to work; `geneos migrate` can merge their directories and update configurations. Check customised SAN and Floating Netprobe templates for name clashes in the shared template directory.

* Some `pkg/config` `Load()` and `Save()` options were renamed without backwards compatibility; update dependent Go code.

## [v1.5.2](CHANGELOG.md#version-v152)

TLS root and signing certificate/key directories changed, and functionality previously in `tls new` moved to `tls create`. Review scripts and paths.

## [v1.5.0](CHANGELOG.md#version-v150)

* Check SAN gateway configurations if connections fail; the gateway configuration format changed. Re-setting the gateways may help, but manual cleanup of `san.json` may still be necessary.

* SAN and Gateway variable storage changed. Old values are converted when the configuration is updated, but previously incorrect variable-name casing is not corrected automatically; review it.

* Running instances as other users or under `sudo` was deprecated. Do not rely on the old privilege-handling behaviour.

* `pkg/logger` was removed, and `pkg/config` and other public APIs changed. Update dependent Go code before upgrading.

## [v1.4.2](CHANGELOG.md#version-v142---20221221)

Remote hosts named by IP addresses are renamed to `A-B-C-D`; check scripts that refer to those names.

## [v1.4.1](CHANGELOG.md#version-v141---20221219)

The `pkg/config` expansion functions gained options, changing their API. Go consumers should update calls as necessary.

## [v1.2.1 release candidates](CHANGELOG.md#version-v121-rc3---20221007)

The release-candidate changes leading to v1.2.1 included removal of built-in credential opaquing in output in favour of `${enc:...}`. Existing instance configuration files are not automatically updated to use configuration expansion; see the [rc1 notes](CHANGELOG.md#version-v121-rc1---20220928). Support for `$var` expansion was removed in favour of `${var}` in [v1.2.0-rc2](CHANGELOG.md#version-v120-rc2---20220926).

## [v1.2.0-rc1](CHANGELOG.md#version-v120-rc1---20220921)

The Geneos `api` and `api-streams` XML-RPC package APIs were substantially changed. Other public package APIs also changed since v1.0.0; review dependent Go code.
