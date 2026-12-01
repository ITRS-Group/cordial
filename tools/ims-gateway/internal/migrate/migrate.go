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

// Package migrate translates the configuration files of the
// `servicenow2` integration to those of the `ims-gateway` and the
// `geneos incident` commands.
//
// The proxy configuration, `servicenow2.proxy.yaml`, becomes an
// `ims-gateway.yaml` and the client configuration,
// `servicenow2.client.yaml`, becomes an `ims.yaml` for `geneos incident
// raise` and `geneos incident query`.
//
// The two programs use the same code to build, transform and submit
// incidents, and the differences between them are almost all in names:
//
//   - the top level sections: `servicenow` is now `snow` and `proxy` is
//     now `ims-gateway`
//
//   - the internal fields passed between client and proxy, which had a
//     single underscore prefix (`_subject`), have a double underscore
//     prefix and are grouped by use (`__incident_subject`). A field with
//     a single underscore prefix is no longer internal and would be
//     sent to ServiceNow
//
// Both files are translated so that they keep their meaning, and both
// have to be translated, as an old client cannot talk to a new
// gateway. The YAML is edited in place, so comments are kept, but
// comments are not rewritten and may refer to the old names.
package migrate

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// OldPath and NewPath are the default `server.path` of the servicenow2
// proxy and the ims-gateway. The client URL is the listen address
// followed by the path.
const (
	OldPath = "/snow/api/v2"
	NewPath = "/ims-gateway/api/v1"
)

// knownFields are the internal fields that have new names
var knownFields = map[string]string{
	// set by the client from the Geneos environment
	"_gateway":  "__itrs_gateway",
	"_probe":    "__itrs_probe",
	"_entity":   "__itrs_entity",
	"_sampler":  "__itrs_sampler",
	"_dataview": "__itrs_dataview",
	"_severity": "__itrs_severity",
	"_value":    "__itrs_value",
	"_row":      "__itrs_row",
	"_column":   "__itrs_column",
	"_headline": "__itrs_headline",
	"_profile":  "__itrs_profile",

	// used by the gateway to find the record
	"_table":           "__snow_table",
	"_cmdb_search":     "__snow_cmdb_search",
	"_cmdb_table":      "__snow_cmdb_table",
	"_cmdb_ci_default": "__snow_cmdb_ci_default",

	// the incident itself
	"_correlation_id": "__incident_correlation",
	"_subject":        "__incident_subject",
	"_text":           "__incident_body_text",
	"_update_only":    "__incident_update_only",

	// set by the gateway for the response messages
	"_timestamp": "__timestamp",
	"_number":    "__number",
	"_error":     "__error",
}

// reserved prefixes are those the gateway acts on. A field translated
// to one of these that is not a known field changes meaning, e.g. a
// `__snow_` prefix is removed and the field sent to ServiceNow.
var reservedPrefixes = []string{"__snow_", "__sdp_", "__itrs_", "__incident_"}

// Notes collects what was changed that a user needs to know about, and
// what could not be translated and has to be checked by hand.
type Notes struct {
	Changes []string
	Checks  []string

	generic map[string]string
}

func (n *Notes) change(format string, args ...any) {
	n.Changes = append(n.Changes, fmt.Sprintf(format, args...))
}

func (n *Notes) check(format string, args ...any) {
	n.Checks = append(n.Checks, fmt.Sprintf(format, args...))
}

// finish adds a summary of the fields renamed by the generic rule
func (n *Notes) finish() {
	if len(n.generic) == 0 {
		return
	}
	var names []string
	for k, v := range n.generic {
		names = append(names, k+" -> "+v)
	}
	sort.Strings(names)
	n.change("internal fields with no new name were given a double underscore prefix: %s", strings.Join(names, ", "))
	n.check("any Geneos Action or Effect that sets these fields on the command line must use the new names: %s", strings.Join(names, ", "))
}

// Field returns the new name of an internal field. Names that are not
// internal, i.e. that do not start with a single underscore, are
// returned unchanged.
func Field(name string) string {
	if !strings.HasPrefix(name, "_") || strings.HasPrefix(name, "__") {
		return name
	}
	if n, ok := knownFields[name]; ok {
		return n
	}
	return "_" + name
}

