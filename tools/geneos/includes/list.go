package includes

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
	geneosxml "github.com/itrs-group/cordial/pkg/geneos"

	genecmd "github.com/itrs-group/cordial/tools/geneos/cmd"
	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

//go:embed _docs/list.md
var includesListCmdDescription string

// versionedDirs specifies the include directories that should be
// checked for semantic-version or holiday snapshot sub-directories.
var versionedDirs = []string{
	"includes",
}

var includesListCmdAll, includesListCmdLong bool
var includesListCmdNoRemote bool
var includesListCmdFormat string

var includesListCmdByGateway bool
var includesListCmdByVersion bool
var includesListCmdByInclude bool

func init() {
	includesCmd.AddCommand(includeListCmd)
	includeListCmd.Flags().String("prefix", "*", "Select the include source prefix, defaults to '*' for all sources")

	includeListCmd.Flags().BoolVarP(&includesListCmdByGateway, "gateway", "g", false, "List include files by gateway usage")
	includeListCmd.Flags().BoolVarP(&includesListCmdByVersion, "version", "v", false, "List include files by version")
	includeListCmd.Flags().BoolVarP(&includesListCmdByInclude, "include", "i", false, "List include files by shared include files")
	includeListCmd.MarkFlagsMutuallyExclusive("gateway", "version", "include")

	includeListCmd.Flags().BoolVarP(&includesListCmdAll, "all", "a", false, "List all include files, including those in versioned directories")
	includeListCmd.Flags().BoolVarP(&includesListCmdLong, "long", "l", false, "Long format with extra information")
	includeListCmd.Flags().BoolVarP(&includesListCmdNoRemote, "no-remote", "n", false, "Exclude remote include files lookups")
	includeListCmd.Flags().StringVarP(&includesListCmdFormat, "format", "f", "column", "Specify the output format for the include list. Supported formats are 'column', 'csv', 'json', 'pretty', 'table' and 'toolkit'.")
}

var includeListCmd = &cobra.Command{
	Use:          "list [NAMES...]",
	Aliases:      []string{"ls"},
	Short:        "List all available include files",
	Long:         includesListCmdDescription,
	SilenceUsage: true,
	Annotations: map[string]string{
		geneos.CmdGlobal:               "true",
		geneos.CmdRequireHome:          "true",
		geneos.CmdWildcardNames:        "true", // only for filtering --gateway view
		geneos.CmdAllowRoot:            "true",
		geneos.CmdNonInstanceArgsError: "true",
		geneos.CmdAuditCommand:         "never",
		geneos.CmdAuditActions:         "never",
	},
	RunE: func(command *cobra.Command, _ []string) error {
		prefix, err := commandIncludePrefix(command, true)
		if err != nil {
			return err
		}
		_, names, _, err := genecmd.FetchArgs(command)
		if err != nil {
			return err
		}
		if err := validateIncludesListFormat(includesListCmdFormat); err != nil {
			return err
		}
		if !includesListCmdByGateway && !includesListCmdByVersion && !includesListCmdByInclude {
			includesListCmdByInclude = true
		}

		return listIncludesForPrefix(geneos.GetHost(genecmd.Hostname), prefix, names...)
	},
}

func validateIncludesListFormat(format string) error {
	switch format {
	case "column", "csv", "json", "pretty", "table", "toolkit":
		return nil
	default:
		return fmt.Errorf("invalid format %q: must be one of column, csv, json, pretty, toolkit or table", format)
	}
}

type includeFile struct {
	Path             string
	OriginalLocation string
	Version          string
	Status           string
	Latency          string
	CertValid        string
	FileInfo         os.FileInfo
	ModTime          time.Time // for remotes, this represents the modification time of the include file on the remote location; for local files, it represents the local modification time
	Size             *int64    // nil when size metadata is unavailable; a pointer to zero is a known empty file
	Remote           bool      // Location is a remote URL
	GatewayLocal     bool      // Location is in or under the gateway home directory
	Shared           bool      // Location is in a shared include directory
}

const (
	includeStatusOK               = "OK"
	includeStatusDuplicates       = "DUPLICATES"
	includeStatusNotFound         = "NOT_FOUND"
	includeStatusPermissionDenied = "PERMISSION_DENIED"
	includeStatusTimeout          = "TIMEOUT"
	includeStatusNotChecked       = "-"
)

type gatewayInclude struct {
	includeFile

	Gateway        geneos.Instance // gateway instance this include belongs to
	Groups         []string        // list of groups for this include
	Priority       int             // priority of the include
	Required       *bool
	ReloadInterval *int   // reload interval for the include
	Location       string // configured location, or setup location relative to the Gateway home
	Disabled       bool   // list of disables associated with this include
}

var versionColumns = []string{"Version", "Files", "Modified", "Size", "Path"}
var versionColumnsLong = []string{"Version", "Files", "TargetVersion", "Perms", "Owner", "LastModified", "Size", "Path"}

var includeColumns = []string{"File", "Copies", "Gateways", "Flags", "LastModified", "Size", "Location"}
var includeColumnsLong = []string{"File", "Copies", "Gateways", "Flags", "Version", "Perms", "Owner", "LastModified", "Size", "Latency", "certValid", "Location"}
var includeColumnsMachine = []string{"File", "Copies", "Gateways", "status", "shared", "gatewayLocal", "remote", "readOnly", "disabled", "optional", "Version", "Perms", "Owner", "LastModified", "Size", "latency", "certValid", "Location"}

