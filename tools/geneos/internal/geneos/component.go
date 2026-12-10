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

package geneos

import (
	"fmt"
	"iter"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
)

// initDirs is a map of component type name to a slice of directories to create
var initDirs = make(map[string][]string)

// slice of registered component types for indirect calls
// this should actually become an Interface
var registeredComponents = make(componentsMap)

// RootComponentName TODO: Describe its purpose and intended use.
const RootComponentName = "root"

const sharedSuffix = "_shared"

// RootComponent TODO: Describe its purpose and intended use.
var RootComponent = Component{
	Name:         RootComponentName,
	PackageTypes: nil,
	Aliases:      []string{"any"},
	DownloadBase: DownloadBases{Default: "", Nexus: ""},
	GlobalSettings: map[string]string{
		// Root URL for all downloads of software archives hardwire
		// delimiters because config may not be initialised for
		// config.Join()
		"download.url": defaultURL,

		// Path List separated additions to the reserved names list, over and above
		// any words matched by FindComponent()
		"reservednames": "all",
	},
	Directories: []string{
		"packages/downloads",
	},
	CleanList: strings.Join([]string{
		"*.old",
		"*.orig",
		"*.bak",
		"core*",
	}, ":"),
	PurgeList: strings.Join([]string{
		"*.log",
		"*.txt",
		"*.pid",
	}, ":"),
}

// definitions and access methods for the generic component types

type componentsMap map[string]*Component

// DownloadBases define the base names for the download archived for
// standard and nexus downloads
type DownloadBases struct {
	Default string
	Nexus   string
}

// Templates define the filename and embedded content for template files
type Templates struct {
	Filename string
	Content  []byte
}

// Component defines a registered component
type Component struct {
	// Name of a component
	Name string

	// Aliases are any names for the component (including the Name, above)
	Aliases []string

	// LegacyPrefix is the three or four letter prefix from legacy `ctl`
	// commands
	LegacyPrefix string

	// LegacyParameters is a map of legacy parameters (including prefix)
	// to new parameter names
	LegacyParameters map[string]string

	// ParentType, if set, is the parent component that the component is
	// under, e.g. 'fa2' has a parent of 'netprobe'. See PackageTypes
	// below.
	ParentType *Component

	// PackageTypes is a list of packages that can be used to support
	// this component when the component doesn't have it's own package.
	// For example, a 'san' could be either a plain 'netprobe' or an
	// 'fa2'. The entries must reference components that do not have
	// PackageTypes set to avoid recursion.
	PackageTypes []*Component

	// DownloadBase lists, for each download source, the path to append
	// to the download URL (without any query string)
	DownloadBase DownloadBases

	// DownloadInfix is the component name in the downloaded file and if
	// set replace this string with component name for download matches,
	// e.g. `geneos-["desktop-activeconsole"]-VERSION...` -> `ac2`
	DownloadInfix string

	// DownloadNameRegexp is a custom regular expression to extract
	// archive information from the download file
	DownloadNameRegexp *regexp.Regexp

	// PackageVariants, if true, allows package commands to accept the
	// component name with a variant suffix, e.g. `md-gateway-EXCH`. The
	// variant selects archives and Nexus artifacts named
	// `COMPONENT-VARIANT-...`, which DownloadNameRegexp must return as
	// the platform, so they install as version `VERSION+VARIANT`.
	PackageVariants bool

	// JRE, if true, means the component's release packages come in
	// two forms, with and without a bundled Java runtime (from 7.13.0,
	// e.g. `geneos-netprobe-standard-jre-VERSION-...`). The choice is
	// made with the JRE option. Packages with a JRE install as version
	// `VERSION+jre`, or `VERSION+PLATFORM.jre`.
	JRE bool

	// JREDefault is the choice used when the JRE option is not set
	JREDefault bool

	// DownloadParams are custom parameters for the download URL. If nil
	// (not len zero) then os=OS is used, where OS is derived from the
	// platform details
	DownloadParams *[]string

	// DownloadParamsNexus are custom parameters for Nexus downloads. If
	// nil then the defaults are:
	//
	//   maven.classifier=linux-x64
	//   maven.extension=tar.gz
	//   maven.groupId=com.itrsgroup.geneos
	DownloadParamsNexus *[]string

	// ArchiveLeaveFirstDir, if true, leaves the first directory in the
	// archive path, otherwise it is stripped. This is used for Active
	// Console and other archives that have a single top-level directory
	// in the archive.
	ArchiveLeaveFirstDir bool

	// Defaults are name=value templates that are "run" for each new
	// instance
	//
	// They are run in order, as later defaults may depend on earlier
	// settings, and so this cannot be a map
	Defaults []string

	UsesKeyfiles bool

	// Directories to be created (under Geneos home) on initialisation
	Directories []string

	// Shared directories for each component
	SharedDirectories []string

	// Templates are any templates for the component. Each Template has
	// a filename and default content
	Templates []Templates

	GlobalSettings map[string]string

	PortRange string
	CleanList string
	PurgeList string

	// ConfigAliases maps new configuration parameters to the original
	// names, e.g. "netprobe.ports" -> "netprobeportrange"
	//
	// We can use this to support older geneos.json config while
	// migrating
	ConfigAliases map[string]string

	// Functions

	// Initialise a component, called if not nil. This is called after
	// component directories have been created and the component is
	// registered. It is called with the Host and the Component itself,
	// so that it can create any files or directories that are not part
	// of the initial directories. The component has to be passed from
	// the caller otherwise there is a reference loop.
	Initialise func(h *Host, ct *Component, override bool) error

	// initialised records the hosts on which Initialise has succeeded,
	// see [Component.InitialiseOnce]
	initialised sync.Map

	// New is the factory method for the component. It has to be added
	// during registration to avoid loops
	New func(string) Instance

	// GetPID returns the process ID of an instance - if nil a standard
	// function for the OS type is used
	GetPID func(arg any, cmdline []string) bool // if set, use this to get the PID of an instance

	// ApplyProfile processes the profile name component key in the
	// profile configuration pf. Components that do not need special
	// handling should use [profile.ApplyCommonProfile]
	ApplyProfile func(h *Host, ct *Component, pf *config.Config, name, key string, forceRebuild bool) error
}

