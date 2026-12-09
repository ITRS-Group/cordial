package adbcmd

import (
	"archive/zip"
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial/pkg/geneos/xpath"
	"github.com/itrs-group/cordial/pkg/logger"
	"github.com/itrs-group/cordial/tools/geneos/cmd"
)

//go:embed _docs/clean.md
var cleanCmdDescription string

var cleanCmdKeepAll, cleanCmdKeepStartupData, cleanCmdSkipModifiers, cleanCmdSkipLinks bool
var cleanCmdVerbose bool
var cleanOptions cleaningOptions
var cleanCmdOutput, cleanCmdLog string

type filterType struct {
	XPath      string
	Gateway    string
	Probe      string
	Entity     string
	Attributes optionSlice
	Sampler    string
	Type       string
	Dataview   string
	URLs       optionSlice
}

var filters filterType = filterType{}
var cleanURLFilters []*regexp.Regexp

func init() {
	adbCmd.AddCommand(cleanCmd)

	// xpath component flags
	cleanOptions = cleaningOptions{
		Gateways:   optionSlice{"remove-all"},
		Probes:     optionSlice{"remove-all"},
		Entities:   optionSlice{"remove-all"},
		Attributes: optionSlice{},
		Samplers:   optionSlice{"keep"},
		Types:      optionSlice{"remove-empty"},
		Dataviews:  optionSlice{"keep"},
		WebPages:   optionSlice{},
	}

	cleanCmd.Flags().StringVarP(&cleanCmdOutput, "output", "o", "",

		`Specify the output `+"`directory`"+` for cleaned ADB files.
If not specified, the cleaned files will replace the
original files in place and a backup of the original
will be created with a timestamp added before the ".adb"
extension.
`)

	cleanCmd.Flags().BoolVarP(&cleanCmdVerbose, "verbose", "v", false, "Report each change made to the dashboard")
	cleanCmd.Flags().StringVarP(&cleanCmdLog, "log", "l", "", "Append command output to `file` instead of the console")

	cleanCmd.Flags().Var(&cleanOptions.Gateways, "gateway", "Gateway name updates. Default 'remove-all'")

	cleanCmd.Flags().Var(&cleanOptions.Probes, "probe", "Probe name updates. Default 'remove-all'")

	cleanCmd.Flags().Var(&cleanOptions.Entities, "entity", "Entity name updates. Default 'remove-all'")

	cleanCmd.Flags().Var(&cleanOptions.Samplers, "sampler", "Sampler name updates. Default 'keep'")

	cleanCmd.Flags().Var(&cleanOptions.Dataviews, "dataview",
		`Dataview name updates. Default 'keep'.

For the above xpath components the valid options, which can be
repeated and are applied in the order given, are:

'remove-all'          - remove all names
'keep'                - keep all names
'remove:NAME'         - remove names matching NAME. NAME can be
                        a glob (not regexp) pattern
'set:ABC'             - set the name to ABC
'replace:/P/R/'       - apply replacement R to names
                        matching the regexp pattern R. The
                        replacement is applied as many times as
                        P matches
`,
	)
	cleanCmd.Flags().Var(&cleanOptions.WebPages, "wwwpage",
		`Web page URL updates. Apply regular-expression replacements to the URL
inside each wwwpage(...) target. Repeat to apply actions in order:

'replace:#PATTERN#REPLACEMENT#' - replace matching URL text. The delimiter
can be any character and must not conflict with the pattern or replacement.
`,
	)

	cleanCmd.Flags().Var(&cleanOptions.Types, "type",

		`Type updates. Default 'remove-empty'.

As for xpath components above, but with the addtional options:

'remove-empty'        - Remove types with an empty name
'set-empty'           - Set types with an empty name. Note that
                        this is different from no type.
`)

	cleanCmd.Flags().Var(&cleanOptions.Attributes, "attribute",
		`Attribute updates.

For each attribute, the valid options, which can be repeated and
are applied in the order given, are:

'remove:NAME[=VALUE]' - remove attribute NAME, optionally only
                        those matching VALUE. Both KEY and VALUE
                        can be glob (not regexp) patterns
'add:NAME=VALUE'      - add attribute NAME with VALUE
'replace:NAME=VALUE'  - replace attribute NAME with VALUE
'replace:NAME=/P/R/'  - replace attribute NAME with
                        the result of applying the regexp
                        pattern P to replacement R. The
                        replacement is applied as many times as
                        P matches
'remove-all'          - remove all attributes
`)

	// TODO: colour schemes for severities - later

	// --severity-critical-colour R,G,B (Int8Slice)
	// --severity-warning-colour R,G,B (Int8Slice)
	// --severity-ok-colour R,G,B (Int8Slice)
	// --severity-undefined-colour R,G,B (Int8Slice)

	cleanCmd.Flags().StringVar(&filters.XPath, "filter-xpath", "", "Filter for matching XPaths, leaving others unchanged\n(applies glob patterns not xpath expressions, e.g. '//managedEntity[(@name=\"LDN*\")]')")
	cleanCmd.Flags().StringVar(&filters.Gateway, "filter-gateway", "", "Filter for matching gateways")
	cleanCmd.Flags().StringVar(&filters.Probe, "filter-probe", "", "Filter for matching probes")
	cleanCmd.Flags().StringVar(&filters.Entity, "filter-entity", "", "Filter for matching entities")
	cleanCmd.Flags().StringVar(&filters.Sampler, "filter-sampler", "", "Filter for matching samplers")
	cleanCmd.Flags().StringVar(&filters.Type, "filter-type", "", "Filter for matching types")
	cleanCmd.Flags().StringVar(&filters.Dataview, "filter-dataview", "",
		`Filter for matching dataviews

All the above filters support glob patterns (not regular expressions).
`,
	)
	cleanCmd.Flags().Var(&filters.Attributes, "filter-attribute", "Filter for matching attributes in the form `NAME=VALUE` where\nVALUE should be '*' if you want to match any value. Can be repeated.\n")
	cleanCmd.Flags().Var(&filters.URLs, "filter-url", "Only process wwwpage URLs matching any supplied regular expression. Can be repeated.\n")

	cleanCmd.Flags().BoolVarP(&cleanCmdKeepAll, "keep-all", "k", false, "Set default action for all processing actions to 'keep' or do nothing")
	cleanCmd.Flags().BoolVar(&cleanCmdSkipModifiers, "skip-modifiers", false, "Skip processing of modifier elements")
	cleanCmd.Flags().BoolVar(&cleanCmdSkipLinks, "skip-links", false, "Skip processing of link elements")
	cleanCmd.Flags().BoolVar(&cleanCmdKeepStartupData, "keep-startup-data", false, "Keep startup data (default is to remove)")

	// don't show default values
	cleanCmd.Flags().Lookup("gateway").DefValue = ""
	cleanCmd.Flags().Lookup("probe").DefValue = ""
	cleanCmd.Flags().Lookup("entity").DefValue = ""
	cleanCmd.Flags().Lookup("attribute").DefValue = ""
	cleanCmd.Flags().Lookup("sampler").DefValue = ""
	cleanCmd.Flags().Lookup("type").DefValue = ""
	cleanCmd.Flags().Lookup("dataview").DefValue = ""
	cleanCmd.Flags().Lookup("filter-attribute").DefValue = ""
	cleanCmd.Flags().Lookup("wwwpage").DefValue = ""
	cleanCmd.Flags().Lookup("filter-url").DefValue = ""

	// add aliases for flags if needed
	cleanCmd.Flags().SetNormalizeFunc(func(f *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "gateways":
			name = "gateway"
		case "probes":
			name = "probe"
		case "entities":
			name = "entity"
		case "attributes":
			name = "attribute"
		case "samplers":
			name = "sampler"
		case "types":
			name = "type"
		case "dataviews":
			name = "dataview"
		}
		return pflag.NormalizedName(name)
	})

	cleanCmd.Flags().SortFlags = false
}