var gatewayColumns = []string{"Gateway", "File", "Priority", "Flags", "Reload", "LastModified", "Size", "Location"}
var gatewayColumnsLong = []string{"Gateway", "File", "Priority", "Flags", "Version", "Reload", "Perms", "Owner", "LastModified", "Size", "Latency", "certValid", "Location"}
var gatewayColumnsMachine = []string{"ID", "Gateway", "File", "Priority", "status", "shared", "gatewayLocal", "remote", "readOnly", "disabled", "optional", "Version", "Reload", "Perms", "Owner", "LastModified", "Size", "latency", "certValid", "Location"}

// listIncludes lists all available include files for the specified host, taking
// into account the command-line flags for filtering and formatting. It
// supports listing by gateway, by version, or by shared include files,
// and can optionally exclude remote include files if the --no-remote
// flag is set.
func listIncludes(h *geneos.Host, names ...string) (err error) {
	return listIncludesForPrefix(h, "", names...)
}

func listIncludesForPrefix(h *geneos.Host, prefix string, names ...string) (err error) {
	root := h.PathTo("gateway")
	geneosHome := h.PathTo()
	// Gateway instances share a parent directory, so any instance home gives the same relative paths.
	gatewayWorkingDir := h.PathTo("gateway", "gateways", "gateway")
	longFormat := includeListLongFormat()
	machineFormat := includeListMachineFormat()

	versionDirs, versionedIncludes, err := getVersionedIncludes(h, root)
	if err != nil {
		return err
	}

	if includesListCmdByVersion {
		versionDirs = slices.DeleteFunc(versionDirs, func(entry fs.DirEntry) bool {
			source, _, _ := parseIncludeVersion(entry.Name())
			return prefix != "" && source != prefix
		})
		resps := responses.GeneralResponses{}

		for _, v := range versionedDirs {
			vinc := versionedIncludes
			vinc = slices.DeleteFunc(vinc, func(e includeFile) bool {
				return e.Version == "" || !includeMatchesPrefix(h, e, prefix)
			})
			d := h.Join(root, v)
			fi, err := h.Stat(d)
			if err != nil {
				return fmt.Errorf("failed to get file info for %s: %w", d, err)
			}
			// first, list current symlinks
			resp := responses.New[responses.General](nil)
			if longFormat {
				resp.Dataview.Table = append(resp.Dataview.Table, []string{
					"current",
					fmt.Sprintf("%d", len(vinc)),
					"-",
					"-", // perms
					"-", // owner
					fi.ModTime().Format(time.RFC3339),
					"-",
					d,
				})
			} else {
				resp.Dataview.Table = append(resp.Dataview.Table, []string{
					"current",
					fmt.Sprintf("%d", len(vinc)),
					fi.ModTime().Format(time.RFC3339),
					"-",
					d,
				})
			}
			resps["current"] = resp

			if includesListCmdAll {
				for _, f := range vinc {
					if longFormat {
						resp.Dataview.Table = append(resp.Dataview.Table, []string{
							"current # " + h.Base(f.Path),
							"-",
							f.Version,
							includePermissions(f.FileInfo.Mode(), true), // perms
							"-", // owner
							f.ModTime.Format(time.RFC3339),
							includeSizeString(f),
							f.Path,
						})
					} else {
						resp.Dataview.Table = append(resp.Dataview.Table, []string{
							"current # " + h.Base(f.Path),
							"-",
							f.ModTime.Format(time.RFC3339),
							includeSizeString(f),
							f.Path,
						})
					}
				}
			}
		}

		for _, v := range versionDirs {
			resp := responses.New[responses.General](nil)
			fi, err := v.Info()
			if err != nil {
				return fmt.Errorf("failed to get file info for %s: %w", v.Name(), err)
			}
			version := v.Name()
			files, err := h.ReadDir(h.Join(root, "includes", version))
			if err != nil {
				return fmt.Errorf("failed to read includes directory for version %s: %w", version, err)
			}
			count := 0
			for _, f := range files {
				if !f.IsDir() && h.Ext(f.Name()) == ".xml" {
					count++
				}
			}
			if longFormat {
				resp.Dataview.Table = append(resp.Dataview.Table, []string{
					version,
					fmt.Sprintf("%d", count),
					"-",
					includePermissions(fi.Mode(), true), // perms
					"-",                                 // owner
					fi.ModTime().Format(time.RFC3339),
					"-",
					h.Join(root, "includes", version),
				})
			} else {
				resp.Dataview.Table = append(resp.Dataview.Table, []string{
					version,
					fmt.Sprintf("%d", count),
					fi.ModTime().Format(time.RFC3339),
					"-",
					h.Join(root, "includes", version),
				})
			}

			if includesListCmdAll {
				for _, f := range files {
					if !f.IsDir() && h.Ext(f.Name()) == ".xml" {
						fi, err := f.Info()
						if err != nil {
							return fmt.Errorf("failed to get file info for %s: %w", f.Name(), err)
						}
						size := fi.Size()
						if longFormat {
							resp.Dataview.Table = append(resp.Dataview.Table, []string{
								version + " # " + f.Name(),
								"-",
								"-",
								includePermissions(fi.Mode(), true), // perms
								"-",                                 // owner
								fi.ModTime().Format(time.RFC3339),
								includeSizeString(includeFile{FileInfo: fi, Size: &size}),
								h.Join(root, "includes", version, f.Name()),
							})
						} else {
							resp.Dataview.Table = append(resp.Dataview.Table, []string{
								version + " # " + f.Name(),
								"-",
								fi.ModTime().Format(time.RFC3339),
								includeSizeString(includeFile{FileInfo: fi, Size: &size}),
								h.Join(root, "includes", version, f.Name()),
							})
						}
					}
				}
			}

			resps[v.Name()] = resp
		}

		columns := versionColumns
		if longFormat {
			columns = versionColumnsLong
		}
		return formatIncludeResponses(os.Stdout, resps, columns)
	}

	sharedIncludes, err := getSharedIncludes(h, root)
	if err != nil {
		return err
	}
	var gatewayNames []string
	if includesListCmdByGateway {
		gatewayNames = names
	}
	gatewayIncludes, includesByPath, err := getGatewayIncludes(h, versionedIncludes, gatewayNames...)
	if err != nil {
		return err
	}

	// update includesByPath with shared and versioned includes
	sharedPaths := make(map[string]struct{}, len(sharedIncludes))
	for _, inc := range sharedIncludes {
		includesByPath[inc.Path] = inc
		sharedPaths[inc.Path] = struct{}{}
	}
	for name, gatewayList := range gatewayIncludes {
		for i := range gatewayList {
			if _, ok := sharedPaths[gatewayList[i].Path]; ok {
				gatewayList[i].Shared = true
			}
		}
		gatewayIncludes[name] = gatewayList
	}

	for _, inc := range versionedIncludes {
		includesByPath[inc.Path] = inc
	}

	// check all the versioned and shared includes for how many gateways
	// reference them, check for duplicate base names (inc versus
	// versioned files) etc.
	if includesListCmdByInclude {
		// build a map of all basenames of includes to a slice of full
		// paths that have that basename
		basenameMap := make(map[string][]string)
		for _, include := range includesByPath {
			if !includeMatchesPrefix(h, include, prefix) {
				continue
			}
			base := h.Base(include.Path)
			if _, ok := basenameMap[base]; !ok {
				basenameMap[base] = []string{}
			}
			basenameMap[base] = append(basenameMap[base], include.Path)
		}

		// now remove duplicate paths from each base
		for base, paths := range basenameMap {
			slices.Sort(paths)
			basenameMap[base] = slices.Compact(paths)
		}

		// count gateways using each by fullpath (or url)
		gatewayCount := make(map[string]int)
		for _, si := range gatewayIncludes {
			for _, p := range si {
				gatewayCount[p.Path]++
			}
		}

		// list all includes in shared / versioned directories along
		// with the count of gateways using each include, show base name
		// and flags to indicate status such as disabled, local,
		// optional, remote, versioned, and executable

		resps := responses.GeneralResponses{}
		for path, inc := range includesByPath {
			log.Debug("processing include", slog.Any("include", inc))
			if !includeMatchesPrefix(h, inc, prefix) {
				log.Debug("skipping include due to prefix mismatch", slog.Any("include", inc), slog.String("prefix", prefix))
				continue
			}
			if inc.GatewayLocal && !includesListCmdAll {
				log.Debug("skipping include because it is local and includesListCmdAll is not set", slog.Any("include", inc))
				continue
			}
			base := h.Base(path)
			paths := basenameMap[base]
			if len(paths) > 1 {
				total := 0
				// Add a row for each include that shares this basename.
				for idx, p := range paths {
					inc, ok := includesByPath[p]
					if !ok {
						return fmt.Errorf("include not found for path %q", p)
					}
					count := gatewayCount[p]
					key := fmt.Sprintf("%s # %d", base, idx+1)
					resp := responses.New(nil)
					rowLocation, err := includeListLocation(h, gatewayWorkingDir, geneosHome, p, inc)
					if err != nil {
						return fmt.Errorf("make include location relative for %q: %w", p, err)
					}
					var row []string
					if machineFormat {
						row = includeFileMachineRow(key, "", count, inc, rowLocation)
					} else {
						row = includeFileRow(key, "", count, inc, rowLocation, longFormat)
					}
					resp.Dataview.Table = append(resp.Dataview.Table, row)
					total += count
					resps[key] = resp
				}

				// Add a summary row for the basename shared by these files.
				resp := responses.New(nil)
				var row []string
				if machineFormat {
					row = includeSummaryMachineRow(base, len(paths), total)
				} else {
					row = includeSummaryRow(base, len(paths), total, longFormat)
				}
				resp.Dataview.Table = append(resp.Dataview.Table, row)
				resps[base] = resp
			} else {
				count := gatewayCount[path]
				resp := responses.New(nil)
				location, err := includeListLocation(h, gatewayWorkingDir, geneosHome, path, inc)
				if err != nil {
					return fmt.Errorf("make include location relative for %q: %w", path, err)
				}
				var row []string
				if machineFormat {
					row = includeFileMachineRow(base, "1", count, inc, location)
				} else {
					row = includeFileRow(base, "1", count, inc, location, longFormat)
				}
				resp.Dataview.Table = append(resp.Dataview.Table, row)
				resps[base] = resp
			}

		}
		columns := includeColumns
		if machineFormat {
			columns = includeColumnsMachine
		} else if longFormat {
			columns = includeColumnsLong
		}
		return formatIncludeResponses(os.Stdout, resps, columns)
	}

	if includesListCmdByGateway {
		// build responses.GeneralReponses and call Formatted to output
		resps := responses.GeneralResponses{}
		columns := gatewayColumns
		if machineFormat {
			columns = gatewayColumnsMachine
		} else if longFormat {
			columns = gatewayColumnsLong
		}

		for gwname, si := range gatewayIncludes {
			for _, p := range si {
				var resp *responses.General
				if !includeMatchesPrefix(h, p.includeFile, prefix) {
					continue
				}
				if p.GatewayLocal && !includesListCmdAll {
					continue
				}

				if resps[gwname] != nil {
					resp = resps[gwname]
				} else {
					resp = responses.New(nil)
					resps[gwname] = resp
				}

				var row []string
				if machineFormat {
					row = gatewayIncludeMachineRow(gwname, p)
				} else {
					row = gatewayIncludeRow(gwname, p, longFormat)
				}
				resp.Dataview.Table = append(resp.Dataview.Table, row)

				// Priority is the third column in both output schemas.
				pri := slices.Index(columns, "Priority")
				slices.SortFunc(resp.Dataview.Table, func(a, b []string) int {
					pi, _ := strconv.Atoi(a[pri])
					pj, _ := strconv.Atoi(b[pri])
					return cmp.Compare(pi, pj)
				})

				resps[gwname] = resp
			}
		}

		return formatIncludeResponses(os.Stdout, resps, columns)
	}
	return nil
}

