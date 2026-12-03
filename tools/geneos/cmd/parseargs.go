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

package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/logger"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

// Command annotation types for command behaviour
//
// Annotations must be read-only.
const (
	// CmdWildcardNames should be "true" or "false". True will pass all
	// names through a path.Match style lookup
	CmdWildcardNames = geneos.CmdWildcardNames

	// CmdNonInstanceArgsError should be "true" to cause a failure if
	// any args do not match any instances. This should prevent
	// misspelled instance names from dropping through as parameters.
	CmdNonInstanceArgsError = geneos.CmdNonInstanceArgsError

	// CmdAllInstancesMustMatch should be "true" to cause a failure if
	// any instance name patterns do not match any instances. This
	// should prevent misspelled instance names from being ignored.
	CmdAllInstancesMustMatch = geneos.CmdAllInstancesMustMatch

	// CmdKeepHosts should be "true" to not expand "@host", for command
	// like copy/move
	CmdKeepHosts = geneos.CmdKeepHosts

	// CmdReplacedBy should be set to the new command that replaces
	// this one. It should be a full path without the executable, e.g.
	// "package install"
	CmdReplacedBy = geneos.CmdReplacedBy

	// CmdRequireHome shouw be "true" if the command requires the Geneos
	// home directory to be set, initialised or not
	CmdRequireHome = geneos.CmdRequireHome

	// CmdGlobal should be "true" if an empty list of instances should
	// mean all instances.
	CmdGlobal = geneos.CmdGlobal

	// CmdAllowRoot should be "true" to allow running as root, otherwise
	// the command will fail if the effective user ID is 0. This can be
	// overridden by the `--allow-root` flag, which will set this
	// annotation to "true" for the duration of the command, or the
	// global configuration option `allow-root` which will set this
	// annotation to "true" for all commands.
	CmdAllowRoot = geneos.CmdAllowRoot

	// CmdAuditCommand is used to enable auditing of the primary
	// command. To audit the resulting actions use CmdAuditActions. The
	// default value comes from the global configuration. Valid values
	// are "always" or "never", to override the global configuration, or
	// "true" or "false" to set a default if there is no global
	// configuration.
	//
	// [geneos.SetAuditCommands] and [geneos.AuditCommands] should be
	// used to set and test the desired auditing behavior.
	CmdAuditCommand = geneos.CmdAuditCommand

	// CmdAuditActions is used to enable auditing of the resulting
	// actions. To audit the primary command triggering the actions use
	// CmdAuditCommand. The default value comes from the global
	// configuration. Valid values are "always" or "never", to override
	// the global configuration, or "true" or "false" to set a default
	// if there is no global configuration.
	//
	// [geneos.SetAuditActions] and [geneos.AuditActions] should be used
	// to set and test the desired auditing behavior.
	CmdAuditActions = geneos.CmdAuditActions

	// CmdProfileTrigger is a booleanused to specify if the command
	// should trigger the application of profiles. This can be used to
	// automatically apply profiles when specific conditions are met.
	CmdProfileTrigger = geneos.CmdProfileTrigger

	// CmdPackageVariants should be "true" to accept a component type
	// with a package variant suffix, e.g. `md-gateway-EXCH`, as the
	// first argument. The variant is returned by FetchVariant.
	CmdPackageVariants = geneos.CmdPackageVariants
)

// TODO: rewrite this
//
// command have the format:
//
// geneos CMD [FLAGS] [component] [instances] [flags] [params]
//
// component, if given, is always first
// instances can be empty to match everything for most commands, glob-wildcards for matching etc.
// flags are processed before parsing other args
// parameters are all items that are not valid instance names (syntax, not existence)
//