// field is [Field] that also records the use of the generic rule
func (n *Notes) field(name string) string {
	f := Field(name)
	if f == name {
		return f
	}
	if _, ok := knownFields[name]; !ok {
		if n.generic == nil {
			n.generic = map[string]string{}
		}
		if _, seen := n.generic[name]; !seen {
			for _, p := range reservedPrefixes {
				if strings.HasPrefix(f, p) {
					n.check("field %q becomes %q, which has the reserved prefix %q and is acted on by the gateway", name, f, p)
				}
			}
		}
		n.generic[name] = f
	}
	return f
}

var plainField = regexp.MustCompile(`^_[A-Za-z0-9_]*$`)

// pattern translates an entry in a list that is matched as a regular
// expression. Only plain field names can be translated.
func (n *Notes) pattern(where, p string) string {
	if plainField.MatchString(p) {
		return n.field(p)
	}
	if strings.Contains(p, "_") && strings.ContainsAny(p, `^$.*+?()[]{}|\`) {
		n.check("%s: pattern %q may match internal fields by their old names and was left as it is", where, p)
	}
	return p
}

// templateRef matches `${_name` in a template where the values are
// fields, such as the gateway response messages
var templateRef = regexp.MustCompile(`\$\{(_[A-Za-z0-9_]+)`)

func (n *Notes) template(s string) string {
	return templateRef.ReplaceAllStringFunc(s, func(m string) string {
		return "${" + n.field(m[2:])
	})
}

// fieldRef matches the names in a `${field:name1:name2:default}`
// expansion in the client, where all other references are to
// environment variables, which keep their names
var fieldRef = regexp.MustCompile(`\$\{field:([^}]*)\}`)

func (n *Notes) fieldRefs(s string) string {
	return fieldRef.ReplaceAllStringFunc(s, func(m string) string {
		parts := strings.Split(m[len("${field:"):len(m)-1], ":")
		// the last part is the default value, not a field
		for i := range len(parts) - 1 {
			parts[i] = n.field(parts[i])
		}
		return "${field:" + strings.Join(parts, ":") + "}"
	})
}

// ErrNotMapping is returned when a document is not a YAML mapping, such
// as an empty file
var ErrNotMapping = errors.New("configuration is not a YAML mapping")

// Proxy translates a `servicenow2.proxy.yaml` document to an
// `ims-gateway.yaml` document.
func Proxy(in []byte, source string) (out []byte, notes *Notes, err error) {
	notes = &Notes{}
	doc, root, err := parse(in)
	if err != nil {
		return nil, nil, err
	}

	if k, _ := lookup(root, "snow"); k != nil {
		return nil, nil, errors.New("configuration already has a `snow` section, it may already have been translated")
	}

	if server := value(root, "server"); server != nil {
		if k, _ := lookup(server, "log"); k != nil {
			if k2, _ := lookup(server, "logs"); k2 == nil {
				k.Value = "logs"
				notes.change("`server.log` is now `server.logs`")
			}
		}
		if p := value(server, "path"); p != nil && p.Kind == yaml.ScalarNode {
			if strings.TrimRight(p.Value, "/") == OldPath {
				p.Value = NewPath
				notes.change("`server.path` changed from the old default %q to the new default %q, clients are translated to match", OldPath, NewPath)
			} else {
				notes.check("`server.path` %q is not the old default and was kept; client URLs must be the listen address followed by this path, and `/snow/TABLE` is added to it for each request", p.Value)
			}
		}
	}

	k, snow := lookup(root, "servicenow")
	if k == nil {
		return nil, nil, errors.New("no `servicenow` section found, this does not look like a servicenow2 proxy configuration")
	}
	k.Value = "snow"
	notes.change("section `servicenow` is now `snow`")

	if tables := value(snow, "tables"); tables != nil && tables.Kind == yaml.SequenceNode {
		for i, t := range tables.Content {
			if t.Kind != yaml.MappingNode {
				continue
			}
			name := fmt.Sprintf("snow.tables[%d]", i)
			if nm := value(t, "name"); nm != nil {
				name = fmt.Sprintf("snow.tables[%s]", nm.Value)
			}
			proxyTable(notes, name, t)
		}
	}

	walkScalars(root, func(s *yaml.Node) {
		s.Value = strings.ReplaceAll(s.Value, "${config:servicenow.", "${config:snow.")
	})

	notes.finish()
	out, err = render(doc, "ims-gateway.yaml", source, notes)
	return
}

func proxyTable(notes *Notes, name string, t *yaml.Node) {
	if d := value(t, "defaults"); d != nil {
		renameKeys(notes, d)
	}

	if r := value(t, "response"); r != nil && r.Kind == yaml.MappingNode {
		for i := 1; i < len(r.Content); i += 2 {
			if v := r.Content[i]; v.Kind == yaml.ScalarNode {
				v.Value = notes.template(v.Value)
			}
		}
	}

	cs := value(t, "current-state")
	if cs == nil || cs.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i < len(cs.Content); i += 2 {
		state, tr := cs.Content[i].Value, cs.Content[i+1]
		if tr.Kind != yaml.MappingNode {
			continue
		}
		where := fmt.Sprintf("%s.current-state.%s", name, state)

		if d := value(tr, "defaults"); d != nil {
			renameKeys(notes, d)
		}
		if r := value(tr, "rename"); r != nil && r.Kind == yaml.MappingNode {
			for j, n := range r.Content {
				if n.Kind == yaml.ScalarNode {
					r.Content[j].Value = notes.field(n.Value)
				}
			}
		}
		for _, list := range []string{"remove", "must-include", "include", "exclude", "filter"} {
			if l := value(tr, list); l != nil {
				eachScalar(l, func(s *yaml.Node) {
					if list == "remove" || list == "must-include" {
						s.Value = notes.field(s.Value)
					} else {
						s.Value = notes.pattern(where+"."+list, s.Value)
					}
				})
			}
		}

		// `filter` is the old name of `include`
		if fk, fv := lookup(tr, "filter"); fk != nil {
			if _, iv := lookup(tr, "include"); iv != nil && iv.Kind == yaml.SequenceNode && fv.Kind == yaml.SequenceNode {
				iv.Content = append(iv.Content, fv.Content...)
				remove(tr, "filter")
				notes.change("%s: `filter` merged into `include`", where)
			} else if iv == nil {
				fk.Value = "include"
				notes.change("%s: `filter` is now `include`", where)
			} else {
				notes.check("%s: has both `filter` and `include`, merge them by hand", where)
			}
		}
	}
}

// Client translates a `servicenow2.client.yaml` document to an
// `ims.yaml` document for the `geneos incident` commands.
func Client(in []byte, source string) (out []byte, notes *Notes, err error) {
	notes = &Notes{}
	doc, root, err := parse(in)
	if err != nil {
		return nil, nil, err
	}

	if k, _ := lookup(root, "ims-gateway"); k != nil {
		return nil, nil, errors.New("configuration already has an `ims-gateway` section, it may already have been translated")
	}

	k, gw := lookup(root, "proxy")
	if k == nil {
		return nil, nil, errors.New("no `proxy` section found, this does not look like a servicenow2 client configuration")
	}
	k.Value = "ims-gateway"
	notes.change("section `proxy` is now `ims-gateway`")

	if gw.Kind == yaml.MappingNode {
		gw.Content = append([]*yaml.Node{scalar("type"), scalar("snow")}, gw.Content...)
		notes.change("`ims-gateway.type` set to `snow`")

		if u := value(gw, "url"); u != nil {
			eachScalar(u, func(s *yaml.Node) {
				trimmed := strings.TrimRight(s.Value, "/")
				if before, ok := strings.CutSuffix(trimmed, OldPath); ok {
					s.Value = before + NewPath
					notes.change("URL %q is now %q, to match the default gateway path", trimmed, s.Value)
				} else {
					notes.check("URL %q does not end with the old default path %q and was kept; it must match the gateway `server.path`", s.Value, OldPath)
				}
			})
		}

		if dk, dv := lookup(gw, "default-query"); dk != nil {
			remove(gw, "default-query")
			sk := scalar("snow")
			sk.HeadComment = dk.HeadComment
			dk.HeadComment = ""
			gw.Content = append(gw.Content, sk, &yaml.Node{
				Kind: yaml.MappingNode,
				Tag:  "!!map",
				Content: []*yaml.Node{
					dk, dv,
				},
			})
			notes.change("`proxy.default-query` is now `ims-gateway.snow.default-query`")
		}
	}

	if d := value(root, "defaults"); d != nil {
		actionGroup(notes, d)
	}
	if p := value(root, "profiles"); p != nil && p.Kind == yaml.MappingNode {
		for i := 1; i < len(p.Content); i += 2 {
			actionGroup(notes, p.Content[i])
		}
	}

	walkScalars(root, func(s *yaml.Node) {
		s.Value = strings.ReplaceAll(s.Value, "${config:proxy.default-query", "${config:ims-gateway.snow.default-query")
		s.Value = strings.ReplaceAll(s.Value, "${config:proxy.", "${config:ims-gateway.")
	})

	notes.check("the Geneos command changes from `servicenow2 client` to `geneos incident raise`; " +
		"`--table` is now `--snow-table`, `field=value` arguments are now `--field field=value` (or `NAME=value` for environment variables) " +
		"and the configuration file is `ims.yaml`")

	notes.finish()
	out, err = render(doc, "ims.yaml", source, notes)
	return
}

// actionGroup translates a sequence of client actions, see
// [ims.ProcessActionGroup]
func actionGroup(notes *Notes, group *yaml.Node) {
	if group.Kind != yaml.SequenceNode {
		return
	}
	for _, a := range group.Content {
		if a.Kind != yaml.MappingNode {
			continue
		}
		if s := value(a, "set"); s != nil && s.Kind == yaml.MappingNode {
			for i := 0; i < len(s.Content); i += 2 {
				s.Content[i].Value = notes.field(s.Content[i].Value)
				walkScalars(s.Content[i+1], func(v *yaml.Node) {
					v.Value = notes.fieldRefs(v.Value)
				})
			}
		}
		if u := value(a, "unset"); u != nil {
			eachScalar(u, func(s *yaml.Node) { s.Value = notes.field(s.Value) })
		}
		if i := value(a, "if"); i != nil {
			walkScalars(i, func(v *yaml.Node) { v.Value = notes.fieldRefs(v.Value) })
		}
		if sg := value(a, "subgroup"); sg != nil {
			actionGroup(notes, sg)
		}
	}
}

// YAML helpers

func parse(in []byte) (doc, root *yaml.Node, err error) {
	doc = &yaml.Node{}
	if err = yaml.Unmarshal(in, doc); err != nil {
		return nil, nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, ErrNotMapping
	}
	return doc, doc.Content[0], nil
}

func render(doc *yaml.Node, target, source string, notes *Notes) ([]byte, error) {
	header := []string{
		fmt.Sprintf("%s translated from %s by `ims-gateway migrate`", target, source),
	}
	if len(notes.Checks) > 0 {
		header = append(header, "", "Check by hand:")
		for _, c := range notes.Checks {
			header = append(header, "  - "+c)
		}
	}
	h := strings.Join(header, "\n")
	if doc.HeadComment != "" {
		h += "\n\n" + doc.HeadComment
	}
	doc.HeadComment = h

	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func scalar(v string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// lookup returns the key and value nodes for key in mapping m
func lookup(m *yaml.Node, key string) (k, v *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

func value(m *yaml.Node, key string) *yaml.Node {
	_, v := lookup(m, key)
	return v
}

func remove(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = slices.Delete(m.Content, i, i+2)
			return
		}
	}
}

// renameKeys translates the keys of a mapping of fields
func renameKeys(notes *Notes, m *yaml.Node) {
	if m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i < len(m.Content); i += 2 {
		m.Content[i].Value = notes.field(m.Content[i].Value)
	}
}

// eachScalar calls fn for a scalar, or for each scalar in a sequence
func eachScalar(n *yaml.Node, fn func(*yaml.Node)) {
	switch n.Kind {
	case yaml.ScalarNode:
		fn(n)
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				fn(c)
			}
		}
	}
}

// walkScalars calls fn for every scalar value (not mapping keys) below n
func walkScalars(n *yaml.Node, fn func(*yaml.Node)) {
	switch n.Kind {
	case yaml.ScalarNode:
		fn(n)
	case yaml.MappingNode:
		for i := 1; i < len(n.Content); i += 2 {
			walkScalars(n.Content[i], fn)
		}
	case yaml.SequenceNode, yaml.DocumentNode:
		for _, c := range n.Content {
			walkScalars(c, fn)
		}
	case yaml.AliasNode:
		// the anchor is translated where it is defined
	}
}