func includeMatchesPrefix(h *geneos.Host, include includeFile, prefix string) bool {
	if prefix == "" {
		return true
	}
	if source, _, err := parseIncludeVersion(include.Version); err == nil {
		return source == prefix
	}
	return strings.HasPrefix(h.Base(include.Path), prefix+".")
}

func includeListLocation(h *geneos.Host, gatewayWorkingDir, geneosHome, location string, include includeFile) (string, error) {
	if include.GatewayLocal {
		return include.OriginalLocation, nil
	}
	if include.Remote || !h.IsAbs(location) {
		return location, nil
	}

	root := strings.TrimSuffix(h.ToSlash(h.Clean(geneosHome)), "/")
	target := h.ToSlash(h.Clean(location))
	if target != root && !strings.HasPrefix(target, root+"/") {
		return location, nil
	}

	relative, err := h.Rel(gatewayWorkingDir, location)
	if err != nil {
		return "", err
	}
	return h.ToSlash(relative), nil
}

func formatIncludeResponses(w io.Writer, result responses.GeneralResponses, columns []string) error {
	if !includesListJSON() {
		headings := slices.Clone(columns)
		delimited := includesListCmdFormat == "csv" || includesListCmdFormat == "toolkit"
		for i, column := range headings {
			if delimited {
				if column == "ID" {
					headings[i] = "ID"
				} else {
					headings[i] = strings.ToLower(column[:1]) + column[1:]
				}
			} else {
				headings[i] = strings.ToUpper(column[:1]) + column[1:]
			}
		}
		if delimited {
			formatted := make(responses.GeneralResponses, len(result))
			for key, response := range result {
				if response == nil || response.Dataview == nil {
					formatted[key] = response
					continue
				}
				copyResponse := *response
				dataview := *response.Dataview
				dataview.Table = make([][]string, len(response.Dataview.Table))
				for i, row := range response.Dataview.Table {
					dataview.Table[i] = slices.Clone(row)
					for j, value := range dataview.Table[i] {
						if j < len(columns) && value == "-" && columns[j] != "File" && columns[j] != "Gateway" && columns[j] != "Location" && columns[j] != "Path" {
							dataview.Table[i][j] = ""
						}
					}
				}
				copyResponse.Dataview = &dataview
				formatted[key] = &copyResponse
			}
			result = formatted
		}
		return result.Formatted(w, includesListCmdFormat, headings, nil)
	}

	rows := make([]map[string]any, 0)
	for _, key := range slices.Sorted(maps.Keys(result)) {
		response := result[key]
		if response == nil || response.Err != nil || response.Dataview == nil {
			continue
		}
		for _, row := range response.Dataview.Table {
			item := make(map[string]any, len(columns))
			for index, column := range columns {
				if index >= len(row) {
					break
				}
				switch column {
				case "shared", "gatewayLocal", "remote", "readOnly", "disabled", "optional", "certValid":
					if row[index] == "N" || row[index] == "-" || row[index] == "" {
						continue
					}
				}
				value := includeJSONValue(column, row[index])
				name := strings.ToLower(column[:1]) + column[1:]
				item[name] = value
			}
			rows = append(rows, item)
		}
	}

	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if includesListCmdFormat == "pretty" {
		encoder.SetIndent("", "    ")
	}
	return encoder.Encode(rows)
}

