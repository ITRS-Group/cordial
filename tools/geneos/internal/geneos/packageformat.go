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
	"slices"
	"strings"
)

// packageFormat describes a Netprobe package format, other than the
// release archive, that can be downloaded but not installed.
type packageFormat struct {
	label     string // for messages, e.g. "RPM package"
	os        string // the only operating system the format is for
	suffix    string // file name suffix, after `-OS-x64`
	platforms bool   // a Linux platform ID can be in the file name
	first     string // the first release in this format, if not all
}

// packageFormats are the formats that can be given to PackageFormat,
// other than the release archive. They are published for the Netprobes
// on x64 only.
var packageFormats = map[string]packageFormat{
	"rpm":   {label: "RPM package", os: "linux", suffix: ".rpm", platforms: true},
	"setup": {label: "Windows setup package", os: "windows", suffix: ".setup.zip", first: "7.13.0"},
}

// PackageFormats returns the names of the package formats, other than
// the release archive, in sorted order.
func PackageFormats() []string {
	return slices.Sorted(func(yield func(string) bool) {
		for f := range packageFormats {
			if !yield(f) {
				return
			}
		}
	})
}

// PackageFormatOS returns the operating system that the package format
// is published for, or an empty string for the release archive, which
// is published for all.
func PackageFormatOS(format string) string {
	return packageFormats[normalisePackageFormat(format)].os
}

// normalisePackageFormat returns the format name used internally, with
// an empty string for the release archive.
func normalisePackageFormat(format string) string {
	switch format {
	case "archive", "tar.gz", "zip":
		return ""
	case "setup.zip":
		return "setup"
	}
	return format
}

// rpmLastEL8 is the last release with an EL8 specific RPM. Later
// releases have a generic RPM that also covers RHEL 8.
const rpmLastEL8 = "7.11.1"

// firstJRE is the first release with Netprobe packages that bundle a
// JRE.
const firstJRE = "7.13.0"

// fullVersionRE matches a full MAJOR.MINOR.PATCH release version.
var fullVersionRE = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// NetprobePackage returns true if component ct is a Netprobe, which
// are the only types published in the formats other than the release
// archive.
func NetprobePackage(ct *Component) bool {
	return ct != nil && strings.HasPrefix(ct.DownloadInfix, "netprobe-")
}

// openRemotePackage requests the package in the format named in opts
// for component ct from the ITRS download site.
//
// The download site searches for its `title` parameter as a substring
// of the file names and returns the newest match, so the exact file
// name is requested, built from the options. For `latest`, or a
// partial version, the release version is first taken from the name of
// the matching archive.
func openRemotePackage(ct *Component, opts *geneosOptions) (source string, resp *http.Response, err error) {
	f, ok := packageFormats[opts.format]
	if !ok {
		return "", nil, fmt.Errorf("%w: unknown package format %q", ErrInvalidArgs, opts.format)
	}
	if !NetprobePackage(ct) {
		return "", nil, fmt.Errorf("%w: %ss are only published for the netprobe and minimal types, not %s", ErrInvalidArgs, f.label, ct)
	}
	osname, arch := opts.targetOSArch()
	if osname != f.os || arch != "x64" {
		return "", nil, fmt.Errorf("%w: %ss are only published for %s on amd64, not %s on %s", ErrInvalidArgs, f.label, f.os, osname, arch)
	}
	platform := getPlatformId(opts.platformId)
	if platform != "" && !f.platforms {
		return "", nil, fmt.Errorf("%w: %ss are not published for a platform, use `--platform none` or leave it out", ErrInvalidArgs, f.label)
	}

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
		log.Debug("package release version", slog.String("archive", archive), slog.String("version", version))
	}

	names, err := packageNames(ct, opts, f, version, platform)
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
		log.Debug("package not found", slog.String("name", name), slog.Int("choice", idx+1))
	}
	if resp != nil {
		resp.Body.Close()
	}
	return "", nil, fmt.Errorf("no %s %s %s on the download site: %w", ct, f.label, strings.Join(names, " or "), fs.ErrNotExist)
}

// packageNames returns the file names to request, in order, for a full
// version and platform in format f, following the JRE choice in opts.
func packageNames(ct *Component, opts *geneosOptions, f packageFormat, version, platform string) (names []string, err error) {
	if f.first != "" && CompareVersion(version, f.first) < 0 {
		return nil, fmt.Errorf("%w: there are no %ss before %s", ErrInvalidArgs, f.label, f.first)
	}
	if f.platforms && platform == "el8" && CompareVersion(version, rpmLastEL8) > 0 {
		return nil, fmt.Errorf("%w: there is no el8 %s after %s, the generic package (use `--platform none`) also supports RHEL 8", ErrInvalidArgs, f.label, rpmLastEL8)
	}
	_, want, explicit := opts.jreChoice(ct)
	if CompareVersion(version, firstJRE) < 0 {
		if want && explicit {
			return nil, fmt.Errorf("%w: there are no %ss with a JRE before %s", ErrInvalidArgs, f.label, firstJRE)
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
		return n + "-" + f.os + "-x64" + f.suffix
	}
	names = append(names, name(want))
	if !explicit {
		// the default is not a requirement, so fall back to the other
		names = append(names, name(!want))
	}
	return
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
