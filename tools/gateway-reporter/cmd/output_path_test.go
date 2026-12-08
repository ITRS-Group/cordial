package cmd

import (
	"path/filepath"
	"testing"
)

func TestOutputPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := t.TempDir()
	abs := filepath.Join(t.TempDir(), "abs.xlsx")

	for _, tt := range []struct{ name, want string }{
		{"rel.xlsx", filepath.Join(dir, "rel.xlsx")},
		{abs, abs},
		{"~/reports/home.xlsx", filepath.Join(home, "reports", "home.xlsx")},
	} {
		if got := outputPath(dir, tt.name); filepath.ToSlash(got) != filepath.ToSlash(tt.want) {
			t.Errorf("outputPath(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
