# Asia (excluding India) holiday calendars

> [!IMPORTANT]
>
> These calendars were built with AI/LLM assistance and have not been validated by humans. Verify dates and suitability before use, and review the [refresh runbook](RUNBOOK.md).

Snapshot v2026.12.11; every Asia source was rescanned on **2026-12-11** except Malaysia, whose live official source was unreachable, so Malaysia remains gathered on 2026-11-20, and the Philippine Official Gazette, which returned a Cloudflare challenge (both calendars are Low and disabled). No Asian dates changed in this refresh. Indonesia's 2027 decree PDF is image-only; its annex was decoded and read visually again and matches both Indonesian calendars (Medium); the IDX calendar is blocked and is not used. South Korea is still Low and disabled (the 2026 local election day rests on a secondary calendar), although its regulation and KASI lunar dates were read. Calendars that could not be fully rescanned are Low and disabled, which is why the snapshot version could still advance. See the [overall holiday calendar guide](README.md) for date formats, coverage limits, source-confidence grades and Geneos scheduling examples.

Gateway include: `holidays.layer0.as.xml`. Under **Layer 0 - Holidays**, the **Layer 0 - Asia - Country** groups hold the named calendars.

India is documented separately under IN. China currently has only an SSE exchange calendar, not a public-holiday calendar. Hong Kong and Macao retain their own published calendars. Indonesia's collective leave is separate from national public holidays and does not establish IDX trading closures. Each calendar retains its local timezone and source-specific limits.

## Calendars

