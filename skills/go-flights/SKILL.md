---
name: go-flights
description: Search Google Flights for flight prices, schedules, routes, round-trip fares, and the cheapest dates matching traveler preferences.
---

# Search flights

Use the installed `go-flights` binary with `-output json` for every search. Keep the default English page language even when answering in another language. Check `go-flights -help` for `-date-end` and `-return`. If the binary is missing or outdated, build from the Go-Flights checkout with Go 1.26.4+ using `go build -o go-flights .` and put that binary on PATH. Never use `go run .`.

Resolve relative dates from the traveler's local date. Use YYYY-MM-DD, today or later, up to 331 days ahead of UTC today. Confirm ambiguous cities and dates. Use three-letter airport codes or metro codes such as NYC, LON, PAR, TYO, CHI and WAS. Check the actual airports in each result.

## Find the cheapest flight or day

1. Translate the route, dates, passengers and constraints into flags. Prefer `-max-stops 0` for nonstop. Search one-way dates in inclusive blocks of up to 14 with `-sort price -limit 5`. Break ties with `-sort price,layover-duration` or `-sort price,departure-time`.
2. Only `-date-end` searches include `by_date`. Rank successful days by `min_price` where `count > 0`. The counts and minima cover all matches before the combined range limit. All five displayed flights could be on one day. For missing itinerary details, rerun that date with the same filters. Changing sort or limit reuses fresh cached results.
3. For each nonempty price-sorted block or retry, compare `results[0].price.amount` for the same passengers, currency and fare basis. Report the cheapest observed option among Google's top flights. Disclose failed dates and any sampling.
4. For flexible round trips, search up to seven relevant date pairs separately with `-return` and `-sort price -limit 1`. Compare starting totals. Stop, airline, connection, duration, layover and emissions filters apply to both legs. Hour filters apply only to the outbound flight.
5. Give the travel date, airlines, actual airports, local times, arrival date if different, duration, stops, layover airports and lengths, fare, currency, basis and relevant fare notes. Share the Google Flights search link for that date using `by_date[].search_url` for ranges or `search_url` otherwise. The traveler selects flights there and prices may change.

## Other requests

- For fastest or latest flights, use `-limit 0`. Minimize `duration_minutes` for fastest or maximize the relevant `local_time` for latest. Layover duration alone cannot identify the fastest flight.
- Hour windows cannot wrap past midnight. For 10 PM through 2 AM departures, search hours 22–23 on the requested date and 0–2 the following day. Check full local timestamps against exact cutoffs. For overnight arrival windows, omit arrival filters and check the returned dates and times with `-limit 0`.
- Multi-city and open-jaw tickets, return-flight selection and baggage filters are unsupported. Direct travelers to Google Flights to check returns and baggage. Empty `fare_notes` do not establish a baggage allowance.

## Examples

Replace the sample dates with the traveler's dates. For the cheapest nonstop next week, search the whole week.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-18 -date-end 2027-01-24 -max-stops 0 -sort price -limit 5
```

For two adults in business class, compare flights to any New York airport.

```sh
go-flights -output json -from LAX -to NYC -date 2027-01-20 -adults 2 -cabin business -sort price -limit 3
```

For a fixed round trip, show up to three outbound options with starting totals for both directions.

```sh
go-flights -output json -from LAX -to MEX -date 2027-01-20 -return 2027-01-25 -sort price -limit 3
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
| `-max-price` | Whole-party fare ceiling in the selected currency |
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
| `-less-emissions` | Request lower emissions, effect unverified |
| `-sort` | Ascending comma-separated price, departure-time, arrival-time or layover-duration |
| `-limit` | Combined limit after sorting, zero returns all |
| `-output` | Always json |
| `-pretty` | Indent JSON if needed |
| `-timeout` | Overall deadline, default 30s or 90s for ranges |
| `-cache-ttl` | Cache age limit, default 10m, maximum 240h |
| `-no-cache` | Fetch fresh results and update cache |

## Read the response

Read stdout even on a nonzero exit. Check `schema_version` is "1". On success, verify `query` matches the request. `count` is the number returned, `total_found` counts matches before limiting and `truncated` signals omitted results. The top-level `search_url` opens the first displayed date or the first successful date if empty.

Quote `price.amount` in `price.currency` for the requested party. Do not multiply it by passenger count. Clarify whether a budget is per traveler or for the group before setting `-max-price`. A `one_way` fare covers one direction. A `round_trip_total` is Google's “from” price for both directions with that outbound option. The final total depends on the return selected. Never invent return schedules or flight numbers.

Departure and arrival include `airport_name` and `local_time` without a time zone. Use `duration_minutes` for elapsed time and `total_layover_minutes` for time in connections.

`meta.cached` means every date came from cache, up to ten minutes old by default. Mixed ranges can contain cached dates. `meta.fetched_at` is the oldest successful fetch and `meta.attempts` counts network attempts. Use `-no-cache` when asked to check again or before booking.

## Handle failures and empty searches

Inspect `error.code` and `error.retryable`. When `by_date` is present, use each day's error even on exit 0. If all days fail, the exit code reflects only the first day. Retry only dates with `error.retryable: true`, once each with `-date D -date-end D` and the same filters. Increase `-timeout` for deadlines. Compare recovered results and report remaining gaps. Skip the whole-command retry below for these ranges. The CLI already retries transient failures up to twice and never caches failures.

Report no exact matches only when the search succeeded with `count: 0`. For ranges, qualify this by which dates succeeded. Share its search link and offer clearly labeled alternatives. Never silently relax constraints or treat a failed search as empty.

| Exit | Action |
| --- | --- |
| 0 | Read results and any per-date errors. Check count before indexing. |
| 1 | Report the internal failure and stop. |
| 2 | Use `error.message` to correct the flag corresponding to `error.field` (e.g. `return_date` maps to `-return`). |
| 3 | Confirm the unrecognized route and airport codes with the traveler. |
| 4 | Verification blocked the search. Retry the same command once. |
| 5 | Retry once for an upstream failure. Increase `-timeout` if the deadline expired. |
| 6 | Report that the page could not be read and the tool may need updating. Never guess fares. |
