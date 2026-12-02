package xmlrpc

import "time"

type xmlrpcOptions struct {
	insecureSkipVerify bool
	timeout            time.Duration
}

// Option TODO: Describe its purpose and intended use.
type Option func(*xmlrpcOptions)

func evalOptions(c *xmlrpcOptions, options ...Option) {
	for _, opt := range options {
		opt(c)
	}
}

// InsecureSkipVerify
func InsecureSkipVerify() Option {
	return func(xo *xmlrpcOptions) {
		xo.insecureSkipVerify = true
	}
}

// Secure takes an argument to force checking of the Netprobe
// certificate if the connection is HTTPS. Unlike InsecureSkipVerify,
// this can be used with a boolean variable passed in from the command
// line or in a config file without further tests.
func Secure(secure bool) Option {
	return func(xo *xmlrpcOptions) {
		xo.insecureSkipVerify = !secure
	}
}

// DefaultTimeout is the limit on each request made by a Client unless
// changed with [Timeout]
const DefaultTimeout = 30 * time.Second

// Timeout sets a limit on each request made by the Client, including
// reading the response, the default being [DefaultTimeout]. A zero
// value means no limit, other than any context set with
// [Client.WithContext].
func Timeout(timeout time.Duration) Option {
	return func(xo *xmlrpcOptions) {
		xo.timeout = timeout
	}
}
