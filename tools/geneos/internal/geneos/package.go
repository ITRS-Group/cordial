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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
)

// list of platform in release package names
var platformSuffixList = []string{
	"el8",
	"el9",
	"el10",
}

// ReleaseDetails is a set of values for a release
type ReleaseDetails struct {
	Component string    `json:"Component"`
	Host      string    `json:"Host"`
	Version   string    `json:"Version"`
	Latest    bool      `json:"Latest,string"`
	Links     []string  `json:"Links,omitempty"`
	Instances int       `json:"Instances"`
	ModTime   time.Time `json:"LastModified"`
	Path      string    `json:"Path"`
}

// GetReleases returns a slice of PackageDetails containing all the
// directories Geneos packages directory on the given host. Symlinks in
// the packages directory are matches to any targets and unmatched
// symlinks are ignored.
//
// No validation is done on the contents, only that a directory exists.
func GetReleases(h *Host, ct *Component) (releases []*ReleaseDetails, err error) {
	var ok bool
	if ok, err = h.IsAvailable(); !ok {
		return
	}
	basedir := h.PathTo("packages", ct.String())
	ents, err := h.ReadDir(basedir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return
	}

	var links = make(map[string][]string)
	for _, dir := range ents {
		if dir.Type()&fs.ModeSymlink != 0 {
			if link, err := h.Readlink(h.Join(basedir, dir.Name())); err == nil {
				link = h.Clean(link)
				links[link] = append(links[link], dir.Name())
			}
		}
	}

	latest := ""
	versions, err := InstalledReleases(h, ct)
	if err != nil {
		// not found is ok, just return an empty slice
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return
	}
	if len(versions) > 0 {
		latest = versions[len(versions)-1]
	}

	// latest, _ := LatestInstalledVersion(h, ct, "")
	for _, ent := range ents {
		if ent.IsDir() && !IsStagingDir(ent.Name()) {
			info, err := ent.Info()
			if err != nil {
				// skip entries with errors
				log.Debug("skipping entry", slog.Any("error", err), slog.String("name", ent.Name()))
				continue
			}
			// usedBy := len(instance.Instances(h, ct, instance.FilterParameters("protected=true", "version="+ent.Name())))
			releases = append(releases, &ReleaseDetails{
				Component: ct.String(),
				Host:      h.String(),
				Version:   ent.Name(),
				Latest:    ent.Name() == latest,
				Links:     links[ent.Name()],
				ModTime:   info.ModTime().UTC(),
				Path:      h.Join(basedir, ent.Name()),
			})
		}
	}

	// sort by version, with any directories that are not versions
	// last, in name order
	slices.SortFunc(releases, func(a, b *ReleaseDetails) int {
		_, va := parseReleaseVersion(a.Version)
		_, vb := parseReleaseVersion(b.Version)
		switch {
		case va == nil && vb == nil:
			return strings.Compare(a.Version, b.Version)
		case va == nil:
			return 1
		case vb == nil:
			return -1
		}
		if c := CompareVersion(a.Version, b.Version); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})

	return releases, nil
}

