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
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

// ConfigFileType returns the configuration file extension, defaulting
// to "json" if not set.
func ConfigFileType() (conftype string) {
	conftype = config.Get[string](config.Global(), "configtype")
	if conftype == "" {
		conftype = "json"
	}
	return
}

// ConfigFileTypes contains a list of supported configuration file
// extensions
func ConfigFileTypes() []string {
	return []string{"json", "yaml"}
}

// Read will load the instance config file if available, otherwise
// try to load the "legacy" .rc file. The instance struct must be
// initialised before the call.
//
// The modtime of the underlying config file is recorded in ConfigLoaded
// and checked before re-loading
//
// support cache?
//
// error check core values - e.g. Name
func Read(i geneos.Instance) (err error) {
	if i == nil {
		return os.ErrInvalid
	}

	// loading always checks the host again for the instance directory
	ResetHome(i)

	h := i.Host()
	home := Home(i)

	// have we loaded a file with the same modtime before?
	if !i.Loaded().IsZero() {
		conf := config.Path(i.Type().Name,
			config.Format(ConfigFileType()),
			config.Host(h),
			config.FromDir(home),
			config.UseDefaults(false),
			config.MustExist(),
		)
		st, err := h.Stat(conf)

		if err == nil && st.ModTime().Equal(i.Loaded()) {
			return nil
		}
	}

	prefix := i.Type().LegacyPrefix
	aliases := i.Type().LegacyParameters

	cf, err := config.Read(i.Type().Name,
		config.Format(ConfigFileType()),
		config.Host(h),
		config.FromDir(home),
		config.UseDefaults(false),
		config.MustExist(),
	)

	// override the home from the config file and use the directory the
	// config was found in
	config.Set(i.Config(), "home", home)

	used := config.Path(i.Type().Name,
		config.Format(ConfigFileType()),
		config.Host(h),
		config.FromDir(home),
		config.UseDefaults(false),
	)

	if err == nil {
		i.Config().SetConfigType(cf.ConfigType())
	} else {
		rc := ComponentFilepath(i, "rc")
		if rcErr := ReadRCConfig(h, cf, rc, prefix, aliases); rcErr != nil {
			switch {
			case !errors.Is(err, fs.ErrNotExist):
				return err
			case !errors.Is(rcErr, fs.ErrNotExist):
				return rcErr
			default:
				return fmt.Errorf("%w: instance directory %q does not contain a supported configuration file", fs.ErrNotExist, home)
			}
		}
		used = rc
		i.Config().SetConfigType("rc")
	}

	// now we have them, merge them into main instance config
	i.Config().MergeConfigMap(cf.AllSettings())

	// aliases have to be set AFTER loading from file (https://github.com/spf13/viper/issues/560)
	for a, k := range aliases {
		i.Config().RegisterAlias(a, k)
	}

	st, err := h.Stat(used)
	if err == nil {
		i.SetLoaded(st.ModTime())
	}

	return nil
}

