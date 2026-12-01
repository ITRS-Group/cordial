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

package migrate

import (
	"bytes"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/ims"
)

const (
	oldProxyExample  = "../../../../integrations/servicenow2/servicenow2.proxy.example.yaml"
	oldClientExample = "../../../../integrations/servicenow2/servicenow2.client.example.yaml"
	newProxyExample  = "../../ims-gateway.example.yaml"
)

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decode(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := yaml.Unmarshal(b, &m); err != nil {
		t.Fatalf("output is not valid YAML: %v\n%s", err, b)
	}
	return m
}

func TestField(t *testing.T) {
	for in, want := range map[string]string{
		"_subject":          "__incident_subject",
		"_text":             "__incident_body_text",
		"_correlation_id":   "__incident_correlation",
		"_cmdb_search":      "__snow_cmdb_search",
		"_gateway":          "__itrs_gateway",
		"_number":           "__number",
		"_myfield":          "__myfield",
		"short_description": "short_description",
		"__already":         "__already",
		"_":                 "__",
	} {
		if got := Field(in); got != want {
			t.Errorf("Field(%q) = %q, want %q", in, got, want)
		}
	}
}

// the translated example has the same tables as the hand written
// ims-gateway example, which was made from it
func TestProxyExample(t *testing.T) {
	out, notes, err := Proxy(readFile(t, oldProxyExample), "old")
	if err != nil {
		t.Fatal(err)
	}
	got := decode(t, out)
	want := decode(t, readFile(t, newProxyExample))

	if _, ok := got["servicenow"]; ok {
		t.Error("`servicenow` section still present")
	}
	gotSnow, _ := got["snow"].(map[string]any)
	wantSnow, _ := want["snow"].(map[string]any)
	if !reflect.DeepEqual(gotSnow["tables"], wantSnow["tables"]) {
		t.Errorf("tables differ\ngot:  %v\nwant: %v", gotSnow["tables"], wantSnow["tables"])
	}
	server, _ := got["server"].(map[string]any)
	if server["path"] != NewPath {
		t.Errorf("server.path = %v", server["path"])
	}
	if len(notes.Checks) != 0 {
		t.Errorf("unexpected checks: %v", notes.Checks)
	}
	// comments are kept
	if !bytes.Contains(out, []byte("# current state 0 - doesn't exist")) {
		t.Error("comments were not kept")
	}
}

func TestProxyDetails(t *testing.T) {
	in := `
server:
  path: /custom
  log:
    max-size: 10
servicenow:
  url: ${config:servicenow.base}
  tables:
    - name: incident
      search: "cmdb_ci=${cmdb_ci}^assignment_group=${config:servicenow.group}"
      current-state:
        1:
          filter: [ state, work_notes ]
        2:
          filter: [ state ]
          include: [ _text ]
        3:
          exclude: [ "^_.*" ]
          rename:
            _mine: _theirs
`
	out, notes, err := Proxy([]byte(in), "test")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"path: /custom",
		"logs:",
		"url: ${config:snow.base}",
		"assignment_group=${config:snow.group}",
		"include: [state, work_notes]",
		"include: [__incident_body_text, state]",
		"__mine: __theirs",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("output does not contain %q\n%s", want, s)
		}
	}
	if strings.Contains(s, "filter") {
		t.Errorf("`filter` still present\n%s", s)
	}
	checks := strings.Join(notes.Checks, "\n")
	for _, want := range []string{"/custom", `"^_.*"`, "_mine", "_theirs"} {
		if !strings.Contains(checks, want) {
			t.Errorf("checks do not mention %q: %v", want, notes.Checks)
		}
	}
	// the checks are also at the top of the file
	if !strings.Contains(s, "# Check by hand:") {
		t.Errorf("checks not in header\n%s", s)
	}
}

