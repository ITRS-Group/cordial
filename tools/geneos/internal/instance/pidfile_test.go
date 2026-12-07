package instance

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itrs-group/cordial/pkg/host"
	"github.com/itrs-group/cordial/pkg/process"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// pidFileTestInstance is an instance of a process that cannot be found by
// scanning /proc, because its binary is not the name of the process, so
// that only the PID file can find it
func pidFileTestInstance(t *testing.T, name string) (*procTestInstance, *exec.Cmd) {
	t.Helper()
	requireProc(t)
	cmd := startSleep(t, name)
	i := newProcTestInstance(t, "not-the-binary-name", name)
	if _, err := GetLivePID(i); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("process found by scanning, GetLivePID() error = %v", err)
	}
	return i, cmd
}

func readTestPIDInfo(t *testing.T, i *procTestInstance) process.PIDInfo {
	t.Helper()
	b, err := os.ReadFile(pidFilePath(i))
	if err != nil {
		t.Fatal(err)
	}
	var info process.PIDInfo
	if err = json.Unmarshal(b, &info); err != nil {
		t.Fatal(err)
	}
	return info
}

func TestWritePIDFile(t *testing.T) {
	// a restrictive umask, as for root, must not make the file unreadable
	// to other users
	defer setTestUmask(0o077)()

	i, cmd := pidFileTestInstance(t, "41001")
	writePIDFile(i, cmd.Process.Pid, cmd)

	st, err := os.Stat(pidFilePath(i))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o644 {
		t.Errorf("mode = %o, want 644", st.Mode().Perm())
	}
	info := readTestPIDInfo(t, i)
	if info.PID != cmd.Process.Pid || info.Executable != cmd.Path || info.Identity == "" || info.Started.IsZero() {
		t.Errorf("unexpected content: %+v", info)
	}
	if len(info.Args) != 0 || info.Dir != "" {
		t.Errorf("arguments or directory recorded: %+v", info)
	}
	if matches, _ := filepath.Glob(filepath.Join(i.Home(), "*.tmp")); len(matches) != 0 {
		t.Errorf("temporary files left: %v", matches)
	}

	// an existing file that cannot be written to, such as one left by
	// another user, is replaced
	if err = os.Chmod(pidFilePath(i), 0o444); err != nil {
		t.Fatal(err)
	}
	writePIDFile(i, cmd.Process.Pid, cmd)
	if st, err = os.Stat(pidFilePath(i)); err != nil || st.Mode().Perm() != 0o644 {
		t.Errorf("replaced file: %v, %v", st, err)
	}
}

func TestPIDFileFindsProcess(t *testing.T) {
	i, cmd := pidFileTestInstance(t, "41002")
	writePIDFile(i, cmd.Process.Pid, cmd)

	for name, get := range map[string]func(*procTestInstance) (int, error){
		"GetPID":     func(i *procTestInstance) (int, error) { return GetPID(i) },
		"GetLivePID": func(i *procTestInstance) (int, error) { return GetLivePID(i) },
	} {
		if pid, err := get(i); err != nil || pid != cmd.Process.Pid {
			t.Errorf("%s() = %d, %v, want %d", name, pid, err, cmd.Process.Pid)
		}
	}
	if !IsRunning(i) {
		t.Error("IsRunning() = false")
	}
}

func TestPIDFileStale(t *testing.T) {
	tests := []struct {
		name   string
		modify func(info *process.PIDInfo)
	}{
		{"process has gone", func(info *process.PIDInfo) {
			// a PID that is not in use
			info.PID = 0x3fffff
		}},
		{"start time differs, PID reused", func(info *process.PIDInfo) {
			boot, _, _ := strings.Cut(info.Identity, ":")
			info.Identity = boot + ":1"
		}},
		{"host has rebooted", func(info *process.PIDInfo) {
			_, ticks, _ := strings.Cut(info.Identity, ":")
			info.Identity = "another-boot:" + ticks
		}},
		{"program differs, PID reused", func(info *process.PIDInfo) {
			info.Executable = "/opt/geneos/netprobe/netprobe.linux_64"
			// with the start time unknown only the program can say
			boot, _, _ := strings.Cut(info.Identity, ":")
			info.Identity = boot + ":"
		}},
		{"no boot ID to compare", func(info *process.PIDInfo) {
			info.Identity = ""
		}},
	}
	for n, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, cmd := pidFileTestInstance(t, "4101"+string(rune('0'+n)))
			writePIDFile(i, cmd.Process.Pid, cmd)
			info := readTestPIDInfo(t, i)
			tt.modify(&info)
			b, _ := json.Marshal(info)
			if err := os.WriteFile(pidFilePath(i), b, 0o644); err != nil {
				t.Fatal(err)
			}

			if pid, err := GetLivePID(i); !errors.Is(err, os.ErrProcessDone) {
				t.Errorf("GetLivePID() = %d, %v, want os.ErrProcessDone", pid, err)
			}
			if IsRunning(i) {
				t.Error("IsRunning() = true for a stale file")
			}
		})
	}
}

