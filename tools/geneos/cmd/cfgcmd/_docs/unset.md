Unset removes the program configuration value for any arguments given on the command line.

No validation is done and there if you mistype a key name it is still considered valid to remove an non-existing key.

> [!WARNING]
> **Deprecated: the `::` key delimiter.** Releases before v1.30.1 used `::` as the delimiter for keys in a hierarchy, for example `config::rebuild`. Keys written this way are still accepted, as a temporary aid to moving scripts, and are treated as `config.rebuild`, but a warning is shown and support will be removed in a future release. Change them to use a dot (`.`).
