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

// Package config adds local extensions to viper as well as supporting Geneos
// encryption key files and basic encryption and decryption.
package config

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/pflag"
)

// Config provides synchronized access to configuration values, defaults,
// environment variables, and file-backed settings.
type Config struct {
	config               *config        // the config structure associated with this Config instance, defaults to global
	rwmutex              *sync.RWMutex  // mutex to protect concurrent access to the above viper
	configType           string         // The type of configuration file loaded ("rc", "json", "yaml" etc) - this is not the same as the config type used for unmarshalling, which is determined by the file extension or SetConfigType() call and is stored in viper.ConfigType()
	defaultExpandOptions []ExpandOption // the default set of expansion options to be used for this Config instance
	delimiter            string         // the delimiter used for nested configuration keys, typically "."
	appUserConfDir       string         // the directory path for the user's application-specific configuration files
}

// global is the default configuration container for non-method callers
var global *Config

// globalMutex protects the global variable, not the contents of the
// Config it points to, which has its own lock.
var globalMutex sync.RWMutex

func init() {
	global = New()
}

// getGlobal returns the current global Config
func getGlobal() *Config {
	globalMutex.RLock()
	defer globalMutex.RUnlock()
	return global
}

// New returns a Config instance initialised with a new viper instance.
// Can be called with config.DefaultExpandOptions(...) to set defaults for
// future calls that use Expand.
func New(options ...FileOption) *Config {
	return newFromFileOptions(evalFileOptions(options...))
}

// newFromFileOptions returns a new Config from opts. The embedded
// defaults, if any, are the base of the configuration and anything read
// later is merged over them. Settings from DefaultsFrom are set in the
// defaults layer, which is only consulted for settings that are not set
// by any other source. If the UseDefaults option is false then none of
// the defaults are used.
func newFromFileOptions(opts *fileOptions) *Config {
	var appUserConfDir string

	// on error path remains empty, which is okay
	appUserConfDir, _ = UserConfigPath(opts.appName)

	cf := &Config{
		config:               newWithOptions(opts),
		rwmutex:              &sync.RWMutex{},
		delimiter:            opts.delimiter,
		appUserConfDir:       appUserConfDir,
		defaultExpandOptions: slices.Clone(opts.expandOptions),
	}
	if opts.envPrefix != "" {
		cf.SetEnvPrefix(opts.envPrefix)
		cf.automaticEnv()
	}

	if !opts.useDefaults {
		return cf
	}

	if len(opts.internalDefaults) > 0 {
		buf := bytes.NewBuffer(opts.internalDefaults)
		internalDefaults := &Config{
			config:  newConfig(),
			rwmutex: &sync.RWMutex{},
		}
		internalDefaults.setConfigType(opts.internalDefaultsFormat)
		if err := internalDefaults.readConfig(buf); err == nil || !opts.internalDefaultsCheckErrors {
			cf.MergeConfigMap(internalDefaults.AllSettings())
		}
	}

	if opts.defaultConfig != nil {
		for k, v := range opts.defaultConfig.AllSettings() {
			cf.Default(k, v)
		}
	}
	return cf
}

// newScratch returns a new Config to read a single source into, which
// is then merged into the final Config. It has the same key delimiter
// but none of the defaults or environment bindings, so that these do
// not get merged in as if they were part of the source.
func newScratch(options ...FileOption) *Config {
	opts := evalFileOptions(options...)
	opts.useDefaults = false
	opts.envPrefix = ""
	return newFromFileOptions(opts)
}

// Global returns the global Config instance
func Global() *Config {
	return getGlobal()
}

// ResetConfig reinitialises the global configuration object. Existing
// settings will be copied over. This is primarily to be able to change
// the default delimiter after start-up.
func ResetConfig(options ...FileOption) {
	resetGlobal(evalFileOptions(options...), "")
}

