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

package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/itrs-group/cordial/pkg/process"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// The PID file of an instance records the process that `geneos start`
// created, so that it can be found again by a user who cannot look at
// the process in /proc, for example because it was started as root. It
// is only a fallback when the process cannot be found by scanning
// /proc, and is used only on the local host. The file is always made
// readable by everyone, whatever the umask of the user that starts the
// instance, but contains nothing that is secret: no arguments or
// environment are recorded.
const pidFileMode os.FileMode = 0o644

// pidFilePath returns the path of the PID file of the instance, which is
// in the instance directory, like the other component files.
func pidFilePath(i geneos.Instance) string {
	return ComponentFilepath(i, "pid")
}

// writePIDFile records the process started with cmd for the instance.
// The file is written to a temporary name and renamed, so that a reader
// never sees part of it and so that a file left by another user, which
// cannot be written to, can be replaced if the directory allows it. Any
// error is logged but is not returned, as the instance has started.
func writePIDFile(i geneos.Instance, pid int, cmd *exec.Cmd) {
	h := i.Host()
	if pid <= 0 || !h.IsLocalhost() {
		return
	}

	info := process.PIDInfo{
		PID:        pid,
		Executable: cmd.Path,
		Started:    time.Now().Truncate(time.Second),
		Identity:   process.Identity(h, pid),
	}
	b, err := json.Marshal(info)
	if err != nil {
		return
	}

	path := pidFilePath(i)
	tmp := path + ".tmp"
	if err = h.WriteFile(tmp, append(b, '\n'), pidFileMode); err == nil {
		// the mode given to WriteFile is changed by the umask, and only
		// applies if the file is created, so set it explicitly
		if err = h.GetFs().Chmod(tmp, pidFileMode); err == nil {
			err = h.Rename(tmp, path)
		}
	}
	if err != nil {
		h.Remove(tmp)
		i.Log().Debug("cannot write PID file", slog.String("path", path), slog.Any("error", err))
	}
}

// removePIDFile removes the PID file of the instance, if it can be.
func removePIDFile(i geneos.Instance) {
	if h := i.Host(); h.IsLocalhost() {
		h.Remove(pidFilePath(i))
	}
}

// pidFromFile returns the PID recorded in the PID file of the instance
// if that process is still running, and is the one that was started. If
// the file is for a process that has gone, or has been replaced by
// another that reuses the PID, it is stale and is removed if possible.
//
// The process has to exist, which is checked by sending signal 0 to it,
// where a permission error still means that it exists. Then, in order:
//
//   - if the host has rebooted since the file was written, it is stale
//
//   - if the start time of the process can be read and is not the one
//     recorded, it is stale
//
//   - if the command line of the process can be read and its program is
//     not the one recorded, it is stale
//
//   - the process is confirmed if either of those could be read and
//     matched, or, when /proc is hidden from the user (hidepid), if
//     only the boot is known to be the same
func pidFromFile(i geneos.Instance) (pid int, ok bool) {
	h := i.Host()
	if !h.IsLocalhost() {
		return 0, false
	}

	path := pidFilePath(i)
	b, err := h.ReadFile(path)
	if err != nil {
		return 0, false
	}

	stale := func(reason string) (int, bool) {
		i.Log().Debug("ignoring stale PID file", slog.String("path", path), slog.String("reason", reason))
		h.Remove(path)
		return 0, false
	}

	var info process.PIDInfo
	if err = json.Unmarshal(b, &info); err != nil || info.PID <= 0 {
		return stale("not valid")
	}

	if err = h.Signal(info.PID, 0); err != nil && !errors.Is(err, syscall.EPERM) && !errors.Is(err, os.ErrPermission) {
		return stale("process has gone")
	}

	boot, ticks, _ := strings.Cut(info.Identity, ":")
	currentBoot := process.BootID(h)
	if boot == "" || currentBoot == "" {
		// without a boot ID there is nothing to say the PID has not
		// been reused for another process
		return 0, false
	}
	if boot != currentBoot {
		return stale("host has rebooted")
	}

	if current := process.StartTicks(h, info.PID); current != "" && ticks != "" {
		if current != ticks {
			return stale("PID reused, start time differs")
		}
	}
	if cmdline, err := h.ReadFile(fmt.Sprintf("/proc/%d/cmdline", info.PID)); err == nil && len(cmdline) > 0 {
		argv0, _, _ := strings.Cut(string(cmdline), "\x00")
		if filepath.Base(argv0) != filepath.Base(info.Executable) {
			return stale("PID reused, program differs")
		}
	}
	return info.PID, true
}
