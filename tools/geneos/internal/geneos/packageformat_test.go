package geneos

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
)

// rpmTestFiles are the files on the fake download site, newest first
// for each download base, as the site returns the first match.
var rpmTestFiles = map[string][]string{
	"standard": {
		"geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.tar.gz",
		"geneos-netprobe-standard-7.13.0-el9-linux-x64.tar.gz",
		"geneos-netprobe-standard-jre-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-standard-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.rpm",
		"geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm",
		"geneos-netprobe-standard-jre-7.13.0-linux-x64.rpm",
		"geneos-netprobe-standard-7.13.0-linux-x64.rpm",
		"geneos-netprobe-standard-7.13.0-linux-aarch64.tar.gz",
		"geneos-netprobe-standard-7.11.1-el8-linux-x64.tar.gz",
		"geneos-netprobe-standard-7.11.1-el8-linux-x64.rpm",
		"geneos-netprobe-standard-7.11.1-linux-x64.rpm",
		"geneos-netprobe-standard-jre-7.13.0-windows-x64.zip",
		"geneos-netprobe-standard-7.13.0-windows-x64.zip",
		"geneos-netprobe-standard-jre-7.13.0-windows-x64.setup.zip",
		"geneos-netprobe-standard-7.13.0-windows-x64.setup.zip",
		"geneos-netprobe-standard-7.12.1-windows-x64.zip",
	},
	"minimal": {
		"geneos-netprobe-minimal-jre-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-minimal-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-minimal-jre-7.13.0-el10-linux-x64.rpm",
		"geneos-netprobe-minimal-7.13.0-el10-linux-x64.rpm",
		"geneos-netprobe-minimal-7.13.0-linux-x64.rpm",
		"geneos-netprobe-minimal-7.13.0-windows-x64.zip",
		"geneos-netprobe-minimal-7.13.0-windows-x64.setup.zip",
	},
}

