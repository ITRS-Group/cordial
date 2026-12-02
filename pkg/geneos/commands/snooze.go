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

package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
)

// the largest number of targets sent in a single multiple target
// command, which is the Gateway default limit
const multiTargetBatch = 100

// snoozeCommand returns the name of the snooze command to use for the
// type of target. The Gateway has one command for the gateway,
// probe and managed entity levels and another for the sampler, dataview
// and cell levels, which can also apply to the same item on other
// managed entities.
func snoozeCommand(target *xpath.XPath, entityCommand, itemCommand string) (command string, item bool, err error) {
	switch {
	case target == nil:
		return "", false, fmt.Errorf("%w: no target", ErrUnsupportedTarget)
	case target.IsGateway() || target.IsProbe() || target.IsEntity():
		return entityCommand, false, nil
	case target.IsSampler() || target.IsDataview() || target.IsHeadline() || target.IsTableCell():
		return itemCommand, true, nil
	}
	return "", false, fmt.Errorf("%w: %s", ErrUnsupportedTarget, target)
}

// runSnooze runs a snooze command against all the items matched by
// target that support it, using as few requests as possible. If there are
// no targets then an error wrapping [ErrNoMatch] is returned.
func (c *Connection) runSnooze(ctx context.Context, command string, target *xpath.XPath, args ...ArgOption) (responses []CommandResponse, err error) {
	targets, err := c.CommandTargets(ctx, command, target)
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoMatch, target)
	}

	var errs []error
	for len(targets) > 0 {
		n := min(len(targets), multiTargetBatch)
		crs, err := c.RunCommandMulti(ctx, command, targets[:n], n, args...)
		responses = append(responses, crs...)
		if err != nil {
			errs = append(errs, err)
			// a rejected request is not worth repeating for the
			// remaining batches
			var restErr *Error
			if len(crs) == 0 && errors.As(err, &restErr) {
				break
			}
		}
		targets = targets[n:]
	}
	return responses, errors.Join(errs...)
}

// SnoozeManual snoozes the items matched by target until they are
// manually unsnoozed, with info as the comment. The target can be a
// gateway, probe, managed entity, sampler, dataview, headline or table
// cell, otherwise an error wrapping [ErrUnsupportedTarget] is returned.
// For the item types the snooze applies only to the matched managed
// entity.
func (c *Connection) SnoozeManual(ctx context.Context, target *xpath.XPath, info string) (err error) {
	command, item, err := snoozeCommand(target, "/SNOOZE:manual", "/SNOOZE:manualAllMe")
	if err != nil {
		return err
	}
	args := []ArgOption{Arg(1, info)}
	if item {
		args = append(args, Arg(5, "this"))
	}
	_, err = c.runSnooze(ctx, command, target, args...)
	return err
}

// Unsnooze removes the snoozing of the items matched by target. The
// target can be of the same types as for [Connection.SnoozeManual].
// Only items that are snoozed are matched, so if none are then an error
// wrapping [ErrNoMatch] is returned. For the item types the snooze is
// removed only for the matched managed entity.
func (c *Connection) Unsnooze(ctx context.Context, target *xpath.XPath) (err error) {
	command, item, err := snoozeCommand(target, "/SNOOZE:unsnooze", "/SNOOZE:unsnoozeAllMe")
	if err != nil {
		return err
	}
	var args []ArgOption
	if item {
		args = append(args, Arg(1, "this"))
	}
	_, err = c.runSnooze(ctx, command, target, args...)
	return err
}

// SnoozeInfo returns the snooze details, in the stdout of each
// response, for each snoozed item matched by target. If there are none
// then an error wrapping [ErrNoMatch] is returned.
func (c *Connection) SnoozeInfo(ctx context.Context, target *xpath.XPath) (crs []CommandResponse, err error) {
	return c.runSnooze(ctx, "/SNOOZE:info", target)
}