// ReadRCConfig reads an old-style, legacy Geneos "ctl" layout
// configuration file and sets values in cf corresponding to updated
// equivalents.
//
// All empty lines and those beginning with "#" comments are ignored.
//
// The rest of the lines are treated as `name=value` pairs and are
// processed as follows:
//
//   - If `name` is either `binsuffix` (case-insensitive) or
//     `prefix`+`name` then it saved as a config item. This is looked up
//     in the `aliases` map and if there is a match then this new name is
//     used.
//   - All other `name=value` entries are saved as environment variables
//     in the configuration for the instance under the `Env` key.
func ReadRCConfig(r host.Host, cf *config.Config, p string, prefix string, aliases map[string]string) (err error) {
	rcf, err := config.Read("rc",
		config.Host(r),
		config.FilePath(p),
		config.MustExist(),
		config.Format("env"),
		config.UseDefaults(false),
	)

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		log.Debug("loading rc",
			slog.Any("error", err),
			slog.String("file", config.Path("rc",
				config.Host(r),
				config.FilePath(p),
				config.Format("env"),
				config.UseDefaults(false),
			)),
		)
		return
	}

	var env []string
	for _, k := range rcf.AllKeys() {
		v := config.Get[string](rcf, k)
		if k == "binsuffix" || strings.HasPrefix(k, prefix) {
			if nk, ok := aliases[k]; ok {
				config.Set(cf, nk, v)
			} else {
				config.Set(cf, k, v)
			}
		} else {
			// set env var
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	if len(env) > 0 {
		config.Set(cf, "env", env)
	}

	// label the type as an "rc" to make it easy to check later
	cf.SetConfigType("rc")

	return
}

// ReadKVConfig reads a file containing key=value lines, returning a map
// of key to value. We need this to preserve the case of keys, which
// config forces to lowercase, when writing this file back out via
// WriteKVConfig().
func ReadKVConfig(r host.Host, p string) (kvs map[string]string, err error) {
	data, err := r.ReadFile(p)
	if err != nil {
		return
	}

	kvs = make(map[string]string)

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			err = fmt.Errorf("invalid line (must be key=value) %q", line)
			return
		}
		// trim double and single quotes and tabs and spaces from value
		value = strings.Trim(value, "\"' \t")
		kvs[key] = value
	}
	return
}

// WriteKVConfig writes out the map kvs to the file on host r at path p.
//
// TODO: write to tmp file and rotate to protect
func WriteKVConfig(r host.Host, p string, kvs map[string]string) (err error) {
	f, err := r.Create(p, 0664)
	if err != nil {
		return
	}
	defer f.Close()
	_, err = f.Write(MarshalKVConfig(kvs))
	return
}

// MarshalKVConfig returns the contents of a file as written by
// WriteKVConfig for the map kvs.
func MarshalKVConfig(kvs map[string]string) []byte {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(kvs)) {
		fmt.Fprintf(&b, "%s=%s\n", k, kvs[k])
	}
	return []byte(b.String())
}

// write is the internal function that writes the instance configuration
// to the standard file for that instance. All legacy parameter
// (aliases) are removed from the set of values saved. Any empty
// configuration values are removed from the saved configuration.
func write(i geneos.Instance) (err error) {
	// speculatively migrate the config, in case there is a legacy .rc
	// file in place. Migrate() returns an error only for real errors
	// and returns nil if there is no .rc file to migrate.
	//
	// TODO: we need to apply any values passed in here too
	if resp := Migrate(i); resp.Err != nil {
		return resp.Err
	}

	// fix earlier mistake with default settings and quoting `none`
	if listenip, ok := config.Lookup[string](i.Config(), "listenip"); ok && listenip == `"none"` {
		config.Set(i.Config(), "listenip", "none")
	}

	lpKeys := slices.Collect(maps.Keys(i.Type().LegacyParameters))
	format := i.Config().ConfigType()
	if format == "" {
		format = ConfigFileType()
	}

	if err = i.Config().Write(i.Type().Name,
		config.Format(format),
		config.Host(i.Host()),
		config.SearchDirs(Home(i)),
		config.AppName(i.Name()),
		config.OmitEmptyValues(),
		config.IgnoreKeys(lpKeys...),
	); err != nil {
		i.Log().Debug("saving config failed", slog.Any("error", err))
		return
	}

	if st, err := i.Host().Stat(i.Config().ConfigFileUsed()); err == nil {
		i.SetLoaded(st.ModTime())
	}

	return
}

