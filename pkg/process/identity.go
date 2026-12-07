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

package process

import (
	"fmt"
	"strings"

	"github.com/itrs-group/cordial/pkg/host"
)

// BootID returns the identifier of the current boot of host h, or an
// empty string if it cannot be read, for example on a host without
// /proc. The file is readable by every user.
func BootID(h host.Host) string {
	b, err := h.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// StartTicks returns the start time of process pid, in clock ticks
// after the host booted, which with [BootID] identifies a process even
// if its PID is later reused. An empty string is returned if it cannot
// be read. Unlike the exe and cwd links, /proc/PID/stat is readable for
// processes of other users unless /proc is mounted with hidepid.
func StartTicks(h host.Host, pid int) string {
	stat, err := h.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return ""
	}
	// the command name, in brackets, can contain spaces and brackets,
	// so count the fields after the last closing bracket. Field 3 is
	// the first of them and the start time is field 22.
	s := string(stat)
	closing := strings.LastIndex(s, ")")
	if closing < 0 {
		return ""
	}
	fields := strings.Fields(s[closing+1:])
	if len(fields) < 20 {
		return ""
	}
	return fields[19]
}

// Identity returns a string that identifies process pid on host h for
// the life of the current boot, in the format BOOTID:TICKS. Either part
// can be empty if it cannot be read.
func Identity(h host.Host, pid int) string {
	return BootID(h) + ":" + StartTicks(h, pid)
}
