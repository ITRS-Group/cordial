package geneos

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalArchivesNumericVersionOrder(t *testing.T) {
	dir := t.TempDir()
	names := []string{
		"geneos-gateway-7.9.1-linux-x64.tar.gz",
		"geneos-gateway-7.10.0-linux-x64.tar.gz",
		"geneos-gateway-7.12.2-linux-x64.tar.gz",
		"geneos-gateway-7.4.2-linux-x64.tar.gz",
	}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	ct := &Component{Name: "gateway"}
	got, err := LocalArchives(ct, Source(dir))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"geneos-gateway-7.4.2-linux-x64.tar.gz",
		"geneos-gateway-7.9.1-linux-x64.tar.gz",
		"geneos-gateway-7.10.0-linux-x64.tar.gz",
		"geneos-gateway-7.12.2-linux-x64.tar.gz",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