// Write will write and rebuild the instance, returning a response with
// any errors and a list of completed steps. On success it also triggers
// a reload of the instance to pick up any changes to the config that
// are made by the rebuild.
//
// Options to not rebuild or reload the instance can be passed as
// instance.NoRebuild() and instance.NoReload() respectively.
func Write(i geneos.Instance, options ...ConfigOption) (resp *responses.General) {
	var err error

	opts := evalConfigOptions(options...)

	resp = responses.New[responses.General](i)

	// writing the configuration can create or move the instance directory
	defer ResetHome(i)

	i.Log().Debug("writing config", slog.Bool("noRebuild", opts.noRebuild), slog.Bool("noReload", opts.noReload))

	if err := write(i); err != nil {
		resp.Err = err
		return
	}
	resp.Completed = append(resp.Completed, "config written")

	if opts.noRebuild {
		return
	}

	changed, err := i.Rebuild(false)
	if err != nil {
		if errors.Is(err, geneos.ErrNotSupported) {
			// not an error if not supported
			i.Log().Debug("rebuild not supported for component type", slog.String("type", i.Type().Name))
			err = nil
		}
		resp.Err = err
		return
	}
	if changed {
		resp.Completed = append(resp.Completed, "instance rebuilt")
	}

	if opts.noReload || !changed {
		i.Log().Debug("skipping reload")
		return
	}

	// if rebuild succeeds, send the instance a reload to pick up any
	// changes to the config that are made by the rebuild
	i.Log().Debug("reloading instance")
	if err = i.Reload(); err != nil {
		if errors.Is(err, geneos.ErrNotSupported) || errors.Is(err, os.ErrProcessDone) {
			i.Log().Debug("reload not supported or not running, ignoring", slog.String("type", i.Type().Name))
			err = nil
		} else {
			i.Log().Debug("reloading config failed", slog.Any("error", err))
		}
		resp.Err = err
		return
	}
	resp.Completed = append(resp.Completed, "instance reloaded")

	return
}

// from go crypto/x509/root_unix.go
//
// Possible certificate files; stop after finding one.
var certFiles = []string{
	"/etc/ssl/certs/ca-certificates.crt",                // Debian/Ubuntu/Gentoo etc.
	"/etc/pki/tls/certs/ca-bundle.crt",                  // Fedora/RHEL 6
	"/etc/ssl/ca-bundle.pem",                            // OpenSUSE
	"/etc/pki/tls/cacert.pem",                           // OpenELEC
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", // CentOS/RHEL 7
	"/etc/ssl/cert.pem",                                 // Alpine Linux
}

// SecureArgs returns command line arguments, environment variables,
// and any files that need to be checked for secure connections based on
// the TLS configuration of the instance.
//
// If the instance has not been migrated to the new TLS parameters then
// it calls SetSecureArgs() instead, but with the addition of file
// checks for any args that are not prefixed with a dash (`-`).
func SecureArgs(i geneos.Instance) (args []string, env []string, fileChecks []string, err error) {
	cf := i.Config()

	sp, err := securePort(i)
	if err != nil {
		return
	}

	// has this instance been migrated to the new TLS parameters?
	if !cf.IsSet(cf.Join(TLSBASE, CERTIFICATE)) {
		args = setSecureArgsLegacy(i, sp)
		for _, arg := range args {
			if !strings.HasPrefix(arg, "-") {
				fileChecks = append(fileChecks, arg)
			}
		}
		return
	}

	// look for:
	//   tls.certificate 		--> -ssl-certificate
	//   tls.privatekey  		--> -ssl-certificate-key
	//   tls.certchain   		--> -ssl-certificate-chain (--initial), ignored later
	//   tls.verify			--> if set but no chain, use Geneos global roots
	//   tls.minimumversion 	--> -minTLSversion (default 1.2) or MIN_TLS_VERSION env var for Netprobe
	//   tls.ca-bundle 		--> -ssl-certificate-chain (--final)

	if cert := PathTo(i, config.Join(TLSBASE, CERTIFICATE)); cert != "" {
		args = append(args, secureListenArgs(i, sp)...)
		args = append(args, "-ssl-certificate", cert)
		fileChecks = append(fileChecks, cert)
	} else if sp != 0 {
		warnSecurePortNoCertificate(i, sp)
	}

	if privkey := PathTo(i, config.Join(TLSBASE, PRIVATEKEY)); privkey != "" {
		args = append(args, "-ssl-certificate-key", privkey)
		fileChecks = append(fileChecks, privkey)
	}

	tlsVerify := true
	if t, ok := config.Lookup[bool](cf, cf.Join(TLSBASE, TLSVERIFY)); ok {
		tlsVerify = t
	}

	if tlsVerify {
		chain := PathTo(i, config.Join(TLSBASE, CABUNDLE))

		if chain != "" {
			args = append(args, "-ssl-certificate-chain", chain)
			fileChecks = append(fileChecks, chain)
		} else {
			// use global roots, if one exists, starting with Geneos ca-bundle.pem
			for _, rc := range certFiles {
				if _, err := i.Host().Stat(rc); err == nil {
					i.Log().Debug("using root certs", slog.String("path", rc))
					args = append(args, "-ssl-certificate-chain", rc)
					fileChecks = append(fileChecks, rc)
					break
				}
			}
		}
	}

	// minimum TLS version - from instance, global or 1.2 as a default
	minTLS, found := config.Lookup[string](cf, cf.Join(TLSBASE, MINVERSION))
	if !found {
		minTLS = config.Get[string](config.Global(), config.Join(TLSBASE, MINVERSION), config.DefaultValue("1.2"))
	}
	if minTLS != "" {
		if IsA(i, "minimal", "netprobe", "fa2", "san", "floating") {
			env = append(env, fmt.Sprintf("MIN_TLS_VERSION=%s", minTLS))
		} else {
			args = append(args, "-minTLSversion", minTLS)
		}
	}
	return
}