var cleanFilterXPath *xpath.XPath = &xpath.XPath{}

func applyCleanDefaults(editMode, startupDataExplicit bool) {
	if cleanCmdKeepAll || editMode {
		cleanOptions.Gateways[0] = "keep"
		cleanOptions.Probes[0] = "keep"
		cleanOptions.Entities[0] = "keep"
	}
	if editMode {
		if len(cleanOptions.Types) == 1 && cleanOptions.Types[0] == "remove-empty" {
			cleanOptions.Types[0] = "keep"
		}
		if !startupDataExplicit {
			cleanCmdKeepStartupData = true
		}
	}
}

var cleanCmd = &cobra.Command{
	Use:          "clean [flags] [PATH...]",
	Aliases:      []string{"edit"},
	Short:        "Clean or edit ADB file(s)",
	Long:         cleanCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		cmd.CmdGlobal:       "false",
		cmd.CmdRequireHome:  "false",
		cmd.CmdAllowRoot:    "true",
		cmd.CmdAuditCommand: "false", // no environmental effect
		cmd.CmdAuditActions: "false",
	},
	RunE: func(command *cobra.Command, paths []string) (err error) {
		log = logger.Logger.With("command", "adb clean")
		if len(paths) == 0 {
			return fmt.Errorf("no dashboard files given on command line")
		}

		if cleanCmdSkipModifiers && cleanCmdSkipLinks {
			return fmt.Errorf("cannot skip both modifiers and links")
		}

		applyCleanDefaults(command.CalledAs() == "edit", command.Flags().Changed("keep-startup-data"))

		// update options elements to remove initial default if any
		// other options have been set
		if len(cleanOptions.Gateways) > 1 {
			cleanOptions.Gateways = cleanOptions.Gateways[1:]
		}
		if len(cleanOptions.Probes) > 1 {
			cleanOptions.Probes = cleanOptions.Probes[1:]
		}
		if len(cleanOptions.Entities) > 1 {
			cleanOptions.Entities = cleanOptions.Entities[1:]
		}
		if len(cleanOptions.Samplers) > 1 {
			cleanOptions.Samplers = cleanOptions.Samplers[1:]
		}
		if len(cleanOptions.Types) > 1 {
			cleanOptions.Types = cleanOptions.Types[1:]
		}
		if len(cleanOptions.Dataviews) > 1 {
			cleanOptions.Dataviews = cleanOptions.Dataviews[1:]
		}

		if err = validateReplaceSpecs(cleanOptions); err != nil {
			return err
		}

		if filters.XPath != "" {
			cleanFilterXPath, err = xpath.Parse(filters.XPath)
			if err != nil {
				return fmt.Errorf("invalid filter XPath: %w", err)
			}
		}
		cleanURLFilters = make([]*regexp.Regexp, 0, len(filters.URLs))
		for _, pattern := range filters.URLs {
			re, err := regexp.Compile(pattern)
			if err != nil {
				return fmt.Errorf("invalid URL filter %q: %w", pattern, err)
			}
			cleanURLFilters = append(cleanURLFilters, re)
		}

		report := command.OutOrStdout()
		if cleanCmdLog != "" {
			if err := checkCleanLogPath(cleanCmdLog, cleanCmdOutput, paths); err != nil {
				return err
			}
			logFile, err := os.OpenFile(cleanCmdLog, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
			if err != nil {
				return fmt.Errorf("open log file: %w", err)
			}
			originalLog := log
			defer func() {
				log = originalLog
				if closeErr := logFile.Close(); closeErr != nil {
					if err != nil {
						err = fmt.Errorf("%v; close log file: %w", err, closeErr)
					} else {
						err = fmt.Errorf("close log file: %w", closeErr)
					}
				}
			}()
			// A newly created log can resolve through a symlinked directory
			// to a destination that did not exist during the first check.
			if err := checkCleanLogPath(cleanCmdLog, cleanCmdOutput, paths); err != nil {
				return err
			}
			report = &cleanLogWriter{Writer: logFile}
			log = slog.New(slog.NewTextHandler(report, &slog.HandlerOptions{Level: &logger.LogLevel})).With("command", "adb clean")
		}

		// these have to be evaluated in order as ResolveTo() will
		// remove items to the right of the element passed

		if filters.Gateway != "" {
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Gateway{Name: filters.Gateway})
		}

		if filters.Probe != "" {
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Probe{Name: filters.Probe})
		}

		if filters.Entity != "" {
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Entity{Name: filters.Entity})
		}

		if len(filters.Attributes) > 0 {
			if cleanFilterXPath.Entity == nil {
				cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Entity{})
			}
			for _, a := range filters.Attributes {
				name, value, found := strings.Cut(a, "=")
				if !found {
					value = "*"
				}
				cleanFilterXPath.Entity.Attributes[name] = value
			}
		}

		if filters.Sampler != "" {
			log.Debug("Setting Sampler filter", slog.String("Sampler", filters.Sampler))
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Sampler{Name: filters.Sampler})
		}

		if filters.Type != "" {
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Sampler{})
			cleanFilterXPath.Sampler.Type = &filters.Type
		}

		if filters.Dataview != "" {
			cleanFilterXPath = cleanFilterXPath.ResolveTo(&xpath.Dataview{Name: filters.Dataview})
		}

		// carry on with the other files after a failure
		commandLog := log
		defer func() { log = commandLog }()
		for _, file := range paths {
			log = commandLog.With("file", file)
			stats, cleanErr := cleanCommand(file, cleanCmdOutput, cleanCmdVerbose)
			if logWriter, ok := report.(*cleanLogWriter); ok && logWriter.err != nil {
				return fmt.Errorf("write log: %w", logWriter.err)
			}
			if cleanErr != nil {
				if cleanCmdLog == "" {
					err = cmd.ReportFailure(file, cleanErr)
				} else {
					if _, writeErr := fmt.Fprintf(report, "%s: %s\n", file, cleanErr); writeErr != nil {
						return fmt.Errorf("write log: %w", writeErr)
					}
					err = cmd.ErrReported
				}
				continue
			}
			if _, writeErr := fmt.Fprintf(report, "%s: %s\n", file, stats.summary()); writeErr != nil {
				return fmt.Errorf("write report: %w", writeErr)
			}
			for _, change := range stats.mutations {
				if _, writeErr := fmt.Fprintf(report, "  %s\n", change); writeErr != nil {
					return fmt.Errorf("write report: %w", writeErr)
				}
			}
		}

		return
	},
}

