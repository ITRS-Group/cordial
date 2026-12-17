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
	if err := os.MkdirAll(filepath.Join(root, "packages", "netprobe", "active_prod"), 0o755); err != nil {
		t.Fatal(err)
	}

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