// setSecureArgsLegacy checks and returns a slice of arguments for legacy TLS
// parameters to enable secure connections if the correct configuration
// values are set. The private key may be in the certificate file and
// the chain is optional.
//
// sp is the separate TLS listener port from [securePort], or zero.
func setSecureArgsLegacy(i geneos.Instance, sp uint16) (args []string) {
	cf := i.Config()

	files := PathsTo(i, CERTIFICATE, PRIVATEKEY, CERTCHAIN)
	if len(files) == 0 || files[0] == "" {
		if sp != 0 {
			warnSecurePortNoCertificate(i, sp)
		}
		return
	}
	cert, privkey, chain := files[0], files[1], files[2]

	if cert != "" {
		args = append(args, secureListenArgs(i, sp)...)
		args = append(args, "-ssl-certificate", cert)
	}
	if privkey != "" {
		args = append(args, "-ssl-certificate-key", privkey)
	}

	if chain == "" {
		chain = i.Host().PathTo(TLSBASE, geneos.DeprecatedChainCertFile)
	}

	// default is to use chain unless explicitly set to false or the
	// chain file doesn't exist
	usechain, ok := config.Lookup[bool](cf, USECHAIN)
	if !ok || (ok && usechain) {
		s, err := i.Host().Stat(chain)
		if err == nil && !s.IsDir() {
			args = append(args, "-ssl-certificate-chain", chain)
		}
	}
	return
}