type cleanLogWriter struct {
	io.Writer
	err error
}

func (w *cleanLogWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err != nil {
		w.err = err
	}
	return n, err
}

type cleanStats struct {
	verbose                bool
	entry                  string
	mutations              []string
	xpathLinks             int
	urlLinks               int
	modifierAliasesCleared int
	modifierFiltersUpdated int
	labelsUpdated          int
	startupDataUpdated     int
	startupDataRemoved     int
	gatewaysChanged        int
	probesChanged          int
	entitiesChanged        int
	attributesChanged      int
	samplersChanged        int
	typesChanged           int
	dataviewsChanged       int
}

func (s *cleanStats) recordMutation(location, kind, before, after string) {
	if s != nil && s.verbose {
		s.mutations = append(s.mutations, fmt.Sprintf("%s%s: %s: %q -> %q", s.entry, location, kind, before, after))
	}
}

func (s *cleanStats) recordXPathChange(before, after *xpath.XPath) {
	s.xpathLinks++
	if (before.Gateway == nil) != (after.Gateway == nil) || before.Gateway != nil && before.Gateway.Name != after.Gateway.Name {
		s.gatewaysChanged++
	}
	if (before.Probe == nil) != (after.Probe == nil) || before.Probe != nil && before.Probe.Name != after.Probe.Name {
		s.probesChanged++
	}
	if (before.Entity == nil) != (after.Entity == nil) || before.Entity != nil && before.Entity.Name != after.Entity.Name {
		s.entitiesChanged++
	}
	var beforeAttributes, afterAttributes map[string]string
	if before.Entity != nil {
		beforeAttributes = before.Entity.Attributes
	}
	if after.Entity != nil {
		afterAttributes = after.Entity.Attributes
	}
	if !maps.Equal(beforeAttributes, afterAttributes) {
		s.attributesChanged++
	}
	if (before.Sampler == nil) != (after.Sampler == nil) || before.Sampler != nil && before.Sampler.Name != after.Sampler.Name {
		s.samplersChanged++
	}
	var beforeType, afterType *string
	if before.Sampler != nil {
		beforeType = before.Sampler.Type
	}
	if after.Sampler != nil {
		afterType = after.Sampler.Type
	}
	if !equalOptionalString(beforeType, afterType) {
		s.typesChanged++
	}
	if (before.Dataview == nil) != (after.Dataview == nil) || before.Dataview != nil && before.Dataview.Name != after.Dataview.Name {
		s.dataviewsChanged++
	}
}