// ParseArgs does the heavy lifting of sorting out non-flag command line
// ares for the various commands. The results are passed in the command
// context value "data" as a CmdValType struct. The main RunE function
// for each command can then call ParseTypeNames or ParseTypeNamesParams
// to get the results.
func ParseArgs(c *cobra.Command, args []string) (err error) {
	// given a list of args (after command has been seen), check if first
	// arg is a component type and de-dup the names. A name of "all" will
	// will override the rest and result in a lookup being done
	//
	// args with an '=' should be checked and only allowed if there are
	// names?
	//
	// support glob style wildcards for instance names - allow through, let
	// loopCommand* deal with them
	//
	// process command args in a standard way flags will have been handled
	// by another function before this one any args with '=' are treated as
	// parameters
	//
	// a bare argument with a '@' prefix means all instance of type on a
	// host

	var ct *geneos.Component
	// default host from `-H` flag (default `localhost`)
	h := geneos.GetHost(Hostname)

	cmdGlobal, _ := strconv.ParseBool(c.Annotations[CmdGlobal])

	cmdKeepHosts, _ := strconv.ParseBool(c.Annotations[CmdKeepHosts])
	cmdWildcardNames, _ := strconv.ParseBool(c.Annotations[CmdWildcardNames])
	cmdAllInstancesMustMatch, _ := strconv.ParseBool(c.Annotations[CmdAllInstancesMustMatch])
	cmdPackageVariants, _ := strconv.ParseBool(c.Annotations[CmdPackageVariants])

	// set audit configuration in the global configuration based on
	// command annotations

	cf := config.Global()

	// set audit configuration for commands based on annotations.
	// default (if the annotation is not defined) is same as "true",
	// which can be overridden by the global audit setting.
	auditCommands := c.Annotations[CmdAuditCommand]
	confKey := config.Join("audit", "commands")
	switch auditCommands {
	case "always":
		geneos.SetAuditCommands(true)
	case "never":
		geneos.SetAuditCommands(false)
	case "", "true": // only true if the global audit setting is not already set
		if !cf.IsSet(confKey) {
			geneos.SetAuditCommands(true)
		}
	case "false": // only false if the global audit setting is not already set
		if !cf.IsSet(confKey) {
			geneos.SetAuditCommands(false)
		}
	}

	// if the result is true, then log the command as early as possible.
	// this fails for environments that are being initialised, and there
	// is a matching call in the `init` and `deploy` commands
	if geneos.AuditCommands() {
		logger.Audit().Event(c.CommandPath(), logger.CommandLine(redactArgs(c, os.Args)))
	}

	// set audit configuration for commands based on annotations.
	// default (if the annotation is not defined) is same as "true",
	// which can be overridden by the global audit setting.
	auditActions := c.Annotations[CmdAuditActions]
	confKey = config.Join("audit", "actions")
	switch auditActions {
	case "always":
		geneos.SetAuditActions(true)
	case "never":
		geneos.SetAuditActions(false)
	case "", "true": // only true if the global audit setting is not already set
		if !cf.IsSet(confKey) {
			geneos.SetAuditActions(true)
		}
	case "false": // only false if the global audit setting is not already set
		if !cf.IsSet(confKey) {
			geneos.SetAuditActions(false)
		}
	}

	log.Debug("command annotations", slog.Bool("cmdGlobal", cmdGlobal), slog.Bool("cmdKeepHosts", cmdKeepHosts), slog.Bool("cmdWildcardNames", cmdWildcardNames), slog.Bool("cmdAllInstancesMustMatch", cmdAllInstancesMustMatch))

	cd := cmddata(c)
	if cd == nil {
		return fmt.Errorf("command context not found")
	}

	if cmdGlobal {
		cd.Lock()
		cd.globals = true
		cd.Unlock()
	}

	log.Debug("args", slog.Int("len", len(args)), slog.Any("args", args))

	// first, if there is at least one arg then try to consume the first
	// as a component type, then drop through
	if len(args) > 0 {
		if ct = geneos.ParseComponent(args[0]); ct != nil {
			cd.Lock()
			cd.component = ct
			cd.Unlock()
			args = args[1:]
		} else if cmdPackageVariants {
			var variant string
			if ct, variant = geneos.ParseComponentVariant(args[0]); ct != nil {
				cd.Lock()
				cd.component = ct
				cd.variant = variant
				cd.Unlock()
				args = args[1:]
			}
		}
	}

	// if there are no arguments check for "no args means all instances"
	// annotation and return
	if len(args) == 0 {
		if cmdGlobal {
			// return everything that matches, at this point any
			// hostname h and component ct are set
			names := instance.AllInstanceNames(h, ct)
			if len(names) > 0 {
				cd.Lock()
				cd.names = names
				cd.Unlock()
			}
		}
		// always return, with or without instance names set
		return
	}

	// now range over args, and as soon as any is not a valid name (this
	// includes unexpanded glob patterns) put them into params
	var names, params []string
	for i, a := range args {
		if cmdKeepHosts && strings.HasPrefix(a, "@") {
			names = append(names, a)
			continue
		}
		// if !validNameRE.MatchString(a) {
		if !instance.ValidName(a) {
			log.Debug("not a valid instance name, moving to parameters", slog.String("name", a))
			params = args[i:]
			break
		}
		names = append(names, a)
	}

	// names is now a list of instance names or patterns, process and remove dups
	if cmdWildcardNames {
		names, err = instance.Match(h, ct, cmdKeepHosts, cmdAllInstancesMustMatch, names...)
	}

	log.Debug("parsed args", slog.Any("ct", ct), slog.Any("args", args), slog.Any("params", params), slog.Any("names", names))

	cd.Lock()
	cd.names = names
	cd.params = params
	cd.Unlock()

	return
}

