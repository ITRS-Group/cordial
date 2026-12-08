# `gdna pubkey`

Output the public key corresponding to a licd private key, if set in `gdna.licd-private-key` (a path can start with `~/` for your home directory) or, if that is empty, in the default key file `gdna-private-key.pem` in the `geneos` directory in your user configuration directory. This is for use with the licd from version 7.8.0 and later, which supports JWT authentication using public/private key pairs.
