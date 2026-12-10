package minimal

import (
	"testing"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

func TestFilenameJRE(t *testing.T) {
	for _, tt := range []struct{ name, ct, version, platform string }{
		{"geneos-netprobe-standard-jre-7.13.0-linux-x64.tar.gz", "netprobe", "7.13.0", "jre"},
		{"geneos-netprobe-minimal-jre-7.13.0-el9-linux-aarch64.tar.gz", "minimal", "7.13.0", "el9.jre"},
		{"geneos-netprobe-standard-7.13.0-linux-x64.tar.gz", "netprobe", "7.13.0", ""},
	} {
		ct, v, p, _, err := geneos.FilenameToComponentVersion(nil, tt.name)
		if err != nil || ct == nil || ct.Name != tt.ct || v != tt.version || p != tt.platform {
			t.Errorf("%s: got %v %q %q %v, want %q %q", tt.name, ct, v, p, err, tt.version, tt.platform)
		}
	}
}