func equalOptionalString(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (s cleanStats) summary() string {
	linkCount := s.xpathLinks + s.urlLinks
	parts := make([]string, 0, 4)
	if linkCount == 0 {
		parts = append(parts, "No links updated")
	} else {
		linkTypes := make([]string, 0, 2)
		if s.xpathLinks > 0 {
			linkTypes = append(linkTypes, pluralCount(s.xpathLinks, "XPath"))
		}
		if s.urlLinks > 0 {
			linkTypes = append(linkTypes, pluralCount(s.urlLinks, "URL"))
		}
		parts = append(parts, fmt.Sprintf("%s updated (%s)", pluralCount(linkCount, "link"), strings.Join(linkTypes, ", ")))
	}

	xpathChanges := make([]string, 0, 7)
	for _, change := range []struct {
		name  string
		count int
	}{
		{"Gateway", s.gatewaysChanged},
		{"Probe", s.probesChanged},
		{"Managed Entity", s.entitiesChanged},
		{"Attribute", s.attributesChanged},
		{"Sampler", s.samplersChanged},
		{"Type", s.typesChanged},
		{"Dataview", s.dataviewsChanged},
	} {
		if change.count > 0 {
			xpathChanges = append(xpathChanges, pluralCount(change.count, change.name))
		}
	}
	if len(xpathChanges) > 0 {
		parts = append(parts, "XPath changes: "+strings.Join(xpathChanges, ", "))
	}
	if s.modifierAliasesCleared > 0 {
		parts = append(parts, pluralCount(s.modifierAliasesCleared, "modifier alias")+" cleared")
	}
	if s.modifierFiltersUpdated > 0 {
		parts = append(parts, pluralCount(s.modifierFiltersUpdated, "modifier filter")+" updated")
	}
	if s.labelsUpdated > 0 {
		parts = append(parts, pluralCount(s.labelsUpdated, "label")+" updated")
	}
	if s.startupDataUpdated > 0 {
		parts = append(parts, pluralCount(s.startupDataUpdated, "startup-data line")+" updated")
	}
	if s.startupDataRemoved > 0 {
		parts = append(parts, pluralCount(s.startupDataRemoved, "startup-data entry")+" removed")
	}
	return strings.Join(parts, "; ")
}

func pluralCount(count int, singular string) string {
	if count == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	lower := strings.ToLower(singular)
	if strings.HasSuffix(lower, "entry") || strings.HasSuffix(lower, "entity") {
		return fmt.Sprintf("%d %sies", count, strings.TrimSuffix(singular, "y"))
	}
	if strings.HasSuffix(lower, "alias") {
		return fmt.Sprintf("%d %ses", count, singular)
	}
	return fmt.Sprintf("%d %ss", count, singular)
}

func checkCleanLogPath(logPath, outputDir string, files []string) error {
	logAbs, err := filepath.Abs(logPath)
	if err != nil {
		return err
	}
	logInfo, err := os.Stat(logPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect log file: %w", err)
	}
	for _, file := range files {
		dest := file
		if outputDir != "" {
			dest = filepath.Join(outputDir, filepath.Base(file))
		}
		for _, protected := range []string{file, dest, dest + ".cleaned"} {
			abs, err := filepath.Abs(protected)
			if err != nil {
				return err
			}
			info, statErr := os.Stat(protected)
			if statErr != nil && !os.IsNotExist(statErr) {
				return fmt.Errorf("inspect dashboard path: %w", statErr)
			}
			if abs == logAbs || logInfo != nil && info != nil && os.SameFile(logInfo, info) {
				return fmt.Errorf("log file %q conflicts with dashboard path %q", logPath, protected)
			}
		}
	}
	return nil
}

func cleanCommand(file, outputDir string, verbose bool) (stats cleanStats, err error) {
	stats.verbose = verbose
	dest := file

	// create output directory if specified, or fail
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, 0775); err != nil {
			return stats, err
		}
		dest = filepath.Join(outputDir, filepath.Base(file))
	}

	zr, err := zip.OpenReader(file)
	if err != nil {
		return
	}
	defer zr.Close()

	w, err := os.Create(dest + ".cleaned")
	if err != nil {
		return
	}
	// must close before remove on Windows, so put the remove on the
	// defer stack first
	defer os.Remove(dest + ".cleaned")
	defer w.Close()

	zw := zip.NewWriter(w)
	defer zw.Close()

	// Look for the Activedashboard extension file
	for _, f := range zr.File {
		stats.entry = f.Name
		switch path.Ext(f.Name) {
		case extension:
			// do stuff and write it to the archive
			r, err := f.Open()
			if err != nil {
				return stats, err
			}
			wr, err := zw.Create(f.Name)
			if err != nil {
				r.Close()
				return stats, err
			}
			err = cleanActivedashboardWithStats(r, wr, &stats)
			r.Close()
			if err != nil {
				return stats, err
			}
		case ".dbo":
			// skip if told to, else update the data item paths and
			// copy the rest as-is
			if cleanCmdKeepStartupData {
				r, err := f.Open()
				if err != nil {
					return stats, err
				}
				wr, err := zw.Create(f.Name)
				if err != nil {
					r.Close()
					return stats, err
				}
				err = cleanStartupData(r, wr, &stats)
				r.Close()
				if err != nil {
					return stats, err
				}
			} else {
				stats.startupDataRemoved++
				stats.recordMutation("", "startup-data entry removed", f.Name, "")
			}
		default:
			// copy everything else as-is
			err = zw.Copy(f)
			if err != nil {
				return
			}
		}
	}

	// rename file

	// close handles for windows before renames, a failure here means
	// the cleaned file is incomplete and must not replace the original
	if err = zw.Close(); err != nil {
		return stats, err
	}
	if err = w.Close(); err != nil {
		return stats, err
	}
	zr.Close()

	backup := true
	if outputDir != "" {
		absOutDir, err := filepath.Abs(outputDir)
		if err != nil {
			return stats, err
		}
		srcDir, err := filepath.Abs(filepath.Dir(file))
		if err != nil {
			return stats, err
		}

		// if the source and dest directories are different, no backup is needed
		if absOutDir != srcDir {
			backup = false
		}
	}

	if backup {
		// back up original file with timestamp
		ts := time.Now().Format("20060102150405")
		ext := filepath.Ext(file)
		pre := strings.TrimSuffix(file, ext)
		if err = os.Rename(file, pre+"-"+ts+ext); err != nil {
			// fail if we cannot backup file
			return
		}
	}

	err = os.Rename(dest+".cleaned", dest)
	return stats, err
}

// scanLinesKeepEOL is a bufio.SplitFunc like bufio.ScanLines but the
// line terminator is retained in the token.
func scanLinesKeepEOL(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i+1], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// splitEOL separates a line from its terminator, "\n", "\r\n" or empty.
func splitEOL(s string) (line, eol string) {
	line = strings.TrimSuffix(s, "\n")
	if len(line) < len(s) {
		if l := strings.TrimSuffix(line, "\r"); len(l) < len(line) {
			return l, "\r\n"
		}
		return line, "\n"
	}
	return s, ""
}