// String returns the stringified name of ct. If ct is nil then return
// an empty string.
func (ct *Component) String() (name string) {
	if ct == nil {
		return ""
	}
	return ct.Name
}

func (ct *Component) AllSharedDirectories() []string {
	return slices.Clone(ct.SharedDirectories)
}

// MarshalJSON returns the JSON encoding of ct. If ct is nil then return
// the JSON encoding of "unknown".
func (ct *Component) MarshalJSON() (b []byte, err error) {
	if ct == nil {
		return []byte(`"unknown"`), nil
	}
	return []byte(`"` + ct.Name + `"`), nil
}

// IsA returns true is any of the names match the any of the names
// defined in Aliases. The check is case-insensitive.
func (ct *Component) IsA(names ...string) bool {
	if ct == nil {
		return false
	}
	return slices.ContainsFunc(names, func(b string) bool {
		return strings.EqualFold(ct.Name, b) || slices.ContainsFunc(ct.Aliases, func(a string) bool { return strings.EqualFold(a, b) })
	})
}

// MakeDirs creates the directory structure for the component ct.
// If ct is nil then the Root component type is used. If there is an
// error creating the directory then the error is immediately returned
// and the list of directories may only be partially created. It is an
// error if h is nil, ALL or UNKNOWN.
func (ct *Component) MakeDirs(h *Host) (err error) {
	name := RootComponentName
	if h.IsUnknown() || h == ALL {
		return fmt.Errorf("cannot create directories for host %q: %w", h, ErrInvalidArgs)
	}
	if ct != nil {
		name = ct.Name
	}
	geneos := config.Get[string](h.Config, cordial.ExecutableName()) // root for host h
	for _, d := range initDirs[name] {
		dir := h.Join(geneos, d)
		if err = h.MkdirAll(dir, 0775); err != nil {
			return
		}
	}
	return
}

// GlobalSetting returns the value of the global (user) setting key for
// the component, e.g. the PortRange, CleanList or PurgeList keys, as a
// string. The default is the value registered in the component's
// GlobalSettings, if any, otherwise an empty string.
//
// An explicitly set value for the legacy name of key, from
// ConfigAliases, is honoured when the key itself is not set or is still
// at its registered default.
func (ct *Component) GlobalSetting(key string) string {
	if ct == nil || key == "" {
		return ""
	}
	cf := config.Global()
	alias := ct.ConfigAliases[key]
	if alias == "" || alias == key {
		return config.Get[string](cf, key)
	}

	value := config.Get[string](cf, key, config.PromoteFrom(alias))
	if value == ct.GlobalSettings[key] {
		if legacy, ok := config.Lookup[string](cf, alias); ok {
			return legacy
		}
	}
	return value
}

// initState is the state of the initialisation of a component on one
// host. The mutex serialises attempts, so that concurrent callers wait
// for the first to finish.
type initState struct {
	mutex sync.Mutex
	done  bool
}

