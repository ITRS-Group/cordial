/*
Copyright © 2024 ITRS Group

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
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/certs"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/host"
)

// sourcesChanged is set when the database schema has been updated, which
// forces the next fetch to load all the file sources again, and is
// cleared by a fetch that has loaded them.
var sourcesChanged atomic.Bool

// openDB opens the given DSN and returns a *sql.DB object. Remember to
// close it, else WAL files are left behind.
//
// The pool is limited to a single connection, which forces all queries
// onto one connection to avoid SQLite deadlocks and, for an in-memory
// database, to always use the same database as each connection has its
// own. A query must therefore not be run using the *sql.DB while a
// transaction is open.
//
// check if a `gdna-version` table already exists and then do version
// specific updates as necessary. currently none, just update version
func openDB(ctx context.Context, cf *config.Config, dsnBase string, readonly bool) (db *sql.DB, err error) {
	dsn := config.Get[string](cf, dsnBase)
	if after, ok := strings.CutPrefix(dsn, "file:"); ok {
		// check and replace short form home in a file DSN
		dsn = "file:" + config.ResolveHome(after)
	}
	log.Info("opening database", slog.String("dsn", dsn))
	db, err = sql.Open(dbtype, dsn)
	if err != nil {
		log.Error("cannot connect to database", slog.String("dsn", dsn), slog.Any("error", err))
		return
	}
	db.SetMaxOpenConns(1)

	if err = db.PingContext(ctx); err != nil {
		return
	}

	if readonly {
		return
	}

	// if `db.on-open` exists, run it
	onOpen := config.Get[string](cf, cf.Join("db", "on-open"))
	if onOpen != "" {
		if _, err = db.ExecContext(ctx, onOpen); err != nil {
			return
		}
	}

	versionQuery := config.Get[string](cf, cf.Join("db", "gdna-version", "query"))
	if versionQuery != "" {
		var version string
		if err = db.QueryRowContext(ctx, versionQuery).Scan(&version); err != nil {
			// assume, poorly, that this is because the table does not
			// yet exist (as the ping and on-open did not error above)
			//
			// create a new version table and update it
			createVersion := config.Get[string](cf, cf.Join("db", "gdna-version", "create"))
			if _, err := db.ExecContext(ctx, createVersion); err != nil {
				return db, err
			}
		}
		insertVersion := config.Get[string](cf, cf.Join("db", "gdna-version", "insert"))
		_, err = db.ExecContext(ctx, insertVersion, sql.Named("version", cordial.VERSION))
		if err != nil {
			log.Error("updating gdna_version", slog.Any("error", err))
		}
	}

	err = updateSchema(ctx, db, cf)
	return
}

// updateSchema applies any required schema updates to bring the database
// schema up to the latest version
func updateSchema(ctx context.Context, db *sql.DB, cf *config.Config) (err error) {
	// update schema as required
	userVersionQuery := "PRAGMA user_version"
	userVersionUpdate := "PRAGMA user_version = %d"
	var userVersion int64
	if err = db.QueryRowContext(ctx, userVersionQuery).Scan(&userVersion); err != nil {
		return
	}
	log.Debug("user_version", slog.Int64("user_version", userVersion))

	// now look for larger values in config
	for i := userVersion + 1; ; i++ {
		updateBase := config.Join("db", "schema-updates", strconv.FormatInt(i, 10))
		if !cf.IsSet(updateBase) {
			break
		}
		log.Debug("found update", slog.Int64("version", i))
		var lookup map[string]string
		if i == 4 {
			lookup, err = historicalPluginTables(ctx, db, cf)
			if err != nil {
				return
			}
		}
		checkQuery := config.Get[string](cf, config.Join(updateBase, "check"))
		updateQuery := config.Get[string](cf, config.Join(updateBase, "update"), config.LookupTable(lookup))

		if updateQuery == "" {
			err = fmt.Errorf("no update query for version %d", i)
			return
		}

		required := 1

		if checkQuery != "" {
			if err = db.QueryRowContext(ctx, checkQuery).Scan(&required); err != nil {
				return
			}
			log.Debug("checked", slog.String("query", checkQuery), slog.Int("required", required))
		}

		if required > 0 {
			log.Debug("updateQuery", slog.String("query", updateQuery))
			if err = execInTx(ctx, db, updateQuery); err != nil {
				return
			}
			// flag an update has happened, force reload of file sources later on, which then clears it
			sourcesChanged.Store(true)
			log.Debug("completed update", slog.Int64("version", i))
		} else {
			log.Debug("update not required", slog.Int64("version", i))
		}

		// update user_version
		log.Debug("set user_version", slog.Int64("user_version", i))
		if _, err = db.ExecContext(ctx, fmt.Sprintf(userVersionUpdate, i)); err != nil {
			return
		}
	}

	return
}

// execInTx runs query in a transaction of its own
func execInTx(ctx context.Context, db *sql.DB, query string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, query); err != nil {
		return err
	}
	return tx.Commit()
}

func historicalPluginTables(ctx context.Context, db *sql.DB, cf *config.Config) (map[string]string, error) {
	// Schema update 4 used the configured table names before the layer rename.
	tables := make(map[string]string)
	for _, plugin := range []struct {
		name   string
		legacy string
	}{
		{"layer1", "level1_plugins"},
		{"layer1-optional", "level1_optional_plugins"},
		{"layer2", "level2_plugins"},
	} {
		current := config.Get[string](cf, config.Join("plugins", plugin.name, "table"))
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ? COLLATE NOCASE
		)`, current).Scan(&exists); err != nil {
			return nil, fmt.Errorf("checking historical plugin table %q: %w", current, err)
		}
		if exists {
			tables["historical-"+plugin.name+"-table"] = current
		} else {
			tables["historical-"+plugin.name+"-table"] = plugin.legacy
		}
	}
	return tables, nil
}

// queryToTable returns the result of running the given query inside the
// transaction tx as a table of data as a two dimensional slice of
// strings. The first row returned is always the column names and should
// be discarded if using your own.
func queryToTable(ctx context.Context, tx *sql.Tx, columns []string, query string) (table [][]string, err error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return
	}
	defer rows.Close()

	if len(columns) > 0 {
		table = append(table, columns)
	} else {
		c, err := rows.Columns()
		if err != nil {
			return table, err
		}
		table = append(table, c)
	}

	for rows.Next() {
		r2, err := scanStrings(rows, len(table[0]))
		if err != nil {
			return table, err
		}
		table = append(table, r2)
	}
	err = rows.Err()
	return
}

// scanStrings reads the current row, of n columns, as strings, where a
// NULL is an empty string
func scanStrings(rows *sql.Rows, n int) ([]string, error) {
	values := make([]sql.NullString, n)
	dest := make([]any, n)
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}

	row := make([]string, n)
	for i, v := range values {
		row[i] = v.String
	}
	return row, nil
}

// queryHeadlines runs query inside the transaction tx and returns a
// ordered slice of headlines names and a map of those names to values.
func queryHeadlines(ctx context.Context, tx *sql.Tx, query string) (names []string, headlines map[string]string, err error) {
	headlines = make(map[string]string)

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return
	}
	defer rows.Close()

	c, err := rows.Columns()
	if err != nil {
		return
	}
	if len(c) < 2 {
		err = os.ErrInvalid
		return
	}

	for rows.Next() {
		var r2 []string
		if r2, err = scanStrings(rows, len(c)); err != nil {
			return
		}

		names = append(names, r2[0])
		headlines[r2[0]] = r2[1]
	}
	err = rows.Err()
	return
}

// licdDescriptionRE matches the description of a detail report row for
// a licd before 7.0.0, which is `host:port [host ID]`
var licdDescriptionRE = regexp.MustCompile(`^(.+?):(\d+)\s\[(.*)\]$`)

// detailReportToDB reads lines from a csv.Reader c and based on the
// contents transforms and inserts them into the database using the
// active transaction tx. The format of the fields in the csv file are
// from the detail report documented here:
//
// <https://docs.itrsgroup.com/docs/geneos/current/administration/licence-daemon/index.html#csv-files>
//
// The source, sourceType, sourcePath and sourceTimestamp parameters are
// populated by the calling functions that access the original data.
// source is a unique and long lived label for the data source,
// sourceType is one of "http", "https", "file" or "licd". sourcePath is
// the original path or URL to the data and sourceTimestamp is the best
// value of the time the data was generated - for files this is the
// modification time while for http/https is either the `Last-Modified`
// header value or the time of the request.
func detailReportToDB(ctx context.Context, cf *config.Config, tx *sql.Tx, c *csv.Reader, source, sourceType, sourcePath string, sourceTimestamp time.Time) (err error) {
	var licdExtended bool
	isoTime := sourceTimestamp.UTC().Format(time.RFC3339)

	// read column names
	colNames, err := c.Read()
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("detail report for %s is empty: %w", source, io.ErrUnexpectedEOF)
	}
	if err != nil && !errors.Is(err, csv.ErrFieldCount) {
		return fmt.Errorf("reading detail report for %s: %w", source, err)
	}
	// remember to clone colNames as reuserecords is in use
	colNames = slices.Clone(colNames)

	if len(colNames) >= 22 {
		// reporting file or licd >= 7.0.0, new columns available
		licdExtended = true
	}

	// column names in the old output includes space separators
	for i, c := range colNames {
		colNames[i] = strings.TrimSpace(c)
	}

	columns := map[string]int{}
	for i, c := range colNames {
		columns[strings.ToLower(c)] = i
	}

	gatewaysInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.gateways.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.gateways.insert")))
		return
	}
	defer gatewaysInsertStmt.Close()

	probesInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.probes.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.probes.insert")))
		return
	}
	defer probesInsertStmt.Close()

	osInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.os-versions.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.os-versions.insert")))
		return
	}
	defer osInsertStmt.Close()

	samplersInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.samplers.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.samplers.insert")))
		return
	}
	defer samplersInsertStmt.Close()

	caSamplersInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.ca-samplers.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.ca-samplers.insert")))
		return
	}
	defer caSamplersInsertStmt.Close()

	gwSamplersInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.gw-samplers.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.gw-samplers.insert")))
		return
	}
	defer gwSamplersInsertStmt.Close()

	gwComponentsInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.gw-components.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.gw-components.insert")))
		return
	}
	defer gwComponentsInsertStmt.Close()

	// transform and insert
	for {
		fields, err := c.Read()
		if errors.Is(err, io.EOF) {
			// all good, end of CSV input, just return
			break
		}
		if err != nil && !errors.Is(err, csv.ErrFieldCount) {
			log.Error("error reading CSV line", slog.Any("error", err), slog.String("src", source))
			return err
		}

		if len(fields) < len(colNames) {
			line, _ := c.FieldPos(0)
			return fmt.Errorf("number of fields in CSV at line %d is less than headings for %s", line, source)
		}

		values := make(map[string]string, len(colNames))
		for i, c := range colNames {
			values[strings.ToLower(c)] = strings.TrimSpace(fields[i])
		}

		var host_name, port, token_id, host_id string
		individual := sql.NullBool{
			Valid: false,
			Bool:  true,
		}

		if licdExtended {
			host_name, port, host_id = values["host_name"], values["port"], values["host_id"]
			token_id = host_id
			if strings.Contains(values["description"], "[INDIVIDUAL]") {
				individual.Valid = true
				token_id = "INDIVIDUAL"
			}
		} else if len(values["description"]) > 0 {
			matches := licdDescriptionRE.FindStringSubmatch(values["description"])
			if len(matches) == 4 {
				host_name, port, host_id = matches[1], matches[2], matches[3]
				token_id = host_id
				if host_id == "[INDIVIDUAL]" {
					individual.Valid = true
					token_id = "INDIVIDUAL"
				}
				// line, col := c.FieldPos(columns["Description"])
				// return fmt.Errorf("only found %d matches in 'description' column at line %d, column %d: %q", len(matches), line, col, source)
			}
		}

		switch values["component"] {
		case "binary":
			// 5,gateway:LOB_GATEWAY_1102,gateway:LOB_GATEWAY_1102,binary,netprobe,itrsrh6005160:7036 [240a1690],1
			if values["item"] != "netprobe" {
				line, col := c.FieldPos(4)
				return fmt.Errorf("unknown binary type %q at line %d, column %d: %q", values["item"], line, col, source)
			}

			// create names SQL value here to update AIX to strip
			// machine ID below, if matched
			osField := colOrNull("os", columns, fields)

			// TODO: process OS here
			if osField.Valid {
				var family, major, minor, patch, build, rest string
				var found bool

				family, rest, found = strings.Cut(osField.String, " ")
				switch strings.ToLower(family) {
				case "linux":
					if major, rest, found = strings.Cut(rest, "."); found {
						if minor, rest, found = strings.Cut(rest, "."); found {
							if patch, rest, found = strings.Cut(rest, "-"); found {
								build = rest
							}
						}
					}
				case "windows":
					// so many version strings and so little time
					var name string
					if name, rest, found = strings.Cut(rest, " "); found {
						if name == "Server" {
							major, rest, found = strings.Cut(rest, " ")
							major = "Server " + major
							if strings.HasPrefix(rest, "R2 ") {
								minor = "R2"
							}
						} else {
							major, minor, _ = strings.Cut(name, ".")
						}

						// build is either in parenthesis or the last
						// part of the string, after the last "."
						if _, build, found = strings.Cut(rest, "(Build"); found {
							build = strings.TrimSpace(strings.TrimSuffix(build, ")"))
						} else {
							if off := strings.LastIndex(rest, "."); off != -1 {
								build = rest[off+1:]
							}
						}
					}

				case "aix":
					if major, rest, found = strings.Cut(rest, "."); found {
						if minor, rest, found = strings.Cut(rest, " "); found {
							// ignore the rest, which is a machine ID
						}
					}
					// update os string to remove machine ID
					osField.String = fmt.Sprintf("AIX %s.%s", major, minor)
				case "sunos":
					if major, rest, found = strings.Cut(rest, "."); found {
						minor = rest
					}
				default:

				}

				if major != "" {
					_, err = osInsertStmt.ExecContext(ctx,
						sql.Named("os", osField),
						sql.Named("family", family),
						sql.Named("major", major),
						sql.Named("minor", minor),
						sql.Named("patch", patch),
						sql.Named("build", build),
					)
					if err != nil {
						log.Error("inserting os-version", slog.Any("error", err), slog.String("os", osField.String))
					}
				}
			}

			_, err = probesInsertStmt.ExecContext(ctx,
				sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
				sql.Named("probeName", host_name),
				sql.Named("probePort", port),
				sql.Named("tokenID", token_id),
				sql.Named("time", isoTime),
				sql.Named("source", source),
				sql.Named("os", osField),
				sql.Named("version", colOrNull("version", columns, fields)),
			)
			if err != nil {
				log.Error("inserting probe", slog.Any("error", err))
			}

		case "plugin":
			// 21,gateway:LOB_GATEWAY_1102,gateway:LOB_GATEWAY_1102,binary,netprobe,itrsrh002111:7036 [410a355f],1
			_, err = samplersInsertStmt.ExecContext(ctx,
				sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
				sql.Named("plugin", values["item"]),
				sql.Named("probeName", host_name),
				sql.Named("probePort", port),
				sql.Named("tokenID", token_id),
				sql.Named("number", values["number"]),
				sql.Named("individual", individual),
				sql.Named("time", isoTime),
				sql.Named("source", source),
			)
			if err != nil {
				log.Error("inserting sampler", slog.Any("error", err))
			}

		case "ca_plugin":
			// 2851,gateway:LOB_GATEWAY_1085,gateway:LOB_GATEWAY_1085,ca_plugin,prometheus-plugin,position-cd-transformer-c1-6-gem,1
			var entity string
			if licdExtended {
				entity = values["managed_entity"]
			} else {
				entity = values["description"]
			}
			_, err = caSamplersInsertStmt.ExecContext(ctx,
				sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
				sql.Named("plugin", values["item"]),
				sql.Named("entity", entity),
				sql.Named("probeName", colOrNull("host_name", columns, fields)),
				sql.Named("probePort", colOrNull("port", columns, fields)),
				sql.Named("tokenID", colOrNull("host_id", columns, fields)),
				sql.Named("number", values["number"]),
				sql.Named("time", isoTime),
				sql.Named("source", source),
			)
			if err != nil {
				log.Error("inserting CA sampler", slog.Any("error", err))
			}

		case "gateway_component":
			// 1,gateway:LOB_GATEWAY_1102,gateway:LOB_GATEWAY_1102,gateway_component,database-logging,,1
			_, err = gwComponentsInsertStmt.ExecContext(ctx,
				sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
				sql.Named("component", values["item"]),
				sql.Named("number", values["number"]),
				sql.Named("time", isoTime),
				sql.Named("source", source),
			)
			if err != nil {
				log.Error("inserting gateway component", slog.Any("error", err))
			}

			// also add gateways directly to a gateways table
			if fields[4] == "gateway" {
				_, err = gatewaysInsertStmt.ExecContext(ctx,
					sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
					sql.Named("host", colOrNull("gateway_host", columns, fields)),
					sql.Named("port", colOrNull("gateway_port", columns, fields)),
					sql.Named("version", colOrNull("version", columns, fields)),
					sql.Named("time", isoTime),
					sql.Named("source", source),
				)
				if err != nil {
					log.Error("inserting gateway", slog.Any("error", err))
				}
			}

		case "gateway-plugin":
			// 8188,EQ,gateway:LOB_GATEWAY_1165,gateway-plugin,gateway-breachpredictor,,1
			_, err = gwSamplersInsertStmt.ExecContext(ctx,
				sql.Named("gateway", strings.TrimSpace(strings.TrimPrefix(values["requestingcomponent"], "gateway:"))),
				sql.Named("plugin", values["item"]),
				sql.Named("number", values["number"]),
				sql.Named("time", isoTime),
				sql.Named("source", source),
			)
			if err != nil {
				log.Error("inserting gateway sampler", slog.Any("error", err))
			}

		default:
			// error
			line, col := c.FieldPos(1)
			log.Error("ignoring unknown entry", slog.String("component", values["component"]), slog.Int("line", line), slog.Int("column", col), slog.String("src", source))
		}

		if err != nil {
			return err
		}
	}

	valid := true
	if maxAge := config.Get[time.Duration](cf, "gdna.stale-after"); maxAge > 0 && time.Since(sourceTimestamp) > maxAge {
		valid = false
	}

	return updateSources(ctx, cf, tx, source, sourceType, sourcePath, valid, sourceTimestamp, "OK")
}

// summaryReportToDB reads lines from a csv.Reader c and based on the
// contents transforms and inserts them into the database using the
// active transaction tx. The format of the fields in the csv file are
// from the summary report documented here:
//
// <https://docs.itrsgroup.com/docs/geneos/current/administration/licence-daemon/index.html#csv-files>
func summaryReportToDB(ctx context.Context, cf *config.Config, tx *sql.Tx, c *csv.Reader, source, sourceType, sourcePath string, sourceTimestamp time.Time) (err error) {
	var expiry time.Time
	var mode, licencename, hostname, hostid string

	var row []string
	isoTime := sourceTimestamp.UTC().Format(time.RFC3339)

	for {
		// consumes lines as name/value pairs until more columns show up, e.g. the "Group,..." as CSV header
		row, err = c.Read()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("summary report for %s has no licence table: %w", source, io.ErrUnexpectedEOF)
		}
		if err != nil && !errors.Is(err, csv.ErrFieldCount) {
			return fmt.Errorf("reading summary report for %s: %w", source, err)
		}
		if len(row) > 2 {
			break
		}
		if len(row) != 2 {
			return os.ErrInvalid
		}

		switch strings.ToLower(row[0]) {
		case "expiry":
			expiry, err = time.Parse("02 January 2006", row[1])
			if err != nil {
				log.Error("license expiry date", slog.Any("error", err), slog.String("date", row[1]))
			}
		case "mode":
			mode = strings.ToLower(row[1])
		case "licencename":
			licencename = row[1]
		case "hostname":
			hostname = row[1]
		case "hostid":
			hostid = row[1]
		default:
			// ignore
		}
	}

	// don't record token information for monitor mode, just metadata
	if mode == "monitoring" {
		// update sources with extra info
		return execSQL(ctx, cf, tx, "db.sources-licence", "insert", nil,
			sql.Named("source", source),
			sql.Named("licenceexpiry", expiry),
			sql.Named("licencemode", mode),
			sql.Named("licencename", licencename),
			sql.Named("hostname", hostname),
			sql.Named("hostid", hostid),
		)
	}

	// at this point row should contain the column headings

	columns := map[string]int{}
	for i, c := range row {
		columns[strings.ToLower(c)] = i
	}

	groupsIndex, ok := columns["group"]
	if !ok {
		log.Error("cannot find `groups` columns in summary report", slog.String("src", source))
		return
	}
	tokenIndex, ok := columns["token"]
	if !ok {
		log.Error("cannot find `token` columns in summary report", slog.String("src", source))
		return
	}
	totalIndex, ok := columns["total"]
	if !ok {
		log.Error("cannot find `total` columns in summary report", slog.String("src", source))
		return
	}
	usedIndex, ok := columns["used"]
	if !ok {
		log.Error("cannot find `used` columns in summary report", slog.String("src", source))
		return
	}
	freeIndex, ok := columns["free"]
	if !ok {
		log.Error("cannot find `free` columns in summary report", slog.String("src", source))
		return
	}

	tokensInsertStmt, err := tx.PrepareContext(ctx, config.Get[string](cf, "db.tokens.insert"))
	if err != nil {
		log.Error("cannot prepare statement", slog.Any("error", err), slog.String("query", config.Get[string](cf, "db.tokens.insert")))
		return
	}
	defer tokensInsertStmt.Close()

	for {
		row, err = c.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil && !errors.Is(err, csv.ErrFieldCount) {
			return fmt.Errorf("reading summary report for %s: %w", source, err)
		}
		if len(row) != len(columns) {
			line, _ := c.FieldPos(0)
			log.Error("incorrect column count", slog.String("src", source), slog.Int("line", line))
			continue
		}
		if row[groupsIndex] != "Overall" {
			// we ignore all non "Overall" group lines
			continue
		}

		// update license token table

		_, err = tokensInsertStmt.ExecContext(ctx,
			sql.Named("token", row[tokenIndex]),
			sql.Named("total", sql.NullString{
				Valid:  row[totalIndex] != "Unlimited",
				String: row[totalIndex],
			}),
			sql.Named("used", row[usedIndex]),
			sql.Named("free", sql.NullString{
				Valid:  row[freeIndex] != "Unlimited",
				String: row[freeIndex],
			}),
			sql.Named("time", isoTime),
			sql.Named("source", source),
		)
		if err != nil {
			log.Error("inserting token", slog.Any("error", err), slog.String("src", source))
			return err
		}
	}

	// update sources with extra info
	return execSQL(ctx, cf, tx, "db.sources-licence", "insert", nil,
		sql.Named("source", source),
		sql.Named("licenceexpiry", expiry),
		sql.Named("licencemode", mode),
		sql.Named("licencename", licencename),
		sql.Named("hostname", hostname),
		sql.Named("hostid", hostid),
	)
}

// colOrNull returns a sql.NullString which is populated if the column
// exists and the value in that column is not an empty string, otherwise
// it is left as null. column is the name, columns is a mapping of
// column names to field offsets and fields are the values.
func colOrNull(column string, columns map[string]int, fields []string) (val sql.NullString) {
	if v, ok := columns[column]; ok && fields[v] != "" {
		val = sql.NullString{
			Valid:  true,
			String: fields[v],
		}
	}
	return
}

// traceQuery logs a query at the trace level, which is enabled by the
// `--trace` flag
func traceQuery(ctx context.Context, query string) {
	log.Log(ctx, levelTrace, "query trace", slog.String("query", query))
}

// createTables iterates over the top-level settings in root and runs
// the query in createSelector under each one.
func createTables(ctx context.Context, cf *config.Config, tx *sql.Tx, root, createSelector string) (err error) {
	if !cf.IsSet(root) {
		err = errors.New("createTables: no root config given")
		return
	}

	if createSelector == "" {
		err = fmt.Errorf("createTable: createSelector for %s empty", root)
		return
	}

	// split root on dot. If `root` were empty it would have been caught
	// earlier, so prefixFields is always at least one element long
	prefixFields := strings.FieldsFunc(root, func(r rune) bool { return r == '.' })

	log.Debug("called with root and selector", slog.String("root", root), slog.String("selector", createSelector))

	// the `root` could be a config item which is either a slice of
	// strings with named config items, which are self-contained table
	// configurations or a config item that contains multiple table
	// configurations, by name
	var createQueries []string
	switch r := config.Get[any](cf, root).(type) {
	case []any:
		// an indirect list of table names
		for _, t := range r {
			// if `root` is two words or longer (e.g. `db.main-tables`)
			// then replace the last component (`main-tables`) with the
			// table name, as the convention is that the list of tables
			// is at then same level as the table definitions.
			createQueries = append(createQueries, config.Join(append(prefixFields[0:len(prefixFields)-1], fmt.Sprint(t), createSelector)...))
		}
	case map[string]any:
		// a list of config sections with a table name
		for _, t := range slices.Sorted(maps.Keys(r)) {
			createQueries = append(createQueries, config.Join(append(prefixFields, fmt.Sprint(t), createSelector)...))
		}
	default:
		err = fmt.Errorf("createTables: unsupported config type %s", root)
		return
	}

	filters := buildFilterSQL(cf)

	for _, table := range createQueries {
		if !cf.IsSet(table) {
			log.Debug("table not in config, skipping", slog.String("table", table))
			continue
		}

		query := config.Get[string](cf, table, filters)
		traceQuery(ctx, query)
		if _, err = tx.ExecContext(ctx, query); err != nil {
			log.Error("creating table", slog.String("table", table), slog.String("query", query), slog.Any("error", err))
			return
		}
	}
	return
}

// runPostInsertHooks is a manual trigger to clean-up the most recent
// data inserted into the data tables. This is not done using triggers
// as some of the clean-up is based on aggregate functions over all the
// data.
func runPostInsertHooks(ctx context.Context, cf *config.Config, tx *sql.Tx) (err error) {
	log.Debug("running post-insert hooks")

	for _, table := range config.Get[[]string](cf, cf.Join("db", "main-tables")) {
		if postInsertQuery := config.Get[string](cf, cf.Join("db", table, "post-insert")); postInsertQuery != "" {
			log.Debug("post-insert query", slog.String("table", table), slog.String("query", postInsertQuery))
			if _, err = tx.ExecContext(ctx, postInsertQuery); err != nil {
				log.Error("post-insert failed", slog.String("table", table), slog.Any("error", err))
				return err
			}
		}
	}

	return
}

// updateReportingDatabase
func updateReportingDatabase(ctx context.Context, cf *config.Config, tx *sql.Tx, validSources []string) (err error) {
	// update sources `valid` column
	var oldestTime time.Time
	var oldestTimeUnix int64
	maxAge := config.Get[time.Duration](cf, cf.Join("gdna", "stale-after"))
	if maxAge != 0 {
		// subtract stale-after from current time for comparison in update
		oldestTime = time.Now().Add(-maxAge)
		oldestTimeUnix = oldestTime.Unix()
	}

	if len(validSources) == 0 {
		rows, err := tx.QueryContext(ctx, "SELECT source FROM sources WHERE valid = 1")
		if err != nil {
			return err
		}
		defer rows.Close()
		var source string
		for rows.Next() {
			if err = rows.Scan(&source); err != nil {
				return err
			}
			validSources = append(validSources, source)
		}
		if err = rows.Err(); err != nil {
			return err
		}
	}

	// the source names come from file names and URLs, so they are bound
	// as parameters and not quoted into the query
	var placeholders []string
	args := []any{
		sql.Named("oldestValidTime", oldestTimeUnix),
		sql.Named("oldestValueTimeISO", oldestTime.UTC().Format(time.RFC3339)),
		sql.Named("maxAge", maxAge.String()),
	}
	for i, source := range validSources {
		name := "source" + strconv.Itoa(i)
		placeholders = append(placeholders, "@"+name)
		args = append(args, sql.Named(name, source))
	}

	if err = execSQL(ctx, cf, tx, "db.sources", "update-valid", map[string]string{"sources": strings.Join(placeholders, ", ")}, args...); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("filters", "include"), "create"); err != nil {
		return
	}
	if err = processFilters(ctx, cf, tx, "include"); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("filters", "exclude"), "create"); err != nil {
		return
	}
	if err = processFilters(ctx, cf, tx, "exclude"); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("filters", "group"), "create"); err != nil {
		return
	}
	if err = processGroups(ctx, cf, tx); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("filters", "allocations"), "create"); err != nil {
		return
	}
	if err = processAllocations(ctx, cf, tx); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("db", "main-tables"), "create-active"); err != nil {
		return
	}
	if err = createTables(ctx, cf, tx, config.Join("db", "main-tables"), "create-inactive"); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, "plugins", "create"); err != nil {
		return
	}

	if err = loadPluginTables(ctx, cf, tx); err != nil {
		return
	}

	if err = createTables(ctx, cf, tx, config.Join("db", "report-tables"), "create"); err != nil {
		return
	}

	return execSQL(ctx, cf, tx, config.Join("db", "reporting-updates"), "update", nil)
}

// execSQL is a simple wrapper to run ExecContext for the transaction tx
// and query found in cf under `root`.`queryName` passing the arguments
// in args. Any error is returned.
func execSQL(ctx context.Context, cf *config.Config, tx *sql.Tx, root, queryName string, lookupTable map[string]string, args ...any) (err error) {
	query := config.Get[string](cf, config.Join(root, queryName), config.LookupTable(lookupTable))
	if _, err = tx.ExecContext(ctx, query, args...); err != nil {
		log.Error("executing SQL", slog.Any("error", err), slog.String("query", query))
	}
	return
}

// readLicdReports calls a function with a io.ReadCloser to read the
// contents and process/load them. The caller must close the reader.
// Support for http/https/file and plain paths as well as "~/" prefix to
// mean home directory.
//
// If savedRemoteSources is not empty, then any successfully read source
// will be saved to a file in the directory with the hostname as the
// primary filename, a timestamp and `_summary` or `_detail` suffix
// before the extension, e.g. `hostname_20240601T150405_summary.csv`.
func readLicdReports(ctx context.Context, cf *config.Config, tx *sql.Tx, source, saveRemoteSources string) (sources []string, err error) {
	var signedToken string

	// save a timestamp to the output files, if any, will be consistent
	timestamp := time.Now().Format("20060102T150405")

	source = config.ResolveHome(source)
	u, err := url.Parse(source)
	if err != nil {
		return
	}

	dbUpdated := sourcesChanged.Load()

	// new authentication, if private key exists.
	//
	// first try to parse the value, as it may be embedded PEM,
	// otherwise try to read it as a file path.
	if privateKey := config.Get[config.Secret](cf, cf.Join("gdna", "licd-private-key")); len(privateKey) > 0 {
		var signingMethod jwt.SigningMethod
		defer clear(privateKey)

		pk, err := certs.ReadPrivateKeyFromPEM(privateKey)
		if err != nil {
			privateKeyPath := config.ResolveHome(string(privateKey))
			pk, err = certs.ReadPrivateKey(host.Localhost, privateKeyPath)
			if err != nil {
				log.Error("parsing licd private key", slog.String("path", privateKeyPath), slog.Any("error", err))
				return sources, err
			}
		}
		defer clear(pk)

		pkey, pkeyType, err := certs.ParsePrivateKey(pk)
		if err != nil {
			log.Error("parsing private key", slog.Any("error", err))
			return sources, err
		}

		switch pkeyType {
		case certs.RSA:
			signingMethod = jwt.SigningMethodRS256
		case certs.ECDSA:
			signingMethod = jwt.SigningMethodES256
		case certs.ED25519:
			signingMethod = jwt.SigningMethodEdDSA
		default:
			log.Error("unsupported licd private key type", slog.String("type", string(pkeyType)))
			return sources, fmt.Errorf("unsupported licd private key type %q", pkeyType)
		}

		// create token
		token := jwt.NewWithClaims(signingMethod, jwt.MapClaims{
			"iss": "gdna",
			"sub": "gdna",
			"aud": "licd",
			"iat": jwt.NewNumericDate(time.Now()).Unix(),
			"nbf": jwt.NewNumericDate(time.Now()).Unix(),
			"exp": jwt.NewNumericDate(time.Now().Add(5 * time.Minute)).Unix(),
		})

		signedToken, err = token.SignedString(pkey)
		if err != nil {
			log.Debug("signing licd JWT token", slog.Any("error", err))
			return sources, err
		}
	}

	switch u.Scheme {
	case "https", "http":
		// the port is part of the name so that licds on the same host
		// are different sources
		sourceName := u.Scheme + ":" + u.Hostname()
		if port := u.Port(); port != "" {
			sourceName += ":" + port
		}

		// source timestamp defaults to "now" and is only updated from
		// the detail report, the summary report time is ignored
		ts := time.Now()

		client := licdHTTPClient(cf)

		// the summary and detail reports are one source, which is not
		// loaded at all if either fails
		if err = runSource(ctx, cf, tx, sourceName, u.Scheme, source, ts, func() error {
			// read summary data
			uSummary := u.JoinPath(SummaryPath)
			body, err := licdGet(ctx, client, uSummary.String(), signedToken)
			if err != nil {
				return err
			}

			if err = func() error {
				defer body.Close()
				r := io.Reader(body)
				if w := saveRemoteSource(saveRemoteSources, u.Hostname(), timestamp, "summary", source); w != nil {
					defer w.Close()
					r = io.TeeReader(r, w)
				}

				c := csv.NewReader(r)
				c.ReuseRecord = false
				c.Comment = '#'

				return summaryReportToDB(ctx, cf, tx, c, sourceName, u.Scheme, source, ts)
			}(); err != nil {
				log.Error("processing summary report", slog.String("src", source), slog.Any("error", err))
				return err
			}

			// read detail data
			uDetail := u.JoinPath(DetailsPath)
			body, err = licdGet(ctx, client, uDetail.String(), signedToken)
			if err != nil {
				return err
			}

			defer body.Close()
			r := io.Reader(body)
			if w := saveRemoteSource(saveRemoteSources, u.Hostname(), timestamp, "detail", source); w != nil {
				defer w.Close()
				r = io.TeeReader(r, w)
			}

			c := csv.NewReader(r)
			c.ReuseRecord = true
			c.Comment = '#'

			return detailReportToDB(ctx, cf, tx, c, sourceName, u.Scheme, source, ts)
		}); err != nil {
			return sources, err
		}
		sources = append(sources, sourceName)

	default:
		log.Debug("looking for files matching", slog.String("pattern", source))

		files, err := filepath.Glob(source)
		if err != nil {
			return sources, err
		}

		if len(files) == 0 {
			log.Warn("no matches found", slog.String("pattern", source))
			return sources, nil
		}

		// any file with the suffix `_summary` before the extension is
		// loaded as a license summary. A file that fails does not stop
		// the others being loaded.
		var errs []error
		for _, file := range files {
			// skip _summary files, check them explicitly later
			if strings.HasSuffix(strings.TrimSuffix(file, filepath.Ext(file)), "_summary") {
				continue
			}

			sourceName, err := readLicdFile(ctx, cf, tx, file, dbUpdated)
			if err != nil {
				log.Error("cannot read licd file", slog.String("file", file), slog.Any("error", err))
				errs = append(errs, err)
				if errors.Is(err, errSavepoint) || ctx.Err() != nil {
					break
				}
				continue
			}
			sources = append(sources, sourceName)
		}
		return sources, errors.Join(errs...)
	}

	return sources, nil
}

// readLicdFile loads a licd detail report file and the summary report
// that goes with it, if any, in a savepoint so that a failure of either
// leaves none of the rows of the source. The name of the source is
// always returned, even with an error.
//
// A detail report that has not changed since it was last loaded is
// skipped, unless forced, but the summary report is still checked as it
// can be added later.
func readLicdFile(ctx context.Context, cf *config.Config, tx *sql.Tx, file string, forced bool) (sourceName string, err error) {
	ts := time.Now()
	file, _ = filepath.Abs(file)
	file = filepath.ToSlash(file)

	sourceName = "file:" + strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))

	s, err := os.Stat(file)
	if err != nil {
		log.Error("stat file failed", slog.String("file", file), slog.Any("error", err))
		// record the failure
		updateSources(ctx, cf, tx, sourceName, "file", file, false, ts, err)
		return
	}
	if s.IsDir() {
		// record failure as source file is a directory
		updateSources(ctx, cf, tx, sourceName, "file", file, false, ts, os.ErrInvalid)
		return sourceName, os.ErrInvalid // geneos.ErrIsADirectory
	}

	if !overrideFiletime {
		ts = s.ModTime()
	}

	unchanged := false
	var tm sql.NullString
	query := config.Expand[string](cf, `SELECT lastSeen FROM ${db.sources.table} WHERE source = ?`)
	if err := tx.QueryRowContext(ctx, query, sourceName).Scan(&tm); err != nil {
		log.Debug("no data for query", slog.String("query", query), slog.String("src", sourceName), slog.Any("error", err))
	}
	if tm.Valid {
		last, err := time.Parse(time.RFC3339, tm.String)
		if err != nil {
			log.Error("parse time failed", slog.String("tm", tm.String), slog.Any("error", err))
			// drop through, time is nil
		}

		if ts.Truncate(time.Second).Equal(last) && !(onStart || onStartEMail) && !forced {
			log.Debug("no update since", slog.String("tm", tm.String))
			unchanged = true
		}
	}

	// the detail and summary reports are one source, which is not loaded
	// at all if either fails
	err = runSource(ctx, cf, tx, sourceName, "file", file, ts, func() error {
		if !unchanged {
			r, err := os.Open(file)
			if err != nil {
				log.Error("opening file failed", slog.String("file", file), slog.Any("error", err))
				return nil
			}
			c := csv.NewReader(r)
			c.ReuseRecord = true
			c.Comment = '#'

			err = detailReportToDB(ctx, cf, tx, c, sourceName, "file", file, ts)
			r.Close()
			if err != nil {
				log.Error("processing detail report", slog.String("file", file), slog.Any("error", err))
				return err
			}
		}

		// now try to process a _summary file for the same, which uses
		// the same source name
		summary := strings.TrimSuffix(file, filepath.Ext(file)) + "_summary" + filepath.Ext(file)

		r, err := os.Open(summary)
		if err != nil {
			log.Debug("opening file failed", slog.String("file", summary), slog.Any("error", err))
			return nil
		}
		defer r.Close()

		c := csv.NewReader(r)
		c.ReuseRecord = true
		c.Comment = '#'

		if err = summaryReportToDB(ctx, cf, tx, c, sourceName, "file", summary, ts); err != nil {
			log.Error("processing summary report", slog.String("file", summary), slog.Any("error", err))
		}
		return err
	})
	return sourceName, err
}

// licdGet requests url from a licd, with a bearer token if there is
// one, and returns the body of the response, which the caller must
// close, or an error for any response that is not a success.
func licdGet(ctx context.Context, client *http.Client, url, token string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode > 299 {
		resp.Body.Close()
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}
	return resp.Body, nil
}

// saveRemoteSource creates the file to save a copy of a report fetched
// from a remote licd in the directory dir, if it is set, and returns it,
// or nil if there is no directory or the file cannot be created. The
// caller must close it.
func saveRemoteSource(dir, host, timestamp, kind, source string) *os.File {
	if dir == "" {
		return nil
	}
	w, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s_%s_%s.csv", host, timestamp, kind)))
	if err != nil {
		log.Error("creating file to save "+kind+" report", slog.String("src", source), slog.Any("error", err))
		return nil
	}
	return w
}

// the HTTP client used for all the requests to licds, which is shared
// so that connections are reused. It is replaced when the settings that
// it uses change and closed on a reload.
var licdClients struct {
	sync.Mutex
	key    licdClientKey
	client *http.Client
}

type licdClientKey struct {
	skipVerify bool
	chain      string
	timeout    time.Duration
}

// licdHTTPClient returns the shared HTTP client for requests to licds
// using the settings in cf
func licdHTTPClient(cf *config.Config) *http.Client {
	key := licdClientKey{
		skipVerify: config.Get[bool](cf, cf.Join("gdna", "licd-skip-verify")),
		timeout:    config.Get[time.Duration](cf, cf.Join("gdna", "licd-timeout")),
	}

	if !key.skipVerify {
		if chainfile := config.Get[string](cf, cf.Join("gdna", "licd-chain")); chainfile != "" {
			if chain, err := os.ReadFile(config.ResolveHome(chainfile)); err != nil {
				log.Warn("cannot read licd certificate chain, continuing with system certificates only", slog.Any("error", err))
			} else {
				key.chain = string(chain)
			}
		}
	}

	licdClients.Lock()
	defer licdClients.Unlock()

	if licdClients.client != nil && licdClients.key == key {
		return licdClients.client
	}
	closeLicdClientLocked()

	// a nil pool uses the system certificates, which can only be added to
	// if they can be read
	roots, err := x509.SystemCertPool()
	if err != nil {
		log.Warn("cannot read system certificates, continuing anyway", slog.Any("error", err))
		roots = nil
	}
	if key.chain != "" {
		if roots == nil {
			roots = x509.NewCertPool()
		}
		roots.AppendCertsFromPEM([]byte(key.chain)) // ignore ok/not ok
	}

	licdClients.key = key
	licdClients.client = &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{
				RootCAs:            roots,
				InsecureSkipVerify: key.skipVerify,
			},
			IdleConnTimeout: 30 * time.Second,
		},
		Timeout: key.timeout,
	}
	return licdClients.client
}

// closeLicdClient closes any idle connections to licds and drops the
// shared client, so that the next request uses the current settings
func closeLicdClient() {
	licdClients.Lock()
	defer licdClients.Unlock()
	closeLicdClientLocked()
}

func closeLicdClientLocked() {
	if licdClients.client != nil {
		licdClients.client.CloseIdleConnections()
		licdClients.client = nil
	}
}

// updateSources updates the sources table with the given information
func updateSources(ctx context.Context, cf *config.Config, tx *sql.Tx, source, sourceType, path string, valid bool, t time.Time, status any) error {
	isoTime := t.UTC().Format(time.RFC3339)
	// is source is an error then unwrap it as prefix with a plain
	// "ERROR:"
	if s, ok := status.(error); ok {
		if cause := errors.Unwrap(s); cause != nil {
			s = cause
		}
		status = "ERROR: " + s.Error()
	}
	return execSQL(ctx, cf, tx, "db.sources", "insert", nil,
		sql.Named("source", source),
		sql.Named("sourceType", sourceType),
		sql.Named("path", path),
		sql.Named("firstSeen", isoTime),
		sql.Named("lastSeen", isoTime),
		sql.Named("status", fmt.Sprint(status)),
		sql.Named("valid", valid),
	)
}