func includesListJSON() bool {
	return includesListCmdFormat == "json" || includesListCmdFormat == "pretty"
}

func includeListLongFormat() bool {
	return includesListCmdLong || includeListMachineFormat()
}

func includeListMachineFormat() bool {
	switch includesListCmdFormat {
	case "csv", "toolkit":
		return true
	default:
		return includesListJSON()
	}
}

func includePermissions(mode fs.FileMode, includeType bool) string {
	if includesListJSON() {
		return fmt.Sprintf("%#o", mode.Perm())
	}
	if includeType {
		return mode.String()
	}
	return mode.Perm().String()
}

func includeFileStatus(include includeFile) string {
	if include.Status != "" {
		return include.Status
	}
	if include.Remote {
		return includeStatusNotChecked
	}
	if include.FileInfo == nil {
		return includeStatusNotFound
	}
	return includeStatusOK
}

func includeMetadataValue(value string) string {
	if value == "" {
		return includeStatusNotChecked
	}
	return value
}

func includeStatusFromStatError(err error) string {
	switch {
	case err == nil:
		return includeStatusOK
	case errors.Is(err, fs.ErrNotExist):
		return includeStatusNotFound
	case errors.Is(err, fs.ErrPermission):
		return includeStatusPermissionDenied
	default:
		return "FAILED: " + err.Error()
	}
}

