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

package geneos

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
)

// rpmLastEL8 is the last release with an EL8 specific RPM. Later
// releases have a generic RPM that also covers RHEL 8.
const rpmLastEL8 = "7.11.1"

// rpmFirstJRE is the first release with Netprobe packages that bundle a
// JRE.
const rpmFirstJRE = "7.13.0"

// fullVersionRE matches a full MAJOR.MINOR.PATCH release version.
var fullVersionRE = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// RPMSupported returns true if RPM packages are published for component
// ct, which are the Netprobes.
func RPMSupported(ct *Component) bool {
	return ct != nil && ct.DownloadInfix != "" && strings.HasPrefix(ct.DownloadInfix, "netprobe-")
}

// openRemoteRPM requests the RPM package for component ct from the
// ITRS download site.
//
// The download site searches for its `title` parameter as a substring
// of the file names and returns the newest match, so the exact file
// name is requested, built from the options. For `latest`, or a
// partial version, the release version is first taken from the name of
// the matching archive.
func openRemoteRPM(ct *Component, opts *geneosOptions) (source string, resp *http.Response, err error) {
	if !RPMSupported(ct) {
		return "", nil, fmt.Errorf("%w: RPM packages are only published for the netprobe and minimal types, not %s", ErrInvalidArgs, ct)
	}
	osname, arch := opts.targetOSArch()
	if osname != "linux" || arch != "x64" {
		return "", nil, fmt.Errorf("%w: RPM packages are only published for linux on amd64, not %s on %s", ErrInvalidArgs, osname, arch)
	}
	platform := getPlatformId(opts.platformId)

	version := opts.version
	if !fullVersionRE.MatchString(version) {
		// find the release that `latest` or a partial version selects
		// from the name of its archive. The search for an archive with
		// a version cannot include a platform, and the search for the
		// latest one can return an archive for another platform, so
		// only the version is used.
		generic := *opts
		generic.platformId = ""
		var archive string
		if archive, err = remoteArchiveName(ct, &generic); err != nil {
			return
		}
		if _, version, _, _, err = FilenameToComponentVersion(ct, archive); err != nil {
			return
		}
		log.Debug("RPM release version", slog.String("archive", archive), slog.String("version", version))
	}

	names, err := rpmNames(ct, opts, version, platform)
	if err != nil {
		return
	}

	for idx, name := range names {
		if resp != nil {
			resp.Body.Close()
		}
		source, resp, err = openRemoteDefaultArchive(ct, opts, name)
		if err != nil {
			return
		}
		if resp == nil || resp.StatusCode < 300 {
			return
		}
		if resp.StatusCode != http.StatusNotFound {
			return
		}
		log.Debug("RPM not found", slog.String("name", name), slog.Int("choice", idx+1))
	}
	if resp != nil {
		resp.Body.Close()
	}
	return "", nil, fmt.Errorf("no %s RPM package %s on the download site: %w", ct, strings.Join(names, " or "), fs.ErrNotExist)
}

// rpmNames returns the RPM file names to request, in order, for a full
// version and platform, following the JRE choice in opts.
func rpmNames(ct *Component, opts *geneosOptions, version, platform string) (names []string, err error) {
	if err = checkRPMPlatform(version, platform); err != nil {
		return
	}
	_, want, explicit := opts.jreChoice(ct)
	if CompareVersion(version, rpmFirstJRE) < 0 {
		if want && explicit {
			return nil, fmt.Errorf("%w: there are no RPM packages with a JRE before %s", ErrInvalidArgs, rpmFirstJRE)
		}
		want, explicit = false, true
	}

	name := func(jre bool) string {
		n := "geneos-" + ct.DownloadInfix
		if jre {
			n += "-jre"
		}
		n += "-" + version
		if platform != "" {
			n += "-" + platform
		}
		return n + "-linux-x64.rpm"
	}
	names = append(names, name(want))
	if !explicit {
		// the default is not a requirement, so fall back to the other
		names = append(names, name(!want))
	}
	return
}

// checkRPMPlatform returns an error for a platform that has no RPM
// package for the release version.
func checkRPMPlatform(version, platform string) error {
	if platform == "el8" && CompareVersion(version, rpmLastEL8) > 0 {
		return fmt.Errorf("%w: there is no el8 RPM package after %s, the generic package (use `--platform none`) also supports RHEL 8", ErrInvalidArgs, rpmLastEL8)
	}
	return nil
}

// remoteArchiveName returns the file name of the release archive that
// the options select for component ct, without downloading it.
func remoteArchiveName(ct *Component, opts *geneosOptions) (filename string, err error) {
	source, resp, err := openRemoteDefaultArchive(ct, opts, "")
	if err != nil {
		return
	}
	if source, resp, err = selectJRE(ct, opts, source, resp); err != nil {
		return
	}
	if resp == nil {
		return "", fmt.Errorf("no download source available for %s: %w", ct, ErrInvalidArgs)
	}
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		if resp.StatusCode == http.StatusNotFound {
			return "", fmt.Errorf("cannot find %s release that matches version %s: %w", ct, opts.version, fs.ErrNotExist)
		}
		return "", fmt.Errorf("cannot access %s release at %q version %s: %s", ct, source, opts.version, resp.Status)
	}
	return FilenameFromHTTPResp(resp, resp.Request.URL)
}
