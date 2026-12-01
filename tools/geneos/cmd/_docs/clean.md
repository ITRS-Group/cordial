Clean the working directory for matching instances.

The default behaviour is to leave the instance running and only remove files known to be old or inactive.

The `--full`/`-F` option has been replaced by the `reset` command and now fails with a message saying so. Use `geneos reset`, with `--restart` to start the instances again afterwards.

**Note**: Files removed by `geneos clean` are defined in the geneos main configuration file `geneos.json` as `[TYPE].clean`. Files also removed by `geneos reset` are defined in the geneos main configuration file `geneos.json` as `[TYPE].purge`. Both these lists are formatted as a PathListSeparator (typically a colon) separated list of file pattern globs (not regular expressions).