// Install a Geneos software release. The destination host h and the
// component type ct must be given. options controls behaviour like
// local only and restarts of affected instances.
func Install(h *Host, ct *Component, options ...GeneosOption) (err error) {
	var archive io.ReadCloser
	var filename string
	var filesize int64

	log.Debug("installing release", slog.String("host", h.String()), slog.String("component", ct.String()))
	if h == ALL || ct == nil {
		return ErrInvalidArgs
	}

	if len(ct.PackageTypes) > 0 {
		opts := evalOptions(options...)
		var successes int
		var failures error
		for _, ct := range ct.PackageTypes {
			if err = Install(h, ct, options...); err != nil {
				log.Debug("error installing release", slog.Any("error", err), slog.String("host", h.String()), slog.String("component", ct.String()))
				if opts.sourceExplicit && errors.Is(err, fs.ErrExist) {
					successes++
					continue
				}
				if opts.sourceExplicit && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errArchiveMismatch) {
					return err
				}
				failures = errors.Join(failures, err)
			} else {
				successes++
			}
		}
		if opts.sourceExplicit && successes == 0 {
			return failures
		}
		return nil
	}

	options = append(options, Onto(h))
	opts := evalOptions(options...)
	if !opts.platformSet {
		// no explicit override, use the host's platform ID
		options = append(options, SetPlatformID(config.Get[string](h.Config, h.Config.Join("osinfo", "platform_id"))))
		opts = evalOptions(options...)
	}

	archive, filename, filesize, err = OpenArchive(h, ct, options...)
	if err != nil {
		err = withDownloadTimeoutHint(err)
		if errors.Is(err, fs.ErrExist) {
			ctFromFile, version, platform, _, _ := FilenameToComponentVersion(ct, filename)
			if platform != "" {
				version = version + "+" + platform
			}
			result := "installed"
			if opts.downloadonly {
				result = "downloaded"
			}
			fmt.Printf("%s release on %s %q already %s from %s\n", ctFromFile, h, version, result, filename)
			// log.Error("release already installed", slog.String("host", h.String()), slog.String("component", ctFromFile.String()), slog.String("version", version+platform), slog.String("source", filename))
			return
		}
		if errors.Is(err, fs.ErrNotExist) {
			if IsURL(opts.source) {
				return
			}
			log.Debug("not found", slog.String("component", ct.String()), slog.String("src", opts.source), slog.Bool("isdir", IsDir(opts.source)))
			if !opts.sourceExplicit && (opts.localOnly || (!opts.downloadonly && IsDir(opts.source))) {
				log.Debug("not found but local install only selected, skipping", slog.String("component", ct.String()), slog.String("src", opts.source))
				return nil
			}
		}
		return
	}
	defer archive.Close()

	if opts.downloadonly {
		switch filesize {
		case -1:
			fmt.Printf("%s archive already downloaded to %s\n", ct, filepath.Join(opts.source, filename))
		case archiveCopiedFromCache:
			fmt.Printf("%s archive copied from the download cache to %s, not downloaded again\n", ct, filepath.Join(opts.source, filename))
		}
		return
	}

	if _, err := unarchive(h, ct, archive, filename, filesize, options...); err != nil {
		if errors.Is(err, fs.ErrExist) {
			ctFromFile, version, platform, _, _ := FilenameToComponentVersion(ct, filename)
			if platform != "" {
				version = version + "+" + platform
			}
			fmt.Printf("%s release on %s %q already installed from %s\n", ctFromFile, h, version, filename)
			// log.Error("release already installed", slog.String("host", h.String()), slog.String("component", ctFromFile.String()), slog.String("version", version+platform), slog.String("source", filename))
			if opts.doupdate {
				return Update(h, ct, options...)
			}
		}
		return err
	}

	if opts.doupdate {
		return Update(h, ct, options...)
	}
	return
}

// CheckBasename checks if a base release exists and is either a
// directory orlinked to a directory, returning true if it does. It does
// not check for the result pointing to a valid package installation.
//
// The basename defaults to `active_prod` unless option
// geneos.Basename() is passed. No other options are supported.
func CheckBasename(h *Host, ct *Component, options ...GeneosOption) (exists bool, err error) {
	if h == ALL || ct == nil {
		return false, ErrInvalidArgs
	}

	if len(ct.PackageTypes) > 0 {
		for _, ct := range ct.PackageTypes {
			exists, err = CheckBasename(h, ct, options...)
			if err != nil {
				log.Debug("error checking basename", slog.Any("error", err), slog.String("host", h.String()), slog.String("component", ct.String()))
				return
			}
			if exists {
				return
			}
		}
		return
	}

	opts := evalOptions(options...)

	basedir := h.PathTo("packages", ct.String())
	basepath := h.Join(basedir, opts.basename)

	exists = false
	if _, err = h.Stat(basepath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return
	}

	// follow any link to make sure the result is a directory
	st, err := h.Stat(basepath)
	if err != nil {
		err = nil
		return
	}

	if st.IsDir() {
		exists = true
	}

	return
}

// Update will check and update the base link given in the options. If
// the base link exists then the force option must be used to update it,
// otherwise it is created as expected. When called from unarchive()
// this allows new installs to work without explicitly calling update.
//
// If h or ct are wildcards (ALL or nil) then hosts and components that
// have no matching release are skipped without error, otherwise a
// missing release is an error. All other errors are joined and returned
// after all the hosts and components have been processed.
func Update(h *Host, ct *Component, options ...GeneosOption) (err error) {
	wildcard := h == nil || h == ALL || ct == nil

	// failures are returned together, after trying all of them
	for h := range h.OrList() {
		for ct := range ct.OrList() {
			if uerr := update(h, ct, options...); uerr != nil {
				if wildcard && errors.Is(uerr, os.ErrNotExist) {
					continue
				}
				err = errors.Join(err, uerr)
			}
		}
	}

	return
}

