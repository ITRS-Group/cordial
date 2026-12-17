package geneos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
)

// openRemoteArchive locates and opens a remote software archive file
// using the Geneos download conventions. It returns the underlying
// filename and the archives as a http.Response object.
//
// GeneosOptions supported are PlatformID, UseNexus, UseSnapshots,
// Version, Username and Password. PlatformID and Version cannot be set
// at the same time.
func openRemoteArchive(ct *Component, options ...GeneosOption) (filename string, resp *http.Response, err error) {
	var source string

	opts := evalOptions(options...)

	switch {
	case opts.format != "":
		if opts.downloadtype == "nexus" {
			return "", nil, fmt.Errorf("%w: %s packages are only downloaded from the ITRS download site, not Nexus", ErrInvalidArgs, opts.format)
		}
		if source, resp, err = openRemotePackage(ct, opts); err != nil {
			return
		}

	case opts.downloadtype == "nexus":
		source, resp, err = openRemoteNexusArchive(ct, opts)
		if err != nil {
			return
		}

	default:
		source, resp, err = openRemoteDefaultArchive(ct, opts, "")
		if err != nil {
			return
		}
		source, resp, err = selectJRE(ct, opts, source, resp)
		if err != nil {
			return
		}
	}

	if resp == nil {
		err = fmt.Errorf("no download source available for %s: %w", ct, ErrInvalidArgs)
		return
	}

	// process both nexus and resources status codes below
	if resp.StatusCode > 299 {
		resp.Body.Close()
		switch resp.StatusCode {
		case 404:
			fmt.Printf("cannot find %s package that matches version %s\n", ct, opts.version)
			err = fs.ErrNotExist
		default:
			err = fmt.Errorf("cannot access %s package at %q version %s: %s", ct, source, opts.version, resp.Status)
		}
		return
	}

	filename, err = FilenameFromHTTPResp(resp, resp.Request.URL)
	if err != nil {
		resp.Body.Close()
		return "", nil, err
	}

	log.Debug("download check for versions", slog.String("component", ct.String()), slog.String("version", opts.version), slog.String("filename", filename), slog.Int64("contentLength", resp.ContentLength))
	return
}

// selectJRE checks the archive in resp, as returned by the download
// site, against the JRE choice in opts for components with packages
// both with and without a bundled JRE. The download site searches for
// the title as a substring of the file name and returns the newest
// match, which is the JRE package if there is one, so if a package
// without a JRE is wanted then a second request is made for the
// matching file name, without the JRE marker. If an explicit choice for
// a JRE cannot be met then it is an error. resp is returned as-is if it
// is not a successful response or the component has no JRE choice.
func selectJRE(ct *Component, opts *geneosOptions, source string, resp *http.Response) (string, *http.Response, error) {
	supported, want, explicit := opts.jreChoice(ct)
	if !supported || ct.DownloadParams != nil || resp == nil || resp.StatusCode > 299 {
		return source, resp, nil
	}

	filename, err := FilenameFromHTTPResp(resp, resp.Request.URL)
	if err != nil {
		resp.Body.Close()
		return "", nil, err
	}
	if archiveHasJRE(filename) == want {
		return source, resp, nil
	}

	if want {
		// the site returns the JRE package first if there is one
		resp.Body.Close()
		if explicit {
			fmt.Printf("cannot find %s package with a JRE that matches version %s\n", ct, opts.version)
			return "", nil, fs.ErrNotExist
		}
		// not a default we can meet, so use what we have
		return openRemoteDefaultArchive(ct, opts, filename)
	}

	nojre := strings.Replace(filename, "-jre-", "-", 1)
	log.Debug("requesting package without JRE", slog.String("component", ct.String()), slog.String("jre", filename), slog.String("nojre", nojre))
	source2, resp2, err := openRemoteDefaultArchive(ct, opts, nojre)
	if err == nil && resp2 != nil && resp2.StatusCode < 300 {
		resp.Body.Close()
		return source2, resp2, nil
	}
	if resp2 != nil {
		resp2.Body.Close()
	}
	if explicit {
		resp.Body.Close()
		fmt.Printf("cannot find %s package without a JRE that matches version %s\n", ct, opts.version)
		return "", nil, fs.ErrNotExist
	}
	// the default is not available so use the package with the JRE
	return source, resp, nil
}