// Migrate is a helper that checks if the configuration was loaded from
// a legacy .rc file and if it has it then saves the current
// configuration (it does not reload the .rc file) in a new format file
// and renames the .rc file to .rc.orig to allow Revert to work.
//
// Also now check if instance directory path has changed. If so move it.
func Migrate(i geneos.Instance) (resp *responses.General) {
	resp = responses.New[responses.General](i)

	cf := i.Config()

	// the instance directory may be renamed
	defer ResetHome(i)

	// check if instance directory is up-to date. Only instances in a
	// legacy location, which is one of the standard instance
	// directories for the component, are moved. A custom home directory
	// is never moved.
	h := i.Host()
	current := h.Dir(i.Home())
	shouldbe := i.Type().InstancesDir(h)
	if current != shouldbe && slices.Contains(i.Type().InstancesBaseDirs(h), current) {
		if resp.Err = h.MkdirAll(shouldbe, 0775); resp.Err != nil {
			return
		}
		if resp.Err = h.Rename(i.Home(), h.Join(shouldbe, i.Name())); resp.Err != nil {
			return
		}
		ResetHome(i)
		config.Set(cf, "home", h.Join(shouldbe, i.Name()))
		resp.ResultText = append(resp.ResultText, fmt.Sprintf("%s moved from %s to %s\n", i, current, shouldbe))
	}

	// only migrate if labelled as a .rc file
	if cf.ConfigType() != "rc" {
		return
	}

	// if no .rc, return
	if _, resp.Err = i.Host().Stat(ComponentFilepath(i, "rc")); errors.Is(resp.Err, fs.ErrNotExist) {
		resp.Err = nil
		return
	}

	// if new file exists, return
	if _, resp.Err = i.Host().Stat(ComponentFilepath(i)); resp.Err == nil {
		resp.Err = nil
		return
	}

	// remove type label before save
	cf.SetConfigType("")

	resp = responses.MergeResponse(resp, Write(i))

	if resp.Err != nil {
		// restore type label on error
		cf.SetConfigType("rc")
		i.Log().Error("failed to write new configuration file", slog.Any("error", resp.Err))
		return
	}

	// back-up .rc
	if resp.Err = i.Host().Rename(ComponentFilepath(i, "rc"), ComponentFilepath(i, "rc", "orig")); resp.Err != nil {
		i.Log().Error("failed to rename old config", slog.Any("error", resp.Err))
	}

	i.Log().Debug("migrated to JSON config")
	resp.Completed = append(resp.Completed, "migrated")
	return
}

// SetDefaults is a common function called by component factory
// functions to iterate over the component specific instance
// struct and set the defaults as defined in the 'defaults'
// struct tags.
func SetDefaults(i geneos.Instance, name string) (err error) {
	cf := i.Config()
	h := i.Host()
	if cf == nil {
		i.Log().Error("no config found")
		return fmt.Errorf("no configuration initialised")
	}

	aliases := i.Type().LegacyParameters
	root := config.Get[string](h.Config, cordial.ExecutableName())
	cf.Default("name", name)

	// add a bootstrap for 'root'
	// data to a template must be renewed each time
	settings := cf.ExpandAllSettings(config.NoDecode(true))
	settings["root"] = root
	settings["os"] = config.Get[string](h.Config, "os")
	textJoinFuncs := template.FuncMap{"join": h.Join}

	// set bootstrap values used by templates
	for _, s := range i.Type().Defaults {
		var b bytes.Buffer
		k, v, found := strings.Cut(s, "=")
		if !found {
			i.Log().Error("invalid default (must be key=value)", slog.String("default", s))
			continue
		}
		t, err := template.New(k).Funcs(textJoinFuncs).Parse(v)
		if err != nil {
			i.Log().Error("parse error", slog.Any("error", err), slog.String("template", v))
			return err
		}
		if err = t.Execute(&b, settings); err != nil {
			i.Log().Error("cannot set defaults", slog.Any("error", err), slog.String("template", v))
			return err
		}
		// if default is an alias, resolve it here
		if aliases != nil {
			nk, ok := aliases[k]
			if ok {
				k = nk
			}
		}
		settings[k] = b.String()
		cf.Default(k, b.String())
	}

	return
}

