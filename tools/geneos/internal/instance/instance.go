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
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/logger"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

// The Instance type is the common data shared by all instances.
//
// Instances are cached and shared between goroutines. The fields Conf
// and ConfigLoaded can change after an instance is created, so they must
// only be used with the methods Config, SetConfig, Loaded and SetLoaded
// once it can be shared, which are safe for concurrent use. The other
// fields must not be changed after the instance is created.
type Instance struct {
	Conf         *config.Config      `json:"-"`
	InstanceHost *geneos.Host        `json:"-"`
	Component    *geneos.Component   `json:"-"`
	ConfigLoaded time.Time           `json:"-"`
	Logger       *slog.Logger        `json:"-"`
	AuditLogger  *logger.AuditLogger `json:"-"`

	mutex sync.RWMutex // protects Conf and ConfigLoaded
}

// Config returns the configuration of the instance. It is safe to call
// on a nil Instance.
func (i *Instance) Config() *config.Config {
	if i == nil {
		return nil
	}
	i.mutex.RLock()
	defer i.mutex.RUnlock()
	return i.Conf
}

// SetConfig replaces the configuration of the instance.
func (i *Instance) SetConfig(cf *config.Config) {
	if i == nil {
		return
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.Conf = cf
}

// Loaded returns the modification time of the configuration file that
// the instance was loaded from, or the zero time if it is not loaded.
func (i *Instance) Loaded() time.Time {
	if i == nil {
		return time.Time{}
	}
	i.mutex.RLock()
	defer i.mutex.RUnlock()
	return i.ConfigLoaded
}

// SetLoaded sets the modification time of the loaded configuration file.
func (i *Instance) SetLoaded(t time.Time) {
	if i == nil {
		return
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.ConfigLoaded = t
}

// IsA returns true if instance i has a type that is component of one of
// names.
func IsA(i geneos.Instance, names ...string) bool {
	it := i.Type().String()
	for _, name := range names {
		if ct := geneos.ParseComponent(name); ct != nil && ct.IsA(it) {
			return true
		}
	}
	return false
}

// Factory returns a configured component instance, reusing the entry in
// cache when one already exists. prepare applies component-specific
// settings before defaults are expanded; initialize sets component
// specific fields after the common configuration is ready.
func Factory[T geneos.Instance](
	name string,
	component *geneos.Component,
	cache *sync.Map,
	newInstance func(*geneos.Host, *geneos.Component) T,
	prepare func(T, *geneos.Component) error,
	initialize func(T),
) T {
	var zero T
	if name == "" {
		return zero
	}

	h, packageType, local := ParseName(name)
	if local == "" || h.IsUnknown() || (h.IsLocalhost() && geneos.LocalRoot() == "") {
		return zero
	}

	key := h.FullName(local)
	if cached, ok := cache.Load(key); ok {
		if i, ok := cached.(T); ok {
			return i
		}
	}

	i := newInstance(h, component)
	if prepare != nil {
		if err := prepare(i, packageType); err != nil {
			log.Error("component-specific setup failed", slog.Any("instance", i), slog.Any("error", err))
			return zero
		}
	}
	if err := SetDefaults(i, local); err != nil {
		log.Error("set component defaults failed", slog.Any("instance", i), slog.Any("error", err))
		return zero
	}

	config.Set(i.Config(), "home", Home(i))
	if initialize != nil {
		initialize(i)
	}
	cache.Store(key, i)
	return i
}

// SeedPackagedSetup copies the packaged setup file into an instance home
// when no setup file exists there yet.
func SeedPackagedSetup(i geneos.Instance) {
	if i == nil {
		return
	}
	setup := PathTo(i, "setup")
	if setup == "" {
		return
	}
	h := i.Host()
	if _, err := h.Stat(setup); err == nil {
		return
	}
	src := h.Join(BaseVersion(i), "config", h.Base(setup))
	data, err := h.ReadFile(src)
	if err != nil {
		return
	}
	if err := h.WriteFile(setup, data, 0664); err != nil {
		return
	}
	i.AuditEvent("action/import", nil, slog.Any("file", h.Base(setup)))
}

// JavaPIDCheck matches a Java command line to a gateway instance.
func JavaPIDCheck(i geneos.Instance, cmdline []string, defaultMainClass string) bool {
	if i == nil || i.Host() == nil || len(cmdline) == 0 {
		return false
	}
	executable := i.Host().Base(cmdline[0])
	if executable != "java" && executable != "java.exe" {
		return false
	}

	mainClass := config.Get[string](i.Config(), "main-class",
		config.PromoteFrom("mainclass"), config.DefaultValue(defaultMainClass))
	setup := PathTo(i, "setup")
	home := i.Home()
	var homeOK, appOK bool
	for _, arg := range cmdline[1:] {
		if arg == "-Dapp.home="+home || arg == setup {
			homeOK = true
		}
		if arg == mainClass {
			appOK = true
		}
		if homeOK && appOK {
			return true
		}
	}
	return false
}

func finishResponse(action string, i geneos.Instance, resp *responses.General) {
	responses.Finished(resp)
	if geneos.AuditActions() && !resp.Audited {
		i.AuditEvent("action/"+action, resp.Err)
		resp.Audited = true
	}
}

// DisplayName returns the type, name and non-local host as a string
// suitable for display.
func DisplayName(i geneos.Instance) string {
	if i == nil {
		return "<nil>"
	}
	if i.Host().IsLocalhost() {
		return fmt.Sprintf("%s %q", i.Type(), i.Name())
	}
	return fmt.Sprintf("%s \"%s@%s\"", i.Type(), i.Name(), i.Host())
}

// ShortName returns the instance name with the "@HOST" suffix as a
// string
func ShortName(i geneos.Instance) string {
	if i == nil {
		return "<nil>"
	}
	return i.Name() + "@" + i.Host().String()
}

// IDString returns a string suitable as a unique rowname for Toolkit
// output and other places. For local instance it return `TYPE:NAME` and
// for remote instances it returns `TYPE:NAME@HOST`
func IDString(i geneos.Instance) string {
	if i == nil {
		return "<nil>"
	}
	if i.Host().IsLocalhost() {
		return i.Type().String() + ":" + i.Name()
	}
	return i.Type().String() + ":" + i.Name() + "@" + i.Host().String()
}

// ReservedName returns true if name is a reserved word. Reserved names
// are checked against all the values registered by components at
// start-up.
func ReservedName(name string) (ok bool) {
	log.Debug("checking", slog.String("name", name))
	if geneos.ParseComponent(name) != nil {
		log.Debug("matches a reserved word")
		return true
	}
	if reserved := config.Get[string](config.Global(), "reservednames"); reserved != "" {
		list := strings.SplitSeq(reserved, ",")
		for n := range list {
			if strings.EqualFold(name, strings.TrimSpace(n)) {
				log.Debug("matches a user defined reserved name", slog.String("name", name), slog.String("reserved", n))
				return true
			}
		}
	}
	return
}

// LogFilePath returns the full path to the log file for the instance.
func LogFilePath(i geneos.Instance) (logfile string) {
	if i == nil {
		return ""
	}
	h := i.Host()
	logdir := h.Clean(config.Get[string](i.Config(), "logdir"))
	switch {
	case logdir == "":
		logfile = i.Home()
	case h.IsAbs(logdir):
		logfile = logdir
	default:
		logfile = h.Join(i.Home(), logdir)
	}
	logfile = h.Join(logfile, config.Get[string](i.Config(), "logfile"))
	return
}

// Signal sends the signal to the instance. If the instance process
// cannot be found then os.ErrProcessDone is returned, and any other
// error from looking up the process is returned unchanged. A signal is
// never sent to PID 0.
func Signal(i geneos.Instance, signal syscall.Signal) (err error) {
	if i == nil {
		return os.ErrInvalid
	}
	pid, err := GetPID(i) // check cache first
	if err != nil {
		if !errors.Is(err, os.ErrProcessDone) {
			return err
		}
		// only check live PID if no entry found in cache. If a PID is
		// found in the cache but the process has terminated, signal
		// will just return os.ErrProcessDone, so we don't want to check
		// live PID in that case.
		pid, err = GetLivePID(i)
		if err != nil {
			if errors.Is(err, os.ErrProcessDone) {
				return os.ErrProcessDone
			}
			return err
		}
	}
	if pid <= 0 {
		return os.ErrProcessDone
	}

	return i.Host().Signal(pid, signal)
}

// ProfileTargets selects the targets of a profile-specific action.
type ProfileTargets uint8

const (
	ProfileAndMembers ProfileTargets = iota
	ProfileOnly
	ProfileMembersOnly
)

func profileTargets(values []any) (ProfileTargets, []any) {
	targets := ProfileAndMembers
	args := make([]any, 0, len(values))
	for _, value := range values {
		if mode, ok := value.(ProfileTargets); ok {
			targets = mode
		} else {
			args = append(args, value)
		}
	}
	return targets, args
}

// Do calls fn for matching instances concurrently. A ProfileTargets value
// in values selects profile objects, their members, or both, and is not
// passed to fn. Other values are passed unchanged. Actions are audited
// when enabled by the command annotations.
//
// Every name that does not match an instance, or matches one that
// cannot be loaded, has a response with an error and without an
// instance, using the name as the key, so that it is reported and fails
// the command. The remaining instances are still processed.
func Do(action string, h *geneos.Host, ct *geneos.Component, names []string, fn func(i geneos.Instance, values ...any) *responses.General, values ...any) (rs responses.GeneralResponses) {
	fn = dryRun(action, fn)
	targets, values := profileTargets(values)
	if ct.IsA("profile") {
		rs = make(responses.GeneralResponses)

		for _, n := range names {
			p, err := Get(ct, n)
			if err != nil {
				log.Debug("failed to get profile", slog.String("profile", n), slog.Any("error", err))
				rs[n] = responses.NewFailed(profileError(err))
				continue
			}

			// action instances first, skip the profile itself on error
			var instances []geneos.Instance
			if targets != ProfileOnly {
				instances = Instances(h, nil, MatchParameters(config.Join("config", "profile")+"="+n))
			}
			respmap := DoInstances(action, instances, fn, values...)
			maps.Copy(rs, respmap)

			// do not apply the profile itself if any instance returned an error
			if targets == ProfileMembersOnly || slices.ContainsFunc(slices.Collect(maps.Values(respmap)), func(r *responses.General) bool {
				return r.Err != nil
			}) {
				continue
			}

			// do profile after instances
			resp := fn(p, values...)
			finishResponse(action, p, resp)
			rs["_"+p.String()] = resp
		}
		return
	}

	instances := Instances(h, ct, MatchNames(names...))
	rs = DoInstances(action, instances, fn, values...)
	addMissing(rs, h, ct, names, instances)
	return
}

// DoSerial is a variant of Do that executes the function calls
// serially. This is for use by functions that are not concurrency safe.
//
// If the command annotations indicate that auditing is enabled, an
// audit event will be generated for each instance function called and
// the success or failure will be recorded in an attribute "result".
func DoSerial(action string, h *geneos.Host, ct *geneos.Component, names []string, fn func(i geneos.Instance, values ...any) *responses.General, values ...any) (rs responses.GeneralResponses) {
	fn = dryRun(action, fn)
	targets, values := profileTargets(values)
	rs = make(responses.GeneralResponses)

	if ct.IsA("profile") {
		for _, n := range names {
			p, err := Get(ct, n)
			if err != nil {
				log.Debug("failed to get profile", slog.String("profile", n), slog.Any("error", err))
				rs[n] = responses.NewFailed(profileError(err))
				continue
			}

			// the instances, stop on error as for Do()
			var instances []geneos.Instance
			if targets != ProfileOnly {
				instances = Instances(h, nil, MatchParameters(config.Join("config", "profile")+"="+n))
			}
			var failed bool
			for _, i := range instances {
				resp := fn(i, values...)
				finishResponse(action, i, resp)
				rs[i.String()] = resp
				if resp.Err != nil {
					failed = true
				}
			}
			if failed {
				return
			}

			if targets == ProfileMembersOnly {
				continue
			}

			// do profile after instances
			resp := fn(p, values...)
			finishResponse(action, p, resp)
			rs["_"+p.String()] = resp
		}
		return
	}

	instances := Instances(h, ct, MatchNames(names...))

	for _, c := range instances {
		resp := fn(c, values...)
		finishResponse(action, c, resp)
		rs[c.String()] = resp
	}

	addMissing(rs, h, ct, names, instances)
	return
}

// DoTypes is like Do but for all of the component types given by ct, or
// by types if ct is nil, which should not include profiles. Each name
// must match an instance of at least one of the types, instead of all of
// them as it would if Do was called for each type.
func DoTypes(action string, h *geneos.Host, ct *geneos.Component, types []*geneos.Component, names []string, fn func(i geneos.Instance, values ...any) *responses.General, values ...any) (rs responses.GeneralResponses) {
	fn = dryRun(action, fn)
	var instances []geneos.Instance
	for ct := range ct.OrList(types...) {
		instances = append(instances, Instances(h, ct, MatchNames(names...))...)
	}
	rs = DoInstances(action, instances, fn, values...)
	addMissing(rs, h, ct, names, instances)
	return
}

// profileError returns the error for a profile that could not be
// loaded.
func profileError(err error) error {
	if errors.Is(err, geneos.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
		return geneos.ErrNotExist
	}
	return err
}

// addMissing adds a response with an error to rs, using the name as the
// key, for each of names that is not the name of one of instances, the
// result of looking up names on host h and of type ct. The special names
// "all" and those that are only a host, which can match any number of
// instances including none, are not checked.
func addMissing(rs responses.GeneralResponses, h *geneos.Host, ct *geneos.Component, names []string, instances []geneos.Instance) {
	for _, name := range names {
		if name == "all" || strings.HasPrefix(name, "@") {
			continue
		}
		nh, _, n := ParseName(name, h)
		found := slices.ContainsFunc(instances, func(i geneos.Instance) bool {
			return i.Name() == n && (nh == geneos.ALL || nh == i.Host())
		})
		if found {
			continue
		}
		rs[name] = responses.NewFailed(notFound(nh, ct, n))
	}
}

// notFound returns the error for the instance called name, without any
// host, that was not returned by [Instances]. This is geneos.ErrNotExist
// unless the instance directory is found but the instance could not be
// loaded, in which case it is the error from loading it.
func notFound(h *geneos.Host, ct *geneos.Component, name string) error {
	for h := range h.OrList() {
		for ct := range ct.OrList() {
			for _, existing := range AllInstanceNames(h, ct) {
				if _, _, n := ParseName(existing, h); n != name {
					continue
				}
				if _, err := GetWithHost(h, ct, name); err != nil {
					return err
				}
			}
		}
	}
	return geneos.ErrNotExist
}

// DoInstances is a variant of Do that takes a slice of instances
// instead of performing a look-up up by host, type and name. This is
// for use by functions that have already got the instances and need to
// call a function on them concurrently.
//
// If the command annotations indicate that auditing is enabled, an
// audit event will be generated for each instance function called and
// the success or failure will be recorded in an attribute "result".
func DoInstances(action string, instances []geneos.Instance, fn func(geneos.Instance, ...any) *responses.General, values ...any) (rs responses.GeneralResponses) {
	fn = dryRun(action, fn)
	var wg sync.WaitGroup
	var mu sync.Mutex

	rs = make(responses.GeneralResponses, len(instances))

	// limit the number of concurrent calls, each of which may be using
	// an SSH session or doing other I/O
	limit := make(chan struct{}, maxConcurrentInstances)

	for _, c := range instances {
		if c == nil {
			continue
		}
		limit <- struct{}{}
		wg.Go(func() {
			defer func() { <-limit }()

			resp := fn(c, values...)
			if resp == nil {
				resp = responses.New[responses.General](c)
			}
			finishResponse(action, c, resp)

			key := c.String()
			if resp.Instance != nil {
				key = resp.Instance.String()
			}
			mu.Lock()
			rs[key] = resp
			mu.Unlock()
		})
	}
	wg.Wait()

	return
}

// DryRun, when true, makes Do, DoSerial, DoTypes and DoInstances
// report each instance that would be acted on instead of calling the
// action function. It is set by the --dry-run option of the commands
// that support it, see cmd.AddDryRunFlag.
var DryRun bool

// dryRun returns fn, or if DryRun is set a function that only reports
// the instance and the action. The dry run is not audited.
func dryRun(action string, fn func(geneos.Instance, ...any) *responses.General) func(geneos.Instance, ...any) *responses.General {
	if !DryRun {
		return fn
	}
	return func(i geneos.Instance, _ ...any) *responses.General {
		resp := responses.New[responses.General](i)
		resp.Completed = append(resp.Completed, fmt.Sprintf("dry run, would be changed by %q", action))
		resp.Audited = true
		return resp
	}
}

// maxConcurrentInstances is the maximum number of instances that
// DoInstances will process at the same time.
const maxConcurrentInstances = 16

// Disable the instance i. Does not try to stop a running instance and
// returns an error if it is running.
func Disable(i geneos.Instance) (err error) {
	if i == nil {
		return os.ErrInvalid
	}
	if IsRunning(i) {
		return fmt.Errorf("instance %s running", i)
	}

	disablePath := ComponentFilepath(i, geneos.DisableExtension)

	h := i.Host()

	f, err := h.Create(disablePath, 0664)
	if err != nil {
		return err
	}
	f.Close()
	return
}

// Enable removes the disabled flag, if any,m from instance i.
func Enable(i geneos.Instance) (err error) {
	if i == nil {
		return os.ErrInvalid
	}
	disableFile := ComponentFilepath(i, geneos.DisableExtension)
	if _, err = i.Host().Stat(disableFile); err != nil {
		// not disabled, return with no error
		return nil
	}
	return i.Host().Remove(disableFile)
}

// Get return instance `name` of component type ct, and loads the
// config. It is an error if the config cannot be loaded. The instance
// is loaded from the host given in the name after any '@' or, if none,
// localhost is used.
func Get(ct *geneos.Component, name string) (instance geneos.Instance, err error) {
	if ct == nil || name == "" {
		return nil, geneos.ErrInvalidArgs
	}

	// the host is checked first, as the factory returns a nil instance
	// for both a bad host and a missing root directory
	h, _, _ := ParseName(name)
	if err = checkHost(h); err != nil {
		return nil, err
	}

	instance = ct.New(name)
	if isNilInstance(instance) {
		// if no instance is created, check why
		if h.IsLocalhost() && geneos.LocalRoot() == "" {
			return nil, geneos.ErrRootNotSet
		}
		return nil, geneos.ErrInvalidArgs
	}
	err = instance.Load()
	return
}

// isNilInstance returns true if i is nil or an interface value holding
// a nil pointer, which is what the component factories return when they
// cannot create an instance.
func isNilInstance(i geneos.Instance) bool {
	if i == nil {
		return true
	}
	v := reflect.ValueOf(i)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// checkHost returns an error if h cannot be used as the host for an
// instance, that is if it is nil or the unknown host.
func checkHost(h *geneos.Host) error {
	switch {
	case h == nil:
		return fmt.Errorf("no host given: %w", geneos.ErrInvalidArgs)
	case h == geneos.UNKNOWN:
		return fmt.Errorf("unknown host: %w", geneos.ErrNotExist)
	}
	return nil
}

// GetWithHost return instance of component name of type ct from host h
// and loads the config. It is an error if the config cannot be loaded.
// If name has an embedded "@HOST" it must match h, else that is an
// error.
func GetWithHost(h *geneos.Host, ct *geneos.Component, name string) (instance geneos.Instance, err error) {
	if ct == nil || h == geneos.ALL || name == "" {
		return nil, geneos.ErrInvalidArgs
	}
	if err = checkHost(h); err != nil {
		return nil, err
	}

	if strings.Contains(name, "@") && !strings.HasSuffix(name, "@"+h.String()) {
		err = geneos.ErrInvalidArgs
		return
	}

	instance = ct.New(h.FullName(name))
	if isNilInstance(instance) {
		if h.IsLocalhost() && geneos.LocalRoot() == "" {
			return nil, geneos.ErrRootNotSet
		}
		return nil, geneos.ErrInvalidArgs
	}
	err = instance.Load()
	return
}

// Instances returns a slice of all instances on host h of component
// type ct, where both can be nil in which case all hosts or component
// types are used respectively. The options allow filtering based on
// names or parameter matches.
func Instances(h *geneos.Host, ct *geneos.Component, options ...InstanceOption) (instances []geneos.Instance) {
	var instanceNames []string

	opts := evalInstanceOptions(options...)

	// directories are only listed once for this call, but never kept
	// for the next
	lister := newDirLister()

	for ct := range ct.OrList() {
		for _, name := range lister.instanceNames(h, ct) {
			instanceNames = append(instanceNames, ct.String()+":"+name)
		}
	}

	if len(opts.names) > 0 {
		instanceNames = slices.DeleteFunc(instanceNames, func(n string) bool {
			ih, _, in := ParseName(n, h)
			for _, v := range opts.names {
				h, _, name := ParseName(v, h)
				if name == in && (h == geneos.ALL || h == ih) {
					return false
				}
			}
			return true
		})
	}

	for _, name := range instanceNames {
		h, ct, name := ParseName(name, h)
		i, err := GetWithHost(h, ct, name)
		if err != nil {
			continue
		}
		if opts.matchParentPackage {
			if pkgtype, ok := config.Lookup[string](i.Config(), "pkgtype"); ok {
				if pkgtype != ct.String() {
					continue
				}
			}
		}
		instances = append(instances, i)
	}

	// now add parent type matches
	if opts.matchParentPackage && ct != nil && ct.ParentType != nil {
		pt := ct.ParentType

		var parentNames []string
		for _, name := range lister.instanceNames(h, pt) {
			parentNames = append(parentNames, pt.String()+":"+name)
		}

		if len(opts.names) > 0 {
			parentNames = slices.DeleteFunc(parentNames, func(n string) bool {
				ih, _, in := ParseName(n, h)
				for _, v := range opts.names {
					h, _, name := ParseName(v, h)
					if name == in && (h == geneos.ALL || h == ih) {
						return false
					}
				}
				return true
			})
		}

		for _, name := range parentNames {
			h, nct, name := ParseName(name, h)
			i, err := GetWithHost(h, nct, name)
			if err != nil {
				continue
			}
			if pkgtype, ok := config.Lookup[string](i.Config(), "pkgtype"); ok {
				// check the ORIGINAL component here
				if pkgtype != ct.String() {
					continue
				}
			}

			instances = append(instances, i)
		}
	}

	if len(opts.parameters) > 0 {
		params := map[string]string{}
		for _, v := range opts.parameters {
			if v == "" {
				continue
			}
			k, v, found := strings.Cut(v, "=")
			if !found {
				continue
			}
			params[k] = v
		}

		instances = slices.DeleteFunc(instances, func(i geneos.Instance) bool {
			for p, v := range params {
				if config.Get[string](i.Config(), p) != v {
					return true
				}
			}
			return false
		})
	}

	return
}

type instanceOptions struct {
	names              []string
	parameters         []string
	matchParentPackage bool
}

// InstanceOption TODO: Describe its purpose and intended use.
type InstanceOption func(*instanceOptions)

func evalInstanceOptions(options ...InstanceOption) (opts *instanceOptions) {
	opts = &instanceOptions{}
	for _, opt := range options {
		opt(opts)
	}
	return
}

// MatchNames returns an InstanceOption that filters instances based on
// matching names. The names should be in the form [TYPE:]NAME[@HOST] and
// are ORed together. If a name is not in that form it is ignored.
func MatchNames(names ...string) InstanceOption {
	return func(io *instanceOptions) {
		io.names = names
	}
}

// MatchParameters returns an InstanceOption that filters instances
// based on matching config parameters. The parameters should be in the
// form "key=value" and are ANDed together. If a parameter is not in
// that form it is ignored.
func MatchParameters(parameters ...string) InstanceOption {
	return func(io *instanceOptions) {
		io.parameters = parameters
	}
}

// MatchParentPackage returns an InstanceOption that filters instances
// to those whose component could be a parent type for another component
// *and* the package type matches. For example, a `netprobe` may use a
// `pkgtype` of `minimal`, so when looking for `minimal` instances, also
// include `netprobe` instances that have a `pkgtype` of `minimal`.
func MatchParentPackage() InstanceOption {
	return func(io *instanceOptions) {
		io.matchParentPackage = true
	}
}

// AllInstanceNames returns a slice of all the base names for instance
// directories for a given component ct on host h. No checking is done
// to validate that the directory contains a valid instance.
// AllInstanceNames are qualified with the host name. Regular files are
// ignored.
//
// For each host and component the names are in sorted order, and a name
// that is in more than one of the directories for the component, such
// as a legacy one, is only returned once.
func AllInstanceNames(h *geneos.Host, ct *geneos.Component) (names []string) {
	return newDirLister().instanceNames(h, ct)
}

// dirLister lists directories of instances, remembering the result for
// each directory so that it is only read once. It is meant to be used
// for a single call, to share the work between the parts of that call,
// and must not be kept, as it would return stale results.
type dirLister struct {
	dirs map[dirKey][]string
}

type dirKey struct {
	host *geneos.Host
	dir  string
}

func newDirLister() *dirLister {
	return &dirLister{dirs: map[dirKey][]string{}}
}

// subdirs returns the sorted names of the directories in dir on host h,
// or nothing if it cannot be read.
func (l *dirLister) subdirs(h *geneos.Host, dir string) []string {
	key := dirKey{h, dir}
	if names, ok := l.dirs[key]; ok {
		return names
	}

	var names []string
	if d, err := h.ReadDir(dir); err == nil {
		for _, f := range d {
			if f.IsDir() {
				names = append(names, f.Name())
			}
		}
		slices.Sort(names)
	}
	l.dirs[key] = names
	return names
}

// instanceNames is AllInstanceNames using l to list directories.
func (l *dirLister) instanceNames(h *geneos.Host, ct *geneos.Component) (names []string) {
	for h := range h.OrList() {
		for ct := range ct.OrList() {
			seen := map[string]struct{}{}
			for _, dir := range ct.InstancesBaseDirs(h) {
				for _, name := range l.subdirs(h, dir) {
					if _, ok := seen[name]; ok {
						continue
					}
					seen[name] = struct{}{}
					names = append(names, name+"@"+h.String())
				}
			}
		}
	}

	return
}

// Match applies file glob patterns to all instance names (stripped of
// hostname) on the host h and of the component type ct and returns all
// matches. Valid patterns are the same as for path.Match.
//
// Duplicates are removed from the returned slice, which is in pattern
// order and, for each pattern, in host, component and name order.
//
// Patterns that resolve to empty (e.g. @hostname) are returned
// unchanged and unchecked against valid names.
//
// Patterns that have no globbing special characters are returned as-is
// and the caller is expected to validate them.
func Match(h *geneos.Host, ct *geneos.Component, keepHosts bool, mustMatch bool, patterns ...string) (names []string, err error) {
	// each directory is only listed once for all of the patterns
	lister := newDirLister()

	for _, pattern := range patterns {
		if pattern == "all" {
			pattern = "*"
		}

		// a host-only name implies a wildcard at host
		if !keepHosts && strings.HasPrefix(pattern, "@") {
			pattern = "*" + pattern
		}

		h, _, p := ParseName(pattern, h) // override 'h' inside loop

		var matched bool
		for _, name := range lister.instanceNames(h, ct) {
			_, _, n := ParseName(name, h)
			if match, _ := path.Match(p, n); match {
				matched = true
				if h == geneos.ALL {
					names = append(names, n)
				} else {
					names = append(names, n+"@"+h.String())
				}
			}
		}

		if !matched {
			if mustMatch {
				err = fmt.Errorf("%q does not match any instance names", pattern)
				return
			}

			// if it's a valid name just save it for the caller to check later, otherwise ignore it
			if ValidName(pattern) {
				log.Debug("pattern does not match any instance names but is a valid name, returning it for caller to check", slog.String("pattern", pattern))
				names = append(names, pattern)
			} else {
				log.Debug("pattern does not match any instance names and is not a valid name, ignoring", slog.String("pattern", pattern))
			}
		}
	}

	// remove duplicates in the slice of names without changing order.
	// this is unlike [slices.Compact] which preserves order but removes
	// consecutive duplicates only.
	newNames := []string{}
	mapNames := make(map[string]struct{}, len(names))
	for _, n := range names {
		if _, ok := mapNames[n]; !ok {
			mapNames[n] = struct{}{}
			newNames = append(newNames, n)
		}
	}
	names = newNames

	// if the result is no matches but we were given patterns, return
	// those patterns and let the caller fail them when loading
	if len(names) == 0 && len(patterns) > 0 {
		return patterns, nil
	}
	return names, nil
}

// ParseName returns the parts of an instance name in the format
// [TYPE:]NAME[@HOST]. ct defaults to nil and host to localhost unless
// an optional default host is passed as a var arg.
func ParseName(name string, defaultHost ...*geneos.Host) (host *geneos.Host, ct *geneos.Component, instance string) {
	var t, h string
	var found bool

	if len(defaultHost) == 0 {
		host = geneos.LOCAL
	} else {
		host = defaultHost[0]
	}

	t, name, found = strings.Cut(name, ":")
	if found {
		ct = geneos.ParseComponent(t)
	} else {
		name = t
	}

	instance, h, found = strings.Cut(name, "@")
	if found {
		host = geneos.GetHost(h)
	}

	return
}

// ImportFiles TODO: Document its behavior, inputs, and effects.
func ImportFiles(i geneos.Instance, files ...string) (err error) {
	for _, item := range files {
		var dest, source string
		dest, source, err = geneos.ImportSource(i.Host(), i.Home(), item)
		if err != nil {
			return
		}
		if i.Type() == nil || dest == "" {
			continue
		}
		setup := config.Get[string](i.Config(), "setup")
		h := i.Host()
		setupBase := h.Base(PathTo(i, "setup"))
		if setupBase == "." {
			setupBase = h.Base(setup)
		}
		if dest != setupBase && dest != h.Base(setup) && dest != setup {
			continue
		}
		i.AuditEvent("action/import", err, slog.String("source", source), slog.String("file", dest))
	}
	return
}

// validNameRE is the test for what is a potentially valid instance name
// versus a parameter. spaces are valid - dumb, but valid - for now. If
// the name starts with number then the next character cannot be a
// number or '.' to help distinguish from versions.
//
// in addition to static names we also allow glob-style characters
// through
//
// look for "[flavour:]name[@host]" - only name can contain glob chars
var validNameRE = regexp.MustCompile(`^(\w+:)?([\w\.\-\ _\*\?\[\]\^\]]+)?(@[\w\-_\.]*)?$`)

// ValidName TODO: Document its behavior, inputs, and effects.
func ValidName(name string) bool {
	return validNameRE.MatchString(name)
}
