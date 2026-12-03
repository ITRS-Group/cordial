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

package mdgateway

import (
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

func TestFilenameToComponentVersion(t *testing.T) {
	tests := []struct {
		filename string
		version  string
		platform string
		suffix   string
		ok       bool
	}{
		{"md-gateway-1.0.0.tar.gz", "1.0.0", "", "tar.gz", true},
		{"md-gateway-1.0.0-SNAPSHOT-linux-x64.tar.gz", "1.0.0-SNAPSHOT", "", "tar.gz", true},
		{"md-gateway-1.0.0-20260826.031023-95-linux-x64.tar.gz", "1.0.0-20260826.031023-95", "", "tar.gz", true},
		{"md-gateway-exch1-1.0.0-linux-x64.tar.gz", "1.0.0", "exch1", "tar.gz", true},
		{"md-gateway-exch1-1.0.0-20261030.041812-1-linux-x64.tar.gz", "1.0.0-20261030.041812-1", "exch1", "tar.gz", true},
		{"md-gateway-exch1-1.0.0-20261030.041812-1-windows-x64.zip", "1.0.0-20261030.041812-1", "exch1", "zip", true},
		{"md-gateway-exch2-1.0.0-SNAPSHOT-20260826.031023-95-linux-x64.tar.gz", "1.0.0-SNAPSHOT-20260826.031023-95", "exch2", "tar.gz", true},
		{"md-gateway-all-1.0.0-linux-x64.tar.gz", "1.0.0", "all", "tar.gz", true},
		// renamed to install with older releases
		{"md-gateway-1.0.0-20261030.041812-1-exch1-linux-x64.tar.gz", "1.0.0-20261030.041812-1", "exch1", "tar.gz", true},
		{"md-gateway-1.0.0-exch1-windows-x64.zip", "1.0.0", "exch1", "zip", true},
		{"md-gateway-exch1-1.0.0-20261030.041812-1.pom", "", "", "", false},
		{"md-gateway-exch1-1.0.0-20261030.041812-1-linux-x64.tar.gz.md5", "", "", "", false},
		{"tr-gateway-exch2-1.0.0-linux-x64.tar.gz", "", "", "", false},
	}

	for _, tt := range tests {
		ct, version, platform, suffix, err := geneos.FilenameToComponentVersion(&Component, tt.filename)
		if !tt.ok {
			if err == nil {
				t.Errorf("%s: expected error, got component %v version %q", tt.filename, ct, version)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", tt.filename, err)
			continue
		}
		if ct != &Component || version != tt.version || platform != tt.platform || suffix != tt.suffix {
			t.Errorf("%s: got (%v, %q, %q, %q), want (%s, %q, %q, %q)", tt.filename, ct, version, platform, suffix, name, tt.version, tt.platform, tt.suffix)
		}
	}
}

// With no component given, every registered component's regexp is
// tried in map order. The default regexp also matches exchange
// packages, as the unknown component `md-gateway-exch1`, so the
// md-gateway regexp must be preferred whatever the order.
func TestFilenameToComponentVersionAnyComponent(t *testing.T) {
	const filename = "md-gateway-exch1-1.0.0-20261030.041812-1-linux-x64.tar.gz"

	// a component without DownloadNameRegexp uses the default regexp
	defaultRE := &geneos.Component{Name: "test-default-regexp"}
	defaultRE.Register(nil)

	for range 50 {
		ct, version, platform, _, err := geneos.FilenameToComponentVersion(nil, filename)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ct != &Component || version != "1.0.0-20261030.041812-1" || platform != "exch1" {
			t.Fatalf("got (%v, %q, %q), want (%s, %q, %q)", ct, version, platform, name, "1.0.0-20261030.041812-1", "exch1")
		}
	}
}

func TestParseComponentVariant(t *testing.T) {
	tests := []struct {
		name    string
		variant string
		ok      bool
	}{
		{"md-gateway-exch1", "exch1", true},
		{"MD-Gateway-EXCH1", "exch1", true},
		{"mdgw-exch2", "exch2", true},
		{"mdgateway-all", "all", true},
		{"md-gateway", "", false},
		{"md-gateway-", "", false},
		{"md-gateway-1.0.0", "", false},
		{"md-gateway-exch1-1", "", false},
		{"gateway-exch1", "", false},
	}

	for _, tt := range tests {
		ct, variant := geneos.ParseComponentVariant(tt.name)
		if !tt.ok {
			if ct != nil {
				t.Errorf("%s: got (%v, %q), want no match", tt.name, ct, variant)
			}
			continue
		}
		if ct != &Component || variant != tt.variant {
			t.Errorf("%s: got (%v, %q), want (%s, %q)", tt.name, ct, variant, name, tt.variant)
		}
	}
}

func TestArchiveIsVariant(t *testing.T) {
	tests := []struct {
		filename string
		variant  string
		want     bool
	}{
		{"md-gateway-exch1-1.0.0-20261030.041812-1-linux-x64.tar.gz", "exch1", true},
		{"md-gateway-exch1-1.0.0-20261030.041812-1-windows-x64.zip", "exch1", true},
		{"md-gateway-1.0.0-20261030.041812-1-exch1-linux-x64.tar.gz", "exch1", true},
		{"md-gateway-exch2-1.0.0-20261030.041812-1-linux-x64.tar.gz", "exch1", false},
		{"md-gateway-1.0.0-20261030.041812-1-linux-x64.tar.gz", "exch1", false},
		{"md-gateway-1.0.0-20261030.041812-1-linux-x64.tar.gz", "", true},
		{"md-gateway-exch1-1.0.0-20261030.041812-1.pom", "exch1", false},
	}

	for _, tt := range tests {
		if got := geneos.ArchiveIsVariant(&Component, tt.filename, tt.variant); got != tt.want {
			t.Errorf("ArchiveIsVariant(%q, %q) = %v, want %v", tt.filename, tt.variant, got, tt.want)
		}
	}
}
