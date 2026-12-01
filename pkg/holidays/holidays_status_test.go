package holidays

import (
	"encoding/xml"
	"html"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	geneosxml "github.com/itrs-group/cordial/pkg/geneos"
	"github.com/itrs-group/cordial/pkg/holidays/internal/statusgen"
)

var (
	statusInsertPattern = regexp.MustCompile(`(?s)INSERT INTO (holiday_calendars_[a-z_]+) \(calendar, kind, confidence, gathered, refresh, last_date, note, recurring, dated\) VALUES(.*?);\s*$`)
	statusRowPattern    = regexp.MustCompile(`\(('(?:[^']|'')*'), ('(?:[^']|'')*'), ('(?:[^']|'')*'), ('(?:[^']|'')*'), ('(?:[^']|'')*'), (NULL|'[^']*'), ('(?:[^']|'')*'), ('[^']*'), ('[^']*')\)`)
	gatheredPattern     = regexp.MustCompile(`Gathered: (\d{4}-\d{2}-\d{2})`)
	confidencePattern   = regexp.MustCompile(`Confidence: (High|Medium|Low)\b`)
	sourcesPattern      = regexp.MustCompile(`(?s)Sources?:(.*?)(?:\n\s*\n\s*Notes?:|\nNotes?:|\z)`)
	sourceURLPattern    = regexp.MustCompile(`https?://[^\s<>]+`)
)

type statusRow struct {
	calendar, kind, confidence, gathered, refresh, lastDate, note, recurring, dated string
}

func unquoteSQL(s string) string {
	return strings.ReplaceAll(strings.Trim(s, "'"), "''", "'")
}

