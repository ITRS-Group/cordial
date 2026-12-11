# Financial centre holiday calendars

> [!IMPORTANT]
>
> These holiday calendars were built using AI/LLM-assisted collection and conversion processes and have not been validated by humans. They must be treated as unverified reference data, not as authoritative schedules. Exercise care before operational use: verify every relevant date, observance, jurisdiction, market and timezone against current official sources, and confirm that the calendar is suitable for its intended schedule.
>
> Review the [holiday calendar refresh runbook](RUNBOOK.md) for how dates are obtained, interpreted, converted and rated, including the process's limitations. The runbook describes the collection workflow but does not provide human validation.

Snapshot **v2026.12.11**. A full refresh on **2026-12-11** (UTC) fully
rescanned 53 of the 55 calendars (96%). Two could not be fully rescanned and
are Low confidence and disabled: Malaysia (live official source unreachable; it
stays gathered on 2026-11-20) and the Philippines (the Official Gazette
returned a Cloudflare challenge). South Africa, which was Low in the previous
snapshot, is Medium and enabled again because the JSE client portal was read.
South Korea is still Low and disabled because its 2026 election day rests on a
secondary calendar, although every source was read. The snapshot version is
advanced when at least 90% of calendars are fully rescanned, with the rest
downgraded this way; see the [runbook](RUNBOOK.md). Each regional page records
what could not be read. The only date change from the 2026-12-02 refresh is the
addition of the Hesse 2027 public holidays. Public holiday and exchange calendars
are listed separately. Dates are local to the timezone shown. Tables use
`DD-MM` for day-first dates (including the US as requested), `MM-DD` where
month-first is customary in East Asia, and `YYYY-MM-DD` for Canada. The date
column identifies the format. Coverage is the current year plus up to five years ahead
(no dates after 2031-12-11 in the 2026-12-11 snapshot). A missing year is not a
statement that there are no holidays.

The lists cover full-day holidays only. Where published, observed or
compensatory dates are included as specified by the source. Normal
weekends, local or industry-specific holidays unless noted, shortened
sessions, settlement-only holidays and emergency closures are not inferred.
Review the linked sources before use and whenever the authorities issue
updates. Each Geneos calendar starts with its **Annually recurring** dates,
encoded as `DD/MM` (for example, `25/12`). Year-specific holidays and
substitute dates follow in chronological order as `DD/MM/YYYY`. An
observed date that replaces the nominal date (rather than adding to it)
is not encoded as annually recurring.

## Source confidence

These are qualitative **source-format and extraction-confidence** notes,
assessed on **2026-12-11**, not probabilities that a holiday is correct.
An official machine-readable calendar is explicitly intended for automated
use and generally reduces transcription and layout ambiguity. It can still
be stale, incomplete, published for a different jurisdiction or market, or
interpreted incorrectly. A PDF or web page can be legally authoritative
while being less reliable to extract automatically.

- **High:** An identified official JSON or CSV calendar with explicit dated
  records. Check the schema, character encoding, jurisdiction and horizon,
  and interpret any observance or market-scope fields.

- **Medium:** An official human-readable HTML table, notice, statutory rule
  or exchange schedule. Dates, layout, footnotes and scope require human
  interpretation; a web page is not treated as a structured feed merely
  because it is HTML.

- **Low:** Dates depend on secondary HTML tables or reproduced documents,
  particularly where the official dated source could not be retrieved.
  Verify against the relevant authority before operational use.

For PDFs, a directly checked text-based official schedule would normally be
**Medium**, with additional column, footnote and text-extraction checks.
Scanned/image PDFs or OCR-only dates warrant **Low** until manually
corroborated. The Malaysian PDF below was unavailable: its dates were taken
from a secondary web listing, not extracted from that PDF.

The assessment uses the source representations recorded with this
snapshot. A page link without an identified machine-readable resource is
not upgraded to High on the assumption that an API exists behind it.
Mixed-source calendars have separate ratings where the collection record
supports that distinction. Ratings do not extend the published horizon,
validate annual-recurrence choices, or make estimated dates authoritative.
Each regional document records the source format and confidence beside
its calendars. The same notes remain in each XML calendar's source comment.

### Low-confidence calendars are disabled

Every calendar containing Low-confidence source data is supplied with
`disabled="true"` on its named `<activeTime>`, including mixed-source calendars
whose other dates have higher confidence. Merely referencing it does not
enable the distributed definition.

To use one, copy the active time into your own writable Gateway setup or site
include. Review the sources and ensure the calendar is suitable for your
jurisdiction, market and monitoring schedule. Edit dates manually where needed
before enabling the reviewed local copy. Give the copy a distinct name and
reference that name from your schedule, leaving the read-only distributed
calendar disabled. Regional documentation and each affected XML comment
identify this required review.

## Regional documentation

| Region | Documentation | XML include / status |
| --- | --- | --- |
| Africa | [Africa](holiday-calendars-af.md) | `holidays.layer0.af.xml` |
| Asia (excluding India) | [Asia excluding India](holiday-calendars-as.md) | `holidays.layer0.as.xml` |
| Europe and UK | [Europe and UK](holiday-calendars-eu.md) | `holidays.layer0.eu.xml` |
| India | [India](holiday-calendars-in.md) | `holidays.layer0.in.xml` |
| Middle East | [Middle East](holiday-calendars-me.md) | No verified calendars in this snapshot. |
| North America | [North America](holiday-calendars-na.md) | `holidays.layer0.na.xml` |
| Oceania | [Oceania](holiday-calendars-oc.md) | `holidays.layer0.oc.xml` |
| South America | [South America](holiday-calendars-sa.md) | `holidays.layer0.sa.xml` |

