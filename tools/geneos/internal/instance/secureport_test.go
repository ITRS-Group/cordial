package instance_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/internal/component/licd"
	"github.com/itrs-group/cordial/tools/geneos/internal/component/netprobe"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

// TestSecureArgsSecurePort checks that a Netprobe with a `secureport`
// gets a separate TLS listener with `-secure-port` and keeps `-port`
// plain, in both the new and the old TLS layouts (issue #340)
func TestSecureArgsSecurePort(t *testing.T) {
	root := newTestRoot(t)
	useNetprobeRelease(t, root, "7.12.1")

	for _, legacy := range []bool{false, true} {
		name := "new-layout"
		if legacy {
			name = "old-layout"
		}
		t.Run(name, func(t *testing.T) {
			i, err := instance.Add(geneos.LOCAL, &netprobe.Component, "secureport-"+name, instance.Insecure(true))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = i.Unload() })

			cf := i.Config()
			config.Set(cf, "port", 8037)
			if legacy {
				config.Set(cf, instance.CERTIFICATE, "cert.pem")
				config.Set(cf, instance.PRIVATEKEY, "key.pem")
			} else {
				config.Set(cf, cf.Join(instance.TLSBASE, instance.CERTIFICATE), "cert.pem")
				config.Set(cf, cf.Join(instance.TLSBASE, instance.PRIVATEKEY), "key.pem")
			}

			args, _, _, err := instance.SecureArgs(i)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(args, "-secure") || slices.Contains(args, "-secure-port") {
				t.Errorf("without secureport args = %v, want -secure", args)
			}

			// `geneos set` saves the value as a string
			var sp any = 7037
			if legacy {
				sp = "7037"
			}
			config.Set(cf, instance.SECUREPORT, sp)
			args, _, _, err = instance.SecureArgs(i)
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(args, "-secure") {
				t.Errorf("with secureport args = %v, want no -secure", args)
			}
			if pos := slices.Index(args, "-secure-port"); pos < 0 || pos+1 >= len(args) || args[pos+1] != "7037" {
				t.Errorf("with secureport args = %v, want -secure-port 7037", args)
			}
			if !slices.Contains(args, "-ssl-certificate") {
				t.Errorf("with secureport args = %v, want the certificate options", args)
			}

			config.Set(cf, instance.SECUREPORT, 8037)
			if _, _, _, err = instance.SecureArgs(i); err == nil || !strings.Contains(err.Error(), "same as port") {
				t.Errorf("secureport equal to port error = %v, want an error", err)
			}

			cmdArgs, _, _, err := i.Command(true)
			if err == nil {
				t.Errorf("Command() with secureport equal to port succeeded: %v", cmdArgs)
			}
		})
	}
}

// TestSecurePortOnlyForNetprobes checks that `secureport` is ignored by
// component types that do not support it
func TestSecurePortOnlyForNetprobes(t *testing.T) {
	newTestRoot(t)

	i, err := instance.Add(geneos.LOCAL, &licd.Component, "secureport-licd", instance.Insecure(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i.Unload() })
	cf := i.Config()
	config.Set(cf, cf.Join(instance.TLSBASE, instance.CERTIFICATE), "cert.pem")
	config.Set(cf, instance.SECUREPORT, 7041)

	args, _, _, err := instance.SecureArgs(i)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(args, "-secure") || slices.Contains(args, "-secure-port") {
		t.Errorf("licd args = %v, want -secure and no -secure-port", args)
	}
}

// TestGetAllPortsIncludesSecurePort checks that a `secureport` is not
// given to a new instance
func TestGetAllPortsIncludesSecurePort(t *testing.T) {
	newTestRoot(t)

	i, err := instance.Add(geneos.LOCAL, &licd.Component, "secureport-ports", instance.Insecure(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i.Unload() })
	config.Set(i.Config(), instance.SECUREPORT, 7999)
	if resp := instance.Write(i, instance.NoRebuild()); resp.Err != nil {
		t.Fatal(resp.Err)
	}

	if _, ok := instance.GetAllPorts(geneos.LOCAL)[7999]; !ok {
		t.Error("GetAllPorts() does not include the secureport")
	}
}

// useNetprobeRelease makes the netprobe active_prod package a link to
// an installed release directory, so that the instance version is
// version, or there is no release if version is empty
func useNetprobeRelease(t *testing.T, root, version string) {
	t.Helper()
	packages := filepath.Join(root, "packages", "netprobe")
	link := filepath.Join(packages, "active_prod")
	if err := os.MkdirAll(packages, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(link)
	if version == "" {
		if err := os.Mkdir(link, 0o755); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Join(packages, version), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(version, link); err != nil {
		t.Fatal(err)
	}
}

// TestSecurePortVersionGate checks that `-secure-port` is only used for
// a Netprobe release that supports it, 7.12.0 or later, and that older
// or unknown releases keep the legacy `-secure`
func TestSecurePortVersionGate(t *testing.T) {
	root := newTestRoot(t)
	useNetprobeRelease(t, root, "7.12.1")

	i, err := instance.Add(geneos.LOCAL, &netprobe.Component, "secureport-version", instance.Insecure(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i.Unload() })
	cf := i.Config()
	config.Set(cf, "port", 8037)
	config.Set(cf, cf.Join(instance.TLSBASE, instance.CERTIFICATE), "cert.pem")
	config.Set(cf, instance.SECUREPORT, 7037)

	for _, tc := range []struct {
		version    string
		securePort bool
	}{
		{version: "7.11.2"},
		{version: "7.12.0", securePort: true},
		{version: "7.12.1", securePort: true},
		{version: "8.0.0", securePort: true},
		{version: ""}, // no release installed, version unknown
	} {
		t.Run("release "+tc.version, func(t *testing.T) {
			useNetprobeRelease(t, root, tc.version)
			args, _, _, err := instance.SecureArgs(i)
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(args, "-secure-port"); got != tc.securePort {
				t.Errorf("args = %v, -secure-port used = %v, want %v", args, got, tc.securePort)
			}
			if got := slices.Contains(args, "-secure"); got == tc.securePort {
				t.Errorf("args = %v, -secure used = %v, want %v", args, got, !tc.securePort)
			}
		})
	}

	// a secureport that is the same as port is only an error when it
	// would be used
	config.Set(cf, instance.SECUREPORT, 8037)
	useNetprobeRelease(t, root, "7.11.2")
	if _, _, _, err := instance.SecureArgs(i); err != nil {
		t.Errorf("older release with secureport equal to port error = %v, want none", err)
	}
}