func includeRemoteStatus(err error) string {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return includeStatusTimeout
	}
	return "FAILED"
}

// remoteIncludeTimeout is the longest to wait for the metadata of each
// remote include, so that one server that does not answer does not
// stop a listing
var remoteIncludeTimeout = 15 * time.Second

func fetchRemoteIncludeMetadata(location string) (time.Time, *int64, string, string, string) {
	if includesListCmdNoRemote {
		return time.Time{}, nil, includeStatusNotChecked, includeStatusNotChecked, includeStatusNotChecked
	}

	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), remoteIncludeTimeout)
	defer cancel()
	var resp *http.Response
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, location, nil)
	if err == nil {
		resp, err = http.DefaultClient.Do(req)
	}
	latency := strconv.FormatInt(time.Since(started).Round(time.Millisecond).Milliseconds(), 10) + "ms"
	certValid := includeCertValid(location, resp, err)
	if err != nil {
		return time.Time{}, nil, includeRemoteStatus(err), latency, certValid
	}
	defer resp.Body.Close()

	status := includeStatusOK
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		status = fmt.Sprintf("FAILED: %d", resp.StatusCode)
	}

	var modTime time.Time
	if lastModified := resp.Header.Get("Last-Modified"); lastModified != "" {
		if parsed, err := http.ParseTime(lastModified); err == nil {
			modTime = parsed.Local()
		}
	}
	var size *int64
	if contentLength := resp.Header.Get("Content-Length"); contentLength != "" {
		if parsed, err := strconv.ParseInt(contentLength, 10, 64); err == nil {
			size = &parsed
		}
	}
	return modTime, size, status, latency, certValid
}

func includeCertValid(location string, resp *http.Response, err error) string {
	if !strings.HasPrefix(strings.ToLower(location), "https://") {
		return includeStatusNotChecked
	}
	if err != nil {
		var verificationError *tls.CertificateVerificationError
		var unknownAuthority x509.UnknownAuthorityError
		var hostnameError x509.HostnameError
		var invalidCertificate x509.CertificateInvalidError
		if errors.As(err, &verificationError) ||
			errors.As(err, &unknownAuthority) ||
			errors.As(err, &hostnameError) ||
			errors.As(err, &invalidCertificate) {
			return "N"
		}
		return includeStatusNotChecked
	}
	if resp != nil && resp.TLS != nil && len(resp.TLS.VerifiedChains) > 0 {
		return "Y"
	}
	return "N"
}

func includeJSONValue(column, value string) any {
	switch column {
	case "Copies", "Files", "Gateways", "Priority":
		if column == "Copies" && value == "" {
			return 0
		}
		if number, err := strconv.Atoi(value); err == nil {
			return number
		}
	case "Size":
		if value == "" || value == "-" {
			return int64(-1)
		}
		if size, err := strconv.ParseInt(value, 10, 64); err == nil {
			return size
		}
		return int64(-1)
	}
	return value
}

func includeSizeString(include includeFile) string {
	if include.Size == nil {
		if includesListCmdFormat == "json" || includesListCmdFormat == "pretty" {
			return "-1"
		}
		return ""
	}
	if !includesListJSON() {
		return humanize.Bytes(uint64(*include.Size))
	}
	return fmt.Sprintf("%d", *include.Size)
}

func includeFileRow(name, copies string, gatewayCount int, include includeFile, location string, long bool) []string {
	modified := ""
	if !include.ModTime.IsZero() {
		modified = include.ModTime.Format(time.RFC3339)
	}
	size := includeSizeString(include)
	if !long {
		return []string{name, copies, fmt.Sprintf("%d", gatewayCount), renderFlags(include), modified, size, location}
	}

	permissions := ""
	if include.FileInfo != nil {
		permissions = includePermissions(include.FileInfo.Mode(), false)
	}
	return []string{name, copies, fmt.Sprintf("%d", gatewayCount), renderFlags(include), include.Version, permissions, "", modified, size, includeMetadataValue(include.Latency), includeMetadataValue(include.CertValid), location}
}