These are geographic documentation/include labels, not ISO country codes
or political membership designations. The file names use two-letter region
codes (`af`, `as`, `eu`, `in`, `na`, `oc`, `sa`); the Gateway groups use the
full region names. Europe and UK includes the whole United Kingdom (Great
Britain and Northern Ireland), not only EU members; Asia excludes India;
Oceania covers Australia and New Zealand; North America includes
Mexico. India has city bank and NSE cash-market calendars with retained source
research. Africa has South African public holidays and the Nigerian and BRVM
exchanges. Middle East has no encoded calendars in this snapshot.

Regional indexes and country sections are alphabetical by country or
territory, then public holidays, bank holidays, collective leave and exchange closures.
The XML country groups use the same order, so public and exchange calendars stay
together for each jurisdiction.

## Calendar status view

Each regional include also carries an optional status type, **Layer 0 - Holidays Status - Region**, with its own sampler, rules and source links. Add the type to a managed entity on the Gateway's own virtual probe to see, for each calendar in that include, its confidence, when it was last gathered, the last year-specific date it holds whether it is active on the Gateway's date, and whether its latest refresh was complete. The rules flag a calendar that is close to running out, has already run out, or has not been refreshed recently, and a `kind` cell link opens each calendar's sources.

The status view needs no external probe, file or script: a Gateway-SQL sampler creates its table once from static values. A Low confidence calendar is supplied disabled, so a copy that you enable under another name is not visible in the view. See each regional page for the columns and thresholds.

## Refresh process

The [monthly refresh runbook](RUNBOOK.md) describes source retrieval, date
conversion, confidence assessment and validation for maintainers and LLM
agents. It is included in the archive as `docs/RUNBOOK.md` and `docs/RUNBOOK.pdf`
so users can inspect the collection process as well as the resulting dates.

## Optional installation

Holidays are distributed separately as `geneos-holiday-includes-vYYYY.MM.DD.tar.gz`.
Their version is the date the source data was fetched, not the Cordial release
or archive build date. This snapshot is `v2026.12.11`, recorded in
the source tree's `pkg/holidays/VERSION`. Month and day are always two digits. Updating documentation
or rebuilding the archive does not change the snapshot version.
They are distributed separately from the standard ITRS includes.

The archive uses the installer-compatible `geneos-includes-v<version>/`
wrapper, containing a `holidays-v<version>/` directory of `holidays.*.xml`
files, `scripts/install-includes.sh`, and a `docs/` directory with this guide,
regional Markdown and PDFs, and the refresh runbook in both formats.
The archive filename differs from its internal wrapper intentionally; the
wrapper name is independent of the external archive filename.

Installation creates `holidays-v<version>/` below the selected destination and
missing stable links such as `holidays.layer0.in.xml`. It does not add Gateway
include references or enable calendars, and existing links are preserved.
For a later release, install it into the same destination, inspect the versioned
files and existing links, and change links only after checking Gateway setups.

From the repository root, `make holidays` builds the optional archive into
`release-<cordial-version>/`, using `pkg/holidays/VERSION` and Docker to package the XML and
Markdown/PDF documentation. The full release pipeline also publishes this
archive and includes it in `SHA256SUMS`. The standard include archive remains
available through `make includes`.

### Installation

Extract the archive into a separate directory, change into its top-level
wrapper, and run the supplied shell installer with the absolute path to the
destination include directory:

```shell
tar -xzf /path/to/geneos-holiday-includes-v2026.12.11.tar.gz
cd geneos-includes-v2026.12.11
sh scripts/install-includes.sh /path/to/deployment/gateway/includes
```

The shared installer detects the `holidays` source, installs its XML read-only
into a new version directory, and creates only missing top-level holiday
links. Existing files, links (including dangling ones), standard ITRS includes
and local configuration are left alone. There are no configuration templates
in the holiday archive, so it does not create or migrate configuration files.
Choose a destination whose files can be referenced using a relative path from
the Gateway working directory, keeping that relationship inside the Gateway
deployment so it can be relocated without changing setup-file paths.
The installer refuses an already-installed version rather than overwriting it.
It does not add Gateway references, enable calendars or update existing links.
The shell installer assumes a trusted, already-extracted archive. Before
switching links to a later version, inspect every referencing Gateway setup.

## Use in Geneos

Add only the XML includes listed above that your Gateway needs.

Under Active Times, look in **Layer 0 - Holidays** for the country
groups and reference a **named calendar**, not its group, alongside
your normal schedule. For example:

```xml
<activeTime name="London monitoring hours">
    <scheduledPeriod>
        <startTime>08:00</startTime>
        <endTime>18:00</endTime>
        <days>
            <monday>true</monday>
            <tuesday>true</tuesday>
            <wednesday>true</wednesday>
            <thursday>true</thursday>
            <friday>true</friday>
        </days>
    </scheduledPeriod>
    <activeTime ref="Holidays - UK England and Wales - Public"/>
    <timezone><Europe>London</Europe></timezone>
</activeTime>
```

The include provides override periods, not a standalone business-hours
schedule. Referencing both public and exchange calendars suppresses both
sets of dates; choose only the exchange calendar if public holidays on
which trading continues should remain active. Exchange calendars use the
venue's timezone, which need not match your office's.
Legacy Netprobe-side sampler scheduling does not support calendar timezones.
To use calendar timezones with samplers, also include
`itrs.layer0.foundation.xml`, which enables **Gateway-controlled sampler
active times**. If you do not use the foundation include, enable the same
option in the Gateway setup under **Active Times**:

```xml
<activeTimes>
    <gatewayControlledProbeActiveTimes>true</gatewayControlledProbeActiveTimes>
</activeTimes>
```

If your setup already has an `<activeTimes>` section, add the option there
before the active time definitions rather than creating a second section.
