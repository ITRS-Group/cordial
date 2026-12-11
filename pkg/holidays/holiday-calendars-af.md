# Africa holiday calendars

> [!IMPORTANT]
>
> These calendars were built with AI/LLM assistance and have not been validated by humans. Verify dates and suitability before use, and review the [refresh runbook](RUNBOOK.md).

Africa sources were gathered **2026-12-11**. The package snapshot is `v2026.12.11`. South African public holidays are Medium and enabled again: the JSE client portal, which returned 403 on 2026-12-02, was read with headless Chromium on 2026-12-11. See the [overall holiday calendar guide](README.md) for date formats, coverage limits, source-confidence grades and Geneos scheduling examples.

Gateway include: `holidays.layer0.af.xml`. Under **Layer 0 - Holidays**, the **Layer 0 - Africa - Country** groups hold the named calendars.

Three calendars are encoded: South African public holidays, the Nigerian Exchange and the BRVM regional exchange. A regional grouping does not imply a shared calendar across countries, and a public holiday does not establish an exchange closure. Africa has many more jurisdictions and venues than are encoded here; [markets not encoded](#markets-not-encoded) records what was found for the others.

## Calendars

| Country or territory | Calendar |
| --- | --- |
| Côte d'Ivoire (BRVM, WAEMU) | [`Holidays - CI BRVM - Exchange`](#holidays---ci-brvm---exchange) |
| Nigeria | [`Holidays - NG NGX - Exchange`](#holidays---ng-ngx---exchange) |
| South Africa | [`Holidays - ZA - Public`](#holidays---za---public) |

## Côte d'Ivoire

### Exchange closures

#### `Holidays - CI BRVM - Exchange`

Centre: Abidjan, Côte d'Ivoire. The BRVM serves the West African Economic and Monetary Union and follows public holidays declared in Côte d'Ivoire.

Recorded source format: Official text-based PDF trading calendar. Source confidence: Medium; moon-dependent dates are marked as subject to change.

Timezone: `Africa/Abidjan`. Source: [BRVM 2026 trading calendar](https://www.brvm.org/sites/default/files/20251219_-_calendar_2026_fran_-_ang.pdf), fetched **2026-12-11**. The PDF file metadata is dated 2025-12-19. The BRVM [jours fériés page](https://www.brvm.org/fr/jours-feries) was also checked.

Only 2026 is published; no later year is available yet. The notice lists "anticipated" public holidays. Four Islamic dates marked `(*)` as subject to change are not encoded, because they were not confirmed from an announcement: 17-03-2026, 20-03-2026 (Ramadan), 27-05-2026 (Tabaski) and 26-08-2026 (Maouloud). On 2026-12-02 the BRVM web page listed 26-12-2026, which the PDF does not, so it was not encoded. On 2026-12-11 the web page lists 25-12-2026, which matches the PDF, but it labels that row "Lendemain de la Noël" (the day after Christmas) and no longer lists 26-12-2026; it also still says the calendar is for 2023. The page is inconsistent with itself, so the PDF remains the dated trading calendar.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Labour Day |
| 2026 | 14-05 | Ascension Day |
| 2026 | 25-05 | Whit Monday |
| 2026 | 07-08 | Independence Day |
| 2026 | 25-12 | Christmas Day |

## Nigeria

### Exchange closures

#### `Holidays - NG NGX - Exchange`

Centre: Lagos, Nigeria.

Recorded source format: Official human-readable exchange table. Source confidence: Medium; announcement-dependent dates.

Timezone: `Africa/Lagos`. Source: [NGX trading holidays](https://ngxgroup.com/exchange/trade/becoming-an-investor/trading-holidays/), fetched **2026-12-11**.

The page lists 2026 only and says there is no trading on those days. It also says all holidays depend on public announcements from the Federal Government of Nigeria, with changes effective on confirmation. NGX lists Boxing Day as Monday 28 December, which the Federal Government may still change. 2027 is not published; the Ministry of Interior typically announces it late in December, and replacement days for weekend holidays only a few days ahead. This is an exchange calendar, not a Nigerian public or bank holiday calendar.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 20-03 | Eidul-Fitr |
| 2026 | 23-03 | Eidul-Fitr |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Easter Monday |
| 2026 | 01-05 | Workers' Day |
| 2026 | 27-05 | Eid el-Kabir |
| 2026 | 28-05 | Eid el-Kabir |
| 2026 | 12-06 | Democracy Day |
| 2026 | 01-10 | Independence Day |
| 2026 | 25-12 | Christmas Day |
| 2026 | 28-12 | Boxing Day |

## South Africa

### Public holidays

#### `Holidays - ZA - Public`

Centre: Johannesburg, South Africa.

Recorded source format: Official human-readable government page and statute. Source confidence: Medium; the government page, the Act and the SARB notice were rescanned on 2026-12-11, and the JSE client portal, which returned 403 to curl on 2026-12-02, was read with headless Chromium. Observed-day rules and one-off declarations need review. The calendar was Low and disabled in the 2026-12-02 snapshot and is enabled again because every source behind it was rescanned.

Timezone: `Africa/Johannesburg`. Sources, fetched **2026-12-11**:

- [South African Government public holidays](https://www.gov.za/about-sa/public-holidays), which lists 2026 and 2027.

- [Public Holidays Act 36 of 1994](https://www.gov.za/documents/public-holidays-act).

- The [SARB notice](https://www.resbank.co.za/en/home/publications/publication-detail-pages/Financial-Markets/Notices/FMD-Notices/2026/public-holiday-and-non-trading-day-on-wednesday--4-november-2026) titled "Public holiday and non-trading day on Wednesday, 4 November 2026", published 2026-10-15. It states that the SARB will be closed for trading and settlement on that official public holiday.

Fixed-date holidays are annually recurring, following the Act. Good Friday, Family Day and Monday observed days are dated for the two published years. When a holiday falls on a Sunday the following Monday is also a public holiday; a Saturday holiday has no substitute. In 2027, 1 May and 25 December fall on Saturdays and 26 December on a Sunday. The government page does not list a Monday observed day for 26 December 2027; by the Act, 27 December 2027 would also be a holiday, but it is rule-derived and is not encoded until published. Later years lack their moving dates until published.

4 November 2026 was a one-off public holiday for local government elections. It is on the SARB notice but not the government page. The JSE client portal (read on 2026-12-11) shows JSE Market Notice 32826 for the same day and no other holiday notice among its 20 most recent notices, back to 25 November 2026. Other one-off declarations are not inferred.

This is a public holiday calendar, not a JSE, SARB or settlement calendar. The JSE and SARB can also close early on 24 and 31 December.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| Every year | 01-01 | New Year's Day |
| Every year | 21-03 | Human Rights Day |
| Every year | 27-04 | Freedom Day |
| Every year | 01-05 | Workers' Day |
| Every year | 16-06 | Youth Day |
| Every year | 09-08 | National Women's Day |
| Every year | 24-09 | Heritage Day |
| Every year | 16-12 | Day of Reconciliation |
| Every year | 25-12 | Christmas Day |
| Every year | 26-12 | Day of Goodwill |
| 2026 | 03-04 | Good Friday |
| 2026 | 06-04 | Family Day |
| 2026 | 10-08 | National Women's Day observed |
| 2026 | 04-11 | Local government elections (one-off) |
| 2027 | 22-03 | Human Rights Day observed |
| 2027 | 26-03 | Good Friday |
| 2027 | 29-03 | Family Day |

## Markets not encoded

These were researched on 2026-12-01 and have no calendar here. This is a coverage limit, not a statement that they have no holidays.

| Market | Reason not encoded |
| --- | --- |
| Kenya, public holidays | The [Public Holidays Act](https://www.interior.go.ke/wp-content/uploads/2026/06/36.-Public-Holidays-Act-CAP-110.pdf) PDF is a scanned image with no text layer and could not be read without OCR. Eid days are added by Gazette notice, usually about two days beforehand, so a dated calendar needs the Kenya Gazette. |
| Kenya, NSE | No official calendar found; the [NSE FAQ](https://www.nse.co.ke/faqs/) only says it closes on public holidays. |
| Morocco, Casablanca Bourse | The official [market holidays page](https://www.casablanca-bourse.com/en/market-holidays) and futures notice MAT-AV-2026-003 failed TLS certificate verification, so their content was not retrieved. Search summaries describe an official 2026 list. |
| Ghana, GSE | The [GSE events page](https://gse.com.gh/events/today/) leaves Eid dates blank and gives Republic Day as 1 or 3 July and Boxing Day as 26 or 28 December. |
| Egypt, EGX | Closures are announced individually by EGX and the cabinet, with shifted days, and no complete calendar page was found. |
| South Africa, JSE and SARB | They publish year-end schedules and per-event notices rather than an annual calendar. No 2027 notice was found. |
| Botswana, Mauritius, Namibia, Tanzania, Uganda, Zambia, Zimbabwe, Rwanda | No official dated calendar was found; only secondary sites, which disagree. |

Other African financial centres that may be worth adding when official sources are found include Nairobi, Casablanca, Cairo, Accra, Port Louis and Gaborone.

## Calendar status view

The Africa include also carries an optional status type, **Layer 0 - Holidays Status - Africa**, under the **Layer 0 - Holidays Status** type group. Add it to a managed entity on the Gateway's own virtual probe to see one row per calendar in this include. It uses a Gateway-SQL sampler whose table is created once from static values, so it needs no external probe, file or script.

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
