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

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
)

// AddDryRunFlag adds a `--dry-run` option to command c. With it the
// command lists the instances that it would act on without changing
// them. Only add it to commands that make no changes outside of
// instance.Do and the related functions, or that check
// instance.DryRun before doing so.
func AddDryRunFlag(c *cobra.Command) {
	c.Flags().BoolVarP(&instance.DryRun, "dry-run", "n", false, "List the instances selected, without acting on them.\nPer-instance checks, such as protection or expiry, are not applied")
}
