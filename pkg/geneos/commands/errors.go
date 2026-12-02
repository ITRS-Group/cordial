/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package commands

import (
	"errors"
	"strconv"
	"strings"

	"github.com/itrs-group/cordial/pkg/rest"
)

// Sentinel errors returned (possibly wrapped) by the package. Use
// [errors.Is] to test for them.
var (
	// ErrNoMatch is returned when a target XPath matches no data items
	ErrNoMatch = errors.New("no matches")

	// ErrNotUnique is returned when a command that requires a single
	// target is given an XPath that does not match exactly one data
	// item
	ErrNotUnique = errors.New("target does not match exactly one data item")

	// ErrUnsupportedTarget is returned when a command cannot be used with
	// the type of data item given as the target
	ErrUnsupportedTarget = errors.New("unsupported target type")

	// ErrTokenExpired is returned, without contacting the Gateway, when
	// the connection's SSO bearer token has expired
	ErrTokenExpired = errors.New("SSO token expired")
)

// Error is the error type returned when the Gateway reports an error,
// either as an HTTP error status or as an error status in the command
// response. Use [errors.As] to extract it and test StatusCode, e.g.
// http.StatusForbidden for invalid credentials or insufficient
// permissions.
type Error struct {
	// StatusCode is the HTTP status code of the response
	StatusCode int

	// Status is the HTTP status line (e.g. "403 Forbidden") for HTTP
	// errors, or "error" if the command itself failed
	Status string

	// Message is the error text returned by the Gateway
	Message string
}

func (e *Error) Error() string {
	if e.Message == "" {
		return e.Status
	}
	return e.Status + ": " + e.Message
}

// Unwrap returns the equivalent [*rest.HTTPError] for an error with an
// HTTP error status, without the response body, so that code that
// handles errors from the [rest] package also works with this one.
// There is none for a command error reported in a successful response.
func (e *Error) Unwrap() error {
	if e.StatusCode >= 200 && e.StatusCode <= 299 {
		return nil
	}
	he := &rest.HTTPError{StatusCode: e.StatusCode}
	if strings.HasPrefix(e.Status, strconv.Itoa(e.StatusCode)) {
		he.Status = e.Status
	}
	return he
}