func TestPIDFileStaleIsRemoved(t *testing.T) {
	i, cmd := pidFileTestInstance(t, "41020")
	writePIDFile(i, cmd.Process.Pid, cmd)
	_ = cmd.Process.Kill()
	_, _ = cmd.Process.Wait()

	if _, err := GetLivePID(i); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("GetLivePID() error = %v, want os.ErrProcessDone", err)
	}
	if _, err := os.Stat(pidFilePath(i)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale PID file not removed: %v", err)
	}
}

func TestPIDFileInvalid(t *testing.T) {
	i, _ := pidFileTestInstance(t, "41021")
	for _, content := range []string{"", "not json", `{"pid":0}`, `{"pid":-5}`} {
		if err := os.WriteFile(pidFilePath(i), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if pid, ok := pidFromFile(i); ok {
			t.Errorf("content %q: pidFromFile() = %d, true", content, pid)
		}
	}
}

// A process owned by another user cannot be signalled, but is running.
func TestPIDFileProcessOfAnotherUser(t *testing.T) {
	i, cmd := pidFileTestInstance(t, "41022")
	writePIDFile(i, cmd.Process.Pid, cmd)
	i.host = &geneos.Host{Host: epermHost{host.NewLocal()}, Config: i.host.Config}

	if pid, err := GetLivePID(i); err != nil || pid != cmd.Process.Pid {
		t.Errorf("GetLivePID() = %d, %v, want %d", pid, err, cmd.Process.Pid)
	}
}

func TestStopRemovesPIDFile(t *testing.T) {
	requireProc(t)
	const name = "41023"
	cmd := startSleep(t, name)
	i := newProcTestInstance(t, "sleep", name)
	writePIDFile(i, cmd.Process.Pid, cmd)

	if err := Stop(i); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
	if _, err := os.Stat(pidFilePath(i)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("PID file not removed by Stop(): %v", err)
	}
}

// hidepidHost is a local host where /proc/PID is hidden, as with the
// hidepid mount option for the processes of other users
type hidepidHost struct{ host.Host }

func (h hidepidHost) ReadFile(name string) ([]byte, error) {
	if strings.HasPrefix(name, "/proc/") && name != "/proc/sys/kernel/random/boot_id" {
		return nil, os.ErrNotExist
	}
	return h.Host.ReadFile(name)
}

func (h hidepidHost) Glob(string) ([]string, error) { return nil, nil }

// With /proc/PID hidden only the boot and the process existing can be
// checked, which is still enough to find the process.
func TestPIDFileWithHiddenProc(t *testing.T) {
	i, cmd := pidFileTestInstance(t, "41024")
	writePIDFile(i, cmd.Process.Pid, cmd)
	i.host = &geneos.Host{Host: hidepidHost{host.NewLocal()}, Config: i.host.Config}

	if pid, err := GetLivePID(i); err != nil || pid != cmd.Process.Pid {
		t.Fatalf("GetLivePID() = %d, %v, want %d", pid, err, cmd.Process.Pid)
	}

	// the details of the process are not available, but it is running
	if pi, err := GetProcessInfo(i); err != nil || pi == nil || pi.PID != cmd.Process.Pid {
		t.Errorf("GetProcessInfo() = %+v, %v, want just PID %d", pi, err, cmd.Process.Pid)
	}

	// but a process that has gone, or a reboot, is still seen
	info := readTestPIDInfo(t, i)
	_, ticks, _ := strings.Cut(info.Identity, ":")
	info.Identity = "another-boot:" + ticks
	b, _ := json.Marshal(info)
	if err := os.WriteFile(pidFilePath(i), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := GetLivePID(i); !errors.Is(err, os.ErrProcessDone) {
		t.Errorf("after reboot GetLivePID() error = %v, want os.ErrProcessDone", err)
	}
}

// A reset of an instance that cannot be stopped, such as one started as
// root, must fail before removing anything, whether the process is found
// by scanning /proc or only by its PID file.
func TestResetFailsIfProcessCannotBeStopped(t *testing.T) {
	requireProc(t)

	for _, tt := range []struct {
		name   string
		binary string
	}{
		{"found by scanning", "sleep"},
		{"found by PID file only", "not-the-binary-name"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const name = "41030"
			cmd := startSleep(t, name)
			i := newProcTestInstance(t, tt.binary, name)
			writePIDFile(i, cmd.Process.Pid, cmd)
			i.host = &geneos.Host{Host: epermHost{host.NewLocal()}, Config: i.host.Config}
			purged := writeRollTestFile(t, i.rollTestInstance, "x.log", "x")

			err := Clean(i, FullClean(true))
			if !errors.Is(err, os.ErrPermission) {
				t.Fatalf("Clean() error = %v, want a permission error", err)
			}
			for _, f := range []string{purged, pidFilePath(i)} {
				if _, err := os.Stat(f); err != nil {
					t.Errorf("%s was removed although the instance could not be stopped: %v", f, err)
				}
			}
		})
	}
}
