// Package statusgen generates the holiday status type, sampler, rules and
// knowledge base links in each regional holiday include.
//
// Everything is derived from the calendar definitions in the include itself,
// except the refresh status and note of a calendar, which come from a small
// table kept beside the includes. The include text is edited in place, not
// re-marshalled, so the rest of the file is preserved byte for byte.
package statusgen

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// Status is the manually maintained part of a calendar's status row.
type Status struct {
	// Refresh is "ok" (the default), "partial", "stale" or "expired".
	Refresh string
	// Note says why Refresh is not "ok".
	Note string
}

// ExpiredNote is used for a calendar that has expired when no note is given.
const ExpiredNote = "Every date held is in the past and the next schedule is not yet published; disabled until it is."

var (
	calendarPattern   = regexp.MustCompile(`(?s)<activeTime\b([^>]*?)\bname="([^"]+)"([^>]*)>(.*?)</activeTime>`)
	gatheredPattern   = regexp.MustCompile(`Gathered: (\d{4}-\d\d-\d\d)`)
	confidencePattern = regexp.MustCompile(`Confidence: (\w+)`)
	datedPattern      = regexp.MustCompile(`<date>(\d\d)/(\d\d)/(\d{4})</date>`)
	recurringPattern  = regexp.MustCompile(`<date>(\d\d)/(\d\d)</date>`)
	sourcesPattern    = regexp.MustCompile(`(?s)Sources?:(.*?)(?:\n\s*\n\s*Notes?:|\nNotes?:|\z)`)
	sourceURLPattern  = regexp.MustCompile(`https?://[^\s<>]+`)
	regionPattern     = regexp.MustCompile(`activeTimeGroup name="Layer 0 - ([^"]+?) - [^"]+"`)
	stripPatterns     = map[string]*regexp.Regexp{
		"types":         regexp.MustCompile(`(?s)\t<types>.*?</types>\n`),
		"samplers":      regexp.MustCompile(`(?s)\t<samplers>.*?</samplers>\n`),
		"rules":         regexp.MustCompile(`(?s)\t<rules>.*?</rules>\n`),
		"knowledgeBase": regexp.MustCompile(`(?s)\t<knowledgeBase>.*?</knowledgeBase>\n`),
	}
)

type source struct{ url, label string }

type row struct {
	name, kind, confidence, gathered, refresh, lastDate, note, recurring, dated string
	sources                                                                     []source
}

// LoadStatuses reads the refresh status table: a CSV file with the header
// calendar,refresh,note. Calendars not listed are "ok".
func LoadStatuses(r io.Reader) (map[string]Status, error) {
	records, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 || strings.Join(records[0], ",") != "calendar,refresh,note" {
		return nil, fmt.Errorf("status table must start with the header calendar,refresh,note")
	}
	statuses := make(map[string]Status)
	for _, rec := range records[1:] {
		if len(rec) != 3 {
			return nil, fmt.Errorf("status row %q needs calendar, refresh and note", rec)
		}
		switch rec[1] {
		case "partial", "stale", "expired":
		default:
			return nil, fmt.Errorf("%s: refresh %q must be partial, stale or expired (ok is the default)", rec[0], rec[1])
		}
		if strings.TrimSpace(rec[2]) == "" {
			return nil, fmt.Errorf("%s: refresh %q needs a note", rec[0], rec[1])
		}
		if _, dup := statuses[rec[0]]; dup {
			return nil, fmt.Errorf("%s: listed twice", rec[0])
		}
		statuses[rec[0]] = Status{Refresh: rec[1], Note: rec[2]}
	}
	return statuses, nil
}

// CalendarNames returns the names of the calendars an include defines, so a
// caller can check that every status table entry refers to one.
func CalendarNames(file []byte) ([]string, error) {
	src, err := charmap.ISO8859_1.NewDecoder().String(string(file))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, m := range calendarPattern.FindAllStringSubmatch(src, -1) {
		names = append(names, m[2])
	}
	return names, nil
}

