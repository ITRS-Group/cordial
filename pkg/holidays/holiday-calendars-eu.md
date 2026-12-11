# Europe and UK holiday calendars

> [!IMPORTANT]
>
> These calendars were built with AI/LLM assistance and have not been validated by humans. Verify dates and suitability before use, and review the [refresh runbook](RUNBOOK.md).

Snapshot **v2026.12.11**. All Europe and UK calendars were gathered or rechecked on **2026-12-11**; every source was refetched that day. The only date change is the addition of the Hesse 2027 public holidays; no other calendar changed. See the [overall holiday calendar guide](README.md) for date formats, coverage limits, source-confidence grades and Geneos scheduling examples.

Gateway include: `holidays.layer0.eu.xml`. Under **Layer 0 - Holidays**, the **Layer 0 - Europe and UK - Country** groups hold the named calendars.

Europe and UK is a geographic label, not a statement of European Union membership: the whole United Kingdom (Great Britain and Northern Ireland) is included. Calendar names use `UK` for the United Kingdom rather than the ISO code `GB`, because the calendars include Northern Ireland. Euronext Amsterdam and Paris share one named exchange calendar, documented under Netherlands and referenced from France; Brussels and Lisbon have identical full closures in 2026 and 2027, so use the same calendar for them. Dublin, Milan, Oslo and Athens differ and have their own calendars. England and Wales bank holidays match the published LSE full-day closure horizon in this snapshot, but that equivalence does not cover half-days or trade-reporting exceptions.

## Calendars

