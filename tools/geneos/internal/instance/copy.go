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
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

// Copy copies the instance named source to destination for
// component type ct. If the move argument is true then the source is
// deleted after the copy.
//
// Both source and destination can include host labels as well as being
// only host labels to indicate all instances of type ct on that host.
// If source is in the form `@host` then destination must also be a host
// - and different - or the function returns an error, but is it valid
// to have a specific source and a destination of only `@host` and then
// the name of the instance is used, as with file system operations on
// files and directories normally.
//
// If ct is nil that all component types are considered
func Copy(ct *geneos.Component, source, destination string, options ...CopyOption) (err error) {
	var stopped, done bool
	if source == destination {
		return fmt.Errorf("%w: source and destination must have different names and/or locations", geneos.ErrInvalidArgs)
	}

	log.Debug("copying", slog.String("component", ct.String()), slog.String("source", source), slog.String("destination", destination))

	opts := evalCopyOptions(options...)

	if strings.HasPrefix(source, "@") {
		if !strings.HasPrefix(destination, "@") {
			return fmt.Errorf("%w: destination must be a host when source is a host", geneos.ErrInvalidArgs)
		}
		sHostName := source[1:]      // strings.TrimPrefix(source, "@")
		dHostName := destination[1:] // strings.TrimPrefix(destination, "@")
		if sHostName == dHostName {
			return fmt.Errorf("%w: src and destination host must be different", geneos.ErrInvalidArgs)
		}
		sHost := geneos.GetHost(sHostName)
		if !sHost.Exists() {
			return fmt.Errorf("%w: source host %q not found", host.ErrNotExist, sHostName)
		}
		dHost := geneos.GetHost(dHostName)
		if !dHost.Exists() {
			return fmt.Errorf("%w: destination host %q not found", host.ErrNotExist, dHostName)
		}
		// they both exist, now loop through all instances on src and try to move/copy
		for _, name := range AllInstanceNames(sHost, ct) {
			if copyErr := Copy(ct, name, destination, options...); copyErr != nil {
				fmt.Fprintf(os.Stderr, "%s: %s\n", name, copyErr)
				err = responses.ErrReported
			}
		}
		return err
	}

	if ct == nil {
		var copied bool
		var errs []error
		for ct := range ct.OrList() {
			if err = Copy(ct, source, destination, options...); err != nil {
				log.Debug("error copying", slog.Any("error", err), slog.String("component", ct.String()), slog.String("src", source), slog.String("destination", destination))
				if errors.Is(err, host.ErrNotExist) {
					return
				}
				// a source that is not of this type is not a failure
				if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, geneos.ErrNotExist) {
					errs = append(errs, err)
				}
				continue
			}
			copied = true
		}
		if copied {
			return nil
		}
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		return fmt.Errorf("%w: %q", geneos.ErrNotExist, source)
	}

	src, err := Get(ct, source)
	if err != nil {
		return fmt.Errorf("%w: %q %q", err, ct, source)
	}

	if opts.move {
		if err = CheckProtected(src, opts.allowProtected); err != nil {
			return fmt.Errorf("%s: %w", src, err)
		}
	}

	if resp := Migrate(src); resp.Err != nil {
		return fmt.Errorf("%s %s cannot be migrated to new configuration format", ct, source)
	}

	// if destination is just a host, tack the src prefix on to the start
	// let further calls check for syntax and validity
	if strings.HasPrefix(destination, "@") {
		destination = src.Name() + destination
	}

	dHost, _, _ := ParseName(destination, geneos.LOCAL)
	if !dHost.Exists() {
		return fmt.Errorf("%w: destination host for %q not found", host.ErrNotExist, destination)
	}

	log.Debug("checking", slog.Any("destination", destination))
	dst, err := Get(ct, destination)
	if err == nil && !dst.Loaded().IsZero() {
		return fmt.Errorf("%s already exists", dst)
	}
	log.Debug("destination does not already exist")
	// otherwise carry on
	if dst != nil {
		dst.Unload()
	}

	// copy into the canonical instance directory, which must not already
	// exist, so a failure never removes or merges with existing data
	_, _, dName := ParseName(destination, geneos.LOCAL)
	dstHome := dHost.Join(ct.InstancesDir(dHost), dName)
	if _, err = dHost.Stat(dstHome); err == nil {
		return fmt.Errorf("%s: destination directory %q already exists", destination, dstHome)
	}

	if opts.move {
		if IsRunning(src) {
			if err = Stop(src, WithStopForce(true)); err == nil {
				stopped = true
				// defer a call to restart the original if not "done"
				defer func(i geneos.Instance) {
					if !done {
						Start(i)
					}
				}(src)
			} else {
				return fmt.Errorf("cannot stop %s", source)
			}
		}
	}

	// do a dance here to deep copy-ish the dst
	newdst := src.Type().New(destination)
	if isNilInstance(newdst) {
		return fmt.Errorf("%w: cannot create instance %q", geneos.ErrInvalidArgs, destination)
	}
	ncf := newdst.Config()

	// copy over settings from source
	ncf.MergeConfigMap(src.Config().AllSettings())
	// set the port to zero so that subsequent test for valid ports
	// doesn't match this one
	config.Set(ncf, "port", 0)

	// set override parameters here
	ncf.SetKeyValuePairs(opts.params...)

	// delete one or the other, depending, after finishing other ops.
	// registered before copying so a partial copy is also removed
	defer func(srcname string, srcrem *geneos.Host, srchome string, dst geneos.Instance) {
		if done {
			if opts.move {
				// once we are done, try to delete old instance
				log.Debug("removing old instance", slog.String("instance", srcname))
				srcrem.RemoveAll(srchome)
				ResetHome(src)
				src.Unload()
				fmt.Println(srcname, "moved to", dst)
			} else {
				fmt.Println(srcname, "copied to", destination)
			}
		} else {
			// remove new instance
			log.Debug("removing new instance", slog.String("directory", dstHome))
			dHost.RemoveAll(dstHome)
			ResetHome(newdst)
		}
	}(src.String(), src.Host(), src.Home(), dst)

	// the destination directory is created below
	defer ResetHome(newdst)

	// copy directory
	if err = host.CopyAll(src.Host(), src.Home(), dHost, dstHome); err != nil {
		log.Debug("error copying directory", slog.Any("error", err))
		return
	}

	// XXX update *Home manually, as it's not just the prefix
	config.Set(ncf, "home", dstHome)

	// only set a new port if not set through command line parameters
	if config.Get[uint16](ncf, "port") == 0 {
		if src.Host() == dHost {
			if !opts.move {
				config.Set(ncf, "port", NextFreePort(dHost, dst.Type()))
			} else {
				config.Set(ncf, "port", config.Get[uint16](src.Config(), "port"))
			}
		} else {
			sPort := config.Get[uint16](src.Config(), "port")
			dPortsInUse := GetAllPorts(dHost)
			if _, ok := dPortsInUse[sPort]; ok {
				log.Debug("found port in use", slog.Int("port", int(sPort)))
				config.Set(ncf, "port", NextFreePort(dHost, dst.Type()))
			} else {
				config.Set(ncf, "port", config.Get[uint16](src.Config(), "port"))
			}
		}
	}

	config.Set(ncf, "name", dName)

	if keyfile, ok := config.Lookup[string](ncf, "keyfile", config.NoExpand()); ok {
		config.Set(ncf, "keyfile", keyfile, config.Replace("home"))
	}
	if prevkeyfile, ok := config.Lookup[string](ncf, "prevkeyfile", config.NoExpand()); ok {
		config.Set(ncf, "prevkeyfile", prevkeyfile, config.Replace("home"))
	}

	// config changes don't matter until writing config succeeds
	log.Debug("writing config", slog.Any("config", ncf.AllSettings()))
	if resp := Write(newdst); resp.Err != nil {
		log.Debug("error writing config", slog.Any("error", resp.Err))
		return resp.Err
	}

	done = true

	// now a full clean on the destination
	if err = Clean(newdst, FullClean(true)); err != nil {
		return
	}

	if stopped {
		return Start(newdst)
	}
	return nil
}

type copyOptions struct {
	move           bool
	allowProtected bool
	params         []string
}

func evalCopyOptions(options ...CopyOption) (co *copyOptions) {
	co = &copyOptions{}

	for _, opt := range options {
		opt(co)
	}
	return
}

// CopyOption TODO: Describe its purpose and intended use.
type CopyOption func(*copyOptions)

// Move tells Copy to remove the source instance(s) after the copy.
func Move() CopyOption {
	return func(co *copyOptions) {
		co.move = true
	}
}

// AllowProtected allows a protected instance to be moved
func AllowProtected(allow bool) CopyOption {
	return func(co *copyOptions) {
		co.allowProtected = allow
	}
}

// Params add key=value parameters to the copied/moved destination,
// overriding the values of the source. Currently only supports plain
// paramaters, not structured ones like environments.
func Params(p ...string) CopyOption {
	return func(co *copyOptions) {
		co.params = append(co.params, p...)
	}
}
