# `geneos host add`

Add a remote host `NAME` for seamless control of your Geneos estate.

One or both of `NAME` or `SSHURL` must be given. `NAME` is used as the default hostname if not `SSHURL` is given and, conversely, the hostname portion of the `SSHURL` is used if no NAME is supplied.

The `SSHURL` extends the standard format by allowing a path to the root directory for the remote Geneos installation in the format:

  ssh://[USER@]HOST[:PORT][/PATH]

Here:

`USER` is the username to be used to connect to the target host. If is not defined, it will default to the current username.

`PORT` is the ssh port used to connect to the target host. If not defined the default is 22.

`HOST` the hostname or IP address of the target host. Required.
  
`PATH` is the root Geneos directory used on the target host. If not defined, it is set to the same as the local Geneos root directory.

## Usage

```text
geneos host add [flags] [NAME] [SSHURL]
```

### Options

```text
  -I, --init[=true|false]         Initialise the remote host directories and component files
  -p, --prompt[=true|false]       Prompt for password
  -P, --password SECRET           Password
  -k, --keyfile KEYFILE           Keyfile for encryption of stored password (default /home/peter/.config/geneos/keyfile.aes)
  -i, --privatekey PATH           Private key file
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## Examples

```bash
geneos host add server1
geneos host add ssh://server2:50122
geneos host add remote1 ssh://server.example.com/opt/geneos

```

## SEE ALSO

* [geneos host](geneos_host.md)	 - Remote Host Operations