| Country or territory | Calendar |
| --- | --- |
| France | [`Holidays - FR Metropolitan - Public`](#holidays---fr-metropolitan---public) |
| Germany | [`Holidays - DE Hesse - Public`](#holidays---de-hesse---public) |
| Germany | [`Holidays - DE Xetra and Frankfurt - Exchange`](#holidays---de-xetra-and-frankfurt---exchange) |
| Greece | [`Holidays - GR Euronext Athens - Exchange`](#holidays---gr-euronext-athens---exchange) |
| Ireland | [`Holidays - IE Euronext Dublin - Exchange`](#holidays---ie-euronext-dublin---exchange) |
| Italy | [`Holidays - IT Euronext Milan - Exchange`](#holidays---it-euronext-milan---exchange) |
| Netherlands | [`Holidays - NL - Public`](#holidays---nl---public) |
| Netherlands | [`Holidays - Euronext Amsterdam and Paris - Exchange`](#holidays---euronext-amsterdam-and-paris---exchange) |
| Norway | [`Holidays - NO Euronext Oslo - Exchange`](#holidays---no-euronext-oslo---exchange) |
| United Kingdom | [`Holidays - UK England and Wales - Public`](#holidays---uk-england-and-wales---public) |
| United Kingdom | [`Holidays - UK Northern Ireland - Public`](#holidays---uk-northern-ireland---public) |
| United Kingdom | [`Holidays - UK Scotland - Public`](#holidays---uk-scotland---public) |

## France

### Public holidays

#### `Holidays - FR Metropolitan - Public`

Centre: Paris, France.

Recorded source format: Official government JSON calendar API. Source confidence: High; metropolitan jurisdiction and coverage.

Timezone: `Europe/Paris`. Source: [French government calendar API, metropolitan France](https://calendrier.api.gouv.fr/jours-feries/metropole.json).

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 08-05 | Victory Day |
| 14-07 | National Day |
| 15-08 | Assumption Day |
| 01-11 | All Saints' Day |
| 11-11 | Armistice Day |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 06-04 | Easter Monday |
| 2026 | 14-05 | Ascension Day |
| 2026 | 25-05 | Whit Monday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 06-05 | Ascension Day |
| 2027 | 17-05 | Whit Monday |
| 2028 | 17-04 | Easter Monday |
| 2028 | 25-05 | Ascension Day |
| 2028 | 05-06 | Whit Monday |
| 2029 | 02-04 | Easter Monday |
| 2029 | 10-05 | Ascension Day |
| 2029 | 21-05 | Whit Monday |
| 2030 | 22-04 | Easter Monday |
| 2030 | 30-05 | Ascension Day |
| 2030 | 10-06 | Whit Monday |
| 2031 | 14-04 | Easter Monday |
| 2031 | 22-05 | Ascension Day |
| 2031 | 02-06 | Whit Monday |

The shared [Euronext calendar](#holidays---euronext-amsterdam-and-paris---exchange)
under Netherlands also covers Paris.

## Germany

### Public holidays

#### `Holidays - DE Hesse - Public`

Centre: Frankfurt, Germany.

Recorded source format: Official HTML statutory guidance. Source confidence: Medium; date-rule interpretation.

Timezone: `Europe/Berlin`. Source: [Hesse Ministry of the Interior](https://innen.hessen.de/buerger-staat/feiertage), fetched **2026-12-11**. The page lists 2026 and 2027; the 2027 dates were added in this refresh.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 03-10 | German Unity Day |
| 25-12 | Christmas Day |
| 26-12 | Second Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 14-05 | Ascension Day |
| 2026 | 25-05 | Whit Monday |
| 2026 | 04-06 | Corpus Christi |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 06-05 | Ascension Day |
| 2027 | 17-05 | Whit Monday |
| 2027 | 27-05 | Corpus Christi |

### Exchange closures

#### `Holidays - DE Xetra and Frankfurt - Exchange`

Centre: Frankfurt, Germany.

Recorded source format: Official human-readable exchange schedule. Source confidence: Medium; venue-specific exceptions.

Timezone: `Europe/Berlin`. Source: [Deutsche Börse trading calendar](https://www.cashmarket.deutsche-boerse.com/cash-en/trading/trading-calendar-and-trading-hours).

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 24-12 | Christmas Eve |
| 25-12 | Christmas Day |
| 26-12 | Second Christmas Day |
| 31-12 | New Year's Eve |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2028 | 14-04 | Good Friday |
| 2028 | 17-04 | Easter Monday |
| 2029 | 30-03 | Good Friday |
| 2029 | 02-04 | Easter Monday |
| 2030 | 19-04 | Good Friday |
| 2030 | 22-04 | Easter Monday |
| 2031 | 11-04 | Good Friday |
| 2031 | 14-04 | Easter Monday |

## Greece

### Exchange closures

#### `Holidays - GR Euronext Athens - Exchange`

Centre: Athens, Greece.

Recorded source format: Official human-readable exchange table. Source confidence: Medium; market scope and half-day footnotes.

Timezone: `Europe/Athens`. Source: [Euronext trading hours and holidays](https://www.euronext.com/en/trading/trading-hours-holidays), fetched **2026-12-11**.

Only days marked Closed for Athens are encoded; half trading days and No TAH days are not. Only 2027 is published for Athens; the 2026 table has no Athens column, so 2026 is unverified.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2027 | 01-01 | New Year's Day |
| 2027 | 06-01 | Epiphany |
| 2027 | 15-03 | Clean Monday |
| 2027 | 25-03 | Maundy Thursday |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 30-04 | Orthodox Good Friday |
| 2027 | 03-05 | Orthodox Easter Monday / Irish May Bank Holiday |
| 2027 | 21-06 | Orthodox Whit Monday |
| 2027 | 28-10 | Oxi Day |
| 2027 | 24-12 | Christmas Eve |
| 2027 | 31-12 | New Year's Eve |

## Ireland

### Exchange closures

#### `Holidays - IE Euronext Dublin - Exchange`

Centre: Dublin, Ireland.

Recorded source format: Official human-readable exchange table. Source confidence: Medium; market scope and half-day footnotes.

Timezone: `Europe/Dublin`. Source: [Euronext trading hours and holidays](https://www.euronext.com/en/trading/trading-hours-holidays), fetched **2026-12-11**.

Only days marked Closed for Dublin are encoded; half trading days and No TAH days are not. 2026 and 2027 are published.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Labour Day |
| 2026 | 04-05 | Irish May Bank Holiday |
| 2026 | 25-12 | Christmas Day |
| 2026 | 28-12 | St Stephen's Day (substitute) |
| 2027 | 01-01 | New Year's Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 03-05 | Orthodox Easter Monday / Irish May Bank Holiday |
| 2027 | 27-12 | Christmas Day (substitute) |
| 2027 | 28-12 | St Stephen's Day (substitute) |

## Italy

### Exchange closures

#### `Holidays - IT Euronext Milan - Exchange`

Centre: Milan, Italy.

Recorded source format: Official human-readable exchange table. Source confidence: Medium; market scope and half-day footnotes.

Timezone: `Europe/Rome`. Source: [Euronext trading hours and holidays](https://www.euronext.com/en/trading/trading-hours-holidays), fetched **2026-12-11**.

Only days marked Closed for Milan are encoded; half trading days and No TAH days are not. Milan is closed on 24 and 31 December 2026, which are half trading days in 2027.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Labour Day |
| 2026 | 24-12 | Christmas Eve |
| 2026 | 25-12 | Christmas Day |
| 2026 | 31-12 | New Year's Eve |
| 2027 | 01-01 | New Year's Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |

## Netherlands

### Public holidays

#### `Holidays - NL - Public`

Centre: Amsterdam, Netherlands.

Recorded source format: Official HTML public-holiday guidance. Source confidence: Medium; dates and scope.

Timezone: `Europe/Amsterdam`. Source: [Government of the Netherlands](https://www.government.nl/documents/question-and-answer/work/public-holidays-in-the-netherlands).

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 05-05 | Liberation Day |
| 25-12 | Christmas Day |
| 26-12 | Boxing Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 03-04 | Good Friday |
| 2026 | 05-04 | Easter Sunday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 27-04 | King's Day |
| 2026 | 14-05 | Ascension Day |
| 2026 | 24-05 | Whit Sunday |
| 2026 | 25-05 | Whit Monday |
| 2027 | 26-03 | Good Friday |
| 2027 | 28-03 | Easter Sunday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 27-04 | King's Day |
| 2027 | 06-05 | Ascension Day |
| 2027 | 16-05 | Whit Sunday |
| 2027 | 17-05 | Whit Monday |

### Exchange closures

#### `Holidays - Euronext Amsterdam and Paris - Exchange`

Centre: Amsterdam, Netherlands.

Recorded source format: Official human-readable schedules linked from an HTML page. Source confidence: Medium; market scope and closure footnotes.

Timezone: `Europe/Amsterdam` (same local clock as Paris). Source:
[Euronext cash and derivatives trading calendars](https://www.euronext.com/en/trading/trading-hours-holidays).

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Labour Day |
| 2026 | 25-12 | Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |

## Norway

### Exchange closures

#### `Holidays - NO Euronext Oslo - Exchange`

Centre: Oslo, Norway.

Recorded source format: Official human-readable exchange table. Source confidence: Medium; market scope and half-day footnotes.

Timezone: `Europe/Oslo`. Source: [Euronext trading hours and holidays](https://www.euronext.com/en/trading/trading-hours-holidays), fetched **2026-12-11**.

Only days marked Closed for Oslo are encoded; half trading days and No TAH days are not. Oslo also closes on 24 and 31 December in both years.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 02-04 | Maundy Thursday |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Labour Day |
| 2026 | 14-05 | Ascension Day |
| 2026 | 25-05 | Whit Monday |
| 2026 | 24-12 | Christmas Eve |
| 2026 | 25-12 | Christmas Day |
| 2026 | 31-12 | New Year's Eve |
| 2027 | 01-01 | New Year's Day |
| 2027 | 25-03 | Maundy Thursday |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 06-05 | Ascension Day |
| 2027 | 17-05 | Whit Monday |
| 2027 | 24-12 | Christmas Eve |
| 2027 | 31-12 | New Year's Eve |

## United Kingdom

### Public holidays

#### `Holidays - UK England and Wales - Public`

Centre: London, United Kingdom.

Recorded source format: Official GOV.UK JSON feed; LSE HTML applicability cross-check. Source confidence: High for bank-holiday dates, Medium for exchange applicability.

Timezone: `Europe/London`. Source: [GOV.UK bank holiday feed](https://www.gov.uk/bank-holidays.json).

**Annually recurring:** None on a fixed date. The calendar follows the
published bank holiday dates. For example, Christmas Day is observed on
December 27 in 2027, so a yearless `25/12` would incorrectly add an
override on December 25 as well.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year’s Day |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 04-05 | Early May bank holiday |
| 2026 | 25-05 | Spring bank holiday |
| 2026 | 31-08 | Summer bank holiday |
| 2026 | 25-12 | Christmas Day |
| 2026 | 28-12 | Boxing Day (substitute day) |
| 2027 | 01-01 | New Year’s Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 03-05 | Early May bank holiday |
| 2027 | 31-05 | Spring bank holiday |
| 2027 | 30-08 | Summer bank holiday |
| 2027 | 27-12 | Christmas Day (substitute day) |
| 2027 | 28-12 | Boxing Day (substitute day) |
| 2028 | 03-01 | New Year’s Day (substitute day) |
| 2028 | 14-04 | Good Friday |
| 2028 | 17-04 | Easter Monday |
| 2028 | 01-05 | Early May bank holiday |
| 2028 | 29-05 | Spring bank holiday |
| 2028 | 28-08 | Summer bank holiday |
| 2028 | 25-12 | Christmas Day |
| 2028 | 26-12 | Boxing Day |
| 2029 | 01-01 | New Year’s Day |
| 2029 | 30-03 | Good Friday |
| 2029 | 02-04 | Easter Monday |
| 2029 | 07-05 | Early May bank holiday |
| 2029 | 28-05 | Spring bank holiday |
| 2029 | 27-08 | Summer bank holiday |
| 2029 | 25-12 | Christmas Day |
| 2029 | 26-12 | Boxing Day |

London Stock Exchange on-exchange non-trading days match this list in the
published horizon, so reuse the public calendar. The [LSE business days
table](https://www.londonstockexchange.com/en/resources/markets-products/business-days)
also specifies half-days and trade-reporting exceptions that are not encoded.

The LSE table was rechecked on 2026-12-01 for December 2026 to December 2027.

#### `Holidays - UK Northern Ireland - Public`

Centre: Belfast, United Kingdom.

Recorded source format: Official GOV.UK JSON feed. Source confidence: High for bank-holiday dates.

Timezone: `Europe/London`. Source: [GOV.UK bank holiday feed](https://www.gov.uk/bank-holidays.json), `northern-ireland` division, fetched **2026-12-11**.

**Annually recurring:** None on a fixed date. The calendar follows the published bank holiday dates, including St Patrick's Day, the Battle of the Boyne and substitute days.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year’s Day |
| 2026 | 17-03 | St Patrick’s Day |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 04-05 | Early May bank holiday |
| 2026 | 25-05 | Spring bank holiday |
| 2026 | 13-07 | Battle of the Boyne (Orangemen’s Day) (substitute day) |
| 2026 | 31-08 | Summer bank holiday |
| 2026 | 25-12 | Christmas Day |
| 2026 | 28-12 | Boxing Day (substitute day) |
| 2027 | 01-01 | New Year’s Day |
| 2027 | 17-03 | St Patrick’s Day |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Easter Monday |
| 2027 | 03-05 | Early May bank holiday |
| 2027 | 31-05 | Spring bank holiday |
| 2027 | 12-07 | Battle of the Boyne (Orangemen’s Day) |
| 2027 | 30-08 | Summer bank holiday |
| 2027 | 27-12 | Christmas Day (substitute day) |
| 2027 | 28-12 | Boxing Day (substitute day) |
| 2028 | 03-01 | New Year’s Day (substitute day) |
| 2028 | 17-03 | St Patrick’s Day |
| 2028 | 14-04 | Good Friday |
| 2028 | 17-04 | Easter Monday |
| 2028 | 01-05 | Early May bank holiday |
| 2028 | 29-05 | Spring bank holiday |
| 2028 | 12-07 | Battle of the Boyne (Orangemen’s Day) |
| 2028 | 28-08 | Summer bank holiday |
| 2028 | 25-12 | Christmas Day |
| 2028 | 26-12 | Boxing Day |
| 2029 | 01-01 | New Year’s Day |
| 2029 | 19-03 | St Patrick’s Day (substitute day) |
| 2029 | 30-03 | Good Friday |
| 2029 | 02-04 | Easter Monday |
| 2029 | 07-05 | Early May bank holiday |
| 2029 | 28-05 | Spring bank holiday |
| 2029 | 12-07 | Battle of the Boyne (Orangemen’s Day) |
| 2029 | 27-08 | Summer bank holiday |
| 2029 | 25-12 | Christmas Day |
| 2029 | 26-12 | Boxing Day |

#### `Holidays - UK Scotland - Public`

Centre: Edinburgh, United Kingdom.

Recorded source format: Official GOV.UK JSON feed. Source confidence: High for bank-holiday dates.

Timezone: `Europe/London`. Source: [GOV.UK bank holiday feed](https://www.gov.uk/bank-holidays.json), `scotland` division, fetched **2026-12-11**.

**Annually recurring:** None on a fixed date. The calendar follows the published bank holiday dates, including 2 January, St Andrew's Day and the one-off World Cup bank holiday on 15 June 2026. Scottish bank holidays differ from statutory public holidays.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year’s Day |
| 2026 | 02-01 | 2nd January |
| 2026 | 03-04 | Good Friday |
| 2026 | 04-05 | Early May bank holiday |
| 2026 | 25-05 | Spring bank holiday |
| 2026 | 15-06 | World Cup bank holiday |
| 2026 | 03-08 | Summer bank holiday |
| 2026 | 30-11 | St Andrew’s Day |
| 2026 | 25-12 | Christmas Day |
| 2026 | 28-12 | Boxing Day (substitute day) |
| 2027 | 01-01 | New Year’s Day |
| 2027 | 04-01 | 2nd January (substitute day) |
| 2027 | 26-03 | Good Friday |
| 2027 | 03-05 | Early May bank holiday |
| 2027 | 31-05 | Spring bank holiday |
| 2027 | 02-08 | Summer bank holiday |
| 2027 | 30-11 | St Andrew’s Day |
| 2027 | 27-12 | Christmas Day (substitute day) |
| 2027 | 28-12 | Boxing Day (substitute day) |
| 2028 | 03-01 | New Year’s Day (substitute day) |
| 2028 | 04-01 | 2nd January (substitute day) |
| 2028 | 14-04 | Good Friday |
| 2028 | 01-05 | Early May bank holiday |
| 2028 | 29-05 | Spring bank holiday |
| 2028 | 07-08 | Summer bank holiday |
| 2028 | 30-11 | St Andrew’s Day |
| 2028 | 25-12 | Christmas Day |
| 2028 | 26-12 | Boxing Day |
| 2029 | 01-01 | New Year’s Day |
| 2029 | 02-01 | 2nd January |
| 2029 | 30-03 | Good Friday |
| 2029 | 07-05 | Early May bank holiday |
| 2029 | 28-05 | Spring bank holiday |
| 2029 | 06-08 | Summer bank holiday |
| 2029 | 30-11 | St Andrew’s Day |
| 2029 | 25-12 | Christmas Day |
| 2029 | 26-12 | Boxing Day |

## Calendar status view

The Europe and UK include also carries an optional status type, **Layer 0 - Holidays Status - Europe and UK**, under the **Layer 0 - Holidays Status** type group. Add it to a managed entity on the Gateway's own virtual probe to see one row per calendar in this include. It uses a Gateway-SQL sampler whose table is created once from static values, so it needs no external probe, file or script.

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
