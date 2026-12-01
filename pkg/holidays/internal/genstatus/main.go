// Command genstatus regenerates the status type, sampler, rules and knowledge
// base links in each regional holiday include, from the calendars the includes
// define and the refresh status table refresh-status.csv.
//
// Run it from pkg/holidays, normally with go generate. With -check it changes
// nothing and exits non-zero if an include is out of date.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/itrs-group/cordial/pkg/holidays/internal/statusgen"
)

func main() {
	check := flag.Bool("check", false, "report out-of-date includes instead of rewriting them")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "genstatus:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	f, err := os.Open("refresh-status.csv")
	if err != nil {
		return err
	}
	statuses, err := statusgen.LoadStatuses(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("refresh-status.csv: %w", err)
	}
	files, err := filepath.Glob("files/holidays.layer0.*.xml")
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no includes found; run from pkg/holidays")
	}
	sort.Strings(files)
	known := make(map[string]bool)
	var stale []string
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		calendars, err := statusgen.CalendarNames(data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		for _, c := range calendars {
			known[c] = true
		}
		out, err := statusgen.Update(data, statuses)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if bytes.Equal(out, data) {
			continue
		}
		stale = append(stale, name)
		if !check {
			if err := os.WriteFile(name, out, 0o644); err != nil {
				return err
			}
			fmt.Println("updated", name)
		}
	}
	for c := range statuses {
		if !known[c] {
			return fmt.Errorf("refresh-status.csv lists %q, which no include defines", c)
		}
	}
	if check && len(stale) > 0 {
		return fmt.Errorf("out of date, run go generate ./pkg/holidays: %v", stale)
	}
	return nil
}
