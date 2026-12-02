# `streams` Package

The `streams` package writes messages to the streams of a Geneos API sampler, using either the Gateway XML-RPC API or the REST API.

## XML-RPC

```go
s, err := streams.Open(u, "entity", "sampler", "stream")
if err != nil {
    return err
}
defer s.Close()
fmt.Fprintln(s, "a message")
```

`Open` uses the sampler name as the stream name if none is given. Each `Write` or `WriteString` sends one message with leading and trailing whitespace removed, and `Write` returns the length of the data given. `WriteContext` takes a context that ends the request if it is cancelled. The embedded `xmlrpc.Sampler` has the methods to sign on and off a stream and to send heartbeats.

## REST

```go
s, err := streams.NewRESTStream(u, "entity", "sampler", "stream",
    streams.BasicAuth("user", password),
    streams.RESTTimeout(10*time.Second),
)
if err != nil {
    return err
}
defer s.Close()

ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()
_, err = s.WriteContext(ctx, []byte("a message"))
```

Messages are sent as text with the same whitespace trimming as the XML-RPC stream. HTTPS certificates are verified unless `SkipVerify(true)` is given. `BasicAuth` and `Header` send credentials with every request, and `Close` releases idle connections and clears them.

Entity, sampler and stream names must not be empty or contain a slash.

## Errors

If the server responds with an HTTP error status then the error wraps both `ErrServerError` and a `*rest.HTTPError`, which has the status code and the response body. A redirect that stops the message being delivered, such as a PUT that is re-sent as a GET, is a `*rest.RedirectError`.