func TestProxyRejects(t *testing.T) {
	for name, in := range map[string]string{
		"empty":           "",
		"not servicenow2": "server:\n  listen: x\n",
		"translated":      "snow:\n  url: x\nservicenow:\n  url: y\n",
	} {
		if _, _, err := Proxy([]byte(in), "test"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestClientExample(t *testing.T) {
	out, _, err := Client(readFile(t, oldClientExample), "old")
	if err != nil {
		t.Fatal(err)
	}
	got := decode(t, out)
	gw, _ := got["ims-gateway"].(map[string]any)
	if gw["type"] != "snow" || gw["url"] != "http://localhost:3000"+NewPath {
		t.Errorf("ims-gateway = %v", gw)
	}
	if snow, _ := gw["snow"].(map[string]any); snow["default-query"] != "active=true^opened_by.user_name=geneos" {
		t.Errorf("ims-gateway.snow = %v", gw["snow"])
	}
	if _, ok := gw["default-query"]; ok {
		t.Error("default-query not moved")
	}
}

func TestClientDetails(t *testing.T) {
	in := `
proxy:
  url: [ "https://a:1/custom", "https://b:1/snow/api/v2/" ]
defaults:
  - set:
      _subject: ${_GATEWAY} ${field:_text:_other:default}
    unset: _row
  - if: ${field:_flag:false}
    subgroup:
      - set:
          _deep: x
        unset: [ _a, impact ]
`
	out, notes, err := Client([]byte(in), "test")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"https://a:1/custom",
		"https://b:1" + NewPath,
		"__incident_subject: ${_GATEWAY} ${field:__incident_body_text:__other:default}",
		"unset: __itrs_row",
		"if: ${field:__flag:false}",
		"__deep: x",
		"unset: [__a, impact]",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("output does not contain %q\n%s", want, s)
		}
	}
	if !strings.Contains(strings.Join(notes.Checks, "\n"), "https://a:1/custom") {
		t.Errorf("custom URL not in checks: %v", notes.Checks)
	}
}

// building an incident from the translated configuration gives the
// same fields, with the new names, and so the same correlation ID, as
// the original, for each of the profiles
func TestClientBuildsSameIncident(t *testing.T) {
	old := readFile(t, oldClientExample)
	out, _, err := Client(old, "old")
	if err != nil {
		t.Fatal(err)
	}

	load := func(b []byte) *config.Config {
		t.Helper()
		cf, err := config.Read("test", config.Reader(bytes.NewReader(b)), config.Format("yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return cf
	}
	oldCf, newCf := load(old), load(out)

	envs := []map[string]string{
		{"_SEVERITY": "CRITICAL", "_ALERT_TYPE": "Alert"},
		{"_SEVERITY": "WARNING", "_ALERT_TYPE": "Alert", "_REPEATCOUNT": "1"},
		{"_SEVERITY": "OK", "_ALERT_TYPE": "Clear"},
		{"_SEVERITY": "CRITICAL", "_ALERT_TYPE": "Alert", "_PLUGINNAME": "FKM", "_DATAVIEW": "name", "_filename": "/var/log/x", "_triggerDetails": "2026-01-01 10:00:00 boom"},
		{"_SEVERITY": "CRITICAL", "_ALERT_TYPE": "Alert", "_TAGS": "core", "_DATAVIEW": "Connectivity"},
	}
	for _, profile := range []string{"", "infra", "opsview"} {
		for _, env := range envs {
			t.Run(profile+"/"+env["_SEVERITY"]+env["_DATAVIEW"], func(t *testing.T) {
				for k, v := range map[string]string{"_GATEWAY": "gw", "_NETPROBE_HOST": "host", "_MANAGED_ENTITY": "me", "_ROWNAME": "row", "_COLUMN": "col", "_VALUE": "v"} {
					t.Setenv(k, v)
				}
				for k, v := range env {
					t.Setenv(k, v)
				}

				oldIncident, newIncident := make(ims.Values), make(ims.Values)
				oldErr := ims.BuildIncident(oldCf, oldIncident, profile, "_profile")
				newErr := ims.BuildIncident(newCf, newIncident, profile, ims.PROFILE)
				if (oldErr == nil) != (newErr == nil) {
					t.Fatalf("errors differ: %v, %v", oldErr, newErr)
				}

				if newErr == nil && (newIncident["__incident_subject"] == "" || newIncident["__incident_correlation"] == "") {
					t.Fatalf("incident not built: %v", newIncident)
				}

				want := make(ims.Values)
				for k, v := range oldIncident {
					want[Field(k)] = v
				}
				if !maps.Equal(want, newIncident) {
					keys := slices.Sorted(maps.Keys(want))
					t.Errorf("incidents differ\nwant: %v\ngot:  %v (%v)", want, newIncident, keys)
				}
			})
		}
	}
}
