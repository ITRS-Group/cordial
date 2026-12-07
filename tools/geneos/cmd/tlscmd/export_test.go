package tlscmd

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

func TestWriteExportFileNewIsPrivate(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)

	path := filepath.Join(t.TempDir(), "new.pem")
	if err := writeExportFile(path, []byte("key")); err != nil {
		t.Fatal(err)
	}
	if got := mode(t, path); got != 0600 {
		t.Errorf("mode = %o, want 600", got)
	}
}

func TestWriteExportFileExistingIsKeptAndReplacedPrivately(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.pem")
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	mtime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}

	// a clash with the first choice of name adds -1
	clash := filepath.Join(dir, "file-20260102030405.pem")
	if err := os.WriteFile(clash, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := writeExportFile(path, []byte("new key")); err != nil {
		t.Fatal(err)
	}

	if b, _ := os.ReadFile(path); string(b) != "new key" {
		t.Errorf("new file = %q", b)
	}
	if got := mode(t, path); got != 0600 {
		t.Errorf("new file mode = %o, want 600", got)
	}
	kept := filepath.Join(dir, "file-20260102030405-1.pem")
	if b, _ := os.ReadFile(kept); string(b) != "original" {
		t.Errorf("kept file = %q, want original contents", b)
	}
	if got := mode(t, kept); got != 0600 {
		t.Errorf("kept file mode = %o, want 600 (group and other access removed)", got)
	}
	if b, _ := os.ReadFile(clash); string(b) != "other" {
		t.Errorf("clashing file changed: %q", b)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 3 {
		t.Errorf("unexpected files left in directory: %v", entries)
	}
}

func TestWriteExportFileFollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.pem")
	link := filepath.Join(dir, "link.pem")
	if err := os.WriteFile(target, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target.pem", link); err != nil {
		t.Fatal(err)
	}
	if err := writeExportFile(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Errorf("link was replaced: %v %v", st, err)
	}
	if b, _ := os.ReadFile(target); string(b) != "new" {
		t.Errorf("target = %q", b)
	}
	if got := mode(t, target); got != 0600 {
		t.Errorf("target mode = %o, want 600", got)
	}
}

func TestWriteExportFileNonRegular(t *testing.T) {
	// a device such as /dev/null is written to directly, not replaced
	if err := writeExportFile(os.DevNull, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(os.DevNull); err != nil || st.Mode().IsRegular() {
		t.Errorf("%s was replaced: %v %v", os.DevNull, st, err)
	}
}

func TestWriteExportFileFailure(t *testing.T) {
	dir := t.TempDir()
	if err := writeExportFile(filepath.Join(dir, "missing", "file.pem"), []byte("x")); err == nil {
		t.Error("expected an error for a missing directory")
	}
}