// rpmTestServer is a fake ITRS download site. It searches for the
// title as a substring of the file names and returns the first match,
// a GET is refused and a POST, with credentials, returns the file. The
// names of the files downloaded are returned in the order requested.
func rpmTestServer(t *testing.T) (requested *[]string) {
	t.Helper()
	requested = new([]string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// the site redirects the old Netprobe path and the redirect is
		// refused, as the real site's redirect from https to http is.
		// Here it is a loop, which is also refused, with the redirect
		// response returned along with the error.
		if strings.HasSuffix(r.URL.Path, "/Netprobe") {
			http.Redirect(w, r, r.URL.RequestURI(), http.StatusMovedPermanently)
			return
		}
		files := rpmTestFiles["standard"]
		if strings.Contains(r.URL.Path, "Minimal") {
			files = rpmTestFiles["minimal"]
		}
		title := r.URL.Query().Get("title")
		osname := r.URL.Query().Get("os")
		for _, f := range files {
			if !strings.Contains(f, title) || (osname != "" && !strings.Contains(f, "-"+osname+"-")) {
				continue
			}
			if r.Method == http.MethodGet {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			*requested = append(*requested, f)
			w.Header().Set("Content-Disposition", `attachment; filename="`+f+`"`)
			_, _ = io.WriteString(w, "contents of "+f)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	root := t.TempDir()
	setTestHosts(t, root)
	previousRoot := config.Get[string](config.Global(), cordial.ExecutableName())
	previousURL := config.Get[string](config.Global(), "download.url")
	t.Cleanup(func() {
		config.Set(config.Global(), cordial.ExecutableName(), previousRoot)
		config.Set(config.Global(), "download.url", previousURL)
	})
	config.Set(config.Global(), cordial.ExecutableName(), root)
	config.Set(config.Global(), "download.url", server.URL+"/")
	return
}

var (
	rpmTestNetprobe = &Component{Name: "netprobe", DownloadInfix: "netprobe-standard", JRE: true, JREDefault: true, DownloadBase: DownloadBases{Default: "Netprobe+-+Standard, Netprobe"}}
	rpmTestMinimal  = &Component{Name: "minimal", DownloadInfix: "netprobe-minimal", JRE: true, DownloadBase: DownloadBases{Default: "Netprobe+-+Minimal"}}
	rpmTestGateway  = &Component{Name: "gateway", DownloadBase: DownloadBases{Default: "Gateway"}}
)

func downloadRPM(t *testing.T, ct *Component, version, platform, jre string, extra ...GeneosOption) (filename string, err error) {
	t.Helper()
	return downloadPackage(t, ct, "rpm", "linux", version, platform, jre, extra...)
}

func downloadPackage(t *testing.T, ct *Component, format, osname, version, platform, jre string, extra ...GeneosOption) (filename string, err error) {
	t.Helper()
	dest := t.TempDir()
	options := append([]GeneosOption{
		DownloadOnly(true), Source(dest), Version(version), Onto(LOCAL),
		Username("user"), Password(config.Secret("secret")),
		JRE(jre), PackageFormat(format), TargetPlatform(platform, osname, "amd64"),
	}, extra...)
	body, filename, _, err := OpenArchive(LOCAL, ct, options...)
	if err != nil {
		return
	}
	body.Close()
	got, rerr := os.ReadFile(filepath.Join(dest, filename))
	if rerr != nil || string(got) != "contents of "+filename {
		t.Fatalf("%s in %s = %q, %v; want the downloaded package", filename, dest, got, rerr)
	}
	return
}

func TestDownloadRPM(t *testing.T) {
	tests := []struct {
		name     string
		ct       *Component
		version  string
		platform string
		jre      string
		want     string
	}{
		{"version and platform, default JRE", rpmTestNetprobe, "7.13.0", "el9", "", "geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.rpm"},
		{"version and platform, no JRE", rpmTestNetprobe, "7.13.0", "el9", "no", "geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm"},
		{"version, generic", rpmTestNetprobe, "7.13.0", "none", "yes", "geneos-netprobe-standard-jre-7.13.0-linux-x64.rpm"},
		{"latest and platform, no JRE", rpmTestNetprobe, "latest", "el9", "no", "geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm"},
		{"latest, generic, JRE", rpmTestNetprobe, "latest", "none", "yes", "geneos-netprobe-standard-jre-7.13.0-linux-x64.rpm"},
		{"partial version and platform", rpmTestNetprobe, "7.13", "el9", "no", "geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm"},
		{"before JRE packages", rpmTestNetprobe, "7.11.1", "none", "", "geneos-netprobe-standard-7.11.1-linux-x64.rpm"},
		{"el8 up to 7.11.1", rpmTestNetprobe, "7.11.1", "el8", "", "geneos-netprobe-standard-7.11.1-el8-linux-x64.rpm"},
		{"minimal default is no JRE", rpmTestMinimal, "7.13.0", "el10", "", "geneos-netprobe-minimal-7.13.0-el10-linux-x64.rpm"},
		{"minimal latest", rpmTestMinimal, "latest", "none", "", "geneos-netprobe-minimal-7.13.0-linux-x64.rpm"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rpmTestServer(t)
			got, err := downloadRPM(t, tc.ct, tc.version, tc.platform, tc.jre)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("downloaded %s, want %s", got, tc.want)
			}
		})
	}
}

// the default JRE choice falls back to the other package, an explicit
// one does not
func TestDownloadRPMJREFallback(t *testing.T) {
	saved := rpmTestFiles["standard"]
	t.Cleanup(func() { rpmTestFiles["standard"] = saved })
	rpmTestFiles["standard"] = []string{"geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm"}

	requested := rpmTestServer(t)
	got, err := downloadRPM(t, rpmTestNetprobe, "7.13.0", "el9", "")
	if err != nil || got != "geneos-netprobe-standard-7.13.0-el9-linux-x64.rpm" {
		t.Fatalf("default JRE choice = %q, %v; want the RPM without a JRE", got, err)
	}
	if len(*requested) != 1 {
		t.Fatalf("downloaded %v, want one file", *requested)
	}

	if _, err := downloadRPM(t, rpmTestNetprobe, "7.13.0", "el9", "yes"); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "geneos-netprobe-standard-jre-7.13.0-el9-linux-x64.rpm") {
		t.Fatalf("explicit JRE choice err = %v, want a not found error naming the RPM", err)
	}
}

