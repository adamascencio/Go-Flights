---
name: go-flights
description: Search Google Flights for flight prices, schedules, routes, round-trip fares, and the cheapest dates matching traveler preferences.
---

# Search flights

Use the installed `go-flights` binary. Always pass `-output json` for searches. Check setup with `go-flights -help`. To build from the checkout, use `go build -o go-flights .` and put the binary on PATH. Alternatively, use `go install github.com/adamascencio/Go-Flights@latest` and make the installed `Go-Flights` executable available as `go-flights` on case-sensitive systems. Never use `go run .`.

Resolve relative dates from today. Use YYYY-MM-DD, today through 331 days ahead. Confirm ambiguous cities and dates. Use three-letter airport codes, or metro codes such as NYC, LON, PAR, TYO, CHI and WAS for all airports serving a city. Check the actual airports in each result.

## Find the cheapest flight or day

1. Translate the route, dates, passengers and constraints into flags. Prefer `-max-stops 0` for nonstop. Run one search per inclusive block of up to 14 dates with `-sort price -limit 5`. Add a tie-breaker such as `-sort price,layover-duration` or `-sort price,departure-time`.
2. Read `by_date` before ranking days. Each successful day has a pre-limit count and, if positive, a minimum price in `min_price`. Zero means no matches. An error means the day could not be checked. Retry each retryable failed day once with `-date D -date-end D` and the same filters. Compare the new minima too. Disclose any remaining gaps.
3. When count is positive, compare `results[0].price.amount` across blocks and retries in the same currency and fare basis. Each result has its own date. Report the cheapest observed option among Google's top flights. Google may omit flights.
4. For flexible round trips use one `-return` search per relevant date pair, at most seven pairs, with `-sort price -limit 1`. Compare totals. Only outbound options are available.
5. Give the date, airlines, actual airports, local departure and arrival times, stops, price, currency, basis, fare notes and booking link. Use the matching day's `search_url` when presenting a different day from the first result.

## Examples

Replace the sample dates with the traveler's dates. For the cheapest nonstop next week, search the whole week.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-18 -date-end 2027-01-24 -max-stops 0 -sort price -limit 5
```

For two adults in business class, compare flights to any New York airport.

```sh
go-flights -output json -from LAX -to NYC -date 2027-01-20 -adults 2 -cabin business -sort price -limit 3
```

For a round trip, quote the fare for both directions.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-20 -return 2027-01-25 -sort price -limit 1
```

For morning departures, include the full 11 AM hour.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-20 -earliest-departure-hour 6 -latest-departure-hour 11 -sort price
```

To avoid a connection at LAS, exclude that airport.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-20 -exclude-connections LAS -sort price,layover-duration
```

## Flags

| Flag | Meaning |
| --- | --- |
| `-from` | Origin airport or metro |
| `-to` | Destination airport or metro |
| `-date` | First departure date |
| `-date-end` | Last departure date, one-way only |
| `-return` | Return date on or after departure |
| `-adults` | At least one, default one |
| `-children` | Child count |
| `-infants-on-lap` | At most one per adult |
| `-infants-in-seat` | Seated infants, nine travelers maximum overall |
| `-cabin` | economy (default), premium-economy, business or first |
| `-max-stops` | 0, 1 or 2 on each leg |
| `-max-price` | Fare ceiling in selected currency |
| `-currency` | Three letters, default USD |
| `-airlines` | Include comma-separated two-character airline codes |
| `-exclude-airlines` | Exclude airline codes |
| `-connections` | Include comma-separated connection airport codes |
| `-exclude-connections` | Exclude connection airport codes |
| `-max-duration` | Maximum minutes per leg |
| `-max-layover` | Maximum minutes per layover |
| `-earliest-departure-hour` | First outbound departure hour, 0–23 |
| `-latest-departure-hour` | Last included outbound departure hour |
| `-earliest-arrival-hour` | First outbound arrival hour, 0–23 |
| `-latest-arrival-hour` | Last included outbound arrival hour |
| `-hide-separate-tickets` | Hide separate tickets and self-transfers |
| `-less-emissions` | Request the lower emissions filter |
| `-sort` | Ascending comma-separated price, departure-time, arrival-time or layover-duration |
| `-limit` | Maximum results after sorting, zero returns all |
| `-output` | Always json |
| `-pretty` | Indent JSON if needed |
| `-timeout` | Overall deadline, default 30s or 90s for ranges |
| `-cache-ttl` | Cache age limit, default 10m, maximum 240h |
| `-no-cache` | Fetch fresh results and update cache |

## Read the response

Check `schema_version` is "1" and verify `query` matches the request. `count` is the number returned. `total_found` counts all parsed matches before limiting. `truncated` signals omitted results. The top-level `search_url` opens the first displayed date.

Departure and arrival each include `airport_name` and `local_time` without a time zone. Use `duration_minutes` for elapsed travel. Layovers give minutes, airport and city when available. `total_layover_minutes` sums connections. A `price.basis` of `round_trip_total` covers both directions, while `one_way` covers one. Check `fare_notes` for baggage exclusions. Never invent flight numbers or return schedules.

`meta.cached` means every date came from cache, up to ten minutes old by default. Mixed ranges can contain cached dates. `meta.fetched_at` is the oldest successful fetch and `meta.attempts` counts network attempts. Use `-no-cache` when asked to check again or before booking.

| Exit | Action |
| --- | --- |
| 0 | Read results and any per-date errors. Check count before indexing. |
| 1 | Report the internal failure and stop. |
| 2 | Correct the invalid argument named by `error.field` using `error.message`. |
| 3 | Confirm the unrecognized route and airport codes with the traveler. |
| 4 | Verification blocked the search. Retry the same command once. |
| 5 | Upstream request failed. Retry the same command once. |
| 6 | Tell the traveler the tool needs updating. Never guess fares. |