func includeFileMachineRow(name, copies string, gatewayCount int, include includeFile, location string) []string {
	modified := ""
	if !include.ModTime.IsZero() {
		modified = include.ModTime.Format(time.RFC3339)
	}
	permissions := ""
	if include.FileInfo != nil {
		permissions = includePermissions(include.FileInfo.Mode(), false)
	}
	return []string{
		name,
		copies,
		fmt.Sprintf("%d", gatewayCount),
		includeFileStatus(include),
		includeBooleanValue(include.Shared),
		includeBooleanValue(include.GatewayLocal),
		includeBooleanValue(include.Remote),
		includeReadOnlyValue(include),
		includeStatusNotChecked,
		includeStatusNotChecked,
		include.Version,
		permissions,
		"",
		modified,
		includeSizeString(include),
		includeMetadataValue(include.Latency),
		includeMetadataValue(include.CertValid),
		location,
	}
}

func includeSummaryMachineRow(name string, copies, gatewayCount int) []string {
	return []string{
		name,
		fmt.Sprintf("%d", copies),
		fmt.Sprintf("%d", gatewayCount),
		includeStatusDuplicates,
		includeStatusNotChecked,
		includeStatusNotChecked,
		includeStatusNotChecked,
		includeStatusNotChecked,
		includeStatusNotChecked,
		includeStatusNotChecked,
		"",
		"",
		"",
		"",
		"",
		includeStatusNotChecked,
		includeStatusNotChecked,
		"",
	}
}

func includeSummaryRow(name string, copies, gatewayCount int, long bool) []string {
	row := []string{name, fmt.Sprintf("%d", copies), fmt.Sprintf("%d", gatewayCount), "", "", "", ""}
	if long {
		row = []string{name, fmt.Sprintf("%d", copies), fmt.Sprintf("%d", gatewayCount), "", "", "", "", "", "", "", "", ""}
	}
	return row
}

func gatewayIncludeRow(gateway string, include gatewayInclude, long bool) []string {
	name := path.Base(include.Location)
	if include.Gateway != nil {
		name = include.Gateway.Host().Base(include.Location)
	}
	modified := ""
	if !include.ModTime.IsZero() {
		modified = include.ModTime.Format(time.RFC3339)
	}
	size := includeSizeString(include.includeFile)
	reload := ""
	if include.ReloadInterval != nil {
		reload = fmt.Sprintf("%ds", *include.ReloadInterval)
	}
	row := []string{gateway, name, fmt.Sprintf("%d", include.Priority), renderGatewayFlags(include), reload, modified, size, include.Location}
	if !long {
		return row
	}
	permissions := ""
	if include.FileInfo != nil {
		permissions = includePermissions(include.FileInfo.Mode(), false)
	}
	return []string{gateway, name, fmt.Sprintf("%d", include.Priority), renderGatewayFlags(include), include.Version, reload, permissions, "", modified, size, includeMetadataValue(include.Latency), includeMetadataValue(include.CertValid), include.Location}
}

func gatewayIncludeMachineRow(gateway string, include gatewayInclude) []string {
	name := path.Base(include.Location)
	if include.Gateway != nil {
		name = include.Gateway.Host().Base(include.Location)
	}
	id := fmt.Sprintf("%s:%d", gateway, include.Priority)
	modified := ""
	if !include.ModTime.IsZero() {
		modified = include.ModTime.Format(time.RFC3339)
	}
	reload := ""
	if include.ReloadInterval != nil {
		reload = fmt.Sprintf("%ds", *include.ReloadInterval)
	}
	permissions := ""
	if include.FileInfo != nil {
		permissions = includePermissions(include.FileInfo.Mode(), false)
	}
	optional := includeStatusNotChecked
	if include.Required != nil {
		optional = includeBooleanValue(!*include.Required)
	}
	return []string{
		id,
		gateway,
		name,
		fmt.Sprintf("%d", include.Priority),
		includeFileStatus(include.includeFile),
		includeBooleanValue(include.Shared),
		includeBooleanValue(include.GatewayLocal),
		includeBooleanValue(include.Remote),
		includeReadOnlyValue(include.includeFile),
		includeBooleanValue(include.Disabled),
		optional,
		include.Version,
		reload,
		permissions,
		"",
		modified,
		includeSizeString(include.includeFile),
		includeMetadataValue(include.Latency),
		includeMetadataValue(include.CertValid),
		include.Location,
	}
}

func includeBooleanValue(value bool) string {
	if value {
		return "Y"
	}
	return "N"
}

func includeReadOnlyValue(include includeFile) string {
	if include.Remote || include.FileInfo == nil {
		return includeStatusNotChecked
	}
	return includeBooleanValue(include.FileInfo.Mode()&0222 == 0)
}

func renderFlags(p includeFile) (flags string) {
	if p.Shared {
		flags += "S"
	}

	// gateway local include (not shared)
	if p.GatewayLocal {
		flags += "G"
	}

	// URL / remote
	if p.Remote {
		flags += "U"
	}

	// read-only file
	if !p.Remote && p.FileInfo != nil && p.FileInfo.Mode()&0222 == 0 {
		flags += "R"
	}

	// versioned include file
	if p.Version != "" {
		flags += "V"
	}

	// file not found
	if !p.Remote && p.FileInfo == nil {
		flags += "X"
	}

	if flags == "" {
		flags = "-"
	}

	return sortString(flags)
}

func renderGatewayFlags(p gatewayInclude) (flags string) {
	flags = renderFlags(p.includeFile)

	if flags == "-" {
		flags = ""
	}

	// disabled
	if p.Disabled {
		flags += "D"
	}

	// optional
	if p.Required != nil && !*p.Required {
		flags += "o"
	}

	if flags == "" {
		flags = "-"
	}

	return sortString(flags)
}