// TestHolidayStatusTables checks that a regional include's static status
// table agrees with the calendar definitions in the same file, and that its
// type, sampler and rules are wired together.
func TestHolidayStatusTables(t *testing.T) {
	var checked int
	for _, region := range []string{"af", "as", "eu", "in", "na", "oc", "sa"} {
		raw, err := Files.ReadFile("files/holidays.layer0." + region + ".xml")
		if err != nil {
			t.Fatal(err)
		}
		text, err := includeText(raw)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text, "holiday_calendars_") {
			t.Errorf("%s: regional include has no status table", region)
			continue
		}
		checked++
		var setup geneosxml.Gateway
		if err := unmarshalInclude(raw, &setup); err != nil {
			t.Fatal(err)
		}
		name := regionGroupNames[region]
		samplerName := "Holidays Status - " + name

		// Expected rows from the calendar definitions.
		want := make(map[string]statusRow)
		wantURLs := make(map[string][]string)
		var order []string
		for _, group := range setup.ActiveTimes.Groups[0].Groups {
			for _, calendar := range group.ActiveTimes {
				row := statusRow{calendar: calendar.Name, kind: calendar.Name[strings.LastIndex(calendar.Name, " - ")+3:]}
				if m := gatheredPattern.FindStringSubmatch(calendar.Comment); m != nil {
					row.gathered = m[1]
				}
				if m := confidencePattern.FindStringSubmatch(calendar.Comment); m != nil {
					row.confidence = m[1]
				}
				if calendar.Disabled != nil && *calendar.Disabled {
					row.confidence = "Low"
				}
				var recurring, dated []string
				for _, child := range calendar.Children {
					if child.XMLName.Local != "scheduledPeriod" {
						continue
					}
					var period struct {
						Date string `xml:"date"`
					}
					if err := xml.Unmarshal([]byte("<scheduledPeriod>"+child.Content+"</scheduledPeriod>"), &period); err != nil {
						t.Fatal(err)
					}
					if strings.Count(period.Date, "/") != 2 {
						// Recurring dates give no horizon, but do say whether a day is a holiday.
						recurring = append(recurring, period.Date[3:5]+"-"+period.Date[:2])
						continue
					}
					d, err := time.Parse("02/01/2006", period.Date)
					if err != nil {
						t.Fatal(err)
					}
					iso := d.Format("2006-01-02")
					dated = append(dated, iso)
					if iso > row.lastDate {
						row.lastDate = iso
					}
				}
				sort.Strings(recurring)
				sort.Strings(dated)
				row.recurring, row.dated = strings.Join(recurring, ","), strings.Join(dated, ",")
				if m := sourcesPattern.FindStringSubmatch(calendar.Comment); m != nil {
					for _, line := range strings.Split(m[1], "\n") {
						if u := sourceURLPattern.FindString(line); u != "" {
							wantURLs[calendar.Name] = append(wantURLs[calendar.Name], strings.TrimRight(u, ".,;"))
						}
					}
				}
				want[calendar.Name] = row
				order = append(order, calendar.Name)
			}
		}

		// Actual rows from the sampler's setup SQL.
		sqlStart := strings.Index(text, "<setupSql>")
		sqlEnd := strings.Index(text, "</setupSql>")
		if sqlStart < 0 || sqlEnd < sqlStart {
			t.Fatalf("%s: no setupSql in status sampler", region)
		}
		var setupSQL struct {
			SQL struct {
				Data string `xml:"data"`
			} `xml:"sql"`
		}
		if err := xml.Unmarshal([]byte(text[sqlStart:sqlEnd+len("</setupSql>")]), &setupSQL); err != nil {
			t.Fatal(err)
		}
		insert := statusInsertPattern.FindStringSubmatch(html.UnescapeString(setupSQL.SQL.Data))
		if insert == nil {
			t.Fatalf("%s: setup SQL has no status INSERT", region)
		}
		if wantTable := "holiday_calendars_" + strings.ReplaceAll(strings.ToLower(name), " ", "_"); insert[1] != wantTable {
			t.Errorf("%s: table %q, want %q", region, insert[1], wantTable)
		}
		got := make(map[string]statusRow)
		for _, m := range statusRowPattern.FindAllStringSubmatch(insert[2], -1) {
			row := statusRow{
				calendar: unquoteSQL(m[1]), kind: unquoteSQL(m[2]), confidence: unquoteSQL(m[3]),
				gathered: unquoteSQL(m[4]), refresh: unquoteSQL(m[5]), note: unquoteSQL(m[7]),
				recurring: unquoteSQL(m[8]), dated: unquoteSQL(m[9]),
			}
			if m[6] != "NULL" {
				row.lastDate = unquoteSQL(m[6])
			}
			if _, dup := got[row.calendar]; dup {
				t.Errorf("%s: duplicate status row %q", region, row.calendar)
			}
			got[row.calendar] = row
		}
		if len(got) != strings.Count(insert[2], "\n    (") {
			t.Errorf("%s: parsed %d status rows from %d tuples", region, len(got), strings.Count(insert[2], "\n    ("))
		}
		var names []string
		for n := range got {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if _, ok := want[n]; !ok {
				t.Errorf("%s: status row %q has no calendar", region, n)
			}
		}
		for _, n := range order {
			g, ok := got[n]
			if !ok {
				t.Errorf("%s: calendar %q has no status row", region, n)
				continue
			}
			w := want[n]
			if g.kind != w.kind || g.confidence != w.confidence || g.gathered != w.gathered || g.lastDate != w.lastDate ||
				g.recurring != w.recurring || g.dated != w.dated {
				t.Errorf("%s: status row %+v disagrees with calendar %+v", n, g, w)
			}
			// A calendar with no recurring dates whose last dated entry is before
			// it was gathered applies no closures, so it must be Low confidence
			// (and so disabled) and marked expired.
			if w.recurring == "" && w.lastDate != "" && w.lastDate < w.gathered {
				if w.confidence != "Low" || g.refresh != "expired" {
					t.Errorf("%s: all dates (last %s) precede its gathered date %s; must be Low confidence and refresh expired", n, w.lastDate, w.gathered)
				}
			} else if g.refresh == "expired" {
				t.Errorf("%s: refresh expired, but the calendar still has current dates", n)
			}
			switch g.refresh {
			case "ok":
			case "partial", "stale", "expired":
				if g.note == "" {
					t.Errorf("%s: refresh %q needs a note", n, g.refresh)
				}
			default:
				t.Errorf("%s: unknown refresh status %q", n, g.refresh)
			}
		}

		// Knowledge base links on each row's kind cell match the calendar's
		// Sources list.
		var kb struct {
			Sets []struct {
				KBAs []struct {
					Label   string   `xml:"label"`
					URLs    []string `xml:"urlElements>urlElement>literal"`
					Targets []string `xml:"targets>target"`
				} `xml:"kba"`
			} `xml:"knowledgeBase>kbaSet"`
		}
		if err := unmarshalInclude(raw, &kb); err != nil {
			t.Fatal(err)
		}
		gotURLs := make(map[string][]string)
		rowTarget := regexp.MustCompile(`sampler\[\(@name="` + regexp.QuoteMeta(samplerName) + `"\)\]/dataview\[\(@name="` +
			regexp.QuoteMeta(samplerName) + `"\)\]/rows/row\[\(@name="([^"]+)"\)\]/cell\[\(@column="kind"\)\]$`)
		for _, set := range kb.Sets {
			for _, kba := range set.KBAs {
				if len(kba.URLs) != 1 || len(kba.Targets) != 1 || strings.TrimSpace(kba.Label) == "" {
					t.Errorf("%s: KBA %q needs a label, one URL and one target", region, kba.Label)
					continue
				}
				m := rowTarget.FindStringSubmatch(kba.Targets[0])
				if m == nil {
					t.Errorf("%s: KBA %q target %q is not a kind cell of the status view", region, kba.Label, kba.Targets[0])
					continue
				}
				gotURLs[m[1]] = append(gotURLs[m[1]], kba.URLs[0])
			}
		}
		for _, n := range order {
			if len(wantURLs[n]) == 0 {
				t.Errorf("%s: calendar %q lists no source URLs", region, n)
			}
			if strings.Join(gotURLs[n], "\n") != strings.Join(wantURLs[n], "\n") {
				t.Errorf("%s: KBA URLs %v disagree with the Sources list %v", n, gotURLs[n], wantURLs[n])
			}
		}
		for n := range gotURLs {
			if _, ok := want[n]; !ok {
				t.Errorf("%s: KBA links target unknown calendar %q", region, n)
			}
		}

		// Type, sampler and rules are present and reference each other.
		if setup.Types == nil || setup.Samplers == nil || setup.Rules == nil {
			t.Fatalf("%s: status type, sampler and rules must all be present", region)
		}
		for _, need := range []string{
			`<type name="Layer 0 - Holidays Status - ` + name + `">`,
			`<sampler ref="` + samplerName + `"/>`,
			`<sampler name="` + samplerName + `">`,
			`<ruleGroup name="Layer 0 - Holidays Status - ` + name + `">`,
		} {
			if !strings.Contains(text, need) {
				t.Errorf("%s: missing %s", region, need)
			}
		}
		// The status sampler runs at start-up and once a day at midnight.
		if !strings.Contains(text, "<sampleInterval>\n\t\t\t\t\t<data>0</data>\n\t\t\t\t</sampleInterval>\n\t\t\t\t<sampleTimes>\n\t\t\t\t\t<time>\n\t\t\t\t\t\t<data>00:00</data>") {
			t.Errorf("%s: status sampler must use sampleInterval 0 and a single 00:00 sample time", region)
		}
		for _, column := range []string{"daysRemaining", "ageDays", "refresh", "confidence"} {
			target := `sampler[(@name=&quot;` + samplerName + `&quot;)]/dataview[(@name=&quot;` + samplerName + `&quot;)]/rows/row/cell[(@column=&quot;` + column + `&quot;)]`
			if strings.Count(text, target) != 1 {
				t.Errorf("%s: expected one rule targeting column %s", region, column)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no regional include has a status table")
	}
}

// TestHolidayStatusGenerated checks that each include's status block is what
// the generator produces from its calendars and refresh-status.csv, and that
// every status table entry names a real calendar.
func TestHolidayStatusGenerated(t *testing.T) {
	f, err := os.Open("refresh-status.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	statuses, err := statusgen.LoadStatuses(f)
	if err != nil {
		t.Fatal(err)
	}
	known := make(map[string]bool)
	for _, region := range []string{"af", "as", "eu", "in", "na", "oc", "sa"} {
		data, err := Files.ReadFile("files/holidays.layer0." + region + ".xml")
		if err != nil {
			t.Fatal(err)
		}
		names, err := statusgen.CalendarNames(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			known[n] = true
		}
		out, err := statusgen.Update(data, statuses)
		if err != nil {
			t.Errorf("%s: %v", region, err)
			continue
		}
		if string(out) != string(data) {
			t.Errorf("%s: status block is out of date; run go generate ./pkg/holidays", region)
		}
	}
	for n := range statuses {
		if !known[n] {
			t.Errorf("refresh-status.csv lists %q, which no include defines", n)
		}
	}
}
