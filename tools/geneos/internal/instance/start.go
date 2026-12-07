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

package instance

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
	"github.com/itrs-group/cordial/pkg/logger"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

// Start runs the instance. Options must be [StartOption] types but the
// signature will accept 'any' to avoid import loops from the geneos
// package.
func Start(i geneos.Instance, options ...any) error {
	if i == nil {
		return fmt.Errorf("instance is nil")
	}

	cf := i.Config()

	if IsRunning(i) {
		return geneos.ErrRunning
	}

	if IsDisabled(i) {
		return geneos.ErrDisabled
	}

	if i.Type().IsA("profile") {
		// start all the instances labelled with the profile
		return DoInstances("start",
			Instances(i.Host(), nil, MatchParameters(cf.Join("config", "profile")+"="+i.Name())),
			func(i geneos.Instance, _ ...any) (resp *responses.General) {
				resp = responses.New[responses.General](i)
				if IsAutoStart(i) {
					resp.Err = Start(i, options...)
					resp.Audited = true
				}
				return
			},
		).Report(os.Stdout, responses.IgnoreErr(geneos.ErrRunning))
	}

	// filter out only StartOption types from the options slice
	startOptions := []StartOption{}
	for _, o := range options {
		if option, ok := o.(StartOption); ok {
			startOptions = append(startOptions, option)
		}
	}
	so := evalStartOptions(startOptions...)

	// changing users is not supported
	username := i.Host().Username()
	instanceUsername := config.Get[string](i.Config(), "user")

	if instanceUsername != "" && username != instanceUsername {
		return fmt.Errorf("%s is configured with a different user to the one trying to start it (instance user %q != %q (you))", i, instanceUsername, username)
	}

	binary, found := config.Lookup[string](i.Config(), "program")
	if !found {
		return geneos.ErrNotSupported
	}

	if _, err := i.Host().Stat(binary); err != nil {
		return fmt.Errorf("%q %w", binary, err)
	}

	cmd, err := BuildCmd(i, false, startOptions...)
	if err != nil {
		return err
	}
	if cmd == nil {
		return fmt.Errorf("BuildCmd() returned nil")
	}

	// set underlying user for child proc
	errfile := ComponentFilepath(i, "txt")

	var cpus []int

	cpuList, found := config.Lookup[string](i.Config(), "cpus")
	if found {
		for c := range strings.SplitSeq(cpuList, ",") {
			start, end, found := strings.Cut(c, "-")
			if found {
				s, err := strconv.Atoi(start)
				if err != nil {
					i.Log().Debug("invalid CPU value range start, skipping", slog.String("cpu", c), slog.String("start", start))
					continue
				}
				e, err := strconv.Atoi(end)
				if err != nil {
					i.Log().Debug("invalid CPU value range end, skipping", slog.String("cpu", c), slog.String("end", end))
					continue
				}
				for i := s; i <= e; i++ {
					cpus = append(cpus, i)
				}
			} else if cpu, err := strconv.Atoi(c); err == nil {
				cpus = append(cpus, cpu)
			} else {
				i.Log().Debug("invalid CPU affinity value, skipping", slog.String("cpu", c))
			}
		}
	}

	i.Log().Debug("starting", slog.String("command", cmd.String()), slog.Any("cpus", cpus))
	pid, err := i.Host().Start(cmd, host.ProcessErrfile(errfile), host.ProcessAllowCoreDumps(), host.ProcessCPUAffinity(cpus...))
	if err != nil {
		return err
	}

	writePIDFile(i, pid, cmd)

	fmt.Printf("%s started with PID %d\n", i, pid)
	if !so.skipAudit {
		args := []any{
			logger.CommandLine(cmd.Args),
			slog.Int("pid", pid),
		}
		i.AuditEvent("action/start", nil, args...)
	}
	return nil
}

