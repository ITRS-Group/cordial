# `commands` Package

The `commands` package provides a Go interface to the Geneos Gateway REST Command API.

Gateway documentation for the [REST Service](https://docs.itrsgroup.com/docs/geneos/7.12.0/processing/monitoring-and-alerts/geneos_commands_tr/index.html#rest-service)

The REST service must be enabled in the Gateway configuration, under the top level Commands section Advanced tab. All endpoints, including the time zone one, require an authenticated user if the Gateway has authentication enabled.

## Connecting

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

u, _ := url.Parse("https://gateway.example:7039")
c, err := commands.DialGateway(ctx, u,
    commands.SetBasicAuth("user", password),
)
if err != nil {
    return err
}
defer c.Close()
```

`DialGateways` takes a list of URLs, e.g. for a standby pair, and uses the first that responds. Dialling checks the connection and the credentials. Call `Close` when finished, which also clears the password or token the connection holds. Every call takes a `context.Context`, which is the way to limit the time taken: there are no timeouts, so a call without a deadline waits as long as the Gateway does. A `Connection` can be used by many goroutines.

Options:

* `SetBasicAuth` and `SetBearerToken` set the credentials. `Authorize` requests an SSO token, which needs an SSO agent configured on the Gateway and an HTTP client that does Kerberos, supplied with `HTTPClient`, as this package does not.

* `TLSConfig`, e.g. to trust the Geneos CA, and `AllowInsecureCertificates` configure TLS for the HTTP client the package creates, while `HTTPClient` replaces that client.

* `Ping` replaces the connection check.

## Running commands

* `RunCommand` runs a command against exactly one data item, and `RunCommandAll` against every item matching a target that supports the command.

* `RunCommandMulti` runs a `/SNOOZE` command against many items in one request.

* `Stream` returns the output of a command as it is produced, for long running commands.

* `Match` and `CommandTargets` return the XPaths that match a target, and that a command can be run on.

* `Snapshot` returns the contents of a dataview.

* `SnoozeManual`, `Unsnooze`, `SnoozeInfo`, `SampleNow` and `LastSampleInfo` wrap specific commands.

Arguments are passed with `Arg`, using the argument positions in the command definitions returned by `Commands` and `AvailableCommands`:

```go
responses, err := c.RunCommandAll(ctx, "/SNOOZE:manualAllMe", target,
    commands.Arg(1, "planned maintenance"), commands.Arg(5, "this"))
```

```go
for ev, err := range c.Stream(ctx, "/PLUGIN:lastSampleInfo", dataview) {
    if err != nil {
        return err
    }
    fmt.Print(ev.Text)
}
```

Some commands need a password: a user command with its password option enabled asks for the Gateway command password if it runs on the Gateway, or the Netprobe password if it runs on a Netprobe, and a Netprobe that is password protected needs it for the system commands run on it. Use `CommandPassword` to supply it without needing to know which. The Gateway takes it as an extra argument after the ones the command defines, which is not documented, and the package finds the position from the command definition, moving past any static arguments, which the definition does not list. The password can be given for any command, as one that does not use it ignores it. System commands that have a `WithPassword` version, e.g. `/PLUGIN:PROCESSES:startWithPassword`, list the password as one of their own arguments, and it is used in that position.

```go
cr, err := c.RunCommand(ctx, "ls", target, commands.CommandPassword(password))
```

`GatewayInfo`, `Alive` and `Validate` return the time zone, liveness and setup validation report.

## Errors

If the Gateway reports an error, whether as an HTTP error status or in the command response, the error is an `*Error`, which has the HTTP `StatusCode` and the `Message` from the Gateway. Use `errors.As` to examine it. `ErrNoMatch`, `ErrNotUnique`, `ErrUnsupportedTarget` and `ErrTokenExpired` can be tested with `errors.Is`.

## Output

The text of each message in the output of a command is kept exactly as the Gateway sent it. A message is a complete piece of output, which can span many lines and need not end with a newline. If a stream has more than one message then they are joined with a newline between any that do not already end with one.