// InitialiseOnce calls the Initialise function of the component for the
// host h, unless there is none or it has already succeeded for that
// host. Each host is initialised separately, so that, for example,
// templates are also written on a second host. If Initialise fails then
// the error is returned and the next call tries again.
func (ct *Component) InitialiseOnce(h *Host, override bool) error {
	if ct == nil || ct.Initialise == nil {
		return nil
	}
	v, _ := ct.initialised.LoadOrStore(h.String(), &initState{})
	state := v.(*initState)
	state.mutex.Lock()
	defer state.mutex.Unlock()
	if state.done {
		return nil
	}
	if err := ct.Initialise(h, ct, override); err != nil {
		return err
	}
	state.done = true
	return nil
}

// InstancesDir return the parent directory for the instances of a
// component
func (ct *Component) InstancesDir(h *Host) (dir string) {
	if ct == nil {
		return ""
	}
	dir = h.PathTo(ct, ct.Name+"s")
	return
}

// InstancesBaseDirs returns a list of possible instance directories to
// look for an instance.
func (ct *Component) InstancesBaseDirs(h *Host) (dirs []string) {
	if ct == nil {
		return
	}
	// this check is to support older installations
	if ct.ParentType != nil {
		dirs = append(dirs, h.PathTo(ct.ParentType, ct.Name+"s"))
	}
	dirs = append(dirs, h.PathTo(ct.Name, ct.Name+"s"))
	return
}

// Shared return a path to a location in the shared directory for the
// component on host h joined to subdirectories and file given as subs.
func (ct *Component) Shared(h *Host, subs ...any) string {
	if ct == nil {
		return ""
	}
	parts := []any{}
	if ct.ParentType == nil {
		parts = append(parts, ct, ct.Name+sharedSuffix, subs)
	} else {
		parts = append(parts, ct.ParentType, ct.Name+sharedSuffix, subs)
	}
	return h.PathTo(parts...)
}

// sortedComponents returns all registered components, including the
// root, sorted by name so that iteration order is deterministic.
func sortedComponents() []*Component {
	return slices.SortedFunc(maps.Values(registeredComponents), func(a, b *Component) int {
		return strings.Compare(a.Name, b.Name)
	})
}

// OrList returns and iterator for component types for the first non-nil
// value of: the method receiver or the list of component types passed as
// args. If no arguments are passed then all non-root components are
// returned, sorted by name.
func (ct *Component) OrList(cts ...*Component) iter.Seq[*Component] {
	return func(yield func(*Component) bool) {
		if ct != nil {
			yield(ct)
			return
		}

		if len(cts) == 0 {
			for _, c := range sortedComponents() {
				if c == &RootComponent || c.IsA("profile") {
					continue
				}
				if !yield(c) {
					return
				}
			}
			return
		}

		for _, c := range cts {
			if c == &RootComponent || c.IsA("profile") {
				continue
			}
			if !yield(c) {
				return
			}
		}
	}
}

// AllComponents returns a slice of all registered components, include
// the Root component type, sorted by name
func AllComponents() (cts []*Component) {
	return sortedComponents()
}

// RealComponents returns a slice of all registered components that are
// not the root or profile, sorted by name
func RealComponents() (cts []*Component) {
	for _, ct := range sortedComponents() {
		if ct != &RootComponent && !ct.IsA("profile") {
			cts = append(cts, ct)
		}
	}
	return
}

// UsesKeyFiles returns a slice of registered components that use key
// files, sorted by name
func UsesKeyFiles() (cts []*Component) {
	for _, c := range sortedComponents() {
		if c.UsesKeyfiles {
			cts = append(cts, c)
		}
	}
	return
}

// ParseComponent returns the component type by iterating over all
// the names registered by components and returning as soon as any value
// matches. The comparison is case-insensitive. nil is returned if the
// component does not match any known name.
func ParseComponent(component string) *Component {
	if component == "" {
		return nil
	}
	for _, ct := range registeredComponents {
		if strings.EqualFold(ct.Name, component) ||
			(ct.DownloadInfix != "" && strings.EqualFold(ct.DownloadInfix, component)) ||
			slices.ContainsFunc(ct.Aliases, func(a string) bool { return strings.EqualFold(a, component) }) {
			return ct
		}
	}
	return nil
}

var variantRE = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// ParseComponentVariant splits a name in the form COMPONENT-VARIANT,
// e.g. `md-gateway-EXCH`, for components with PackageVariants set and
// returns the component and the lowercased variant. nil is returned if
// the name does not match. Plain component names are not matched, use
// ParseComponent for those.
func ParseComponentVariant(name string) (ct *Component, variant string) {
	name = strings.ToLower(name)
	for _, c := range registeredComponents {
		if !c.PackageVariants {
			continue
		}
		for _, m := range append([]string{c.Name}, c.Aliases...) {
			if v, found := strings.CutPrefix(name, strings.ToLower(m)+"-"); found && variantRE.MatchString(v) {
				return c, v
			}
		}
	}
	return nil, ""
}
