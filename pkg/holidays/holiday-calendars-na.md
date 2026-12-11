# North America holiday calendars

> [!IMPORTANT]
>
> These calendars were built with AI/LLM assistance and have not been validated by humans. Verify dates and suitability before use, and review the [refresh runbook](RUNBOOK.md).

Snapshot gathered **2026-12-11**. See the [overall holiday calendar guide](README.md) for date formats, coverage limits, source-confidence grades and Geneos scheduling examples.

Gateway include: `holidays.layer0.na.xml`. Under **Layer 0 - Holidays**, the **Layer 0 - North America - Country** groups hold the named calendars.

North America includes Canada, Mexico and the United States. Ontario's nominal statutory holidays are not a universal Canadian bank calendar, and the US public calendars use the federal employee schedule rather than state or city employee calendars. Central, Eastern and Pacific variants apply the same dates at different local midnights. Exchange calendars retain their venue-specific scope, including Cboe's distinction between regular and global trading hours.

## Calendars

| Country or territory | Calendar |
| --- | --- |
| Canada | [`Holidays - CA Ontario - Public`](#holidays---ca-ontario---public) |
| Canada | [`Holidays - CA TSX - Exchange`](#holidays---ca-tsx---exchange) |
| Mexico | [`Holidays - MX - Public`](#holidays---mx---public) |
| Mexico | [`Holidays - MX BMV - Exchange`](#holidays---mx-bmv---exchange) |
| United States | [`Holidays - US Central - Public`](#holidays---us-central---public) |
| United States | [`Holidays - US Eastern - Public`](#holidays---us-eastern---public) |
| United States | [`Holidays - US Pacific - Public`](#holidays---us-pacific---public) |
| United States | [`Holidays - US Cboe Options - Exchange`](#holidays---us-cboe-options---exchange) |
| United States | [`Holidays - US NYSE - Exchange`](#holidays---us-nyse---exchange) |

## Canada

### Public holidays

#### `Holidays - CA Ontario - Public`

Centre: Toronto, Canada.

Recorded source format: Official HTML statutory guidance. Source confidence: Medium; date rules and substitute-day interpretation.

Timezone: `America/Toronto`. Source: [Ontario Employment Standards Act guide](https://www.ontario.ca/document/your-guide-employment-standards-act-0/public-holidays).
Nominal dates only; workplace-specific substitute days are not included.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-07 | Canada Day |
| 25-12 | Christmas Day |
| 26-12 | Boxing Day |

| Date (YYYY-MM-DD) | Holiday / closure |
| --- | --- |
| 2026-02-16 | Family Day |
| 2026-04-03 | Good Friday |
| 2026-05-18 | Victoria Day |
| 2026-09-07 | Labour Day |
| 2026-10-12 | Thanksgiving Day |
| 2027-02-15 | Family Day |
| 2027-03-26 | Good Friday |
| 2027-05-24 | Victoria Day |
| 2027-09-06 | Labour Day |
| 2027-10-11 | Thanksgiving Day |

### Exchange closures

#### `Holidays - CA TSX - Exchange`

Centre: Toronto, Canada.

Recorded source format: Official HTML calendar. Source confidence: Medium; trading versus settlement dates.

Timezone: `America/Toronto`. Source: [TSX, TSXV and Alpha market calendar](https://www.tsx.com/en/trading/calendars-and-trading-hours/calendar).
US settlement-only holidays are not encoded.

| Date (YYYY-MM-DD) | Holiday / closure |
| --- | --- |
| 2026-01-01 | New Year's Day |
| 2026-02-16 | Family Day |
| 2026-04-03 | Good Friday |
| 2026-05-18 | Victoria Day |
| 2026-07-01 | Canada Day |
| 2026-08-03 | Civic Holiday |
| 2026-09-07 | Labour Day |
| 2026-10-12 | Thanksgiving Day |
| 2026-12-25 | Christmas Day |
| 2026-12-28 | Boxing Day (observed) |
| 2027-01-01 | New Year's Day |
| 2027-02-15 | Family Day |
| 2027-03-26 | Good Friday |
| 2027-05-24 | Victoria Day |
| 2027-07-01 | Canada Day |
| 2027-08-02 | Civic Holiday |
| 2027-09-06 | Labour Day |
| 2027-10-11 | Thanksgiving Day |
| 2027-12-27 | Christmas Day (observed) |
| 2027-12-28 | Boxing Day (observed) |

## Mexico

### Public holidays

#### `Holidays - MX - Public`

Centre: Mexico City, Mexico.

Recorded source format: Official HTML statutory guidance. Source confidence: Medium; human-readable dates and scope.

Timezone: `America/Mexico_City`. Source: [PROFEDET mandatory rest days](https://www.gob.mx/profedet/articulos/sabes-cuales-son-los-dias-de-descanso-obligatorio-para-este-2026).
Federal statutory dates; election days and presidential transition days
are not inferred.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 16-09 | Independence Day |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 02-02 | Constitution Day (observed) |
| 2026 | 16-03 | Benito Juárez's birthday (observed) |
| 2026 | 16-11 | Revolution Day (observed) |

### Exchange closures

#### `Holidays - MX BMV - Exchange`

Centre: Mexico City, Mexico.

Recorded source format: Official HTML calendar. Source confidence: Medium; date extraction.

Timezone: `America/Mexico_City`. Source: [BMV market holidays](https://www.bmv.com.mx/es/Grupo_BMV/Calendario_de_dias_festivos).

The BMV page showed only its 2027 table on 2026-12-02 and again on 2026-12-11 (its 2026 table had been replaced), so the 2026 dates are retained from the earlier capture. The 2027 dates were added on 2026-12-02 and were confirmed unchanged on 2026-12-11. As with 2026, the table lists the observed Monday for the three movable civic days, and lists 1 May, 12 December and 25 December even where they fall on a weekend (2027-05-01, 2027-12-12 and 2027-12-25).

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 02-02 | Constitution Day (observed) |
| 2026 | 16-03 | Benito Juárez's birthday (observed) |
| 2026 | 02-04 | Maundy Thursday |
| 2026 | 03-04 | Good Friday |
| 2026 | 01-05 | Labour Day |
| 2026 | 16-09 | Independence Day |
| 2026 | 02-11 | Day of the Dead |
| 2026 | 16-11 | Revolution Day (observed) |
| 2026 | 12-12 | Bank Employees' Day |
| 2026 | 25-12 | Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 01-02 | Constitution Day (observed) |
| 2027 | 15-03 | Benito Juárez's birthday (observed) |
| 2027 | 25-03 | Maundy Thursday |
| 2027 | 26-03 | Good Friday |
| 2027 | 01-05 | Labour Day |
| 2027 | 16-09 | Independence Day |
| 2027 | 02-11 | Day of the Dead |
| 2027 | 15-11 | Revolution Day (observed) |
| 2027 | 12-12 | Bank Employees' Day |
| 2027 | 25-12 | Christmas Day |

## United States

The public calendars below use the US federal employee schedule, not
state or city employee calendars. East and Pacific versions have the same
dates but are separate because they switch at different local midnights.
San Francisco and Las Vegas can share the Pacific version.

### Public holidays

#### `Holidays - US Central - Public`

Centre: Chicago, United States.

Recorded source format: Official OPM HTML tables and rules. Source confidence: Medium; federal employee observance rules.

Timezone: `America/Chicago`. Source: [US Office of Personnel Management](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/).
Same dates as `Holidays - US Eastern - Public`, applied at Central time.

#### `Holidays - US Eastern - Public`

Centre: New York, San Francisco and Las Vegas, United States.

Recorded source format: Official OPM HTML tables and rules. Source confidence: Medium; federal employee observance rules.

Timezone: `America/New_York`. Source: [US Office of Personnel Management](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/).

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 19-01 | Martin Luther King Jr. Day |
| 2026 | 16-02 | Washington's Birthday |
| 2026 | 25-05 | Memorial Day |
| 2026 | 19-06 | Juneteenth |
| 2026 | 03-07 | Independence Day (observed) |
| 2026 | 07-09 | Labor Day |
| 2026 | 12-10 | Columbus Day |
| 2026 | 11-11 | Veterans Day |
| 2026 | 26-11 | Thanksgiving Day |
| 2026 | 25-12 | Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 18-01 | Martin Luther King Jr. Day |
| 2027 | 15-02 | Washington's Birthday |
| 2027 | 31-05 | Memorial Day |
| 2027 | 18-06 | Juneteenth (observed) |
| 2027 | 05-07 | Independence Day (observed) |
| 2027 | 06-09 | Labor Day |
| 2027 | 11-10 | Columbus Day |
| 2027 | 11-11 | Veterans Day |
| 2027 | 25-11 | Thanksgiving Day |
| 2027 | 24-12 | Christmas Day (observed) |
| 2027 | 31-12 | New Year's Day 2028 (observed) |
| 2028 | 17-01 | Martin Luther King Jr. Day |
| 2028 | 21-02 | Washington's Birthday |
| 2028 | 29-05 | Memorial Day |
| 2028 | 19-06 | Juneteenth |
| 2028 | 04-07 | Independence Day |
| 2028 | 04-09 | Labor Day |
| 2028 | 09-10 | Columbus Day |
| 2028 | 10-11 | Veterans Day (observed) |
| 2028 | 23-11 | Thanksgiving Day |
| 2028 | 25-12 | Christmas Day |
| 2029 | 01-01 | New Year's Day |
| 2029 | 15-01 | Martin Luther King Jr. Day |
| 2029 | 19-02 | Washington's Birthday |
| 2029 | 28-05 | Memorial Day |
| 2029 | 19-06 | Juneteenth |
| 2029 | 04-07 | Independence Day |
| 2029 | 03-09 | Labor Day |
| 2029 | 08-10 | Columbus Day |
| 2029 | 12-11 | Veterans Day (observed) |
| 2029 | 22-11 | Thanksgiving Day |
| 2029 | 25-12 | Christmas Day |
| 2030 | 01-01 | New Year's Day |
| 2030 | 21-01 | Martin Luther King Jr. Day |
| 2030 | 18-02 | Washington's Birthday |
| 2030 | 27-05 | Memorial Day |
| 2030 | 19-06 | Juneteenth |
| 2030 | 04-07 | Independence Day |
| 2030 | 02-09 | Labor Day |
| 2030 | 14-10 | Columbus Day |
| 2030 | 11-11 | Veterans Day |
| 2030 | 28-11 | Thanksgiving Day |
| 2030 | 25-12 | Christmas Day |

#### `Holidays - US Pacific - Public`

Centre: New York, San Francisco and Las Vegas, United States.

Recorded source format: Official OPM HTML tables and rules. Source confidence: Medium; federal employee observance rules.

Timezone: `America/Los_Angeles`. Source: [US Office of Personnel Management](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/).
Same dates as `Holidays - US Eastern - Public`. December 31, 2027
is the federal observance of New Year's Day 2028.

### Exchange closures

#### `Holidays - US Cboe Options - Exchange`

Centre: Chicago, United States.

Recorded source format: Official human-readable hours and holiday schedules. Source confidence: Medium; product scope and shortened sessions.

Timezone: `America/New_York` (the venue publishes in Eastern Time).
Source: [Cboe options hours and holidays](https://www.cboe.com/about/hours/us-options/).
Only dates with neither regular nor global trading hours. For a schedule
that monitors regular hours only, the other holidays on the Cboe page
also matter. Do not use this calendar for CME or CBOT futures: consult
the [CME Group product-specific schedules](https://www.cmegroup.com/trading-hours.html). That page returned 403 to automated requests on 2026-12-02 and was not refetched on 2026-12-11; it is a pointer, not a date source.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 03-04 | Good Friday |
| 2026 | 25-12 | Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 24-12 | Christmas Day (observed) |

#### `Holidays - US NYSE - Exchange`

Centre: New York, San Francisco and Las Vegas, United States.

Recorded source format: Official HTML calendar. Source confidence: Medium; full-day versus early closes.

Timezone: `America/New_York`. Source: [NYSE holidays and trading hours](https://www.nyse.com/trade/hours-calendars).
Applies to NYSE markets, including NYSE Arca; use it for monitoring those
markets from any office. No separate Las Vegas equities venue is listed.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 19-01 | Martin Luther King Jr. Day |
| 2026 | 16-02 | Washington's Birthday |
| 2026 | 03-04 | Good Friday |
| 2026 | 25-05 | Memorial Day |
| 2026 | 19-06 | Juneteenth |
| 2026 | 03-07 | Independence Day (observed) |
| 2026 | 07-09 | Labor Day |
| 2026 | 26-11 | Thanksgiving Day |
| 2026 | 25-12 | Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 18-01 | Martin Luther King Jr. Day |
| 2027 | 15-02 | Washington's Birthday |
| 2027 | 26-03 | Good Friday |
| 2027 | 31-05 | Memorial Day |
| 2027 | 18-06 | Juneteenth (observed) |
| 2027 | 05-07 | Independence Day (observed) |
| 2027 | 06-09 | Labor Day |
| 2027 | 25-11 | Thanksgiving Day |
| 2027 | 24-12 | Christmas Day (observed) |
| 2028 | 17-01 | Martin Luther King Jr. Day |
| 2028 | 21-02 | Washington's Birthday |
| 2028 | 14-04 | Good Friday |
| 2028 | 29-05 | Memorial Day |
| 2028 | 19-06 | Juneteenth |
| 2028 | 04-07 | Independence Day |
| 2028 | 04-09 | Labor Day |
| 2028 | 23-11 | Thanksgiving Day |
| 2028 | 25-12 | Christmas Day |

## Calendar status view

The North America include also carries an optional status type, **Layer 0 - Holidays Status - North America**, under the **Layer 0 - Holidays Status** type group. Add it to a managed entity on the Gateway's own virtual probe to see one row per calendar in this include. It uses a Gateway-SQL sampler whose table is created once from static values, so it needs no external probe, file or script.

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
