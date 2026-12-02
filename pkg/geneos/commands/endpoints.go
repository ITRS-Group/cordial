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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// GatewayInfo is the Gateway time zone information
type GatewayInfo struct {
	// Timezone is the configured time zone name, which is empty if the
	// Gateway has none configured
	Timezone string `json:"timezone,omitempty"`

	// LocalTime is the Gateway's local time, without a zone, e.g.
	// "2026-12-02T11:12:46"
	LocalTime string `json:"localTime"`

	// OffsetFromUTC is the Gateway's current offset from UTC, e.g.
	// "+11:00"
	OffsetFromUTC string `json:"offsetFromUtc"`
}

// Time returns the Gateway's local time as a time.Time with the
// Gateway's offset from UTC.
func (g GatewayInfo) Time() (t time.Time, err error) {
	t, err = time.Parse("2006-01-02T15:04:05-07:00", g.LocalTime+g.OffsetFromUTC)
	if err != nil {
		return t, fmt.Errorf("invalid gateway time %q offset %q: %w", g.LocalTime, g.OffsetFromUTC, err)
	}
	return
}

// GatewayInfo returns the Gateway time zone, local time and offset from
// UTC.
func (c *Connection) GatewayInfo(ctx context.Context) (info *GatewayInfo, err error) {
	var resp struct {
		GatewayInfo GatewayInfo `json:"gatewayinfo"`
	}
	if err = c.call(ctx, http.MethodPost, "/rest/gatewayinfo/timezone", &Command{}, &resp); err != nil {
		return nil, err
	}
	return &resp.GatewayInfo, nil
}

// Alive checks the Gateway's liveness endpoint. It returns true if the
// Gateway reports that it is alive, and false with no error if it
// reports that it is not, which is the HTTP 503 status.
func (c *Connection) Alive(ctx context.Context) (alive bool, err error) {
	err = c.call(ctx, http.MethodGet, "/liveness", nil, nil)
	if err == nil {
		return true, nil
	}
	var restErr *Error
	if errors.As(err, &restErr) && restErr.StatusCode == http.StatusServiceUnavailable {
		return false, nil
	}
	return false, err
}

// MimeTypes maps each output stream of a command, "stdout", "stderr"
// and "execLog", to its MIME type
type MimeTypes map[string]string

// UnmarshalJSON decodes the array of single entry objects used by the
// Gateway, e.g. [{"stdout":"text/plain"},{"stderr":"text/plain"}].
func (m *MimeTypes) UnmarshalJSON(b []byte) error {
	var entries []map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		return err
	}
	*m = MimeTypes{}
	for _, e := range entries {
		maps.Copy(*m, e)
	}
	return nil
}

// CommandInfo describes a Gateway command
type CommandInfo struct {
	// Name is the command name, which is used to run it
	Name string `json:"name"`

	// MenuPath is the command's position in the Active Console menu
	MenuPath []string `json:"menuPath"`

	// Groups are the command groups the command belongs to
	Groups []string `json:"groups"`

	Description string `json:"description"`

	// Type is "Internal" for built-in commands and "User" for commands
	// defined in the Gateway setup
	Type string `json:"type"`

	// Targets are the (generic) XPaths the command can be run on
	Targets []string `json:"targets"`

	// Arguments are the arguments the command accepts
	Arguments []CommandArgument `json:"arguments"`

	MimeTypes MimeTypes `json:"mimeTypes"`
}