// resetGlobal replaces the global Config with a new one made from
// opts, copying over the existing settings, and returns it. If
// appUserConfDir is not empty it overrides the default value.
func resetGlobal(opts *fileOptions, appUserConfDir string) *Config {
	globalMutex.Lock()
	defer globalMutex.Unlock()

	tmp := global.AllSettings()
	global = newFromFileOptions(opts)
	if appUserConfDir != "" {
		global.appUserConfDir = appUserConfDir
	}
	global.MergeConfigMap(tmp)
	return global
}

// ErrNoUserConfigDir is returned when the operating system cannot determine
// the user's configuration directory.
var ErrNoUserConfigDir = errors.New("cannot resolve user config directory, check $USER and $HOME exist")

// AppConfigDir returns the application configuration directory for the
// global configuration
func AppConfigDir() string {
	return getGlobal().appUserConfDir
}

// Join returns a configuration key made up of parts joined with the
// default delimiter for the global configuration object.
func Join(parts ...string) string {
	return strings.Join(parts, getGlobal().delimiter)
}

// Join returns a configuration settings key joined with the delimiter
// for the c config object.
func (c *Config) Join(parts ...string) string {
	return strings.Join(parts, c.delimiter)
}

// ConfigType returns the configuration type recorded for c.
func (c *Config) ConfigType() string {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.configType
}

// SetConfigType sets the configuration type used when reading configuration data.
func (c *Config) SetConfigType(t string) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	c.configType = t
	c.setConfigType(t)
}

// BindPFlag binds a pflag.Flag to a key in the configuration.
func (c *Config) BindPFlag(key string, flag *pflag.Flag) (err error) {
	return c.bindPFlag(key, flag)
}

// Sub returns a Config instance rooted at the key passed. If key does
// not exist then an empty config structure is returned, unlike viper
// which returns nil.
//
// Note that viper.Sub() does NOT merge defaults
func (c *Config) Sub(key string) *Config {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.sub(key)
}

// Set stores value at key in c, applying any supplied expansion options.
func Set[T any](c *Config, key string, value T, options ...ExpandOption) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	set(c, key, value, options...)
}

//
// Get functions
//

// Get returns the value associated with the key in the configuration
// structure c, applying the options given. The type T is the expected
// type of the value, which can be one of:
//
//   - bool
//   - int
//   - int64
//   - uint
//   - uint16
//   - float64
//   - string
//   - []string
//   - []byte
//   - map[string]any
//   - map[string]string
//   - map[string][]string
//   - []map[string]string
//   - time.Duration
//   - config.Secret
//
// Other types are returned as-is and the caller is expected to do any
// necessary type assertion. Other specific types may be added in the
// future.
//
// If the key is not set then the zero value for the type is returned,
// with maps and slices initialised to an empty value to avoid nil
// pointer panics in callers that expect a map or slice. If the option
// [`config.DefaultValue`] is used, then the type must be identical to
// T. If it is not, then the default value is the zero value for the
// type T.
func Get[T any](c *Config, key string, options ...ExpandOption) (value T) {
	// any PromoteFrom option changes the config and so needs the write
	// lock, which is only taken if there is something to promote
	c.promote(key, options...)

	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return get[T](c, key, options...)
}

// Lookup is similar to Get, but it also returns a boolean indicating
// whether the key was found in the configuration. If the key is not set
// or has been deleted, found will be false.
func Lookup[T any](c *Config, key string, options ...ExpandOption) (value T, found bool) {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return lookup[T](c, key, options...)
}

// Delete removes the key from the configuration by marking it as
// deleted. The key will be treated as not set by Get and Lookup
// functions.
func Delete(c *Config, key string) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	deleteKey(c, key)
}