// Update returns the include with its status type, sampler, rules and
// knowledge base links regenerated from the calendars it defines. The include
// and the result are ISO-8859-1 encoded, as the Gateway Setup Editor writes
// them. Statuses for calendars in other includes are ignored.
func Update(file []byte, statuses map[string]Status) ([]byte, error) {
	src, err := charmap.ISO8859_1.NewDecoder().String(string(file))
	if err != nil {
		return nil, err
	}
	for _, tag := range []string{"types", "samplers", "rules", "knowledgeBase"} {
		src = stripPatterns[tag].ReplaceAllString(src, "")
	}
	m := regionPattern.FindStringSubmatch(src)
	if m == nil {
		return nil, fmt.Errorf("no Layer 0 region group found")
	}
	region := m[1]

	rows, err := readRows(src, statuses)
	if err != nil {
		return nil, err
	}

	marker := "\t<activeTimes>"
	if strings.Count(src, marker) != 1 {
		return nil, fmt.Errorf("expected one %q section", strings.TrimSpace(marker))
	}
	src = strings.Replace(src, marker, typesXML(region)+samplersXML(region, rows)+rulesXML(region)+marker, 1)
	src = strings.TrimRight(src, " \t\r\n")
	if !strings.HasSuffix(src, "</gateway>") {
		return nil, fmt.Errorf("include does not end with </gateway>")
	}
	src = strings.TrimSuffix(src, "</gateway>") + knowledgeBaseXML(region, rows) + "</gateway>\n"

	out, err := charmap.ISO8859_1.NewEncoder().String(src)
	if err != nil {
		return nil, fmt.Errorf("include has characters outside ISO-8859-1: %w", err)
	}
	return []byte(out), nil
}

