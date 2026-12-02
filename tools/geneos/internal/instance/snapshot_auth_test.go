package instance_test

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/tools/geneos/internal/component/gateway"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

const authTestXPath = `//dataview[(@name="test")]`

// authTestServer is a Gateway REST service that records the credentials
// it is called with
type authTestServer struct {
	*httptest.Server
	mu    sync.Mutex
	users map[string]string
}

func newAuthTestServer(t *testing.T, tls bool) *authTestServer {
	t.Helper()
	s := &authTestServer{users: map[string]string{}}
	mux := http.NewServeMux()
	handler := func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		s.mu.Lock()
		s.users[user] = pass
		s.mu.Unlock()
		if r.URL.Path == "/rest/xpaths/match" {
			_ = json.NewEncoder(w).Encode(map[string]any{"xpaths": []string{authTestXPath}})
			return
		}
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
	mux.HandleFunc("/rest/", handler)
	if tls {
		s.Server = httptest.NewTLSServer(mux)
	} else {
		s.Server = httptest.NewServer(mux)
	}
	t.Cleanup(s.Close)
	return s
}

func (s *authTestServer) seen() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for k, v := range s.users {
		out[k] = v
	}
	return out
}

// newSnapshotGateway creates a gateway instance, with snapshot
// credentials, that is served by s
func newSnapshotGateway(t *testing.T, s *authTestServer, root string) geneos.Instance {
	t.Helper()
	packages := filepath.Join(root, "packages", "gateway")
	if err := os.MkdirAll(filepath.Join(packages, "5.14.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("5.14.0", filepath.Join(packages, "active_prod")); err != nil {
		t.Fatal(err)
	}

	i, err := instance.Add(geneos.LOCAL, &gateway.Component, "snapshot-auth-test", instance.Insecure(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i.Unload() })

	u, _ := url.Parse(s.URL)
	_, port, _ := net.SplitHostPort(u.Host)
	p, _ := strconv.Atoi(port)
	cf := i.Config()
	config.Set(cf, "port", p)
	config.Set(cf, cf.Join("snapshot", "username"), "instanceuser")
	config.Set(cf, cf.Join("snapshot", "password"), "instancepass")
	return i
}

func TestSnapshotCredentialPrecedence(t *testing.T) {
	tests := []struct {
		name    string
		options []instance.SnapshotOptions
		want    map[string]string
	}{
		{
			name: "instance config",
			want: map[string]string{"instanceuser": "instancepass"},
		},
		{
			name: "global defaults do not override instance config",
			options: []instance.SnapshotOptions{
				instance.SnapshotUsername("globaluser"),
				instance.SnapshotPassword(config.Secret("globalpass")),
			},
			want: map[string]string{"instanceuser": "instancepass"},
		},
		{
			name: "explicit username and password override instance config",
			options: []instance.SnapshotOptions{
				instance.SnapshotUsername("cliuser"),
				instance.SnapshotUsernameSet(true),
				instance.SnapshotPassword(config.Secret("clipass")),
				instance.SnapshotPasswordSet(true),
			},
			want: map[string]string{"cliuser": "clipass"},
		},
		{
			name: "explicit password is used with the instance username",
			options: []instance.SnapshotOptions{
				instance.SnapshotPassword(config.Secret("clipass")),
				instance.SnapshotPasswordSet(true),
			},
			want: map[string]string{"instanceuser": "clipass"},
		},
		{
			name: "explicit username does not use the instance or default password",
			options: []instance.SnapshotOptions{
				instance.SnapshotUsername("cliuser"),
				instance.SnapshotUsernameSet(true),
				instance.SnapshotPassword(config.Secret("globalpass")),
			},
			want: map[string]string{"cliuser": ""},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := newTestRoot(t)
			s := newAuthTestServer(t, false)
			i := newSnapshotGateway(t, s, root)

			options := append([]instance.SnapshotOptions{instance.SnapshotXPathOnly(true)}, tc.options...)
			if _, err := instance.SnapshotDataviews(t.Context(), i, []string{authTestXPath}, options...); err != nil {
				t.Fatal(err)
			}
			got := s.seen()
			if len(got) != len(tc.want) {
				t.Fatalf("credentials seen = %v, want %v", got, tc.want)
			}
			for u, p := range tc.want {
				if got[u] != p {
					t.Errorf("credentials seen = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// A direct connection to a TLS Gateway is verified using the Geneos
// ca-bundle.pem, if there is one, as well as the system roots.
func TestSnapshotUsesGeneosCABundle(t *testing.T) {
	root := newTestRoot(t)
	s := newAuthTestServer(t, true)

	snapshot := func() error {
		_, err := instance.SnapshotDataviews(t.Context(), nil, []string{authTestXPath},
			instance.SnapshotEndpoint(s.URL), instance.SnapshotXPathOnly(true))
		return err
	}

	// no ca-bundle.pem, the test server certificate is not trusted
	if err := snapshot(); err == nil {
		t.Fatal("expected certificate verification to fail without a CA bundle")
	}

	bundle := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw})
	if _, err := x509.ParseCertificate(s.Certificate().Raw); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "tls"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(geneos.PathToCABundlePEM(geneos.LOCAL), bundle, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := snapshot(); err != nil {
		t.Fatalf("with the certificate in ca-bundle.pem: %v", err)
	}
}
