The `download` command fetches Geneos release packages from the ITRS download site, or from Nexus with `--nexus`/`-N`, and saves them without installing them. Use it to fill a local software archive or a shared drive, or to fetch packages for other servers.

Give a component `TYPE` to download, or `--all` for all types. With `--all` a type that is not available from the selected site is skipped and listed at the end. The packages are saved to the current directory, or to the `DIRECTORY` given, which is created if it does not exist. A file that is already in the directory with the same size is not downloaded again, and one that is in the download cache, `packages/downloads` in the Geneos installation directory, is copied from there. The command does not need a Geneos installation directory and never changes one.

Downloads require an ITRS client login. Credentials come from those saved by `geneos login`, or the `--username`/`-u` option, which prompts for a password.

By default the latest release is downloaded. Use `--version`/`-V` to select a release, either in full, `MAJOR.MINOR.PATCH`, or in part, such as `7.12` for the latest patch release of 7.12.

The packages are for the local host unless you choose otherwise:

* `--platform`/`-P` takes a Linux platform ID such as `el8`, `el9` or `el10`, or `none` for the generic release.

* `--os`/`-o` is `linux` or `windows`.

* `--arch`/`-a` is `amd64` or `arm64`.

Except for RPM packages, below, a release version cannot be combined with a platform other than `el8`, because of a restriction in how the download site indexes releases.

From release 7.13.0 the Netprobe packages come with and without a bundled Java runtime. Use `--jre` to choose, as for `geneos package install`. The default, `auto`, is the package with a JRE for `netprobe` and the package without one for `minimal`.

## RPM packages

With `--format rpm` the command downloads the RPM package instead of the `tar.gz` archive. ITRS publishes RPM packages only for the `netprobe` and `minimal` types, for Linux on `amd64`. The RPM is only downloaded: `geneos` never installs an RPM. Use `rpm` or `dnf`, or your own software distribution, to install it.

The RPM is chosen with the same options as an archive:

* `--version`/`-V` selects the release. A full version, such as `7.13.0`, can be combined with `--platform`/`-P`.

* `--platform`/`-P` selects the platform specific RPM, such as `el9` or `el10`, or `none` for the generic RPM. There is no `el8` RPM after release 7.11.1; from 7.11.2 the generic RPM also supports RHEL 8.

* `--jre` selects the RPM with a bundled JRE, from 7.13.0. Note that the RPM with a JRE is a different RPM package, `geneos-netprobe-standard-jre`, from the one without, `geneos-netprobe`, and the two conflict.

If there is no RPM for the options, for example for `--arch arm64`, the command fails with a message that says so. The RPM packages are not signed, so check them with a checksum where you can.

## Examples

```bash
# the latest Gateway for this host, to the current directory
geneos package download gateway

# the RHEL 9 RPM of Netprobe 7.13.0, with and without a JRE
geneos package download netprobe -V 7.13.0 -P el9 --format rpm /srv/archive
geneos package download netprobe -V 7.13.0 -P el9 --jre=no --format rpm /srv/archive

# all types for RHEL 9 servers
geneos package download --all -P el9 /srv/archive
```

`geneos package install --download`/`-D` also downloads archives without installing them, and is unchanged.
