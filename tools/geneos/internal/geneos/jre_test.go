package geneos

import (
	"slices"
	"testing"
)

func TestParseJRE(t *testing.T) {
	for in, want := range map[string]string{"": "", "auto": "", "yes": "yes", "TRUE": "yes", "no": "no", "false": "no"} {
		got, err := ParseJRE(in)
		if err != nil || got != want {
			t.Errorf("ParseJRE(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	if _, err := ParseJRE("maybe"); err == nil {
		t.Error("ParseJRE(maybe) did not fail")
	}
}

func TestFilterJREArchives(t *testing.T) {
	all := []string{
		"geneos-netprobe-standard-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-standard-jre-7.13.0-linux-x64.tar.gz",
		"geneos-netprobe-standard-7.12.2-linux-x64.tar.gz",
	}
	std := &Component{Name: "x", JRE: true, JREDefault: true}
	min := &Component{Name: "y", JRE: true}
	for _, tt := range []struct {
		ct   *Component
		jre  string
		want []string
	}{
		{std, "", []string{all[1], all[2]}},
		{min, "", []string{all[0], all[2]}},
		{std, "no", []string{all[0], all[2]}},
		{min, "yes", []string{all[1]}},
		{&Component{Name: "z"}, "yes", all},
	} {
		got := filterJREArchives(tt.ct, &geneosOptions{jre: tt.jre}, slices.Clone(all))
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s jre=%q: got %v, want %v", tt.ct.Name, tt.jre, got, tt.want)
		}
	}
}

func TestHasJRE(t *testing.T) {
	std := &Component{Name: "x", JRE: true, JREDefault: true}
	min := &Component{Name: "y", JRE: true}
	for _, tt := range []struct {
		ct              *Component
		version, choice string
		want            bool
	}{
		{std, "7.13.0+jre", "", true},
		{std, "7.13.0", "", false},
		{std, "7.12.2", "", true},
		{std, "7.13.0", "no", true},
		{std, "7.13.0+el9.jre", "no", false},
		{min, "7.13.0+jre", "", true},
		{min, "7.13.0", "yes", false},
		{&Component{Name: "z"}, "1.0.0", "yes", true},
	} {
		if got := HasJRE(tt.ct, tt.version, tt.choice); got != tt.want {
			t.Errorf("HasJRE(%s, %q, %q) = %v, want %v", tt.ct.Name, tt.version, tt.choice, got, tt.want)
		}
	}
}

func TestNexusArtifactIDsJRE(t *testing.T) {
	ct := &Component{Name: "x", JRE: true, JREDefault: true, DownloadBase: DownloadBases{Nexus: "geneos-netprobe-standard, geneos-netprobe"}}
	for jre, want := range map[string][]string{
		"":    {"geneos-netprobe-standard-jre", "geneos-netprobe-standard", "geneos-netprobe"},
		"yes": {"geneos-netprobe-standard-jre", "geneos-netprobe"},
		"no":  {"geneos-netprobe-standard", "geneos-netprobe"},
	} {
		if got := nexusArtifactIDs(ct, &geneosOptions{jre: jre}); !slices.Equal(got, want) {
			t.Errorf("jre=%q: got %v, want %v", jre, got, want)
		}
	}
}
