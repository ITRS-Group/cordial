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

import "strings"

// splitFunc is the `split` function available to both the text and
// HTML templates. It splits s on sep and returns the non-blank items
// with surrounding white space removed, so an empty or unset value (a
// missing environment variable, for example) gives an empty slice that
// `range` skips. The Geneos _KBA_URLS variable is newline separated,
// so use it like this:
//
//	{{range split .Env._KBA_URLS "\n"}}<a href="{{.}}">{{.}}</a>{{end}}
func splitFunc(s, sep string) (items []string) {
	for _, item := range strings.Split(s, sep) {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return
}

// templateFuncs is the function map for all templates
var templateFuncs = map[string]any{
	"split": splitFunc,
}
