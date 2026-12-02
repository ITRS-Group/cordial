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

package reporter

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/itrs-group/cordial/pkg/geneos/plugins"
	"github.com/itrs-group/cordial/pkg/geneos/xmlrpc"
)

// An APIReporter connects to a Geneos Netprobe using the XML-RPC API
// and publishes Dataview with optional Headlines
type APIReporter struct {
	reporterCommon
	conn          *plugins.Connection
	dv            *xmlrpc.Dataview
	resetDV       bool
	dvCreateDelay time.Duration
	maxrows       int
	timeout       time.Duration
}

// ensure that *APIReporter conforms to the Reporter interface
var _ Reporter = (*APIReporter)(nil)

func init() {
	registerReporter("api", newAPIReporter)
	registerReporter("dataview", newAPIReporter)
}

// newAPIReporter returns a new APIReporter using the following
// configuration settings from cf:
//
// * `geneos.netprobe.hostname`
//
// * `geneos.netprobe.port`
//
// * `geneos.netprobe.secure`
//
// * `geneos.netprobe.skip-verify`
//
// * `geneos.entity`
//
// * `geneos.sampler`
//
// If reset is true then Dataviews are reset on the first use from
// SetReport()
func newAPIReporter(_ string, _ io.Writer, options ...any) (r Reporter, err error) {
	ropts := evalReporterOptions(CollectOptions[ReporterOption](options...)...)
	opts := evalAPIOptions(CollectOptions[APIReporterOption](options...)...)

	a := &APIReporter{
		reporterCommon: newReporterCommon("api", ropts),
		resetDV:        opts.reset,
		dvCreateDelay:  opts.dvCreateDelay,
		maxrows:        opts.maxrows,
		timeout:        opts.timeout,
	}

	scheme := "http"
	if opts.secure {
		scheme = "https"
	}

	u := &url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(opts.hostname, strconv.Itoa(opts.port)),
		Path:   "/xmlrpc",
	}
	a.conn, err = plugins.Open(u, opts.entity, opts.sampler)
	if err != nil {
		return nil, err
	}

	if opts.skipVerify {
		a.conn.InsecureSkipVerify()
	}

	ctx, cancel := a.opContext(0)
	defer cancel()
	smp := a.conn.Sampler.WithContext(ctx)
	if !smp.Exists() {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("checking entity/sampler %s/%s on %s: %w", opts.entity, opts.sampler, u.Host, ctx.Err())
		}
		return nil, fmt.Errorf(
			"no such entity/sampler %s/%s on %s (secure=%v, skip-verify=%v)",
			opts.entity, opts.sampler, u.Host, opts.secure, opts.skipVerify,
		)
	}

	return a, nil
}

// Prepare sets the Dataview group and title from the report structure
// passed. err is returned if the connection fails or the name is
// invalid. Note that in the Geneos api sampler the group and title must
// be different.
func (a *APIReporter) Prepare(report Report) (err error) {
	title := report.Title
	group := report.Dataview.Group
	a.Report = report

	a.dv = a.conn.Dataview(group, title)
	if a.dv == nil {
		err = fmt.Errorf("invalid report name: %s - %s", group, title)
		return
	}

	ctx, cancel := a.opContext(a.dvCreateDelay)
	defer cancel()
	dv := a.dv.WithContext(ctx)
	if a.resetDV {
		dv.Remove()
	}
	if !dv.Exists() {
		if a.dvCreateDelay > 0 {
			time.Sleep(a.dvCreateDelay)
		}

		_, err = a.conn.Sampler.WithContext(ctx).NewDataview(group, title)
		if err != nil {
			return
		}
	}
	return
}

// opContext returns a context for one operation on the Netprobe, which
// ends after the reporter's timeout plus extra, or has no limit if the
// timeout is not positive. The dataview and sampler held by the
// reporter have no context, so the caller derives them with
// WithContext.
func (a *APIReporter) opContext(extra time.Duration) (context.Context, context.CancelFunc) {
	if a.timeout <= 0 {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), a.timeout+extra)
}

// UpdateTable takes a table of data in the form of a slice of slices of
// strings and writes them to the configured APIReporter. The first
// slice must be the column names. UpdateTable replaces all existing data
// in the Dataview.
func (a *APIReporter) UpdateTable(columns []string, rows [][]string) {
	if a.maxrows > 0 && len(rows) > a.maxrows {
		rows = rows[:a.maxrows]
	}

	rows = a.scrambleTable(columns, rows)

	ctx, cancel := a.opContext(a.dvCreateDelay)
	defer cancel()
	dv := a.dv.WithContext(ctx)

	// check if columns have changed
	existing, err := dv.ColumnNames()
	if err != nil {
		return
	}

	// "rowNames" is the default first (and only) column name in an empty dataview
	if !(len(existing) == 1 && existing[0] == "rowNames") && !slices.Equal(existing, columns) {
		// recreate dataview
		groupName, viewName, _ := strings.Cut(dv.String(), "-")
		dv.Remove()
		time.Sleep(a.dvCreateDelay)
		_, err = a.conn.Sampler.WithContext(ctx).NewDataview(groupName, viewName)
		if err != nil {
			return
		}
	}
	_ = dv.UpdateTable(columns, rows...)
}

// AddHeadline TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) AddHeadline(name, value string) {
	if a.dv != nil {
		ctx, cancel := a.opContext(0)
		defer cancel()
		a.dv.WithContext(ctx).Headline(name, value)
	}
}

// AddHeadlines TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) AddHeadlines(headlines map[string]string) {
	if a.dv != nil {
		ctx, cancel := a.opContext(0)
		defer cancel()
		dv := a.dv.WithContext(ctx)
		for _, name := range slices.Sorted(maps.Keys(headlines)) {
			dv.Headline(name, headlines[name])
		}
	}
}

// Reset TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) Reset(report Report) error {
	if a == nil || a.conn == nil {
		return nil
	}
	dv := a.conn.Dataview(report.Dataview.Group, report.Title)
	if dv != nil {
		ctx, cancel := a.opContext(0)
		defer cancel()
		return dv.WithContext(ctx).Remove()
	}
	return nil
}

// Render TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) Render() error {
	// do nothing
	return nil
}

// Close TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) Close() error {
	// do nothing
	return nil
}

// Extension TODO: Document its behavior, inputs, and effects.
func (a *APIReporter) Extension() string {
	return "xmlrpc"
}