func readRows(src string, statuses map[string]Status) ([]row, error) {
	var rows []row
	for _, m := range calendarPattern.FindAllStringSubmatch(src, -1) {
		attrs, name, body := m[1]+m[3], m[2], m[4]
		r := row{name: name, kind: name[strings.LastIndex(name, " - ")+3:]}
		if g := gatheredPattern.FindStringSubmatch(body); g != nil {
			r.gathered = g[1]
		} else {
			return nil, fmt.Errorf("%s: no Gathered date in its comment", name)
		}
		if c := confidencePattern.FindStringSubmatch(body); c != nil {
			r.confidence = c[1]
		} else {
			return nil, fmt.Errorf("%s: no Confidence in its comment", name)
		}
		if strings.Contains(attrs, `disabled="true"`) {
			r.confidence = "Low"
		}
		var dated, recurring []string
		for _, d := range datedPattern.FindAllStringSubmatch(body, -1) {
			dated = append(dated, d[3]+"-"+d[2]+"-"+d[1])
		}
		for _, d := range recurringPattern.FindAllStringSubmatch(body, -1) {
			recurring = append(recurring, d[2]+"-"+d[1])
		}
		sort.Strings(dated)
		sort.Strings(recurring)
		if len(dated) > 0 {
			r.lastDate = dated[len(dated)-1]
		}
		r.dated, r.recurring = strings.Join(dated, ","), strings.Join(recurring, ",")

		r.refresh = "ok"
		status, listed := statuses[name]
		if listed {
			r.refresh, r.note = status.Refresh, status.Note
		}
		expired := len(recurring) == 0 && r.lastDate != "" && r.lastDate < r.gathered
		switch {
		case expired && (!listed || status.Refresh == "expired"):
			r.refresh = "expired"
			if r.note == "" {
				r.note = ExpiredNote
			}
		case expired:
			return nil, fmt.Errorf("%s: every date precedes %s, so its refresh must be expired, not %s", name, r.gathered, status.Refresh)
		case listed && status.Refresh == "expired":
			return nil, fmt.Errorf("%s: marked expired but it still has current dates", name)
		}
		if r.confidence != "Low" && r.refresh == "expired" {
			return nil, fmt.Errorf("%s: an expired calendar must be Low confidence and disabled", name)
		}

		if s := sourcesPattern.FindStringSubmatch(body); s != nil {
			for _, line := range strings.Split(s[1], "\n") {
				loc := sourceURLPattern.FindStringIndex(line)
				if loc == nil {
					continue
				}
				label := strings.TrimSpace(line[loc[1]:])
				if strings.HasPrefix(label, "(") && strings.HasSuffix(label, ")") {
					label = strings.TrimSpace(label[1 : len(label)-1])
				} else {
					label = ""
				}
				r.sources = append(r.sources, source{url: strings.TrimRight(line[loc[0]:loc[1]], ".,;"), label: label})
			}
		}
		if len(r.sources) == 0 {
			return nil, fmt.Errorf("%s: no source URLs in its comment", name)
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no calendars found")
	}
	return rows, nil
}

func sq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

var (
	textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	sqlEscaper  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;")
)

// escape escapes element text; escapeSQL also escapes quotes, as the Gateway
// Setup Editor does for SQL.
func escape(s string) string    { return textEscaper.Replace(s) }
func escapeSQL(s string) string { return sqlEscaper.Replace(s) }

func tableName(region string) string {
	return "holiday_calendars_" + strings.ReplaceAll(strings.ToLower(region), " ", "_")
}

func samplerName(region string) string { return "Holidays Status - " + region }

func typesXML(region string) string {
	return strings.NewReplacer("{R}", region, "{N}", samplerName(region)).Replace(`	<types>
		<typeGroup name="Layer 0 - Holidays Status">
			<type name="Layer 0 - Holidays Status - {R}">
				<!--Adds the {R} holiday calendar status view to a managed entity. The view
lists each calendar in this include with its confidence, when its sources were
last gathered, the last year-specific date it holds and a refresh status. It
reads no external files or probes and runs on the Gateway's own virtual probe,
so attach it to a managed entity on that probe.-->
				<sampler ref="{N}"/>
			</type>
		</typeGroup>
	</types>
`)
}

func setupSQL(region string, rows []row) string {
	table := tableName(region)
	var vals []string
	for _, r := range rows {
		last := "NULL"
		if r.lastDate != "" {
			last = sq(r.lastDate)
		}
		vals = append(vals, fmt.Sprintf("    (%s, %s, %s, %s, %s, %s, %s, %s, %s)",
			sq(r.name), sq(r.kind), sq(r.confidence), sq(r.gathered), sq(r.refresh), last, sq(r.note), sq(r.recurring), sq(r.dated)))
	}
	return fmt.Sprintf("CREATE TABLE %s (calendar TEXT PRIMARY KEY, kind TEXT, confidence TEXT, gathered TEXT,\n"+
		"    refresh TEXT, last_date TEXT, note TEXT, recurring TEXT, dated TEXT);\n"+
		"INSERT INTO %s (calendar, kind, confidence, gathered, refresh, last_date, note, recurring, dated) VALUES\n%s;",
		table, table, strings.Join(vals, ",\n"))
}

func viewSQL(region string) string {
	return "SELECT calendar, kind, confidence,\n" +
		"    CASE WHEN confidence = 'Low' THEN 'Inactive'\n" +
		"         WHEN instr(',' || dated || ',', ',' || date('now', 'localtime') || ',') > 0\n" +
		"           OR instr(',' || recurring || ',', ',' || strftime('%m-%d', 'now', 'localtime') || ',') > 0 THEN 'Active'\n" +
		"         ELSE 'Inactive' END AS activeToday,\n" +
		"    gathered,\n" +
		"    CAST(julianday(date('now')) - julianday(gathered) AS INTEGER) AS ageDays,\n" +
		"    COALESCE(last_date, '') AS lastDate,\n" +
		"    CASE WHEN last_date IS NULL THEN ''\n" +
		"         ELSE CAST(julianday(last_date) - julianday(date('now')) AS INTEGER) END AS daysRemaining,\n" +
		"    refresh, note\n" +
		"FROM " + tableName(region) + "\nORDER BY calendar;"
}

func samplersXML(region string, rows []row) string {
	return strings.NewReplacer("{N}", samplerName(region), "{SETUP}", escapeSQL(setupSQL(region, rows)), "{VIEW}", escapeSQL(viewSQL(region))).Replace(`	<samplers>
		<samplerGroup name="Layer 0 - Holidays Status">
			<sampler name="{N}">
				<!--Static status table for the calendars in this include, created once at
sampler start. The values are generated from the calendar definitions and
checked by the package tests. Recurring dates are ignored when working out the
last date, because they never indicate how far coverage extends.

The sampler runs when it starts and then once a day at 00:00 Gateway local time,
instead of at a regular interval, because the ages and days remaining only
change once a day.

activeToday compares the Gateway's local date at the sample with the dates in
each calendar. It is indicative only: SQLite has no IANA timezone support, so
it ignores the calendar's own timezone and can read a day behind for a calendar
far west of the Gateway. A Low confidence calendar is shown as Inactive because
it is supplied disabled.-->
				<var-group>
					<data>Holidays</data>
				</var-group>
				<sampleInterval>
					<data>0</data>
				</sampleInterval>
				<sampleTimes>
					<time>
						<data>00:00</data>
					</time>
				</sampleTimes>
				<plugin>
					<Gateway-sql>
						<setupSql>
							<sql>
								<data>{SETUP}</data>
							</sql>
						</setupSql>
						<views>
							<view>
								<name>
									<data>{N}</data>
								</name>
								<sql>
									<data>{VIEW}</data>
								</sql>
							</view>
						</views>
					</Gateway-sql>
				</plugin>
			</sampler>
		</samplerGroup>
	</samplers>
`)
}

// cellTarget is the XPath of a column of the status view; row is empty for
// every row.
func cellTarget(region, row, column string) string {
	name := samplerName(region)
	rowPart := "row"
	if row != "" {
		rowPart = `row[(@name=&quot;` + row + `&quot;)]`
	}
	return `/geneos/gateway/directory/probe/managedEntity/sampler[(@name=&quot;` + name + `&quot;)]/dataview[(@name=&quot;` + name +
		`&quot;)]/rows/` + rowPart + `/cell[(@column=&quot;` + column + `&quot;)]`
}

func tx(severity string, ind int) string {
	t := strings.Repeat("\t", ind)
	return fmt.Sprintf("%s<transaction>\n%s\t<update>\n%s\t\t<property>state/@severity</property>\n%s\t\t<severity>%s</severity>\n%s\t</update>\n%s</transaction>",
		t, t, t, t, severity, t, t)
}

func condEq(ind int, prop, text string) string {
	t := strings.Repeat("\t", ind)
	value := "<string/>"
	if text != "" {
		value = "<string>" + text + "</string>"
	}
	return fmt.Sprintf("%s<equal>\n%s\t<dataItem>\n%s\t\t<property>%s</property>\n%s\t</dataItem>\n%s\t%s\n%s</equal>", t, t, t, prop, t, t, value, t)
}

func condAliasEq(ind int, alias, text string) string {
	t := strings.Repeat("\t", ind)
	return fmt.Sprintf("%s<equal>\n%s\t<dataItem>\n%s\t\t<pathAlias ref=\"%s\"/>\n%s\t\t<property>@value</property>\n%s\t</dataItem>\n%s\t<string>%s</string>\n%s</equal>",
		t, t, t, alias, t, t, t, text, t)
}

func condNum(ind int, op, prop string, n int) string {
	t := strings.Repeat("\t", ind)
	return fmt.Sprintf("%s<%s>\n%s\t<dataItem>\n%s\t\t<property>%s</property>\n%s\t</dataItem>\n%s\t<integer>%d</integer>\n%s</%s>",
		t, op, t, t, prop, t, t, n, t, op)
}

type step struct {
	cond     func(ind int) string
	severity string
}

// rule builds a rule on one column. A Low confidence row, then an empty cell,
// is left without severity; the steps follow, then the final severity.
func rule(region, name, column string, steps []step, final string) string {
	chain := append([]step{
		{func(i int) string { return condAliasEq(i, "confidence", "Low") }, "undefined"},
		{func(i int) string { return condEq(i, "@value", "") }, "undefined"},
	}, steps...)
	var build func(chain []step, ind int) string
	build = func(chain []step, ind int) string {
		if len(chain) == 0 {
			return tx(final, ind)
		}
		t := strings.Repeat("\t", ind)
		return fmt.Sprintf("%s<if>\n%s\n%s\n%s\n%s</if>", t, chain[0].cond(ind+1), tx(chain[0].severity, ind+1), build(chain[1:], ind+1), t)
	}
	return "\t\t\t<rule name=\"" + name + "\">\n" +
		"\t\t\t\t<targets>\n\t\t\t\t\t<target>" + cellTarget(region, "", column) + "</target>\n\t\t\t\t</targets>\n" +
		"\t\t\t\t<priority>1</priority>\n\t\t\t\t<pathAliases>\n\t\t\t\t\t<pathAlias name=\"confidence\">../cell[(@column=&quot;confidence&quot;)]</pathAlias>\n\t\t\t\t</pathAliases>\n\t\t\t\t<block>\n" +
		build(chain, 5) + "\n" +
		"\t\t\t\t</block>\n\t\t\t</rule>\n"
}

func rulesXML(region string) string {
	s := strings.NewReplacer("{R}", region).Replace(`	<rules>
		<ruleGroup name="Layer 0 - Holidays Status - {R}">
			<!--Status rules for the {R} holiday calendars. Low confidence calendars are
supplied disabled and a local copy is not visible here, so they are shown
without severity. daysRemaining is days from today to the last year-specific
date held: below 60 is a warning and below 14, including a date in the past,
is critical. ageDays is days since the sources were gathered: over 45 is a
warning and over 90 is critical. A refresh value other than ok means a
source could not be rescanned.-->
			<default name="Holidays Status - {R} Defaults">
				<rule>
					<priorityGroup>11000</priorityGroup>
				</rule>
			</default>
`)
	s += rule(region, "Holidays Status - "+region+" - days remaining", "daysRemaining", []step{
		{func(i int) string { return condNum(i, "lt", "@value", 14) }, "critical"},
		{func(i int) string { return condNum(i, "lt", "@value", 60) }, "warning"},
	}, "ok")
	s += rule(region, "Holidays Status - "+region+" - age", "ageDays", []step{
		{func(i int) string { return condNum(i, "gt", "@value", 90) }, "critical"},
		{func(i int) string { return condNum(i, "gt", "@value", 45) }, "warning"},
	}, "ok")
	s += rule(region, "Holidays Status - "+region+" - refresh", "refresh", []step{
		{func(i int) string { return condEq(i, "@value", "ok") }, "ok"},
	}, "warning")
	s += rule(region, "Holidays Status - "+region+" - confidence", "confidence", nil, "ok")
	return s + "\t\t</ruleGroup>\n\t</rules>\n"
}

func sourceLabel(s source) string {
	text := s.label
	if text == "" {
		if u, err := url.Parse(s.url); err == nil {
			text = u.Host
		}
	}
	return "Source: " + text
}

func knowledgeBaseXML(region string, rows []row) string {
	var b strings.Builder
	b.WriteString("\t<knowledgeBase>\n\t\t<kbaSet name=\"Holidays Status - " + region + " Sources\">\n")
	b.WriteString("\t\t\t<!--Links to the sources behind each calendar, attached to the kind cell of its\n" +
		"row. Generated from the Sources list in each calendar's comment and checked\n" +
		"by the package tests.-->\n")
	for _, r := range rows {
		target := cellTarget(region, r.name, "kind")
		for _, s := range r.sources {
			fmt.Fprintf(&b, "\t\t\t<kba>\n\t\t\t\t<label>%s</label>\n\t\t\t\t<urlElements>\n\t\t\t\t\t<urlElement>\n"+
				"\t\t\t\t\t\t<literal>%s</literal>\n\t\t\t\t\t</urlElement>\n\t\t\t\t</urlElements>\n"+
				"\t\t\t\t<targets>\n\t\t\t\t\t<target>%s</target>\n\t\t\t\t</targets>\n\t\t\t</kba>\n",
				escape(sourceLabel(s)), escape(s.url), target)
		}
	}
	b.WriteString("\t\t</kbaSet>\n\t</knowledgeBase>\n")
	return b.String()
}