// BuildCmd gathers the path to the binary, arguments and any
// environment variables for an instance and returns an exec.Cmd, almost
// ready for execution. Callers will add more details such as working
// directories, user and group etc.
//
// If noDecode is set then any secure environment variables are not decoded,
// so can be used for display to a user without revealing secrets.
//
// Any extras arguments are appended without further checks
func BuildCmd(i geneos.Instance, noDecode bool, options ...StartOption) (cmd *exec.Cmd, err error) {
	var env []string
	var home string

	cf := i.Config()
	h := i.Host()

	so := evalStartOptions(options...)

	binary := PathTo(i, "program")

	args, env, home, err := i.Command(so.skipfilecheck)
	if err != nil {
		return
	}

	opts := strings.Fields(config.Get[string](cf, "options"))
	args = append(args, opts...)

	args = append(args, so.extras...)

	libs := []string{}
	if config.Get[string](cf, "libpaths") != "" {
		libs = append(libs, config.Get[string](cf, "libpaths"))
	}

	if h.OS() != "windows" {
		for _, e := range config.Get[[]string](cf, "env", config.NoDecode(noDecode)) {
			switch {
			case strings.HasPrefix(e, "LD_LIBRARY_PATH="):
				libs = append(libs, strings.TrimPrefix(e, "LD_LIBRARY_PATH="))
			default:
				env = append(env, e)
			}
		}

		if len(libs) > 0 {
			env = append(env, "LD_LIBRARY_PATH="+strings.Join(libs, ":"))
		}
	}

	env = append(env, so.envs...)

	// the local user's profile and home directory are never passed on to
	// processes on remote hosts, those use the values for the remote
	// host, if known
	env = withDefaultEnv(env, h.OS() == "windows", h.IsLocalhost(), config.Get[string](h.Config, "homedir"))

	// finally, set `GENEOS_HOME` if it is not already defined
	if !slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "GENEOS_HOME=") }) {
		env = append(env, "GENEOS_HOME="+h.PathTo())
	}

	cmd = exec.Command(binary, args...)
	cmd.Env = env
	cmd.Dir = home

	return
}

// withDefaultEnv adds a default PATH, and USERPROFILE for Windows, and
// HOME to env if they are not already set. For the local host the
// values come from the environment of this process, otherwise the
// remote home directory, if not empty, is used and the local user's
// values are never passed through.
func withDefaultEnv(env []string, windows, local bool, remoteHome string) []string {
	var userprofile string
	if local {
		userprofile = os.Getenv("USERPROFILE")
	} else if windows {
		userprofile = remoteHome
	}

	// check for a PATH setting, else use a very plain one.
	// this can be overridden by the user using the `-e PATH=...` option
	// to start and restart commands
	if !slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "PATH=") }) {
		if windows {
			p := "C:\\Windows\\System32;C:\\Windows;C:\\Windows\\System32\\Wbem"
			if userprofile != "" {
				env = append(env, "USERPROFILE="+userprofile)
				p = fmt.Sprintf("%s%s;%s", p, userprofile+"\\bin", userprofile+"\\AppData\\Local\\Microsoft\\WindowsApps")
			}
			env = append(env, "PATH="+p)
		} else {
			env = append(env, "PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
		}
	}

	// pass through the user's home directory unless there is one specifically defined
	if !slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "HOME=") }) {
		if !local {
			if remoteHome != "" {
				env = append(env, "HOME="+remoteHome)
			}
		} else if userhome, ok := os.LookupEnv("HOME"); ok {
			env = append(env, "HOME="+userhome)
		} else {
			env = append(env, "HOME="+userprofile)
		}
	}

	return env
}

type startOptions struct {
	envs          []string
	extras        []string
	skipfilecheck bool
	skipAudit     bool
}

// StartOption TODO: Describe its purpose and intended use.
type StartOption func(*startOptions)

func evalStartOptions(options ...StartOption) (d *startOptions) {
	// defaults
	d = &startOptions{}
	for _, opt := range options {
		opt(d)
	}
	return
}

// StartingExtras sets extra command line parameters by splitting extras
// on spaces. Quotes, escaping and other shell-like separators are
// ignored.
func StartingExtras(extras string) StartOption {
	return func(so *startOptions) {
		so.extras = strings.Fields(extras)
	}
}

// StartingEnvs takes a list of extra environment variables (as
// name=value pairs) to append to the standard list for the instance.
func StartingEnvs(envs []string) StartOption {
	return func(so *startOptions) {
		so.envs = envs
	}
}

// SkipFileCheck TODO: Document its behavior, inputs, and effects.
func SkipFileCheck() StartOption {
	return func(so *startOptions) {
		so.skipfilecheck = true
	}
}

// WithoutAudit suppresses the operational audit log entry for this start.
func WithoutAudit() StartOption {
	return func(so *startOptions) {
		so.skipAudit = true
	}
}