| Country or territory | Calendar |
| --- | --- |
| China | [`Holidays - CN SSE - Exchange`](#holidays---cn-sse---exchange) |
| Hong Kong | [`Holidays - HK - Public`](#holidays---hk---public) |
| Indonesia | [`Holidays - ID - Public`](#holidays---id---public) |
| Indonesia | [`Holidays - ID - Collective Leave`](#holidays---id---collective-leave) |
| Japan | [`Holidays - JP - Public`](#holidays---jp---public) |
| Japan | [`Holidays - JP JPX Cash - Exchange`](#holidays---jp-jpx-cash---exchange) |
| Macao | [`Holidays - MO - Public`](#holidays---mo---public) |
| Malaysia | [`Holidays - MY Kuala Lumpur - Public`](#holidays---my-kuala-lumpur---public) |
| Philippines | [`Holidays - PH - Public`](#holidays---ph---public) |
| Singapore | [`Holidays - SG - Public`](#holidays---sg---public) |
| South Korea | [`Holidays - KR - Public`](#holidays---kr---public) |
| Taiwan | [`Holidays - TW Government - Public`](#holidays---tw-government---public) |
| Taiwan | [`Holidays - TW TWSE - Exchange`](#holidays---tw-twse---exchange) |

## China

### Exchange closures

#### `Holidays - CN SSE - Exchange`

Centre: Shanghai, mainland China.

Gathered **2026-12-11**; all sources rescanned, no date changes.

Recorded source format: Official human-readable closure notices. Source confidence: Low; every date held is in the past and the 2027 schedule is not yet published.

**Disabled by default:** This calendar has no current or future dates, so
using it would apply no closures. To use it, copy the active time into your own
writable Gateway setup or site include. Check that it is suitable for your use,
add the dates from the exchange's current notice, and enable only the reviewed
local copy, not the distributed calendar. The release that adds the 2027
schedule re-enables it. The SSE normally publishes the next year's schedule in
December.

Timezone: `Asia/Shanghai`. Source: [Shanghai Stock Exchange closure notices](https://www.sse.com.cn/disclosure/dealinstruc/closed/).
The table follows holiday closure ranges, not additional ordinary
weekends. It is not a public work calendar; government make-up workdays
and Stock Connect sessions follow different rules.

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year holiday |
| 2026 | 01-02 | New Year holiday |
| 2026 | 01-03 | New Year holiday |
| 2026 | 02-15 | Spring Festival |
| 2026 | 02-16 | Spring Festival |
| 2026 | 02-17 | Spring Festival |
| 2026 | 02-18 | Spring Festival |
| 2026 | 02-19 | Spring Festival |
| 2026 | 02-20 | Spring Festival |
| 2026 | 02-21 | Spring Festival |
| 2026 | 02-22 | Spring Festival |
| 2026 | 02-23 | Spring Festival |
| 2026 | 04-04 | Qingming Festival |
| 2026 | 04-05 | Qingming Festival |
| 2026 | 04-06 | Qingming Festival |
| 2026 | 05-01 | Labour Day holiday |
| 2026 | 05-02 | Labour Day holiday |
| 2026 | 05-03 | Labour Day holiday |
| 2026 | 05-04 | Labour Day holiday |
| 2026 | 05-05 | Labour Day holiday |
| 2026 | 06-19 | Dragon Boat Festival |
| 2026 | 06-20 | Dragon Boat Festival |
| 2026 | 06-21 | Dragon Boat Festival |
| 2026 | 09-25 | Mid-Autumn Festival |
| 2026 | 09-26 | Mid-Autumn Festival |
| 2026 | 09-27 | Mid-Autumn Festival |
| 2026 | 10-01 | National Day holiday |
| 2026 | 10-02 | National Day holiday |
| 2026 | 10-03 | National Day holiday |
| 2026 | 10-04 | National Day holiday |
| 2026 | 10-05 | National Day holiday |
| 2026 | 10-06 | National Day holiday |
| 2026 | 10-07 | National Day holiday |

## Hong Kong

### Public holidays

#### `Holidays - HK - Public`

Centre: Hong Kong.

Gathered **2026-12-11**; all sources rescanned, no date changes.

Recorded source format: Official annual HTML tables. Source confidence: Medium; substitute-day notes.

Timezone: `Asia/Hong_Kong`. Sources: [GovHK 2026](https://www.gov.hk/en/about/abouthk/holiday/2026.htm)
and [GovHK 2027](https://www.gov.hk/en/about/abouthk/holiday/2027.htm).
Gazetted general holidays, excluding the ordinary Sunday recurrence.

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | New Year's Day |
| 2026 | 02-17 | Lunar New Year |
| 2026 | 02-18 | Lunar New Year |
| 2026 | 02-19 | Lunar New Year |
| 2026 | 04-03 | Good Friday |
| 2026 | 04-04 | Easter Saturday |
| 2026 | 04-06 | Easter Monday |
| 2026 | 04-07 | Ching Ming Festival (substitute) |
| 2026 | 05-01 | Labour Day |
| 2026 | 05-25 | Buddha's Birthday (substitute) |
| 2026 | 06-19 | Tuen Ng Festival |
| 2026 | 07-01 | Hong Kong SAR Establishment Day |
| 2026 | 09-26 | Day following Mid-Autumn Festival |
| 2026 | 10-01 | National Day |
| 2026 | 10-19 | Chung Yeung Festival (substitute) |
| 2026 | 12-25 | Christmas Day |
| 2026 | 12-26 | First weekday after Christmas Day |
| 2027 | 01-01 | New Year's Day |
| 2027 | 02-06 | Lunar New Year (including substitute day) |
| 2027 | 02-08 | Lunar New Year (including substitute day) |
| 2027 | 02-09 | Lunar New Year (including substitute day) |
| 2027 | 03-26 | Good Friday |
| 2027 | 03-27 | Easter Saturday |
| 2027 | 03-29 | Easter Monday |
| 2027 | 04-05 | Ching Ming Festival |
| 2027 | 05-01 | Labour Day |
| 2027 | 05-13 | Buddha's Birthday |
| 2027 | 06-09 | Tuen Ng Festival |
| 2027 | 07-01 | Hong Kong SAR Establishment Day |
| 2027 | 09-16 | Day following Mid-Autumn Festival |
| 2027 | 10-01 | National Day |
| 2027 | 10-08 | Chung Yeung Festival |
| 2027 | 12-25 | Christmas Day |
| 2027 | 12-27 | First weekday after Christmas Day |

## Indonesia

Timezone: `Asia/Jakarta`. Sources for both calendars: Kemenko PMK's
[2026 announcement](https://www.kemenkopmk.go.id/pemerintah-tetapkan-17-hari-libur-nasional-dan-8-hari-cuti-bersama-tahun-2026)
and the 2027 [joint decree of the Ministers of Religion, Manpower and Administrative Reform](https://www.kemenkopmk.go.id/sites/default/files/pengumuman/2026-09/SKB%20Libur%20Nasional%20dan%20Cuti%20Bersama%20Tahun%202027.pdf)
(Nomor 1205, 3 and 2 of 2026, signed 15 September 2026; see the
[decree page](https://www.kemenkopmk.go.id/surat-keputusan-bersama-menteri-agama-menteri-ketenagakerjaan-dan-menteri-pan-rb-tentang-hari-libur)).

The 2027 decree is an image-only PDF with no text layer. On 2026-12-01 its pages
were extracted and read visually, and the annex lists were compared with an
independent secondary date table. They agree except that the decree lists
11 March 2027 (the second day of Idul Fitri) as a national holiday, so it is a
public holiday here and not collective leave. The decree says the dates of
1 Ramadan, Idul Fitri and Idul Adha are set by a decision of the Minister of
Religion, so the Idul Fitri and Idul Adha dates and the adjacent leave days can
still change. Both calendars were promoted from Low to Medium and enabled on
this evidence.

The [Indonesia Stock Exchange (IDX) trading calendar](https://www.idx.co.id/id/data-pasar/kalender-bursa/)
could not be verified (idx.co.id returned 403 on 2026-12-01) and is not used for
these dates. Neither calendar is a substitute for the IDX schedule.

### Public holidays

#### `Holidays - ID - Public`

Centre: Jakarta, Indonesia.

Gathered **2026-12-11**; the 2026 announcement and the 2027 decree were read.

Recorded source format: Official 2026 HTML announcement and the official 2027 joint decree (image-only PDF, read visually and corroborated). Source confidence: Medium; Idul Fitri and Idul Adha dates can change by ministerial decision; not an IDX calendar.

National public holidays only; excludes collective leave and trading closures.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | International Labour Day |
| 01-06 | Pancasila Day |
| 17-08 | Independence Day |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 16-01 | Isra Mi'raj |
| 2026 | 17-02 | Chinese New Year |
| 2026 | 19-03 | Nyepi (Balinese New Year) |
| 2026 | 21-03 | Idul Fitri |
| 2026 | 22-03 | Idul Fitri (second day) |
| 2026 | 03-04 | Good Friday |
| 2026 | 05-04 | Easter Sunday |
| 2026 | 14-05 | Ascension Day |
| 2026 | 27-05 | Idul Adha |
| 2026 | 31-05 | Waisak Day |
| 2026 | 16-06 | Islamic New Year |
| 2026 | 25-08 | Prophet Muhammad's Birthday |
| 2027 | 05-01 | Isra Mi'raj |
| 2027 | 06-02 | Chinese New Year |
| 2027 | 08-03 | Nyepi (Balinese New Year) |
| 2027 | 10-03 | Idul Fitri |
| 2027 | 11-03 | Idul Fitri (second day) |
| 2027 | 26-03 | Good Friday |
| 2027 | 28-03 | Easter Sunday |
| 2027 | 06-05 | Ascension Day |
| 2027 | 17-05 | Idul Adha |
| 2027 | 20-05 | Waisak Day |
| 2027 | 06-06 | Islamic New Year |
| 2027 | 15-08 | Prophet Muhammad's Birthday |
| 2027 | 26-12 | Isra Mi'raj |

### Collective leave

#### `Holidays - ID - Collective Leave`

Centre: Jakarta, Indonesia.

Gathered **2026-12-11**; the 2026 announcement and the 2027 decree were read.

Recorded source format: Official 2026 HTML announcement and the official 2027 joint decree (image-only PDF, read visually and corroborated). Source confidence: Medium; Idul Fitri and Idul Adha leave days can change by ministerial decision; collective leave is distinct.

Collective leave (*cuti bersama*) is opt-in. Reference this calendar in
addition to `Holidays - ID - Public` only if these leave days apply to your
organisation. No annually recurring dates.

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 16-02 | Chinese New Year collective leave |
| 2026 | 18-03 | Nyepi collective leave |
| 2026 | 20-03 | Idul Fitri collective leave |
| 2026 | 23-03 | Idul Fitri collective leave |
| 2026 | 24-03 | Idul Fitri collective leave |
| 2026 | 15-05 | Ascension Day collective leave |
| 2026 | 28-05 | Idul Adha collective leave |
| 2026 | 24-12 | Christmas collective leave |
| 2027 | 05-02 | Chinese New Year collective leave |
| 2027 | 09-03 | Idul Fitri collective leave |
| 2027 | 12-03 | Idul Fitri collective leave |
| 2027 | 15-03 | Idul Fitri collective leave |
| 2027 | 25-03 | Good Friday collective leave |
| 2027 | 18-05 | Idul Adha collective leave |
| 2027 | 19-05 | Waisak Day collective leave |
| 2027 | 24-12 | Christmas collective leave |

## Japan

### Public holidays

#### `Holidays - JP - Public`

Centre: Tokyo, Japan.

Gathered **2026-12-11**; all sources rescanned, no date changes.

Recorded source format: Official Cabinet Office CSV. Source confidence: High; encoding and published horizon.

Timezone: `Asia/Tokyo`. Source: [Japan Cabinet Office official holiday CSV](https://www8.cao.go.jp/chosei/shukujitsu/syukujitsu.csv).

**Annually recurring**

| Date (MM-DD) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 02-11 | National Foundation Day |
| 02-23 | Emperor's Birthday |
| 04-29 | Showa Day |
| 05-03 | Constitution Memorial Day |
| 05-04 | Greenery Day |
| 05-05 | Children's Day |
| 08-11 | Mountain Day |
| 11-03 | Culture Day |
| 11-23 | Labor Thanksgiving Day |

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-12 | Coming of Age Day |
| 2026 | 03-20 | Vernal Equinox |
| 2026 | 05-06 | Constitution Memorial Day (observed) |
| 2026 | 07-20 | Marine Day |
| 2026 | 09-21 | Respect for the Aged Day |
| 2026 | 09-22 | Holiday between national holidays |
| 2026 | 09-23 | Autumnal Equinox |
| 2026 | 10-12 | Sports Day |
| 2027 | 01-11 | Coming of Age Day |
| 2027 | 03-21 | Vernal Equinox |
| 2027 | 03-22 | Vernal Equinox (observed) |
| 2027 | 07-19 | Marine Day |
| 2027 | 09-20 | Respect for the Aged Day |
| 2027 | 09-23 | Autumnal Equinox |
| 2027 | 10-11 | Sports Day |

### Exchange closures

#### `Holidays - JP JPX Cash - Exchange`

Centre: Tokyo, Japan.

Gathered **2026-12-11**; all sources rescanned, no date changes.

Recorded source format: Official HTML calendar. Source confidence: Medium; cash-market scope.

Timezone: `Asia/Tokyo`. Source: [Japan Exchange Group market holidays](https://www.jpx.co.jp/english/corporate/about-jpx/calendar/index.html).
All dates from `Holidays - JP - Public` plus the recurring dates below. The exchange
active time includes both sets; no second reference is needed. Derivatives
holiday and overnight sessions are out of scope.

**Annually recurring**

| Date (MM-DD) | Holiday / closure |
| --- | --- |
| 01-02 | JPX market holiday |
| 01-03 | JPX market holiday |
| 12-31 | JPX market holiday |

## Macao

### Public holidays

#### `Holidays - MO - Public`

Centre: Macao.

Gathered **2026-12-11**; all sources rescanned, no date changes.

Recorded source format: Official annual HTML tables. Source confidence: Medium; compensatory rest-day interpretation.

Timezone: `Asia/Macau`. Sources: [Macao SAR 2026](https://www.gov.mo/en/public-holidays/year-2026/)
and [Macao SAR 2027](https://www.gov.mo/en/public-holidays/year-2027/).
Includes full-day civil-service compensatory rest days. This is not the
private-sector obligatory-holidays subset. No local equities calendar is
provided; do not substitute HKEX without checking the market monitored.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 01-10 | National Day |
| 02-10 | Day following National Day |
| 02-11 | All Souls' Day |
| 08-12 | Immaculate Conception |
| 20-12 | Macao SAR Establishment Day |
| 24-12 | Christmas Eve |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 17-02 | Lunar New Year |
| 2026 | 18-02 | Lunar New Year |
| 2026 | 19-02 | Lunar New Year |
| 2026 | 03-04 | Good Friday |
| 2026 | 04-04 | Easter Saturday |
| 2026 | 05-04 | Cheng Ming Festival |
| 2026 | 06-04 | Compensatory rest day for Easter Saturday |
| 2026 | 07-04 | Compensatory rest day for Cheng Ming |
| 2026 | 24-05 | Buddha's Birthday |
| 2026 | 25-05 | Compensatory rest day for Buddha's Birthday |
| 2026 | 19-06 | Tung Ng Festival |
| 2026 | 26-09 | Day following Mid-Autumn Festival |
| 2026 | 28-09 | Compensatory rest day for Mid-Autumn holiday |
| 2026 | 18-10 | Chong Yeung Festival |
| 2026 | 19-10 | Compensatory rest day for Chong Yeung |
| 2026 | 21-12 | Compensatory rest day for SAR Establishment Day |
| 2026 | 22-12 | Winter Solstice |
| 2027 | 06-02 | Lunar New Year |
| 2027 | 07-02 | Lunar New Year |
| 2027 | 08-02 | Lunar New Year |
| 2027 | 09-02 | Compensatory rest day for Lunar New Year |
| 2027 | 10-02 | Compensatory rest day for Lunar New Year |
| 2027 | 26-03 | Good Friday |
| 2027 | 27-03 | Easter Saturday |
| 2027 | 29-03 | Compensatory rest day for Easter Saturday |
| 2027 | 05-04 | Cheng Ming Festival |
| 2027 | 03-05 | Compensatory rest day for Labour Day |
| 2027 | 13-05 | Buddha's Birthday |
| 2027 | 09-06 | Tung Ng Festival |
| 2027 | 16-09 | Day following Mid-Autumn Festival |
| 2027 | 04-10 | Compensatory rest day for second National Day holiday |
| 2027 | 08-10 | Chong Yeung Festival |
| 2027 | 22-12 | Winter Solstice |
| 2027 | 27-12 | Compensatory rest day for Christmas Day |

## Malaysia

### Public holidays

#### `Holidays - MY Kuala Lumpur - Public`

Centre: Kuala Lumpur, Malaysia.

Gathered **2026-11-20** (unchanged). On 2026-12-01, 2026-12-02 and again on 2026-12-11 the live Cabinet Division
host timed out; the secondary table was rechecked and an archived copy of the
official PDF was read (see below), so the snapshot date was not advanced.

Recorded source format: Secondary HTML table; official PDF read only from an archived copy. Source confidence: Low; estimated 2027 dates excluded.

**Disabled by default:** To use this calendar, copy the active time into your
own writable Gateway setup or site include. Check that it is suitable for your
use, edit the dates manually if required, and enable only the reviewed local
copy, not the distributed calendar.

Timezone: `Asia/Kuala_Lumpur`. Covers federal and Federal Territory public
holidays applicable in Kuala Lumpur, not Selangor or other Malaysian states.
The [Cabinet Division's 2026 schedule](https://www.kabinet.gov.my/storage/2025/08/HKA-2026.pdf)
could not be fetched live on 2026-12-01, 2026-12-02 or 2026-12-11 (connection timeout). The
Wayback Machine's snapshot of 2026-01-16 is a text-based PDF that lists every
federal 2026 date below, except 20 March (not listed) and with 21 and 22 March
for Hari Raya Puasa; Hari Raya Puasa, Hari Raya Qurban and Deepavali are marked
subject to change. The 20 March additional holiday rests on news reports of
the Prime Minister's announcement of 15 March, not an official notice. The
dated entries use the
[Kuala Lumpur 2026 listing](https://publicholidays.com.my/kuala-lumpur/),
which links to that schedule and includes subsequent observances. The
listing labels its 2027 dates as estimates; they are not included.
In 2026 Thaipusam fell on Federal Territory Day (1 February), so the
nominal date has one override and the two substitute dates are listed below.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-02 | Federal Territory Day |
| 01-05 | Labour Day |
| 31-08 | National Day (Merdeka Day) |
| 16-09 | Malaysia Day |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 02-02 | Thaipusam (substitute holiday) |
| 2026 | 03-02 | Federal Territory Day (substitute holiday) |
| 2026 | 17-02 | Chinese New Year |
| 2026 | 18-02 | Chinese New Year (second day) |
| 2026 | 07-03 | Nuzul Al-Quran |
| 2026 | 20-03 | Hari Raya Aidilfitri (additional holiday) |
| 2026 | 21-03 | Hari Raya Aidilfitri |
| 2026 | 22-03 | Hari Raya Aidilfitri (second day) |
| 2026 | 23-03 | Hari Raya Aidilfitri (substitute holiday) |
| 2026 | 27-05 | Hari Raya Haji |
| 2026 | 31-05 | Wesak Day |
| 2026 | 01-06 | Agong's Birthday |
| 2026 | 02-06 | Wesak Day (substitute holiday) |
| 2026 | 17-06 | Awal Muharram |
| 2026 | 25-08 | Prophet Muhammad's Birthday |
| 2026 | 08-11 | Deepavali |
| 2026 | 09-11 | Deepavali (substitute holiday) |

The [Bursa Malaysia](https://www.bursamalaysia.com/) calendar is not
included: a full-year cash-market closure list could not be verified.

## Philippines

### Public holidays

#### `Holidays - PH - Public`

Centre: Manila, Philippines.

Gathered **2026-12-11**; all four proclamations rescanned, no date changes. The
Official Gazette returned a Cloudflare challenge to curl and to headless
Chromium, so the calendar stays Low. A
16-18 November 2026 proclamation covers the National Capital Region only and is
excluded.

Recorded source format: LawPhil HTML reproductions of proclamations and legislation. Source confidence: Low; working-day exceptions and separate Eid proclamations.

**Disabled by default:** To use this calendar, copy the active time into your
own writable Gateway setup or site include. Check that it is suitable for your
use, edit the dates manually if required, and enable only the reviewed local
copy, not the distributed calendar.

Timezone: `Asia/Manila`. Covers nationwide regular holidays and special
non-working days, not Manila city-only proclamations or PSE closures.
Sources: presidential proclamations (LawPhil copies)
[1006 for 2026](https://lawphil.net/executive/proc/proc2025/proc_1006_2025.html),
[1189 for Eid'l Fitr](https://lawphil.net/executive/proc/proc2026/proc_1189_2026.html),
[1264 for Eid'l Adha](https://lawphil.net/executive/proc/proc2026/proc_1264_2026.html)
and [1427 for 2027](https://lawphil.net/executive/proc/proc2026/proc_1427_2026.html).
EDSA People Power Revolution Anniversary is a special **working** day in
both years. The 2027 Eid dates are not included pending separate proclamations.
Holidays that can move to a nearby weekday under [Republic Act 9492](https://lawphil.net/statutes/repacts/ra2007/ra_9492_2007.html)
use the dates in the proclamations rather than annual overrides.

**Annually recurring**

| Date (MM-DD) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 11-01 | All Saints' Day |
| 12-08 | Feast of the Immaculate Conception |
| 12-25 | Christmas Day |
| 12-31 | Last Day of the Year |

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 02-17 | Chinese New Year |
| 2026 | 03-20 | Eid'l Fitr |
| 2026 | 04-02 | Maundy Thursday |
| 2026 | 04-03 | Good Friday |
| 2026 | 04-04 | Black Saturday |
| 2026 | 04-09 | Day of Valor (Araw ng Kagitingan) |
| 2026 | 05-01 | Labor Day |
| 2026 | 05-27 | Eid'l Adha |
| 2026 | 06-12 | Independence Day |
| 2026 | 08-21 | Ninoy Aquino Day |
| 2026 | 08-31 | National Heroes Day |
| 2026 | 11-02 | All Souls' Day |
| 2026 | 11-30 | Bonifacio Day |
| 2026 | 12-24 | Christmas Eve |
| 2026 | 12-30 | Rizal Day |
| 2027 | 02-06 | Chinese New Year |
| 2027 | 03-25 | Maundy Thursday |
| 2027 | 03-26 | Good Friday |
| 2027 | 03-27 | Black Saturday |
| 2027 | 04-09 | Day of Valor (Araw ng Kagitingan) |
| 2027 | 05-01 | Labor Day |
| 2027 | 06-12 | Independence Day |
| 2027 | 08-21 | Ninoy Aquino Day |
| 2027 | 08-30 | National Heroes Day |
| 2027 | 11-02 | All Souls' Day |
| 2027 | 11-30 | Bonifacio Day |
| 2027 | 12-24 | Christmas Eve |
| 2027 | 12-30 | Rizal Day |

The [Philippine Stock Exchange (PSE)](https://www.pse.com.ph/) calendar is
not included: a full-year cash-market closure list could not be verified.

## Singapore

### Public holidays

#### `Holidays - SG - Public`

Centre: Singapore.

Gathered **2026-12-11**; MOM page (last updated 19 June 2026) rescanned, no date changes. It lists 2025 to 2027.

Recorded source format: Official HTML calendar. Source confidence: Medium; Sunday observances and date amendments.

Timezone: `Asia/Singapore`. Source: [Ministry of Manpower public holidays](https://www.mom.gov.sg/employment-practices/public-holidays).
Includes the published Monday observances for a Sunday rest day.

**Annually recurring**

| Date (DD-MM) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 01-05 | Labour Day |
| 09-08 | National Day |
| 25-12 | Christmas Day |

| Year | Date (DD-MM) | Holiday / closure |
| --- | --- | --- |
| 2026 | 17-02 | Chinese New Year |
| 2026 | 18-02 | Chinese New Year |
| 2026 | 21-03 | Hari Raya Puasa |
| 2026 | 03-04 | Good Friday |
| 2026 | 27-05 | Hari Raya Haji |
| 2026 | 31-05 | Vesak Day |
| 2026 | 01-06 | Vesak Day (observed) |
| 2026 | 10-08 | National Day (observed) |
| 2026 | 08-11 | Deepavali |
| 2026 | 09-11 | Deepavali (observed) |
| 2027 | 06-02 | Chinese New Year |
| 2027 | 07-02 | Chinese New Year |
| 2027 | 08-02 | Chinese New Year (observed) |
| 2027 | 10-03 | Hari Raya Puasa |
| 2027 | 26-03 | Good Friday |
| 2027 | 17-05 | Hari Raya Haji |
| 2027 | 20-05 | Vesak Day |
| 2027 | 28-10 | Deepavali |

## South Korea

### Public holidays

#### `Holidays - KR - Public`

Centre: Seoul, South Korea.

Gathered **2026-12-11**; regulation and secondary calendar rescanned. The
regulation (Presidential Decree 36290, in force 11 May 2026) lists Labour Day
(1 May) as an annual holiday, so it is now annual. 2027 entries are new: they
apply the Article 3 substitute rules to lunar dates from the timeanddate.com
2027 page (Seollal 7 February in Korea time, Buddha's Birthday 13 May, Chuseok
15 September). On 2026-12-11 the KASI solar-lunar conversion page confirmed
those lunar dates and the 2026 ones (17 February, 24 May, 25 September), and the
regulation was read again with headless Chromium (unchanged). The 2026 local
election day (3 June) still rests on the secondary calendar. 2028 is not
encoded.

Recorded source format: Official HTML regulation, official KASI lunar-date page and secondary dated calendar. Source confidence: Low; movable holidays, substitute rules and the secondary election date.

**Disabled by default:** To use this calendar, copy the active time into your
own writable Gateway setup or site include. Check that it is suitable for your
use, edit the dates manually if required, and enable only the reviewed local
copy, not the distributed calendar.

Timezone: `Asia/Seoul`. Sources: [Korean government public holiday regulation](https://www.law.go.kr/법령/관공서의공휴일에관한규정)
dated calendars for [2026](https://www.timeanddate.com/holidays/south-korea/2026)
and [2027](https://www.timeanddate.com/holidays/south-korea/2027), and the
[KASI solar-lunar calendar](https://astro.kasi.re.kr/life/pageView/5).
Includes the 2026 local elections. No separate Korea Exchange schedule
has been verified.

**Annually recurring**

| Date (MM-DD) | Holiday / closure |
| --- | --- |
| 01-01 | New Year's Day |
| 03-01 | Independence Movement Day |
| 05-01 | Labour Day |
| 05-05 | Children's Day |
| 06-06 | Memorial Day |
| 07-17 | Constitution Day |
| 08-15 | Liberation Day |
| 10-03 | National Foundation Day |
| 10-09 | Hangeul Day |
| 12-25 | Christmas Day |

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 02-16 | Seollal holiday |
| 2026 | 02-17 | Seollal holiday |
| 2026 | 02-18 | Seollal holiday |
| 2026 | 03-02 | Independence Movement Day (observed) |
| 2026 | 05-24 | Buddha's Birthday |
| 2026 | 05-25 | Buddha's Birthday (observed) |
| 2026 | 06-03 | Local Election Day |
| 2026 | 08-17 | Liberation Day (observed) |
| 2026 | 09-24 | Chuseok holiday |
| 2026 | 09-25 | Chuseok holiday |
| 2026 | 09-26 | Chuseok holiday |
| 2026 | 10-05 | National Foundation Day (observed) |
| 2027 | 02-08 | Seollal holiday |
| 2027 | 02-09 | Seollal holiday (observed) |
| 2027 | 05-03 | Labour Day (observed) |
| 2027 | 05-13 | Buddha's Birthday |
| 2027 | 07-19 | Constitution Day (observed) |
| 2027 | 08-16 | Liberation Day (observed) |
| 2027 | 09-14 | Chuseok holiday |
| 2027 | 09-15 | Chuseok holiday |
| 2027 | 09-16 | Chuseok holiday |
| 2027 | 10-04 | National Foundation Day (observed) |
| 2027 | 10-11 | Hangeul Day (observed) |
| 2027 | 12-27 | Christmas Day (observed) |

## Taiwan

### Public holidays

#### `Holidays - TW Government - Public`

Centre: Taipei, Taiwan.

Gathered **2026-12-11**; the 115 (2026) and 116 (2027) DGPA CSV files were rescanned and match, no date changes. The 117 (2028) file is not yet published.

Recorded source format: Official DGPA CSV resources linked from the data catalogue. Source confidence: High; distinguish named holidays, weekends and adjusted workdays.

Timezone: `Asia/Taipei`. Source: [Directorate-General of Personnel Administration government work calendar](https://data.gov.tw/en/datasets/14718).
Includes named holidays and adjustments, not ordinary unnamed weekends.

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2026 | 01-01 | Founding Day / New Year's Day |
| 2026 | 02-15 | Lunar New Year holiday |
| 2026 | 02-16 | Lunar New Year holiday |
| 2026 | 02-17 | Lunar New Year holiday |
| 2026 | 02-18 | Lunar New Year holiday |
| 2026 | 02-19 | Lunar New Year holiday |
| 2026 | 02-20 | Substitute holiday |
| 2026 | 02-27 | Substitute holiday |
| 2026 | 02-28 | Peace Memorial Day |
| 2026 | 04-03 | Substitute holiday |
| 2026 | 04-04 | Children's Day |
| 2026 | 04-05 | Tomb-Sweeping Day |
| 2026 | 04-06 | Substitute holiday |
| 2026 | 05-01 | Labour Day |
| 2026 | 06-19 | Dragon Boat Festival |
| 2026 | 09-25 | Mid-Autumn Festival |
| 2026 | 09-28 | Teachers' Day |
| 2026 | 10-09 | Substitute holiday |
| 2026 | 10-10 | National Day |
| 2026 | 10-25 | Taiwan Restoration Day |
| 2026 | 10-26 | Substitute holiday |
| 2026 | 12-25 | Constitution Day |
| 2027 | 01-01 | Founding Day / New Year's Day |
| 2027 | 02-04 | Lunar New Year holiday |
| 2027 | 02-05 | Lunar New Year holiday |
| 2027 | 02-06 | Lunar New Year holiday |
| 2027 | 02-07 | Lunar New Year holiday |
| 2027 | 02-08 | Lunar New Year holiday |
| 2027 | 02-09 | Substitute holiday |
| 2027 | 02-10 | Substitute holiday |
| 2027 | 02-28 | Peace Memorial Day |
| 2027 | 03-01 | Substitute holiday |
| 2027 | 04-04 | Children's Day |
| 2027 | 04-05 | Tomb-Sweeping Day |
| 2027 | 04-06 | Substitute holiday |
| 2027 | 04-30 | Substitute holiday |
| 2027 | 05-01 | Labour Day |
| 2027 | 06-09 | Dragon Boat Festival |
| 2027 | 09-15 | Mid-Autumn Festival |
| 2027 | 09-28 | Teachers' Day |
| 2027 | 10-10 | National Day |
| 2027 | 10-11 | Substitute holiday |
| 2027 | 10-25 | Taiwan Restoration Day |
| 2027 | 12-24 | Substitute holiday |
| 2027 | 12-25 | Constitution Day |
| 2027 | 12-31 | Substitute holiday |

### Exchange closures

#### `Holidays - TW TWSE - Exchange`

Centre: Taipei, Taiwan.

Gathered **2026-12-11**; the 2027 schedule was rescanned, no date changes. The `queryYear` parameter was observed to be ignored on 2026-12-02 (queryYear=2026 and 2028 both returned the 2027 schedule); `date=YYYY0101` selects the year (2026 returned 2026, 2028 returned no data).

Recorded source format: Official JSON holiday schedule. Source confidence: High; interpret trading versus clearing/settlement notes.

Timezone: `Asia/Taipei`. Source: [Taiwan Stock Exchange holiday schedule](https://www.twse.com.tw/rwd/en/holidaySchedule/holidaySchedule?date=20270101&response=json).
February 2 and 3 are closed for trading even though clearing and
settlement remain open.

| Year | Date (MM-DD) | Holiday / closure |
| --- | --- | --- |
| 2027 | 01-01 | Founding Day / New Year's Day |
| 2027 | 02-02 | No trading; clearing and settlement only |
| 2027 | 02-03 | No trading; clearing and settlement only |
| 2027 | 02-04 | Lunar New Year holiday |
| 2027 | 02-05 | Lunar New Year holiday |
| 2027 | 02-06 | Lunar New Year holiday |
| 2027 | 02-07 | Lunar New Year holiday |
| 2027 | 02-08 | Lunar New Year holiday |
| 2027 | 02-09 | Substitute holiday |
| 2027 | 02-10 | Substitute holiday |
| 2027 | 02-28 | Peace Memorial Day |
| 2027 | 03-01 | Substitute holiday |
| 2027 | 04-04 | Children's Day |
| 2027 | 04-05 | Tomb-Sweeping Day |
| 2027 | 04-06 | Substitute holiday |
| 2027 | 04-30 | Substitute holiday |
| 2027 | 05-01 | Labour Day |
| 2027 | 06-09 | Dragon Boat Festival |
| 2027 | 09-15 | Mid-Autumn Festival |
| 2027 | 09-28 | Teachers' Day |
| 2027 | 10-10 | National Day |
| 2027 | 10-11 | Substitute holiday |
| 2027 | 10-25 | Taiwan Restoration Day |
| 2027 | 12-24 | Substitute holiday |
| 2027 | 12-25 | Constitution Day |
| 2027 | 12-31 | Substitute holiday |

## Calendar status view

The Asia include also carries an optional status type, **Layer 0 - Holidays Status - Asia**, under the **Layer 0 - Holidays Status** type group. Add it to a managed entity on the Gateway's own virtual probe to see one row per calendar in this include. It uses a Gateway-SQL sampler whose table is created once from static values, so it needs no external probe, file or script.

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