func sortString(s string) string {
	r := []rune(s)
	slices.Sort(r)
	return string(r)
}

// includeDirs specifies the shared include directories to search for
// include files relative to the top-level `gateway` directory.
// Individual instance references are resolved separately.
var includeDirs = []string{
	"includes/config",
	"shared",
	"gateway_shared",
}

// siteConfigDirs returns the site configuration directories in the
// includes directory, relative to the top-level `gateway` directory.
// Every directory with the site configuration suffix is returned, not
// only the one for the current site, so that files from a previous site
// name or a restored installation are still recognised. The directory
// for the current site is always included.
func siteConfigDirs(h *geneos.Host, gwDir string) (dirs []string) {
	current := geneos.SiteConfigDir()
	dirs = []string{path.Join("includes", current)}
	entries, err := h.ReadDir(h.Join(gwDir, "includes"))
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != current && strings.HasSuffix(entry.Name(), geneos.SiteConfigSuffix) {
			dirs = append(dirs, path.Join("includes", entry.Name()))
		}
	}
	return
}

// getSharedIncludes searches for shared include files within the
// specified gateway directory on the given host. It traverses the
// predefined include directories and collects all XML files, returning
// them as a slice of directory entries.
func getSharedIncludes(h *geneos.Host, gwDir string) (includes []includeFile, err error) {
	if err := geneos.ValidateSite(config.Get[string](config.Global(), "site")); err != nil {
		return nil, err
	}
	dirs := slices.Clone(includeDirs)
	dirs = append(dirs, siteConfigDirs(h, gwDir)...)
	for _, dir := range dirs {
		root := h.Join(gwDir, dir)
		err = h.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			var modtime time.Time

			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			if h.Ext(d.Name()) != ".xml" {
				return nil
			}

			fi, err := d.Info()
			if err != nil {
				return err
			}
			modtime = fi.ModTime()
			size := fi.Size()
			includes = append(includes, includeFile{
				Path:     h.Join(root, path),
				FileInfo: fi,
				ModTime:  modtime,
				Size:     &size,
				Shared:   true,
			})
			return nil
		})
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	return includes, nil
}

func getVersionedIncludes(h *geneos.Host, root string) (versions []fs.DirEntry, versioned []includeFile, err error) {
	for _, dir := range versionedDirs {
		err = h.WalkDir(h.Join(root, dir), func(path string, ent fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if ent.Name() == "." {
				// continue descending
				return nil
			}

			p := h.Join(root, dir, ent.Name())

			if ent.IsDir() {
				// Check if the directory name matches a semantic
				// version pattern, and save. do not descend into
				// directories, so return skipdir
				if _, _, err := parseIncludeVersion(ent.Name()); err == nil {
					versions = append(versions, ent)
				}
				return fs.SkipDir
			} else if info, err := ent.Info(); err == nil && info.Mode()&fs.ModeSymlink != 0 {
				if h.Ext(ent.Name()) != ".xml" {
					return nil
				}
				// save symlink, decompose target path to check if it points to a versioned directory
				target, err := h.Readlink(p)
				if err != nil {
					return err
				}

				v := h.Dir(target)
				if _, _, err := parseIncludeVersion(h.Base(v)); err == nil {
					v = h.Base(v)
				}
				fi, err := h.Stat(p)
				status := includeStatusFromStatError(err)
				if err != nil && status != includeStatusNotFound && status != includeStatusPermissionDenied {
					return err
				}
				include := includeFile{
					Path:    p,
					Version: v,
					Status:  status,
				}
				if fi != nil {
					size := fi.Size()
					include.FileInfo = fi
					include.ModTime = fi.ModTime()
					include.Size = &size
				}
				versioned = append(versioned, include)
			} else {
				if h.Ext(ent.Name()) != ".xml" {
					return nil
				}

				// un-symlinked files, record as a possible issue
				fi, err := ent.Info()
				if err != nil {
					return err
				}
				size := fi.Size()
				versioned = append(versioned, includeFile{
					Path:     p,
					Version:  "", // no version since it's not symlinked
					FileInfo: fi,
					ModTime:  fi.ModTime(),
					Size:     &size,
				})
			}
			return nil
		})
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
	}
	return versions, versioned, nil
}