// openRemoteDefaultArchive requests the archive from the download site.
// If title is not empty then it replaces the title search calculated
// from the options.
func openRemoteDefaultArchive(ct *Component, opts *geneosOptions, title string) (source string, resp *http.Response, err error) {
	// cannot fetch partial versions for OSes with platformID set - restriction on download search interface
	platform := getPlatformId(opts.platformId)

	cf := config.Global()

	baseurl := config.Get[string](cf, cf.Join("download", "url"))
	downloadURL, err := url.Parse(baseurl)
	if err != nil {
		return "", nil, fmt.Errorf("invalid download URL %q: %w", baseurl, err)
	}

	osname, arch := opts.targetOSArch()

	v := url.Values{}

	if ct.DownloadParams == nil && title != "" {
		// an exact file name, the search restrictions below do not
		// apply
		v.Set("os", osname)
	} else if ct.DownloadParams == nil {
		v.Set("os", osname)

		// special handling for el8 platform and versions less than 7.12, for everything else just don't use el8 platform ID
		if platform == "el8" {
			if opts.version != "latest" && CompareVersion(opts.version, "7.12") < 0 {
				log.Error("cannot download specific version for this platform before 7.12 - please download manually", slog.String("platform", platform))
				err = ErrInvalidArgs
				return
			}
			if opts.version == "latest" {
				v.Set("title", osname+"-"+arch)
			} else {
				v.Set("title", opts.version)
			}
		} else if opts.version != "latest" {
			if platform != "" {
				log.Error("cannot download specific version for this platform - please download manually", slog.String("platform", platform))
				err = ErrInvalidArgs
				return
			}
			v.Set("title", opts.version)
		} else if platform != "" {
			v.Set("title", "-"+platform+"-"+osname+"-"+arch)
		} else {
			v.Set("title", osname+"-"+arch)
		}
	} else {
		for _, param := range *ct.DownloadParams {
			if key, value, found := strings.Cut(param, "="); found {
				v.Set(key, value)
			}
		}
		if opts.version != "latest" {
			v.Set("title", opts.version)
		}
	}

	if title != "" {
		v.Set("title", title)
	}

	client := newDownloadClient(downloadTimeout(cf), headerNames(opts.headers)...)

	// the last unsuccessful response from the site, returned if a later
	// source fails with an error, so that, for example, a "not found" is
	// not replaced by the error from a redirect that cannot be followed.
	// For a redirect that is refused the client returns the redirect
	// response as well as the error.
	var lastResp *http.Response
	var lastSource string

	for bp := range strings.FieldsFuncSeq(ct.DownloadBase.Default, func(r rune) bool {
		return unicode.IsSpace(r) || r == ','
	}) {
		// close any unsuccessful response from the previous source
		if resp != nil {
			resp.Body.Close()
			lastResp, lastSource = resp, source
			resp = nil
		}

		var authBody []byte

		// first try plain unauthenticated GET
		basepath, perr := url.Parse(bp)
		if perr != nil {
			log.Error("invalid download path, trying next if configured", slog.Any("error", perr), slog.String("path", bp))
			err = perr
			continue
		}
		basepath.RawQuery = v.Encode()
		source = downloadURL.ResolveReference(basepath).String()

		log.Debug("source url", slog.String("url", source))

		var req *http.Request
		req, err = http.NewRequest("GET", source, nil)
		if err != nil {
			log.Error("cannot create request, trying next if configured", slog.Any("error", err), slog.String("url", source))
			continue
		}

		// add any headers
		for _, h := range opts.headers {
			name, value, found := strings.Cut(h, "=")
			if found {
				req.Header.Add(name, value)
			}
		}

		req1 := req.Clone(req.Context())

		if resp, err = client.Do(req1); err != nil {
			log.Error("cannot perform request, trying next if configured", slog.Any("error", err), slog.String("url", source))
			continue
		}

		if resp.StatusCode < 300 {
			log.Debug("source found", slog.String("url", source), slog.Int("status", resp.StatusCode))
			return
		}

		// if we get a not found status and we are looking for a
		// platform specific archive then also try without the platform
		// in case the release is not available for the platform, eg
		// webserver
		if resp.StatusCode == 404 && platform != "" && title == "" {
			resp.Body.Close()
			if ct.DownloadParams == nil {
				v.Set("title", osname+"-"+arch)
			} else {
				v.Del("title")
			}
			basepath.RawQuery = v.Encode()
			source = downloadURL.ResolveReference(basepath).String()

			log.Debug("platform download failed, retry source url", slog.String("url", source))
			req2 := req.Clone(req.Context())
			if resp, err = client.Do(req2); err != nil {
				log.Error("cannot perform request, trying next if configured", slog.Any("error", err), slog.String("url", source))
				continue
			}
			if resp.StatusCode < 300 {
				log.Debug("source found", slog.String("url", source), slog.Int("status", resp.StatusCode))
				return
			}
		}

		// close before next request
		resp.Body.Close()

		// if that fails, check for creds
		if opts.username == "" {
			creds := config.FindCreds(source, config.AppName(cordial.ExecutableName()))
			if creds != nil {
				opts.username = config.Get[string](creds, "username")
				opts.password = config.Get[config.Secret](creds, "password")
			}
		}

		if opts.username != "" {
			da := downloadauth{
				Username: opts.username,
				Password: string(opts.password),
			}
			authBody, err = json.Marshal(da)
			if err != nil {
				log.Error("cannot marshal auth body, trying next if configured", slog.Any("error", err))
				continue
			}
		}

		if authBody == nil {
			log.Error("source requires authentication but no credentials found, trying next if configured", slog.String("url", source))
			continue
		}
		log.Debug("retrying source with auth", slog.String("url", source), slog.String("username", opts.username))

		if resp.StatusCode == 401 || resp.StatusCode == 403 {
			req, err = http.NewRequest("POST", source, bytes.NewReader(authBody))
			if err != nil {
				log.Error("cannot create request, trying next if configured", slog.Any("error", err), slog.String("url", source))
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			// add any headers
			for _, h := range opts.headers {
				name, value, found := strings.Cut(h, "=")
				if found {
					req.Header.Add(name, value)
				}
			}
			if resp, err = client.Do(req); err != nil {
				log.Error("cannot perform request, trying next if configured", slog.Any("error", err), slog.String("url", source))
				continue
			}
			if resp.StatusCode < 300 {
				log.Debug("source found", slog.String("url", source), slog.Int("status", resp.StatusCode))
				return
			}
			log.Debug("source not found with auth, trying next if configured", slog.Int("status", resp.StatusCode), slog.String("url", source))
		}

		// close before next request
		resp.Body.Close()

		if resp.StatusCode == 404 && platform != "" && title == "" {
			if ct.DownloadParams == nil {
				v.Set("title", osname+"-"+arch)
			} else {
				v.Del("title")
			}
			basepath.RawQuery = v.Encode()
			source = downloadURL.ResolveReference(basepath).String()

			log.Debug("trying source with auth", slog.String("url", source))
			req, err = http.NewRequest("POST", source, bytes.NewReader(authBody))
			if err != nil {
				log.Error("cannot create request, trying next if configured", slog.Any("error", err), slog.String("url", source))
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			// add any headers
			for _, h := range opts.headers {
				name, value, found := strings.Cut(h, "=")
				if found {
					req.Header.Add(name, value)
				}
			}
			if resp, err = client.Do(req); err != nil {
				log.Error("cannot perform request, trying next if configured", slog.Any("error", err), slog.String("url", source))
				continue
			}
			if resp.StatusCode < 300 {
				return
			}
		}

		log.Debug("source not found, trying next if configured", slog.Int("status", resp.StatusCode), slog.String("url", source))
	}
	if lastResp != nil && (resp == nil || err != nil) {
		if resp != nil {
			resp.Body.Close()
		}
		log.Debug("using the last response from the download site", slog.String("url", lastSource), slog.Int("status", lastResp.StatusCode), slog.Any("error", err))
		return lastSource, lastResp, nil
	}
	if resp == nil && err == nil {
		err = fmt.Errorf("no download source configured for %s: %w", ct, ErrInvalidArgs)
	}
	return
}

func openRemoteNexusArchive(ct *Component, opts *geneosOptions) (source string, resp *http.Response, err error) {
	osname, arch := opts.targetOSArch()

	platform := getPlatformId(opts.platformId)

	baseurl := config.Get[string](
		config.Global(),
		config.Join("download", "nexus", "url"),
		config.DefaultValue("https://nexus.itrsgroup.com/service/rest/v1/search/assets/download"),
	)
	downloadURL, err := url.Parse(baseurl)
	if err != nil {
		return "", nil, fmt.Errorf("invalid nexus URL %q: %w", baseurl, err)
	}

	v := url.Values{}
	v.Set("sort", "version")
	v.Set("repository", opts.downloadbase)

	if ct.DownloadParamsNexus == nil {
		v.Set("maven.groupId", "com.itrsgroup.geneos")
		v.Set("maven.extension", "tar.gz")
		if platform != "" && opts.version != "latest" && CompareVersion(opts.version, "7.12") < 0 {
			v.Set("maven.classifier", platform+"-"+osname+"-"+arch)
		} else {
			v.Set("maven.classifier", osname+"-"+arch)
		}
	} else {
		for _, param := range *ct.DownloadParamsNexus {
			if key, value, found := strings.Cut(param, "="); found {
				v.Set(key, value)
			}
		}
	}

	if opts.version != "latest" {
		v.Set("maven.baseVersion", opts.version)
	}

	// check for fallback creds
	if opts.username == "" {
		creds := config.FindCreds(baseurl, config.AppName(cordial.ExecutableName()))
		if creds != nil {
			opts.username = config.Get[string](creds, "username")
			opts.password = config.Get[config.Secret](creds, "password")
		}
	}

	client := newDownloadClient(downloadTimeout(nil), headerNames(opts.headers)...)

	var req *http.Request

	for _, artifactId := range nexusArtifactIDs(ct, opts) {
		// close any unsuccessful response from the previous artifact
		if resp != nil {
			resp.Body.Close()
			resp = nil
		}
		v.Set("maven.artifactId", artifactId)
		downloadURL.RawQuery = v.Encode()
		source = downloadURL.String()
		log.Debug("nexus url", slog.String("url", source))
		if req, err = http.NewRequest("GET", source, nil); err != nil {
			return
		}
		// add any headers
		for _, h := range opts.headers {
			name, value, found := strings.Cut(h, "=")
			if found {
				req.Header.Add(name, value)
			}
		}
		if opts.username != "" {
			log.Debug("setting creds", slog.String("username", opts.username))
			req.SetBasicAuth(opts.username, string(opts.password))
		}
		if resp, err = client.Do(req); err != nil {
			log.Debug("request failed", slog.Any("error", err))
			return
		}
		log.Debug("response status", slog.String("status", resp.Status))
		if resp.StatusCode < 300 {
			return
		}
	}
	return
}

// nexusArtifactIDs returns the Nexus artifact IDs to try, in order, for
// component ct. A package variant is appended to each, e.g.
// `md-gateway-EXCH`.
func nexusArtifactIDs(ct *Component, opts *geneosOptions) (artifacts []string) {
	variant := opts.variant
	supported, want, explicit := opts.jreChoice(ct)
	for artifactId := range strings.FieldsFuncSeq(ct.DownloadBase.Nexus, func(r rune) bool {
		return unicode.IsSpace(r) || r == ','
	}) {
		if variant != "" {
			artifactId += "-" + variant
		}
		if supported && want && (strings.HasSuffix(artifactId, "-standard") || strings.HasSuffix(artifactId, "-minimal")) {
			// packages with a JRE have their own artifact, which is
			// tried first and then the plain one unless explicit
			artifacts = append(artifacts, artifactId+"-jre")
			if explicit {
				continue
			}
		}
		artifacts = append(artifacts, artifactId)
	}
	return
}