// cleanActivedashboard processes an Activedashboard extension file,
// cleaning up DataItemExprNode and DataItemSeverityNode lines as
// specified by the command flags.
func cleanActivedashboard(r io.Reader, w io.Writer) (err error) {
	return cleanActivedashboardWithStats(r, w, nil)
}

func cleanActivedashboardWithStats(r io.Reader, w io.Writer, stats *cleanStats) (err error) {
	scanner := bufio.NewScanner(r)
	// lines can be longer than the default limit of the scanner
	scanner.Buffer(make([]byte, 0, 64*1024), maxSize)
	scanner.Split(scanLinesKeepEOL)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		location := fmt.Sprintf(":%d", lineNumber)
		// keep the original line ending (LF, CRLF or none) so unchanged
		// lines are written back exactly as read
		line, eol := splitEOL(scanner.Text())
		switch {
		// both these classes have the URLTarget in field 4
		case strings.HasPrefix(line, dataItemExprNodeClass), strings.HasPrefix(line, dataItemSeverityNodeClass):
			// skip if told to, else process normally
			if cleanCmdSkipModifiers {
				break
			}

			// split into fields, manually for now - we can't re-marshal
			// yet, so just split and reassemble rather than unmarshal
			// like info does
			parts := strings.Split(line, string(fieldSeparator))
			if len(parts) < 6 {
				log.Warn("Too few fields in modifier line, skipping", slog.Int("fields", len(parts)))
				break
			}

			modifierChanged := false
			parts[4] = rewriteLinkTargets(parts[4], func(kind, target string) string {
				switch kind {
				case "dataitem":
					xpp, err := xpath.Parse(target)
					if err != nil {
						log.Warn("Failed to parse DataitemXpath, skipping", slog.Any("error", err), slog.String("DataitemXpath", target))
						return target
					}
					if cleanFilterXPath != nil && !xpp.Match(cleanFilterXPath) {
						log.Debug("Skipping DataitemXpath due to filter", slog.String("DataitemXpath", xpp.String()), slog.String("Filter", cleanFilterXPath.String()))
						return target
					}
					originalPath := xpp.String()
					updatedPath := updateDataitemXpath(xpp, cleanOptions).String()
					if updatedPath != target {
						stats.recordMutation(location, "dataitem", target, updatedPath)
					}
					if updatedPath != originalPath {
						modifierChanged = true
						if stats != nil {
							originalXPath, _ := xpath.Parse(originalPath)
							stats.recordXPathChange(originalXPath, xpp)
						}
					}
					return updatedPath
				case "wwwpage":
					updatedURL := updateWebPageURL(target, cleanOptions.WebPages, cleanURLFilters)
					if updatedURL != target && stats != nil {
						stats.urlLinks++
						stats.recordMutation(location, "wwwpage", target, updatedURL)
					}
					return updatedURL
				default:
					return target
				}
			})
			if modifierChanged {
				if parts[5] != EMPTY_STRING && stats != nil {
					stats.modifierAliasesCleared++
					stats.recordMutation(location, "modifier alias cleared", parts[5], EMPTY_STRING)
				}
				parts[5] = EMPTY_STRING
			}

			// the data item path filters of the modifier follow the
			// filter count, and normally hold the same path as the
			// target with a wildcard suffix. They are informational
			// but would otherwise keep the old values
			parts = updateModifierFilters(parts, location, stats)

			// join it back up
			line = strings.Join(parts, string(fieldSeparator))

		case strings.HasPrefix(line, canvasTextLayoutClass):
			// text labels show the data item path in display form
			if cleanCmdSkipModifiers {
				break
			}
			line = updateLabelAttributes(line, location, stats)

		case strings.HasPrefix(line, geneosURLClass):
			var gu geneosURL

			// skip if told to, else process normally
			if cleanCmdSkipLinks {
				break
			}
			if err := unmarshalLineToStruct(line, &gu); err != nil {
				log.Warn("Error parsing GeneosURL line", slog.Any("error", err))
				break
			}
			targets := findLinkTargets(gu.URLTarget)
			if len(targets) != 1 || targets[0].start != 0 || targets[0].end != len(gu.URLTarget) {
				// GeneosURL records contain one complete target per entry.
				break
			}
			target := targets[0]
			updatedTarget := target.value
			switch target.kind {
			case "dataitem":
				xp, err := xpath.Parse(target.value)
				if err != nil {
					log.Warn("Failed to parse DataitemXpath, skipping", slog.Any("error", err), slog.String("DataitemXpath", gu.URLTarget))
					break
				}
				if cleanFilterXPath != nil && !xp.Match(cleanFilterXPath) {
					log.Debug("Skipping DataitemXpath due to filter", slog.String("DataitemXpath", xp.String()), slog.String("Filter", cleanFilterXPath.String()))
					break
				}
				updatedTarget = updateDataitemXpath(xp, cleanOptions).String()
				if updatedTarget != target.value && stats != nil {
					originalXPath, _ := xpath.Parse(target.value)
					stats.recordXPathChange(originalXPath, xp)
				}
			case "wwwpage":
				updatedTarget = updateWebPageURL(target.value, cleanOptions.WebPages, cleanURLFilters)
				if updatedTarget != target.value && stats != nil {
					stats.urlLinks++
				}
			}
			if updatedTarget != target.value {
				stats.recordMutation(location, target.kind, target.value, updatedTarget)
				parts := strings.Split(line, string(fieldSeparator))
				parts[2] = target.kind + "(" + updatedTarget + ")"
				line = strings.Join(parts, string(fieldSeparator))
			}
		default:
			// skip all other lines, leave them as-is
		}

		// write it out
		_, err = io.WriteString(w, line+eol)
		if err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading Activedashboard file: %v", err)
	}
	return
}

