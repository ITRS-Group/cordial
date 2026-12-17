/*
Copyright © 2026 ITRS Group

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

package profile

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/itrs-group/cordial/pkg/config"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// ComponentSettings are the settings of a profile entry that apply to
// the component directory of the entry's type, shared by all instances
// of that type, and not to the instance itself.
//
// The component directory is the one two levels above an instance's
// working directory, for example `gateway` for a Gateway or `netprobe`
// for a Minimal Netprobe.
type ComponentSettings struct {
	// Imports is a list of `DEST=SOURCE` entries, as for `geneos
	// import`, with each DEST a path in a subdirectory of the component
	// directory.
	Imports []string `yaml:"imports,omitempty"`
}

// componentImport is one file or directory to import into a component
// directory, with the profile entry that asked for it.
type componentImport struct {
	root   string // component directory
	dest   string // cleaned destination relative to root
	item   string // the expanded `[DEST=]SOURCE` entry
	source string // the expanded SOURCE
	entry  string // the profile entry, for messages
}

// ImportComponentFiles imports the files listed under `component.imports`
// in every entry of profile name into the component directories on
// host h.
//
// All the entries are checked before any file is imported. An entry
// that repeats the destination and source of another is imported only
// once. Two entries that give the same destination with different
// sources are an error, as is a destination that is not a descending
// relative path in a subdirectory of the component directory, or that
// is inside a directory of instances.
//
// A destination that already has the same contents is left alone. One
// with different contents is replaced and the old file is kept with a
// timestamped `.old` suffix, as for `geneos import`.
func ImportComponentFiles(h *geneos.Host, pf *config.Config, name string) error {
	imports, err := componentImports(h, pf, name)
	if err != nil {
		return err
	}
	for _, ci := range imports {
		if _, _, err := geneos.ImportSource(h, ci.root, ci.item); err != nil && !errors.Is(err, geneos.ErrExists) {
			return fmt.Errorf("profile %q: %s: import %q to %s: %w", name, ci.entry, ci.source, h.Join(ci.root, ci.dest), err)
		}
	}
	return nil
}

// componentImports returns the component directory imports of profile
// name, without duplicates, in profile order.
func componentImports(h *geneos.Host, pf *config.Config, name string) (imports []componentImport, err error) {
	profileKey := pf.Join("profiles", name)
	components, _ := config.Lookup[map[string]any](pf, profileKey, config.NoExpand())
	lookup := CommonLookups(h)

	seen := map[string]componentImport{}
	for _, key := range slices.Sorted(maps.Keys(components)) {
		if strings.HasPrefix(key, "_") {
			continue
		}
		ct := geneos.ParseComponent(key)
		if ct == nil {
			return nil, fmt.Errorf("profile %q contains an unknown component type %q", name, key)
		}

		// entries that cannot be read are reported when the component
		// is applied, as they are without any imports
		var commons []Common
		if err := pf.UnmarshalKey(pf.Join(profileKey, key), &commons, config.NoExpand()); err != nil {
			log.Debug("skipping component imports, cannot read entries", slog.String("profile", name), slog.String("component", key), slog.Any("error", err))
			continue
		}

		root := h.PathTo(ct)
		for idx, common := range commons {
			if len(common.Component.Imports) == 0 {
				continue
			}
			entry := fmt.Sprintf("%s entry %d", key, idx+1)
			if n := ExpandInstanceName(pf, name, key, common.Name, lookup); n != "" {
				entry = fmt.Sprintf("%s %q", key, n)
			}

			for _, item := range pf.ExpandStringSlice(common.Component.Imports) {
				dest, source, err := componentImportDest(item)
				if err != nil {
					return nil, fmt.Errorf("profile %q: %s: component import %q: %w", name, entry, item, err)
				}
				if instancesDir(dest) {
					return nil, fmt.Errorf("profile %q: %s: component import %q: %w: destination %q is inside a directory of instances", name, entry, item, geneos.ErrInvalidArgs, dest)
				}

				target := h.Join(root, dest)
				if prev, ok := seen[target]; ok {
					if prev.source == source {
						continue
					}
					return nil, fmt.Errorf("profile %q: %w: %s imports %q and %s imports %q to the same file %s", name, geneos.ErrInvalidArgs, prev.entry, prev.source, entry, source, target)
				}
				ci := componentImport{root: root, dest: dest, item: item, source: source, entry: entry}
				seen[target] = ci
				imports = append(imports, ci)
			}
		}
	}
	return
}

// componentImportDest splits item into a cleaned destination, relative
// to the component directory, and the source. A DEST is required and
// must name a subdirectory, so that no file is written to the component
// directory itself. With a DEST ending in `/` the base name of the
// source is used in that directory, as `geneos import` does.
func componentImportDest(item string) (dest, source string, err error) {
	d, s, ok := strings.Cut(item, "=")
	if !ok || strings.Contains(d, "://") || d == "" {
		return "", "", fmt.Errorf("%w: a destination directory is required, as DIR/=SOURCE or DIR/FILE=SOURCE", geneos.ErrInvalidArgs)
	}
	dest, source = d, s
	if source == "" {
		return "", "", fmt.Errorf("%w: empty source", geneos.ErrInvalidArgs)
	}

	if strings.HasSuffix(dest, "/") {
		dest += sourceBase(source)
	}
	if dest, err = geneos.CleanRelativePath(dest); err != nil || dest == "." {
		return "", "", fmt.Errorf("%w: destination must be a descending relative path", geneos.ErrInvalidArgs)
	}
	if !strings.Contains(dest, "/") {
		return "", "", fmt.Errorf("%w: destination %q must be in a subdirectory of the component directory", geneos.ErrInvalidArgs, dest)
	}
	return
}

// sourceBase returns the last element of a source path or URL.
func sourceBase(source string) string {
	if u, err := url.Parse(source); err == nil && u.Scheme != "" && u.Host != "" {
		source = u.Path
	}
	return path.Base(strings.TrimSuffix(strings.ReplaceAll(source, "\\", "/"), "/"))
}

// instancesDir reports whether dest is in a directory of instances,
// such as `gateways` or `minimals`.
func instancesDir(dest string) bool {
	first, _, _ := strings.Cut(dest, "/")
	plural, ok := strings.CutSuffix(first, "s")
	return ok && geneos.ParseComponent(plural) != nil
}
