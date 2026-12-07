/*
Copyright © 2022 ITRS Group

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
	"errors"
	"fmt"
	"log/slog"
	"os"
	"syscall"
	"time"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
)

// Stop an instance. Options must be [StopOption] types but the
// signature will accept 'any' to avoid import loops from the geneos
// package.
//
// TODO: check for managed CAs and wait for those too.
func Stop(i geneos.Instance, options ...any) (err error) {
	var stoppedPID int

	stopOptions := []StopOption{}
	for _, o := range options {
		if option, ok := o.(StopOption); ok {
			stopOptions = append(stopOptions, option)
		}
	}
	opts := evalStopOptions(stopOptions...)

	if !opts.force && IsProtected(i) {
		return geneos.ErrProtected
	}

	wasRunning := IsRunning(i)
	if wasRunning {
		stoppedPID, _ = GetPID(i)
	}
	if wasRunning && !opts.skipAudit {
		defer func() {
			args := []any{}
			if stoppedPID > 0 {
				args = append(args, slog.Int("pid", stoppedPID))
			}
			i.AuditEvent("action/stop", err, args...)
		}()
	}

	if !wasRunning {
		i.Log().Debug("not running")
		return os.ErrProcessDone
	}

	defer func() {
		if err == nil {
			removePIDFile(i)
		}
	}()

	if !opts.kill {
		if err = Signal(i, syscall.SIGTERM); errors.Is(err, os.ErrProcessDone) {
			return nil
		}

		if errors.Is(err, syscall.EPERM) {
			return os.ErrPermission
		}

		for range 10 {
			time.Sleep(250 * time.Millisecond)
			if err = Signal(i, syscall.SIGTERM); errors.Is(err, os.ErrProcessDone) {
				return nil
			}
		}

		if !IsRunning(i) {
			return nil
		}
	}

	signalErr := Signal(i, syscall.SIGKILL)
	if errors.Is(signalErr, os.ErrProcessDone) {
		return nil
	}

	// SIGKILL cannot be handled but the process may take a while to go,
	// or be unable to, so wait for it for a bounded time
	deadline := time.Now().Add(killWait)
	for {
		time.Sleep(killPoll)
		if !IsRunning(i) {
			return nil
		}
		if !time.Now().Before(deadline) {
			break
		}
	}

	if stoppedPID > 0 {
		err = fmt.Errorf("%w: pid %d", ErrStillRunning, stoppedPID)
	} else {
		err = ErrStillRunning
	}
	if signalErr != nil {
		err = fmt.Errorf("%w (signal error: %w)", err, signalErr)
	}
	return
}

// ErrStillRunning is returned by [Stop] if the process of an instance is
// still running after it has been sent SIGKILL and waited for.
var ErrStillRunning = errors.New("process still running after SIGKILL")

// how long, and how often, to check for a process to be gone after it
// is killed
var (
	killWait = 5 * time.Second
	killPoll = 250 * time.Millisecond
)

type stopOptions struct {
	force     bool
	kill      bool
	skipAudit bool
}

// StopOption TODO: Describe its purpose and intended use.
type StopOption func(*stopOptions)

func evalStopOptions(options ...StopOption) *stopOptions {
	so := &stopOptions{}
	for _, opt := range options {
		opt(so)
	}
	return so
}

// WithStopForce TODO: Document its behavior, inputs, and effects.
func WithStopForce(force bool) StopOption {
	return func(so *stopOptions) {
		so.force = force
	}
}

// WithStopKill TODO: Document its behavior, inputs, and effects.
func WithStopKill(kill bool) StopOption {
	return func(so *stopOptions) {
		so.kill = kill
	}
}

// WithoutStopAudit suppresses the operational audit log entry for this stop.
func WithoutStopAudit() StopOption {
	return func(so *stopOptions) {
		so.skipAudit = true
	}
}