// cleanStartupData copies a startup-data entry line by line, applying
// the cleaning options to the data item paths and the display text in
// it, for example the data bound to a pie chart slice. Lines that do
// not hold a path are copied unchanged. Nothing is skipped by
// `--skip-modifiers` or `--skip-links`, as startup data is neither.
func cleanStartupData(r io.Reader, w io.Writer, stats *cleanStats) error {
	br := bufio.NewReaderSize(r, 64*1024)
	lineNumber := 0
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			lineNumber++
			body, newline := strings.TrimSuffix(line, "\n"), line[len(strings.TrimSuffix(line, "\n")):]
			updated := updateStartupDataLine(body, fmt.Sprintf(":%d", lineNumber), stats)
			if updated != body && stats != nil {
				stats.startupDataUpdated++
			}
			if _, werr := io.WriteString(w, updated+newline); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("error reading startup data: %w", err)
		}
	}
}

// updateStartupDataLine updates the data item targets and the attribute
// display text in one line of startup data.
func updateStartupDataLine(line, location string, stats *cleanStats) string {
	if !strings.Contains(line, "dataitem(") && !strings.Contains(line, "managedEntity(") {
		return line
	}
	parts := strings.Split(line, string(fieldSeparator))
	for i, field := range parts {
		if strings.HasPrefix(field, "dataitem(") {
			parts[i] = rewriteLinkTargets(field, func(kind, target string) string {
				if kind != "dataitem" {
					return target
				}
				xpp, err := xpath.Parse(target)
				if err != nil {
					log.Warn("Failed to parse DataitemXpath, skipping", slog.Any("error", err), slog.String("DataitemXpath", target))
					return target
				}
				if cleanFilterXPath != nil && !xpp.Match(cleanFilterXPath) {
					return target
				}
				updated := updateDataitemXpath(xpp, cleanOptions).String()
				if updated != target {
					stats.recordMutation(location, "startup-data dataitem", target, updated)
				}
				return updated
			})
			continue
		}
		parts[i] = updateLabelAttributes(field, location, nil)
	}
	return strings.Join(parts, string(fieldSeparator))
}

// filterSuffix matches the wildcard suffix of a modifier data item
// filter, such as `//*`, which is not part of a valid XPath.
var filterSuffix = regexp.MustCompile(`/{1,2}\*?$`)

// updateModifierFilters applies the cleaning options to the data item
// path filters in a split modifier line. The count of filters is in
// field 6 and the filters follow it, before the two trailing fields. A
// filter that is not a Geneos XPath is left unchanged.
func updateModifierFilters(parts []string, location string, stats *cleanStats) []string {
	if len(parts) < 9 {
		return parts
	}
	count, err := strconv.Atoi(parts[6])
	if err != nil || count < 1 {
		return parts
	}
	for i := 0; i < count && 7+i < len(parts)-2; i++ {
		updated := updateModifierFilter(parts[7+i])
		if updated != parts[7+i] {
			stats.recordMutation(location, "modifier filter", parts[7+i], updated)
			if stats != nil {
				stats.modifierFiltersUpdated++
			}
			parts[7+i] = updated
		}
	}
	return parts
}

// updateModifierFilter applies the cleaning options to one filter path,
// keeping any wildcard suffix.
func updateModifierFilter(filter string) string {
	if !strings.HasPrefix(filter, "/geneos/") {
		return filter
	}
	suffix := filterSuffix.FindString(filter)
	core := strings.TrimSuffix(filter, suffix)
	xpp, err := xpath.Parse(core)
	if err != nil {
		log.Debug("Skipping modifier filter that is not an XPath", slog.String("filter", filter))
		return filter
	}
	if cleanFilterXPath != nil && !xpp.Match(cleanFilterXPath) {
		return filter
	}
	return updateDataitemXpath(xpp, cleanOptions).String() + suffix
}

// labelEntity matches the display form of a Managed Entity selected by
// attributes in a label, for example `managedEntity(DASHBOARD=PROD)`.
var labelEntity = regexp.MustCompile(`managedEntity\(([^()=,]+=[^()]*)\)`)

// updateLabelAttributes applies the attribute actions to the display
// form of Managed Entity attributes in a text label line. Only
// attributes are handled, because the display form of other path
// elements is not known to be stable. Labels are not changed if any
// filter other than an attribute filter is in use, as a label cannot be
// matched to the path of a data item.
func updateLabelAttributes(line, location string, stats *cleanStats) string {
	if len(cleanOptions.Attributes) == 0 || !labelFilterAllowed() {
		return line
	}
	updated := labelEntity.ReplaceAllStringFunc(line, func(match string) string {
		inner := labelEntity.FindStringSubmatch(match)[1]
		names, attrs, ok := parseLabelAttributes(inner)
		if !ok {
			return match
		}
		if cleanFilterXPath != nil && cleanFilterXPath.Entity != nil {
			for name, pattern := range cleanFilterXPath.Entity.Attributes {
				value, found := attrs[name]
				if matched, _ := path.Match(pattern, value); !found || !matched {
					return match
				}
			}
		}
		attrs = updateAttributesFromOptions(attrs, cleanOptions.Attributes)
		return "managedEntity(" + formatLabelAttributes(names, attrs) + ")"
	})
	if updated != line {
		stats.recordMutation(location, "label", line, updated)
		if stats != nil {
			stats.labelsUpdated++
		}
	}
	return updated
}

// labelFilterAllowed reports whether only attribute filters, if any, are
// set.
func labelFilterAllowed() bool {
	f := cleanFilterXPath
	if f == nil {
		return true
	}
	return f.Gateway == nil && f.Probe == nil && f.Sampler == nil && f.Dataview == nil &&
		(f.Entity == nil || f.Entity.Name == "")
}

// parseLabelAttributes splits `NAME=VALUE` pairs separated by commas,
// returning the names in order. ok is false if any part is not a pair.
func parseLabelAttributes(inner string) (names []string, attrs map[string]string, ok bool) {
	attrs = map[string]string{}
	for _, pair := range strings.Split(inner, ",") {
		name, value, found := strings.Cut(strings.TrimSpace(pair), "=")
		if !found || name == "" {
			return nil, nil, false
		}
		names = append(names, name)
		attrs[name] = value
	}
	return names, attrs, true
}