// CommandArgument describes an argument to a Gateway command
type CommandArgument struct {
	// Index is the argument position, as used with [Arg]
	Index int `json:"index"`

	// Type is the argument type, e.g. "multi-line string", "xpath" or
	// "options"
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`

	// Default is the default value, if any. Its type depends on Type.
	Default any `json:"default,omitempty"`

	// Options are the permitted values if Type is "options"
	Options []ArgumentOption `json:"options,omitempty"`
}

// ArgumentOption is one of the permitted values of an "options" type
// argument
type ArgumentOption struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// Commands returns all of the commands defined on the Gateway,
// regardless of the user's permissions to run them or the targets they
// apply to, excluding commands that run on the Active Console client.
func (c *Connection) Commands(ctx context.Context) (commands []CommandInfo, err error) {
	var resp struct {
		Commands []CommandInfo `json:"commands"`
	}
	if err = c.call(ctx, http.MethodGet, "/rest/commands/all", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Commands, nil
}

// AvailableCommands returns the commands that can be run on target,
// which must match a single data item. If namePattern is not empty then
// only commands with names matching it, as a PCRE2 regular expression,
// are returned. If the Gateway has authentication enabled then only
// commands the user may run are returned.
func (c *Connection) AvailableCommands(ctx context.Context, target *xpath.XPath, namePattern string) (commands []CommandInfo, err error) {
	req := struct {
		Target      *xpath.XPath `json:"target"`
		NamePattern string       `json:"namePattern,omitempty"`
	}{target, namePattern}
	var resp struct {
		Commands []CommandInfo `json:"commands"`
	}
	if err = c.call(ctx, http.MethodPost, "/rest/commands/available", req, &resp); err != nil {
		return nil, err
	}
	return resp.Commands, nil
}

// ValidationResult is the result of validating the Gateway setup
type ValidationResult struct {
	// MaxSeverity is the highest severity of the issues, "None" if there
	// are none
	MaxSeverity string `json:"maxSeverity"`

	Issues []ValidationIssue `json:"issues"`
}

// ValidationIssue is a single problem found in the Gateway setup
type ValidationIssue struct {
	// Severity is "Error" or "Warn"
	Severity    string `json:"severity"`
	Module      string `json:"module"`
	Description string `json:"description"`

	// XPathLocation is the location in the setup of the problem
	XPathLocation string `json:"xpathLocation"`

	// IncludeFile is the include file containing the problem, if any
	IncludeFile string `json:"includeFile,omitempty"`
}

// Validate returns the validation report for the Gateway setup. If the
// Gateway has authentication enabled then the user must have permission
// to view or apply the main Gateway setup file.
func (c *Connection) Validate(ctx context.Context) (result *ValidationResult, err error) {
	var resp struct {
		ValidationResult ValidationResult `json:"validationResult"`
	}
	if err = c.call(ctx, http.MethodGet, "/rest/setup/validate", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.ValidationResult, nil
}

// RunCommandMulti runs a command against all of the targets in a single
// request, using the Gateway's runCommandOnMultipleTargets endpoint,
// which is only available for /SNOOZE commands. Up to limit targets are
// accepted, or the Gateway default of 100 if limit is 0.
//
// A response is returned for every target, including those that failed,
// and the errors for all the failed targets are returned joined
// together, each identifying its target. If the request as a whole is
// rejected, e.g. for an unknown command, then an [*Error] is returned
// and there are no responses.
func (c *Connection) RunCommandMulti(ctx context.Context, command string, targets []*xpath.XPath, limit int, args ...Args) (responses []CommandResponse, err error) {
	if len(targets) == 0 {
		return nil, ErrNoMatch
	}
	arguments := &CommandArgs{}
	evalArgOptions(arguments, args...)
	if _, ok := (*arguments)[netprobePasswordKey]; ok {
		return nil, errors.New("NetprobePassword is not supported for commands run on multiple targets")
	}

	req := struct {
		Command string         `json:"command"`
		Targets []*xpath.XPath `json:"targets"`
		Args    *CommandArgs   `json:"args,omitempty"`
		Limit   int            `json:"limit,omitempty"`
	}{command, targets, arguments, limit}
	var resp struct {
		Results []CommandResponseRaw `json:"results"`
		Status  string               `json:"status"`
	}
	if err = c.call(ctx, http.MethodPost, "/rest/runCommandOnMultipleTargets", req, &resp); err != nil {
		return nil, err
	}

	var errs []error
	for _, r := range resp.Results {
		cr := cookResponse(r)
		responses = append(responses, cr)
		if cr.Status == "error" {
			errs = append(errs, fmt.Errorf("%s: %w", cr.Target, &Error{StatusCode: http.StatusOK, Status: cr.Status, Message: cr.Stderr}))
		}
	}
	return responses, errors.Join(errs...)
}
