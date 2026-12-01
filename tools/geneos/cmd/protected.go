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
)

// AllowProtected is set by the `--protected` option of the commands
// that change instances, to allow them to act on instances marked
// protected (see the `protect` command).
var AllowProtected bool

// AddProtectedFlag adds the `--protected` option to command c. The
// command must check instance.IsProtected, or call
// instance.CheckProtected, with AllowProtected.
func AddProtectedFlag(c *cobra.Command) {
	c.Flags().BoolVar(&AllowProtected, "protected", false, "Also act on instances marked protected")
}