// update is the core function and must be called with non-wild ct and
// host
func update(h *Host, ct *Component, options ...GeneosOption) (err error) {
	if ct == nil || h == ALL {
		return ErrInvalidArgs
	}

	// update each associated package type for a parent component. It is
	// only an error if none of the package types could be updated.
	if len(ct.PackageTypes) > 0 {
		var updated int
		var errs, hard []error
		for _, ct := range ct.PackageTypes {
			if err := Update(h, ct, options...); err != nil {
				log.Debug("error updating package", slog.Any("error", err), slog.String("host", h.String()), slog.String("component", ct.String()))
				errs = append(errs, err)
				if !errors.Is(err, os.ErrNotExist) {
					hard = append(hard, fmt.Errorf("error updating %s package on %s: %w", ct, h, err))
				}
				continue
			}
			updated++
		}
		if updated == 0 {
			return errors.Join(errs...)
		}
		// a package type that is not installed is fine as long as one
		// of the others was updated
		return errors.Join(hard...)
	}

	// from here hosts and component types must be specified

	opts := evalOptions(options...)

	if opts.version == "" {
		opts.version = "latest"
	}

	originalVersion := opts.version

	log.Debug("checking and updating", slog.String("component", ct.String()), slog.String("host", h.String()), slog.String("basename", opts.basename), slog.String("version", opts.version))

	basedir := h.PathTo("packages", ct.String()) // use the actual ct not the parent, if there is one
	basepath := h.Join(basedir, opts.basename)

	if opts.version == "latest" {
		opts.version = ""
	}

	version := ""
	versions, err := InstalledReleases(h, ct)
	if err != nil {
		// not found is ok, just return an empty slice
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return
	}
	versions = slices.DeleteFunc(versions, func(version string) bool { return !strings.HasPrefix(version, opts.version) })
	if opts.variant != "" {
		versions = slices.DeleteFunc(versions, func(version string) bool { return !strings.HasSuffix(version, "+"+opts.variant) })
	}
	if supported, want, explicit := opts.jreChoice(ct); supported {
		// as for local archives, an explicit choice limits the versions
		// and otherwise the default is a preference, but only where
		// both are installed for the same release
		versions = slices.DeleteFunc(versions, func(v string) bool {
			if installedJRE(v) == want {
				return false
			}
			if explicit {
				return true
			}
			return slices.ContainsFunc(versions, func(o string) bool {
				return installedJRE(o) == want && CompareVersion(o, v) == 0 && platformOf(o) == platformOf(v)
			})
		})
	}
	if len(versions) > 0 {
		version = versions[len(versions)-1]
	}

	if version == "" {
		if opts.variant != "" {
			originalVersion += "+" + opts.variant
		}
		return fmt.Errorf("%s version %q on %s: %w", ct, originalVersion, h, os.ErrNotExist)
	}

	// does the version directory exist?
	existing, err := h.Readlink(basepath)
	if err != nil {
		log.Debug("cannot read link for existing version", slog.Any("error", err), slog.String("basepath", basepath))
	}

	// before removing existing link, check there is something to link to
	if _, err = h.Stat(h.Join(basedir, version)); err != nil {
		return fmt.Errorf("cannot update %s on %s using filter %q: %w", ct, h, opts.version, os.ErrNotExist)
	}

	// if we get here from a package install then that will have already
	// been filtered for "force" in the caller
	if existing == version {
		log.Debug("release already installed", slog.String("host", h.String()), slog.String("component", ct.String()), slog.String("basename", opts.basename), slog.String("version", version))
		// fmt.Printf("%s release on %s %q already %q\n", ct, h, opts.basename, version)
		return nil
	}

	var restarted []Instance
	var stopErrs error
	if opts.start != nil && opts.stop != nil {
		for _, c := range opts.restart {
			// only stop selected instances using components on the host we are working on
			if c.Host() != h {
				continue
			}
			// check for plain type or package type
			if c.Type() != ct && config.Get[string](c.Config(), "pkgtype") != ct.String() {
				continue
			}
			if stopErr := opts.stop(c, opts.override); stopErr == nil {
				// only restart instances that we stopped, regardless of success of install/update
				restarted = append(restarted, c)
				defer func() {
					if startErr := opts.start(c); startErr != nil {
						err = errors.Join(err, fmt.Errorf("restarting %s: %w", c, startErr))
					}
				}()
			} else if !errors.Is(stopErr, os.ErrProcessDone) {
				stopErrs = errors.Join(stopErrs, fmt.Errorf("stopping %s: %w", c, stopErr))
			}
		}
	}

	if err := h.Remove(basepath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := h.Symlink(version, basepath); err != nil {
		return err
	}
	for _, c := range restarted {
		c.AuditEvent("action/update", nil, slog.String("version", version), slog.String("base", opts.basename))
	}
	fmt.Printf("%s release on %s %q updated to %s\n", ct, h, h.Base(basepath), version)
	return stopErrs
}

// platformOf returns the platform part of an installed version name,
// e.g. `el9` for `7.13.0+el9.jre`, ignoring any JRE marker
func platformOf(version string) string {
	_, meta, _ := strings.Cut(version, "+")
	var parts []string
	for _, p := range strings.Split(meta, ".") {
		if p != "jre" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ".")
}