// RefactorConfig updates the instance config cf for the new instance
// name and directory, based on the old home value in the config file
// and the new home value based on the destination instance directory.
//
// Unless the option config.KeepPort() is passed, ports are updated to
// avoid clashes with existing instances on the destination host. Paths
// are updated based on the old home value in the config file and the
// new home value based on the destination instance directory. Ports are
// updated to avoid clashes with existing instances on the destination
// host. Legacy parameters are removed.
//
// Any `user` setting is removed from the config, as this is no longer
// supported.
//
// All paths with a instance directory prefix are updated to use
// `${config:home}` instead.
//
// `libpaths` is updated to replace any paths with the old install
// prefix to use `${config:install}` instead, and any paths with the old
// version suffix to use `${config:version}` instead.
func RefactorConfig(h *geneos.Host, ct *geneos.Component, cf *config.Config, options ...ConfigOption) (err error) {
	opts := evalConfigOptions(options...)

	// the old name is needed to find the old geneos directory below
	oldName := config.Get[string](cf, "name")

	// the home directory of the instance is changed below
	defer func() {
		resetHome(h, ct, oldName)
		resetHome(h, ct, config.Get[string](cf, "name"))
	}()
	if opts.newName != "" {
		config.Set(cf, "name", opts.newName)
	}

	oldHome := config.Get[string](cf, "home")
	if opts.newDir != "" {
		config.Set(cf, "home", opts.newDir)
	}
	newHome := config.Get[string](cf, "home")

	// the root component name, from pkgtype or the component type
	nct := config.Get[string](cf, "pkgtype", config.DefaultValue(ct.String()))

	newGeneosDir := config.Get[string](h.Config, cordial.ExecutableName())
	oldGeneosDir := strings.TrimSuffix(oldHome, h.Join("/", nct, ct.String()+"s", oldName))

	oldInstall := config.Get[string](cf, "install")
	newInstall := h.PathTo("packages", nct)

	oldShared := h.Join(h.Dir(h.Dir(oldHome)), ct.String()+"_shared")
	newShared := ct.Shared(h)

	version := config.Get[string](cf, "version")

	for _, k := range cf.AllKeys() {
		v := config.Get[any](cf, k, config.NoExpand())
		switch k {
		case "libpaths", "home":
			continue
		case "port":
			if opts.keepPort {
				continue
			}
			ports := GetAllPorts(h)
			if _, ok := ports[config.Get[uint16](cf, k)]; ok {
				// port already in use, get the next one
				config.Set(cf, k, NextFreePort(h, ct))
			}
		default:
			// update path components
			if vs, ok := v.(string); ok {
				// replace home (unanchored)
				if opts.newDir != "" && oldHome != "" {
					vs = strings.Replace(vs, oldHome, newHome, 1)
				}

				// replace install (unanchored)
				if oldInstall != "" && oldInstall != newInstall {
					vs = strings.Replace(vs, oldInstall, newInstall, 1)
				}

				// replace shared (unanchored)
				if oldShared != newShared {
					vs = strings.Replace(vs, oldShared, newShared, 1)
				}

				// finally replace any remaining top-level paths (e.g. shared or tls)
				if oldGeneosDir != "" && oldGeneosDir != newGeneosDir {
					vs = strings.Replace(vs, oldGeneosDir, newGeneosDir, 1)
				}

				config.Set(cf, k, vs, config.Replace("home"))
			}
		}
	}

	libpaths := []string{}
	np := "${config:install}"
	nv := "${config:version}"

	libpathList := config.Get[string](cf, "libpaths", config.NoExpand())
	libpathPrefix := strings.TrimSuffix(h.ToSlash(oldInstall), "/") + "/"
	if libpathList != "" {
		for p := range strings.SplitSeq(libpathList, host.ListSeparators[h.OS()]) {
			p = h.ToSlash(p)
			if after, ok := strings.CutPrefix(p, libpathPrefix); ok {
				subpath := after
				if after, ok := strings.CutPrefix(subpath, version); ok {
					libpaths = append(libpaths, h.Join(np, nv, after))
				} else {
					libpaths = append(libpaths, h.Join(np, subpath))
				}
			} else {
				libpaths = append(libpaths, p)
			}
		}
	}
	config.Set(cf, "libpaths", strings.Join(libpaths, host.ListSeparators[h.OS()]))

	config.Delete(cf, "user")

	return
}

type configOptions struct {
	newName   string
	newDir    string
	keepPort  bool
	noRebuild bool
	noReload  bool
}

// ConfigOption TODO: Describe its purpose and intended use.
type ConfigOption func(*configOptions)

func evalConfigOptions(options ...ConfigOption) (opts *configOptions) {
	opts = &configOptions{}
	for _, opt := range options {
		opt(opts)
	}
	return
}

