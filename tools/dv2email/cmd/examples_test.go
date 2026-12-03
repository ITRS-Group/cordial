package cmd

import (
	"bytes"
	htmpl "html/template"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	ttmpl "text/template"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/commands"
)

func TestSplitFunc(t *testing.T) {
	if got := splitFunc("", "\n"); len(got) != 0 {
		t.Errorf("empty string gave %q", got)
	}
	if got, want := splitFunc(" a\n\nb \n", "\n"), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

// TestExampleTemplates renders each shipped example template with
// alert, clear and no alert environments. Set EXAMPLES_OUT to a
// directory to keep the HTML for viewing in a browser.
func TestExampleTemplates(t *testing.T) {
	cols := []string{"partitionName", "freeSpace", "percentageUsed", "fileSystem", "freeInodes", "totalInodes", "totalSpace", "device", "status"}
	disk := []struct {
		name, sev string
		cells     []string
	}{
		{"/", "OK", []string{"739182 MB", "19 %", "ext4", "60407422", "62447616", "959270 MB", "/dev/nvme0n1p2", "OK"}},
		{"/boot/efi", "UNDEFINED", []string{"1067 MB", "1 %", "vfat", "0", "0", "1073 MB", "/dev/nvme0n1p1", "OK"}},
		{"/media/hdd0", "CRITICAL", []string{"611104 MB", "99 %", "btrfs", "0", "0", "31500343 MB", "/dev/sdf", "OK"}},
		{"/media/nvme0", "OK", []string{"523409 MB", "43 %", "ext4", "61705101", "62513152", "960331 MB", "/dev/nvme2n1p1", "OK"}},
	}
	dv := &commands.Dataview{
		Name:          "Disk",
		SampleTime:    time.Date(2026, 12, 4, 9, 42, 10, 0, time.UTC),
		HeadlineOrder: []string{"totalFreeSpace"},
		Headlines:     map[string]commands.DataItem{"totalFreeSpace": {Value: "1952216 MB"}},
		ColumnOrder:   cols,
		Table:         map[string]map[string]commands.DataItem{},
	}
	for _, r := range disk {
		dv.RowOrder = append(dv.RowOrder, r.name)
		row := map[string]commands.DataItem{}
		for i, v := range r.cells {
			item := commands.DataItem{Value: v}
			if cols[i+1] == "percentageUsed" {
				item.Severity = r.sev
			}
			row[cols[i+1]] = item
		}
		dv.Table[r.name] = row
	}
	envs := map[string]map[string]string{
		"alert": {
			"_ALERT_TYPE": "Alert", "_SEVERITY": "CRITICAL", "_VALUE": "99 %",
			"_ROWNAME": "/media/hdd0", "_COLUMN": "percentageUsed", "_RULE": "Disk > Used > Critical", "_REPEATCOUNT": "3", "_ALERT_CREATED": "2026-12-04 09:12:31", "_GATEWAY": "best-practice", "_PROBE": "tp2", "_MANAGED_ENTITY": "tp2-prod-db01", "_SAMPLER": "Disk", "_DATAVIEW": "Disk",
			"_KBA_URLS": "https://kb.example.com/one\nhttps://kb.example.com/two",
		},
		"clear": {
			"_ALERT_TYPE": "Clear", "_SEVERITY": "OK", "_VALUE": "42 %", "_ALERT_CLEARED": "2026-12-04 10:01:02",
			"_ROWNAME": "/media/hdd0", "_COLUMN": "percentageUsed", "_RULE": "Disk > Used > Critical",
			"_GATEWAY": "best-practice", "_PROBE": "tp2", "_MANAGED_ENTITY": "tp2-prod-db01", "_SAMPLER": "Disk", "_DATAVIEW": "Disk",
		},
		"none": {},
	}

	for _, name := range []string{"ac2-style", "material"} {
		hb, err := os.ReadFile(filepath.Join("..", "examples", name+".html.gotmpl"))
		if err != nil {
			t.Fatal(err)
		}
		tb, err := os.ReadFile(filepath.Join("..", "examples", name+".text.gotmpl"))
		if err != nil {
			t.Fatal(err)
		}
		ht, err := htmpl.New("h").Funcs(templateFuncs).Parse(string(hb))
		if err != nil {
			t.Fatal(name, err)
		}
		tt, err := ttmpl.New("t").Funcs(templateFuncs).Parse(string(tb))
		if err != nil {
			t.Fatal(name, err)
		}
		for envName, env := range envs {
			data := DV2EMailData{Dataviews: []*commands.Dataview{dv}, Env: env}
			var h, x bytes.Buffer
			if err := ht.Execute(&h, data); err != nil {
				t.Fatal(name, envName, err)
			}
			if err := tt.Execute(&x, data); err != nil {
				t.Fatal(name, envName, err)
			}
			if envName == "alert" {
				for _, want := range []string{`<a href="https://kb.example.com/two">`, "target"} {
					if !strings.Contains(h.String(), want) {
						t.Errorf("%s: html missing %q", name, want)
					}
				}
				if !strings.Contains(x.String(), "* https://kb.example.com/one") {
					t.Errorf("%s: text missing KBA list: %s", name, x.String())
				}
			}
			if envName == "none" && strings.Contains(h.String(), "Knowledge base") {
				t.Errorf("%s: KBA section shown without URLs", name)
			}
			if out := os.Getenv("EXAMPLES_OUT"); out != "" {
				os.WriteFile(filepath.Join(out, name+"-"+envName+".html"), h.Bytes(), 0o644)
				os.WriteFile(filepath.Join(out, name+"-"+envName+".txt"), x.Bytes(), 0o644)
			}
		}
	}
}