// getGatewayIncludes retrieves the list of includes for each gateway
// instance on the given host. It takes a host and a list of versioned
// include files, and returns a map where the keys are gateway instance
// names and the values are slices of gatewayInclude structures
// containing detailed information about each include, such as its
// location, version, and file metadata.
func getGatewayIncludes(h *geneos.Host, versioned []includeFile, names ...string) (includesByGateway map[string][]gatewayInclude, includesByPath map[string]includeFile, err error) {
	includesByGateway = make(map[string][]gatewayInclude)
	includesByPath = make(map[string]includeFile)

	for _, i := range instance.Instances(h, nil, instance.MatchNames(names...)) {
		if !instance.IsA(i, "gateway") {
			continue
		}
		var remote bool
		var local bool
		var fullpath string
		var fi fs.FileInfo
		var modtime time.Time
		var size *int64
		var status, latency, certValid string
		var reload *int

		g, err := instance.ReadGatewaySetup(i)
		if err != nil || g.Includes == nil {
			continue
		}

		// handle the main setup file for the gateway, determining if it's local or remote and gathering its metadata
		cf := i.Config()
		setup := config.Get[string](cf, "setup")
		setupLocation := setup

		if strings.HasPrefix(setup, "https://") || strings.HasPrefix(setup, "http://") {
			remote = true
			modtime, size, status, latency, certValid = fetchRemoteIncludeMetadata(setup)
		} else {
			local = true
			if h.IsAbs(setup) {
				fullpath = setup
				setupLocation, err = h.Rel(i.Home(), setup)
				if err != nil {
					return nil, nil, fmt.Errorf("make Gateway %q setup location relative to its home: %w", i.Name(), err)
				}
				setupLocation = h.ToSlash(setupLocation)
			} else {
				fullpath = h.Join(i.Home(), setup)
			}
			fi, err = h.Stat(fullpath)
			status = includeStatusFromStatError(err)
			if fi != nil {
				modtime = fi.ModTime()
				sizeValue := fi.Size()
				size = &sizeValue
			}
		}

		if g.Includes.Reloading != nil {
			reload = g.Includes.Reloading.ReloadInterval
		}

		// add the main setup file too
		gatewaySetup := gatewayInclude{
			Gateway:        i,
			Priority:       g.Includes.Priority,
			Required:       &[]bool{true}[0],
			ReloadInterval: reload,
			Location:       setupLocation,
			Status:         status,
			Latency:        latency,
			CertValid:      certValid,
			Path:           fullpath,
			GatewayLocal:   local,
			Remote:         remote,
			FileInfo:       fi,
			ModTime:        modtime,
			Size:           size,
		}

		gatewaySetup.includeFile.OriginalLocation = gatewaySetup.Location
		includesByPath[gatewaySetup.Path] = gatewaySetup.includeFile

		incByGateway := getIncludesFromSetup(h, i, g.Includes.Includes, g.Includes.IncludeGroups, []string{}, versioned)
		for _, gwp := range incByGateway {
			for _, inc := range gwp {
				inc.includeFile.OriginalLocation = inc.Location
				includesByPath[inc.Path] = inc.includeFile
			}
		}

		incByGateway[i.Name()] = append(incByGateway[i.Name()], gatewaySetup)

		// merge them in
		maps.Copy(includesByGateway, incByGateway)
	}
	return
}

// getIncludesFromSetup recursively extracts all include file
// locations from a given gateway setup, including those in include
// groups. It returns a slice of IncludePath with Groups needing to be
// prefixed with the parent group hierarchy.
func getIncludesFromSetup(h *geneos.Host, gw geneos.Instance, includes []geneosxml.Include, groups []geneosxml.IncludeGroup, groupPath []string, versioned []includeFile) (result map[string][]gatewayInclude) {
	result = make(map[string][]gatewayInclude)

	// Iterate over each include in the provided list and determine its
	// full path, whether it is local or remote, and gather metadata
	// such as modification time, size, and file mode. Also, check for
	// version information if available.
	for _, inc := range includes {
		var local, remote bool
		var fi fs.FileInfo
		var modtime time.Time
		var size *int64
		var version string
		var status, latency, certValid string

		// leave inc.Location unchanged, for inclusion later
		abspath := inc.Location

		if strings.HasPrefix(inc.Location, "https://") || strings.HasPrefix(inc.Location, "http://") {
			remote = true
			modtime, size, status, latency, certValid = fetchRemoteIncludeMetadata(inc.Location)
		} else {
			if !h.IsAbs(inc.Location) {
				abspath = h.Join(gw.Home(), inc.Location)
			}
			if strings.HasPrefix(abspath, gw.Home()) {
				local = true
			}
			i, err := h.Stat(abspath)
			status = includeStatusFromStatError(err)
			if err == nil {
				fi = i
			}
		}

		if v := slices.IndexFunc(versioned, func(v includeFile) bool {
			return abspath == v.Path
		}); v != -1 {
			version = versioned[v].Version
		}

		disabled := slices.ContainsFunc(groups, func(group geneosxml.IncludeGroup) bool {
			return group.Disabled != nil && *group.Disabled
		})

		if fi != nil {
			modtime = fi.ModTime()
			sizeValue := fi.Size()
			size = &sizeValue
		}

		result[gw.Name()] = append(result[gw.Name()], gatewayInclude{
			Path:         abspath,
			FileInfo:     fi,
			ModTime:      modtime,
			Size:         size,
			Status:       status,
			Latency:      latency,
			CertValid:    certValid,
			Version:      version,
			GatewayLocal: local,
			Remote:       remote,

			Gateway:        gw,
			Groups:         groupPath,
			Priority:       inc.Priority,
			Required:       inc.Required,
			ReloadInterval: inc.ReloadInterval,
			Location:       inc.Location,
			Disabled:       disabled || inc.Disabled != nil && *inc.Disabled,
		})
	}

	// Recursively process each include group to extract nested
	// includes. This ensures that all sub-groups are traversed and
	// their includes are added to the result map. The sub-group path is
	// constructed by appending the group name to the current group path.
	for _, inc := range groups {
		// recursively extract includes from sub-groups
		subPath := append(append([]string{}, groupPath...), inc.Name)
		for gwName, si := range getIncludesFromSetup(h, gw, inc.Includes, inc.IncludeGroups, subPath, versioned) {
			result[gwName] = append(result[gwName], si...)
		}
	}

	return result
}
