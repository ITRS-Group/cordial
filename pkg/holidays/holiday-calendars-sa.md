# South America holiday calendars

> [!IMPORTANT]
>
> These calendars were built with AI/LLM assistance and have not been validated by humans. Verify dates and suitability before use, and review the [refresh runbook](RUNBOOK.md).

Snapshot gathered **2026-11-20**; the B3 calendar was rescanned on **2026-12-01** (the package snapshot version is unchanged because other regions were not all rescanned). See the [overall holiday calendar guide](README.md) for date formats, coverage limits, source-confidence grades and Geneos scheduling examples.

Gateway include: `holidays.layer0.sa.xml`. Under **Layer 0 - Holidays**, the **Layer 0 - South America - Country** groups hold the named calendars.

Only Brazil's B3 listed-equities calendar is encoded in this snapshot. It is not a Brazilian public-holiday, foreign-exchange or settlement calendar. Coverage of one venue does not establish closures elsewhere in South America.

## Calendars

| Country or territory | Calendar |
| --- | --- |
| Brazil | [`Holidays - BR B3 Listed Equities - Exchange`](#holidays---br-b3-listed-equities---exchange) |

## Brazil

The public holiday calendar is not encoded. Use the B3 calendar only for
listed equities, not as a substitute for public holidays.

### Exchange closures

#### `Holidays - BR B3 Listed Equities - Exchange`

Centre: São Paulo, Brazil.

Recorded source format: Official human-readable exchange calendar. Source confidence: Medium; market-specific footnotes.

Timezone: `America/Sao_Paulo`. Source: [B3 market calendar](https://www.b3.com.br/en_us/solutions/platforms/puma-trading-system/for-members-and-traders/trading-calendar/holidays/).
Listed equity closures only; not a public holiday, FX or settlement calendar.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 16-02 | Carnival |
| 2026 | 17-02 | Carnival |
| 2026 | 03-04 | Good Friday |
| 2026 | 21-04 | Tiradentes Day |
| 2026 | 01-05 | Labour Day |
| 2026 | 04-06 | Corpus Christi |
| 2026 | 07-09 | Independence Day |
| 2026 | 12-10 | Our Lady of Aparecida |
| 2026 | 02-11 | All Souls' Day |
| 2026 | 20-11 | Black Awareness Day |
| 2026 | 24-12 | Christmas Eve |
| 2026 | 25-12 | Christmas Day |
| 2026 | 31-12 | New Year's Eve |

Buenos Aires (Argentina), Santiago (Chile) and Bogotá (Colombia) are also
financial-centre candidates for SA; no calendars are encoded for them.

## Calendar status view

The South America include also carries an optional status type, **Layer 0 - Holidays Status - South America**, under the **Layer 0 - Holidays Status** type group. Add it to a managed entity on the Gateway's own virtual probe to see one row per calendar in this include. It uses a Gateway-SQL sampler whose table is created once from static values, so it needs no external probe, file or script.

| Column | Meaning |
| --- | --- |
| `confidence` | The calendar's source confidence. Low calendars are supplied disabled, so a copy that a user enables under another name is not visible here. |
| `activeToday` | `Active` when the Gateway's local date at the sample is one of the calendar's dates, otherwise `Inactive`. A Low confidence calendar is always `Inactive` because it is supplied disabled. This is indicative only: SQLite has no timezone database, so the calendar's own timezone is ignored and a calendar far west of the Gateway can read a day behind. |
| `gathered` | The date the calendar's sources were last gathered. |
| `ageDays` | Days since `gathered`. |
| `lastDate` | The last year-specific date the calendar holds. Recurring dates are ignored because they do not show how far coverage extends. A calendar with only recurring dates has no value. |
| `daysRemaining` | Days from today to `lastDate`. A negative value means the calendar has run out. |
| `refresh` | `ok`, `partial` (some sources could not be read), `stale` (the calendar was not rescanned in the latest refresh) or `expired` (every date held is in the past, so the calendar is supplied disabled). |
| `note` | Why a calendar is `partial` or `stale`. |

The matching rules set severity on four columns. Low confidence rows are left without severity.

- `daysRemaining` is a warning below 60 days and critical below 14, including any date in the past.

- `ageDays` is a warning over 45 days and critical over 90.

- `refresh` is a warning when it is not `ok`.

- `confidence` is shown without severity for Low and OK otherwise.

Each row's `kind` cell also carries knowledge base links, one per source URL in the calendar's Sources list, labelled "Source: ...". Right-click the cell to open them. They are generated from the same source list and checked by the package tests.

The sampler runs when it starts and then once a day at 00:00 Gateway local time, because the ages and days remaining change only once a day. A change to a calendar's data appears at the next restart or midnight sample.

The package tests check that every row agrees with the calendar definitions in the same file. Only `refresh` and `note` are maintained by hand during a refresh.
