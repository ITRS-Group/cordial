# `geneos aes`

The `aes` sub-system allows you to manage AES256 keyfiles and perform encryption and decryption.

The `aes` commands provide tools to manage Geneos AES256 key files as documented in the [Secure Passwords](https://docs.itrsgroup.com/docs/geneos/current/Gateway_Reference_Guide/gateway_secure_passwords.htm) section of the manuals.

In addition to the functionality built-in to Geneos as described in the Gateway documentation these encoded password can also be included in configuration files so that plain text passwords and other credentials are not visible to users.


## Commands

| Command / Aliases | Description |
|-------|-------|
| [`geneos aes decode`](geneos_aes_decode.md)	 | Decode a Geneos AES256 format password using a key file |
| [`geneos aes encode`](geneos_aes_encode.md)	 | Encode password to a Geneos AES256 secret using a key file |
| [`geneos aes list / ls`](geneos_aes_list.md)	 | List key files |
| [`geneos aes new`](geneos_aes_new.md)	 | Create a new key file |
| [`geneos aes password / passwd`](geneos_aes_password.md)	 | Encode a password with an AES256 key file |
| [`geneos aes set`](geneos_aes_set.md)	 | Set keyfile for instances |

### Options

```text
      --allow-root[=true|false]   allow running as root (not recommended)
                                  Can also be set with geneos config set allow-root=true
  -G, --config string             config file (defaults are ~/.config/geneos/geneos.json, /etc/geneos/geneos.json)
  -H, --host HOSTNAME             Limit actions to HOSTNAME (not for commands given instance@host parameters) (default "all")
      --profiles string           profiles configuration (defaults are ~/.config/geneos/profiles.yaml, /etc/geneos/profiles.yaml)
```

## SEE ALSO

* [geneos](geneos.md)	 - Take control of your Geneos environments