// formatLabelAttributes writes the attributes in their original order,
// followed by any new names in sorted order.
func formatLabelAttributes(names []string, attrs map[string]string) string {
	out := make([]string, 0, len(attrs))
	seen := map[string]bool{}
	for _, name := range names {
		if value, found := attrs[name]; found {
			out = append(out, name+"="+value)
			seen[name] = true
		}
	}
	extra := []string{}
	for name := range attrs {
		if !seen[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		out = append(out, name+"="+attrs[name])
	}
	return strings.Join(out, ",")
}

func updateDataitemXpath(xpp *xpath.XPath, opts cleaningOptions) *xpath.XPath {
	if xpp.Gateway != nil {
		xpp.Gateway.Name = updateNameFromOptions(xpp.Gateway.Name, opts.Gateways)
	} else if len(opts.Gateways) > 0 {
		name := updateNameFromOptions("", opts.Gateways)
		if name != "" {
			xpp.Gateway = &xpath.Gateway{Name: name}
		}
	}

	if xpp.Probe != nil {
		xpp.Probe.Name = updateNameFromOptions(xpp.Probe.Name, opts.Probes)
	} else if len(opts.Probes) > 0 {
		name := updateNameFromOptions("", opts.Probes)
		if name != "" {
			xpp.Probe = &xpath.Probe{Name: name}
		}
	}

	if xpp.Entity != nil {
		xpp.Entity.Name = updateNameFromOptions(xpp.Entity.Name, opts.Entities)
	} else if len(opts.Entities) > 0 {
		name := updateNameFromOptions("", opts.Entities)
		if name != "" {
			xpp.Entity = &xpath.Entity{Name: name}
		}
	}

	// Attribute actions do not create a Managed Entity. Set the entity first.
	if len(opts.Attributes) > 0 && xpp.Entity != nil {
		xpp.Entity.Attributes = updateAttributesFromOptions(xpp.Entity.Attributes, opts.Attributes)
	}

	// update sampler name first, if required - types below
	if xpp.Sampler != nil {
		xpp.Sampler.Name = updateNameFromOptions(xpp.Sampler.Name, opts.Samplers)
	} else if len(opts.Samplers) > 0 {
		// do not add an empty sampler to a path that has none
		if name := updateNameFromOptions("", opts.Samplers); name != "" {
			xpp.Sampler = &xpath.Sampler{Name: name}
		}
	}

	// updating the type name is more complicated

	// first process it
	var typ *string
	if xpp.Sampler != nil {
		typ = xpp.Sampler.Type
	}
	if len(opts.Types) > 0 {
		typ = updateTypeNameFromOptions(typ, opts.Types)
	}

	// now apply the processed type to the sampler, but only if necessary
	if xpp.Sampler != nil {
		xpp.Sampler.Type = typ
	} else if typ != nil {
		// only create a new sampler if the type is not
		// empty
		xpp.Sampler = &xpath.Sampler{
			Type: typ,
		}
	}

	if xpp.Dataview != nil {
		xpp.Dataview.Name = updateNameFromOptions(xpp.Dataview.Name, opts.Dataviews)
	} else if len(opts.Dataviews) > 0 {
		name := updateNameFromOptions("", opts.Dataviews)
		if name != "" {
			xpp.Dataview = &xpath.Dataview{Name: name}
		}
	}
	return xpp
}

// updateNameFromOptions updates the given name based on the provided
// options. It supports options "remove-all", "remove:NAME", "keep", "set:ABC",
// and "replace:/<pattern>/<replacement>/". "keep" is the default
// behavior and just returns the existing value unchanged.
func updateNameFromOptions(name string, options optionSlice) string {
	// Implement the logic to update the name based on the provided options.
	// This is a placeholder implementation.
	for _, opt := range options {
		switch {
		case opt == "remove-all":
			name = ""
		case strings.HasPrefix(opt, "remove:"):
			pattern := strings.TrimPrefix(opt, "remove:")
			if match, _ := path.Match(pattern, name); match {
				name = ""
			}
		case strings.HasPrefix(opt, "set:"):
			name = strings.TrimPrefix(opt, "set:")
		case strings.HasPrefix(opt, "replace:"):
			spec := strings.TrimPrefix(opt, "replace:")
			name = replaceAll(name, spec)
		case opt == "keep":
			// do nothing, keep the current name
		default:
			// do nothing (keep)
		}
	}
	return name
}

// updateTypeNameFromOptions updates the given type name based on the
// provided options. It supports options:
//
//	"remove-all" - remove types from all entries
//	"remove-empty" - remove the type if the current name is an empty string
//	"remove:NAME" - remove the type if it matches the given NAME. NAME can be a glob (not regexp) pattern, e.g. "PROD*".
//	"keep" - do nothing
//	"set:ABC" - set the type to the specified value
//	"set-empty" - set the type to an empty string
//	"replace:/<pattern>/<replacement>/" - replace the type using the given replacement spec. note there is no way to remove the type for a specific pattern
//
// "keep" is the default behavior and just returns the existing value
// unchanged.
func updateTypeNameFromOptions(input *string, options optionSlice) (result *string) {
	if input != nil {
		result = new(*input)
	}
	for _, opt := range options {
		switch {
		case opt == "remove-all":
			result = nil
		case opt == "remove-empty":
			if result != nil && *result == "" {
				result = nil
			}
		case strings.HasPrefix(opt, "remove:"):
			if result != nil {
				pattern := strings.TrimPrefix(opt, "remove:")
				if match, _ := path.Match(pattern, *result); match {
					result = nil
				}
			}
		case strings.HasPrefix(opt, "set:"):
			result = new(strings.TrimPrefix(opt, "set:"))
		case opt == "set-empty":
			result = new("")
		case strings.HasPrefix(opt, "replace:"):
			if result != nil {
				result = new(replaceAll(*result, strings.TrimPrefix(opt, "replace:")))
			}
		case opt == "keep":
			// do nothing, keep the current name
		default:
			// do nothing (keep)
		}
	}
	return result
}

// updateAttributesFromOptions updates the given attribute map based on
// the provided options. It supports options:
//
//	"remove-all" - remove all attributes by clearing the attribute map
//	"remove:KEY[=VALUE]" - remove the attribute with KEY and optional VALUE. Both can be glob patterns. If VALUE is provided, only remove the attribute if it matches the given VALUE.
//	"add:KEY=VALUE" - set the attribute with the specified KEY to the given VALUE
//	"replace:KEY=VALUE" - replace the VALUE of the attribute KEY
//	"replace:KEY=/pattern/replacement/" - replace the value of the attribute KEY using the given replacement spec
//
// The options are applied in the order given.
func updateAttributesFromOptions(attr map[string]string, options optionSlice) map[string]string {
	for _, opt := range options {
		switch {
		case opt == "remove-all":
			attr = make(map[string]string)
		case strings.HasPrefix(opt, "remove:"):
			key, value, found := strings.Cut(strings.TrimPrefix(opt, "remove:"), "=")
			if found {
				maps.DeleteFunc(attr, func(k string, v string) bool {
					matchK, _ := path.Match(key, k)
					matchV, _ := path.Match(value, v)
					return matchK && matchV
				})
			} else {
				maps.DeleteFunc(attr, func(k string, _ string) bool {
					match, _ := path.Match(key, k)
					return match
				})
			}
		case strings.HasPrefix(opt, "add:"):
			key, value, found := strings.Cut(strings.TrimPrefix(opt, "add:"), "=")
			if found {
				if attr == nil {
					attr = make(map[string]string)
				}
				attr[key] = value
			}
		case strings.HasPrefix(opt, "replace:"):
			key, value, found := strings.Cut(strings.TrimPrefix(opt, "replace:"), "=")
			if found {
				if strings.HasPrefix(value, "/") {
					if oldValue, ok := attr[key]; ok {
						attr[key] = replaceAll(oldValue, value)
					}
				} else {
					if _, ok := attr[key]; ok {
						attr[key] = value
					}
				}
			}
		default:
		}
	}
	return attr
}

// replacement is a parsed replacement spec
type replacement struct {
	re   *regexp.Regexp
	repl string
}

// replacements caches parsed replacement specs, by spec
var replacements sync.Map

// parseReplaceSpec parses a replacement spec in the format
// /<pattern>/<replacement>/ with a delimiter of your choice (e.g., / or
// #). Delimiters can be escaped with a backslash.
func parseReplaceSpec(spec string) (r replacement, err error) {
	if len(spec) < 2 {
		return r, fmt.Errorf("invalid replace option %q: missing delimiter", spec)
	}
	delim := spec[0]
	if spec[len(spec)-1] != delim {
		return r, fmt.Errorf("invalid replace option %q: delimiter mismatch", spec)
	}

	// Split at the first delimiter that is not escaped by a backslash.
	splitAt := -1
	for i := 1; i < len(spec)-1; i++ {
		if spec[i] == '\\' {
			i++
			continue
		}
		if spec[i] == delim {
			splitAt = i
			break
		}
	}
	if splitAt < 0 {
		return r, fmt.Errorf("invalid replace option %q: missing pattern/replacement separator", spec)
	}

	unescapeDelimiter := func(value string) string {
		return strings.ReplaceAll(value, "\\"+string(delim), string(delim))
	}
	pattern := unescapeDelimiter(spec[1:splitAt])
	r.repl = unescapeDelimiter(spec[splitAt+1 : len(spec)-1])
	if r.re, err = regexp.Compile(pattern); err != nil {
		return r, fmt.Errorf("invalid replace option pattern %q: %w", pattern, err)
	}
	return r, nil
}

// replaceAll applies the replacement specified by spec to the given
// name, see [parseReplaceSpec]. Invalid specs leave the name unchanged.
func replaceAll(name, spec string) string {
	v, ok := replacements.Load(spec)
	if !ok {
		r, err := parseReplaceSpec(spec)
		if err != nil {
			log.Error("Invalid replace option", slog.Any("error", err))
		}
		v, _ = replacements.LoadOrStore(spec, r)
	}
	r := v.(replacement)
	if r.re == nil {
		return name
	}
	return r.re.ReplaceAllString(name, r.repl)
}

// validateReplaceSpecs checks all the replacement specs in the options
func validateReplaceSpecs(opts cleaningOptions) error {
	for _, options := range []optionSlice{opts.Gateways, opts.Probes, opts.Entities, opts.Samplers, opts.Types, opts.Dataviews, opts.WebPages} {
		for _, opt := range options {
			if spec, ok := strings.CutPrefix(opt, "replace:"); ok {
				if _, err := parseReplaceSpec(spec); err != nil {
					return err
				}
			}
		}
	}
	for _, opt := range opts.Attributes {
		if after, ok := strings.CutPrefix(opt, "replace:"); ok {
			if _, spec, found := strings.Cut(after, "="); found && strings.HasPrefix(spec, "/") {
				if _, err := parseReplaceSpec(spec); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type optionSlice []string

type cleaningOptions struct {
	Gateways   optionSlice
	Probes     optionSlice
	Entities   optionSlice
	Attributes optionSlice
	Samplers   optionSlice
	Types      optionSlice
	Dataviews  optionSlice
	WebPages   optionSlice
}

func updateWebPageURL(url string, options optionSlice, filters []*regexp.Regexp) string {
	if len(filters) > 0 {
		matched := false
		for _, filter := range filters {
			if filter.MatchString(url) {
				matched = true
				break
			}
		}
		if !matched {
			return url
		}
	}
	for _, option := range options {
		if after, ok := strings.CutPrefix(option, "replace:"); ok {
			url = replaceAll(url, after)
		}
	}
	return url
}

// String TODO: Document its behavior, inputs, and effects.
func (o *optionSlice) String() string {
	return fmt.Sprintf("%v", *o)
}

// Set TODO: Document its behavior, inputs, and effects.
func (o *optionSlice) Set(value string) error {
	*o = append(*o, value)
	return nil
}

// Type TODO: Document its behavior, inputs, and effects.
func (o *optionSlice) Type() string {
	return "OPTION"
}
