Delete the local configuration referring to a remote host. By default only the details used to connect to the host are removed and the instances on the host are not changed.

Use `--stop`/`-S` to stop all the instances on the host first, and `--instances`/`-R` to also delete them, which implies `--stop`. Instances are only deleted if they are disabled, unless you also use `--force`/`-F`. The `--instances` option was previously called `--all`, which is still accepted.