// FetchArgs parses the ct, args and params set by ParseArgs in a Pre
// run and returns the ct and a slice of names and a slice of params.
//
// If the command annotation CmdNonInstanceArgsError is "true" then an
// error will be returned if any params are found, otherwise they are
// returned as a slice of strings.
func FetchArgs(command *cobra.Command) (ct *geneos.Component, args, params []string, err error) {
	// ct, args = ParseTypeNames(command)
	d := cmddata(command)
	if d == nil {
		return
	}
	ct = d.component
	args = d.names
	params = d.params

	cmdNonInstanceArgsError, _ := strconv.ParseBool(command.Annotations[CmdNonInstanceArgsError])
	if cmdNonInstanceArgsError && len(params) > 0 {
		err = fmt.Errorf("unexpected parameters: %v", params)
	}

	return
}

// FetchVariant returns the package variant set by ParseArgs, e.g. `EXCH`
// for `md-gateway-EXCH`, for commands with the CmdPackageVariants
// annotation. It is empty if no variant was given.
func FetchVariant(command *cobra.Command) (variant string) {
	d := cmddata(command)
	if d == nil {
		return
	}
	d.Lock()
	defer d.Unlock()
	return d.variant
}

// redactArgs returns a copy of args, a command line for the command c,
// with the values of options that carry secrets redacted: the secret
// part of NAME=VALUE for `--secure`, `--secureenv` and variables of
// type `secret`, and the whole value for the password options. This is
// in addition to the pattern based redaction done by the logger, which
// cannot know that the VALUE of `-E NAME=VALUE` is a secret.
func redactArgs(c *cobra.Command, args []string) []string {
	const placeholder = "[REDACTED]"

	out := slices.Clone(args)

	// redact returns the value for the flag f
	redact := func(f *pflag.Flag, value string) string {
		switch f.Name {
		case "password", "certs-password", "signing-bundle-password":
			return placeholder
		case "secure", "secureenv":
			if name, _, found := strings.Cut(value, "="); found {
				return name + "=" + placeholder
			}
		case "variable":
			if strings.HasPrefix(value, "secret:") {
				if name, _, found := strings.Cut(value, "="); found {
					return name + "=" + placeholder
				}
			}
		}
		return value
	}

	for i := 0; i < len(out); i++ {
		a := out[i]
		switch {
		case a == "--":
			return out
		case strings.HasPrefix(a, "--") && len(a) > 2:
			name, value, attached := strings.Cut(a[2:], "=")
			f := c.Flags().Lookup(name)
			if f == nil {
				continue
			}
			if attached {
				out[i] = "--" + name + "=" + redact(f, value)
			} else if f.NoOptDefVal == "" && i+1 < len(out) {
				i++
				out[i] = redact(f, out[i])
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			f := c.Flags().ShorthandLookup(a[1:2])
			if f == nil {
				continue
			}
			if len(a) > 2 {
				// attached value, `-Xvalue` or `-X=value`
				if v, ok := strings.CutPrefix(a[2:], "="); ok {
					out[i] = a[:2] + "=" + redact(f, v)
				} else {
					out[i] = a[:2] + redact(f, a[2:])
				}
			} else if f.NoOptDefVal == "" && i+1 < len(out) {
				i++
				out[i] = redact(f, out[i])
			}
		}
	}
	return out
}