func TestDownloadRPMErrors(t *testing.T) {
	tests := []struct {
		name     string
		ct       *Component
		version  string
		platform string
		jre      string
		extra    []GeneosOption
		want     error
	}{
		{"not on the site", rpmTestNetprobe, "7.13.0", "el10", "", nil, fs.ErrNotExist},
		{"el8 after 7.11.1", rpmTestNetprobe, "7.13.0", "el8", "", nil, ErrInvalidArgs},
		{"el8 latest", rpmTestNetprobe, "latest", "el8", "", nil, ErrInvalidArgs},
		{"JRE before 7.13.0", rpmTestNetprobe, "7.11.1", "none", "yes", nil, ErrInvalidArgs},
		{"not a Netprobe", rpmTestGateway, "latest", "none", "", nil, ErrInvalidArgs},
		{"arm64", rpmTestNetprobe, "latest", "none", "", []GeneosOption{TargetPlatform("none", "linux", "arm64")}, ErrInvalidArgs},
		{"windows", rpmTestNetprobe, "latest", "none", "", []GeneosOption{TargetPlatform("none", "windows", "amd64")}, ErrInvalidArgs},
		{"nexus", rpmTestNetprobe, "latest", "none", "", []GeneosOption{UseNexus(true)}, ErrInvalidArgs},
		{"install", rpmTestNetprobe, "7.13.0", "el9", "", []GeneosOption{DownloadOnly(false)}, ErrInvalidArgs},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requested := rpmTestServer(t)
			got, err := downloadRPM(t, tc.ct, tc.version, tc.platform, tc.jre, tc.extra...)
			if !errors.Is(err, tc.want) {
				t.Fatalf("downloaded %q, err = %v; want %v", got, err, tc.want)
			}
			for _, f := range *requested {
				if strings.HasSuffix(f, ".rpm") {
					t.Fatalf("downloaded %s despite the error", f)
				}
			}
		})
	}
}

func TestDownloadSetup(t *testing.T) {
	tests := []struct {
		name    string
		ct      *Component
		format  string
		version string
		jre     string
		want    string
	}{
		{"version, default JRE", rpmTestNetprobe, "setup", "7.13.0", "", "geneos-netprobe-standard-jre-7.13.0-windows-x64.setup.zip"},
		{"version, no JRE", rpmTestNetprobe, "setup.zip", "7.13.0", "no", "geneos-netprobe-standard-7.13.0-windows-x64.setup.zip"},
		{"latest", rpmTestNetprobe, "setup", "latest", "yes", "geneos-netprobe-standard-jre-7.13.0-windows-x64.setup.zip"},
		{"minimal latest", rpmTestMinimal, "setup", "latest", "", "geneos-netprobe-minimal-7.13.0-windows-x64.setup.zip"},
		// the release archive is not the setup package
		{"archive", rpmTestNetprobe, "zip", "7.13.0", "no", "geneos-netprobe-standard-7.13.0-windows-x64.zip"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rpmTestServer(t)
			got, err := downloadPackage(t, tc.ct, tc.format, "windows", tc.version, "none", tc.jre)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("downloaded %s, want %s", got, tc.want)
			}
		})
	}
}

func TestDownloadSetupErrors(t *testing.T) {
	tests := []struct {
		name     string
		ct       *Component
		osname   string
		version  string
		platform string
		want     error
	}{
		{"before 7.13.0", rpmTestNetprobe, "windows", "7.12.1", "none", ErrInvalidArgs},
		{"linux", rpmTestNetprobe, "linux", "7.13.0", "none", ErrInvalidArgs},
		{"platform", rpmTestNetprobe, "windows", "7.13.0", "el9", ErrInvalidArgs},
		{"not a Netprobe", rpmTestGateway, "windows", "latest", "none", ErrInvalidArgs},
		{"not on the site", rpmTestNetprobe, "windows", "7.13.1", "none", fs.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requested := rpmTestServer(t)
			got, err := downloadPackage(t, tc.ct, "setup", tc.osname, tc.version, tc.platform, "")
			if !errors.Is(err, tc.want) {
				t.Fatalf("downloaded %q, err = %v; want %v", got, err, tc.want)
			}
			for _, f := range *requested {
				if strings.HasSuffix(f, ".setup.zip") {
					t.Fatalf("downloaded %s despite the error", f)
				}
			}
		})
	}
}
