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