// UnmarshalKey unmarshals the value associated with the key in the
// configuration structure c into the variable pointed to by rawVal,
// applying the options given. The type of rawVal must be a pointer to
// one of the supported types for Get, or a struct or slice of structs
// that can be unmarshalled by mapstructure with the DecodeHook of
// ExpandFieldsHook. If the type is not supported, then an error is
// returned.
//
// Unless the option `config.NoExpand` is used, then any string fields
// in the value will be expanded using the config.ExpandString function
// with the options given. This allows for dynamic values in the
// configuration file when unmarshalling into a struct or slice of
// structs.
func (c *Config) UnmarshalKey(key string, rawVal any, options ...ExpandOption) error {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	return c.unmarshalKey(key, rawVal, options...)
}

// SetKeyValuePairs takes a list of `key=value` pairs as strings and
// applies them to the config object. An item that is not of the form
// `key=value`, `key+=value` or `key+value` causes an error to be
// returned.
//
// If the separator is either `+=` or `+` then the given value is
// appended to any existing setting. If the value is starts with a dash
// then it is considered a command line option and is appended with a
// space separator, otherwise it is simply concatenated.
func (c *Config) SetKeyValuePairs(items ...string) (err error) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	return c.setKeyValuePairs(items...)
}

// NormalizeKey returns key with any deprecated "::" nested key
// delimiters replaced by ".", logging a warning once per key, for
// configurations that use "." as their delimiter. Other configurations
// and keys are returned unchanged. Use it on keys that come from users,
// such as command line arguments, before looking up, setting or
// deleting them.
func (c *Config) NormalizeKey(key string) string {
	return c.normalizeKey(key)
}

// MergeConfigMap merges vals into c, with values in vals taking precedence.
func (c *Config) MergeConfigMap(vals map[string]any) (err error) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	return c.mergeConfigMap(vals)
}

// AllKeys returns a slice of all the keys in the configuration,
// excluding any that have been marked as deleted. The keys are returned
// in sorted order.
func (c *Config) AllKeys() (keys []string) {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.allKeys()
}

// AllSettings returns a map of all the settings in the configuration,
// excluding any that have been marked as deleted. Only the top-level
// keys are returned, i.e. nested keys are not included and are in the
// value from the map.
//
// To return all the keys and values, use AllKeys to get the keys and
// then Get to get the values for each key.
//
// Values are not expanded when retrieved using this function.
func (c *Config) AllSettings() (value map[string]any) {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.allSettings()
}

// SetEnvPrefix sets the prefix used when mapping environment variables
// to keys. This prefix will be prepended to all environment variable
// names when AutomaticEnv() is called and looking up configuration
// values. For example, if the prefix is set to "ITRS" and the key is
// "geneos_home", the environment variable "ITRS_GENEOS_HOME" will be
// used.
func (c *Config) SetEnvPrefix(prefix string) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	c.setEnvPrefix(prefix)
}

// AutomaticEnv enables lookup of environment variables for
// configuration keys.
func (c *Config) AutomaticEnv() {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	c.automaticEnv()
}

// BindEnv binds the named configuration key to environment variables.
// The first argument is the key in the configuration, and the subsequent
// arguments are the environment variable names to bind to that key. If
// no environment variable names are provided, it will default to using
// the prefix set by SetEnvPrefix followed by "_" and the key as the
// environment variable name.
func (c *Config) BindEnv(key string, envs ...string) (err error) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	return c.bindEnv(key, envs...)
}

// Default sets value as the fallback for key when no other source defines it.
func (c *Config) Default(key string, value any) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	c.setDefault(key, value)
}

// IsSet reports whether key is present in c or any configured source.
func (c *Config) IsSet(key string) (value bool) {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.isSet(key)
}

// ConfigFileUsed returns the path of the file most recently read by c, if any.
func (c *Config) ConfigFileUsed() (f string) {
	c.rwmutex.RLock()
	defer c.rwmutex.RUnlock()
	return c.configFileUsed()
}

// RegisterAlias makes alias refer to the same setting as key.
func (c *Config) RegisterAlias(alias, key string) {
	c.rwmutex.Lock()
	defer c.rwmutex.Unlock()
	c.registerAlias(alias, key)
}