// KeepPort controls whether to keep the same port number in the new
// config or to update it to avoid clashes with existing instances on
// the destination host. By default ports are updated to avoid clashes.
// This option is used when copying an instance within the same host,
// where there will be no clashes, and we want to keep the same port
// numbers.
func KeepPort() ConfigOption {
	return func(opts *configOptions) {
		opts.keepPort = true
	}
}

// NewName returns a ConfigOption that sets the new instance name in the
// config options, which is used by RefactorConfig to set the new name
// in the config file. If not set, RefactorConfig will not update the
// name of the instance.
func NewName(name string) ConfigOption {
	return func(opts *configOptions) {
		opts.newName = name
	}
}

// NewDir returns a ConfigOption that sets the new instance directory in
// the config options, which is used by RefactorConfig to set the new
// home in the config file. If not set, RefactorConfig will use the
// default directory for the instance type on the destination host. This
// option is used when copying an instance within the same host, where
// we want to keep the same directory and just update the name, and
// therefore the default would not be correct. It can also be used to
// specify a custom directory for the new instance.
func NewDir(dir string) ConfigOption {
	return func(opts *configOptions) {
		opts.newDir = dir
	}
}

// NoRebuild controls whether to skip the rebuild step after writing the
// configuration in instance.Commit()
func NoRebuild() ConfigOption {
	return func(opts *configOptions) {
		opts.noRebuild = true
	}
}

// NoReload controls whether to skip the reload step after writing the
// configuration in instance.Commit() and after a successful rebuild if
// supported. NoRebuild implies NoReload.
func NoReload() ConfigOption {
	return func(opts *configOptions) {
		opts.noReload = true
	}
}

// securePortTypes are the component types that support a separate TLS
// listener port with `-secure-port`
var securePortTypes = []string{"minimal", "netprobe"}

// SecurePortMinVersion is the first Netprobe release with the
// `-secure-port` option
const SecurePortMinVersion = "7.12.0"

// securePort returns the separate TLS listener port to use for instance
// i, from its `secureport` parameter. It is zero if the parameter is not
// set, if the component type does not support it, or if the installed
// release is older than [SecurePortMinVersion] or cannot be determined,
// which is logged. The instance then uses the legacy `-secure` option
// on `port`. It is an error if the port is the same as `port`.
func securePort(i geneos.Instance) (uint16, error) {
	if !IsA(i, securePortTypes...) {
		return 0, nil
	}
	cf := i.Config()
	sp := config.Get[uint16](cf, SECUREPORT)
	if sp == 0 {
		return 0, nil
	}
	if CompareVersion(i, SecurePortMinVersion) < 0 {
		_, version, _ := Version(i)
		i.Log().Warn("secureport is ignored, the Netprobe release does not support -secure-port, so -secure is used on port",
			slog.Int("secureport", int(sp)), slog.String("version", version), slog.String("minimum", SecurePortMinVersion))
		return 0, nil
	}
	if sp == config.Get[uint16](cf, "port") {
		return 0, fmt.Errorf("%w: %s %d is the same as port, they must be different", geneos.ErrInvalidArgs, SECUREPORT, sp)
	}
	return sp, nil
}

// warnSecurePortNoCertificate logs that the secure port sp of instance
// i is not used because there is no certificate
func warnSecurePortNoCertificate(i geneos.Instance, sp uint16) {
	i.Log().Warn("secureport is set but the instance has no certificate, so no secure listener is started", slog.Int("secureport", int(sp)))
}

// secureListenArgs returns the arguments that make instance i listen
// for TLS connections. With a secure port sp, from [securePort], that
// is a separate listener, otherwise the legacy `-secure` makes the
// `port` listener secure, for the component types that need it.
func secureListenArgs(i geneos.Instance, sp uint16) []string {
	if sp != 0 {
		return []string{"-secure-port", strconv.Itoa(int(sp))}
	}
	if IsA(i, "minimal", "netprobe", "fa2", "fileagent", "licd") {
		return []string{"-secure"}
	}
	return nil
}
