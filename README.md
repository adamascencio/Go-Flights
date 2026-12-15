# Go-Flights

Search Google Flights from the command line. Choose an airport or a metro code such as NYC, LON, PAR, TYO, CHI or WAS. Results cover Google's top flights and may omit other options.

## Build and search

Build with `go build -o go-flights .` and run `./go-flights -help` for all flags. Replace the dates below with future dates within 331 days. Dates use YYYY-MM-DD. Validation allows yesterday in UTC to accommodate local time zones.

```sh
./go-flights -from LAX -to NYC -date 2027-01-20 -max-stops 0 -sort price
./go-flights -from LAX -to MEX -date 2027-01-18 -date-end 2027-01-24 -sort price,layover-duration -limit 5 -output json
./go-flights -from LAX -to MEX -date 2027-01-20 -return 2027-01-25 -adults 2 -cabin business -output json -pretty
```

One-way ranges include both endpoints and support up to 14 dates. Split longer searches into blocks. Round trips show outbound options priced for both directions. Choosing the return flight and multi-city trips are outside the CLI's scope.

| Flags | Purpose |
| --- | --- |
| `-from`, `-to`, `-date` | Required departure route and date |
| `-date-end`, `-return` | Choose either an inclusive one-way range or a round-trip return date |
| `-adults`, `-children`, `-infants-on-lap`, `-infants-in-seat` | One to nine passengers, at least one adult, at most one lap infant per adult |
| `-cabin` | economy (default), premium-economy, business, first |
| `-max-stops`, `-nonstop` | 0–2 stops per leg, with `-nonstop` equivalent to zero |
| `-max-price`, `-currency` | Price ceiling and three-letter currency, default USD |
| `-airlines`, `-exclude-airlines` | Comma-separated airline codes |
| `-connections`, `-exclude-connections` | Comma-separated connection airport codes |
| `-max-duration`, `-max-layover` | Leg and layover limits in minutes |
| `-earliest-departure-hour`, `-latest-departure-hour` | Inclusive local hours 0–23, outbound only |
| `-earliest-arrival-hour`, `-latest-arrival-hour` | Inclusive local hours 0–23, outbound only |
| `-less-emissions`, `-hide-separate-tickets` | Request lower emissions or hide separate and self-transfer tickets |
| `-language`, `-region` | Default en and us. Only English pages are parsed. |
| `-sort`, `-limit` | Ascending comma-separated sort keys and maximum displayed matches (zero for all) |
| `-output`, `-pretty` | Default table or json, with optional indentation |
| `-timeout` | Overall duration including retries, default 30s or 90s for a range |
| `-cache-ttl`, `-no-cache` | Reuse window (default 10m, maximum 240h) or force a refresh |

Stops, airlines, connections and duration limits apply to both legs. Optional numeric filter flags use -1 to omit a filter and preserve explicit zero. The original departure and arrival start/end hour flags remain available. The reverse-engineered TFS protocol may change. The emissions filter's effect is unverified.

## JSON v1

`-output json` writes one compact object to stdout, replacing the previous array format. Check `schema_version` ("1"), normalized `query`, `search_url`, `count`, `total_found`, `truncated`, `meta` and `results`. Each flight includes airlines, departure and arrival airports with local ISO times without offsets, duration and layovers in minutes, fare notes and a price with amount, requested currency and basis (`one_way` or `round_trip_total`).

Results preserve Google's order within each day by default. Sorting uses `price`, `departure-time`, `arrival-time` or `layover-duration` (sum of connections). Keys break ties in order. Sorting and limits apply across the whole range. The search link opens the first displayed date or the first successful date when empty.

`by_date` records counts and minimum prices before limiting, links and any failures. A zero count is a successful empty search. A failed day has an error. Partial results exit successfully. If every day fails, the first day's error determines the exit status.

Errors in JSON mode contain `error.code`, `message`, `retryable` and, for invalid arguments, `field`. Table mode prints errors to stderr.

| Exit | Meaning |
| --- | --- |
| 0 | Success |
| 1 | internal |
| 2 | invalid_argument |
| 3 | route_not_found |
| 4 | blocked (retryable) |
| 5 | upstream_error (retryable) |
| 6 | parse_error |

## Reliability

Up to two dates run concurrently. Each HTTP request has a 20-second timeout. Verification pages, HTTP 429, server errors and network failures get up to two retries. `meta.attempts` totals HTTP attempts. `meta.cached` indicates all dates were cached and `meta.fetched_at` gives the oldest successful fetch in UTC.

Successful results, including empty searches, are stored under the OS user cache directory in `go-flights/`. The key includes the schema version and full URL. Sorting and limiting reuse the same entry. Entries older than ten days are removed on startup. Use `-no-cache` before booking to bypass reads and save fresh results.

## Grok Bot

Grok Bot needs both the executable on the Bot's computer and the instructions in its private skill library. You can set up both through [Bot chat](https://docs.grok.com/grok-bot/chat-and-collaboration).

1. **Install the CLI.** From the root of this checkout, run `git archive --format=zip -o go-flights-source.zip HEAD` to package the committed source. Attach the ZIP to the Bot you want to use and send this message.

   > Extract the attached Go-Flights source on your computer. From the folder containing go.mod, use Go 1.26.4 or newer to run `go build -o go-flights .`. Put the executable in a directory on your PATH. Run `go-flights -help` from another directory and confirm it lists `-date-end` and `-return`. If you can't run it, tell me what failed.

2. **Save the skill.** Attach [SKILL.md](skills/go-flights/SKILL.md) from this checkout in the same chat and send this message.

   > Save the attached instructions as a private skill named go-flights. Use it for flight prices, schedules, routes and cheapest-date searches. Keep the examples and error handling.

3. **Test it by name.** Ask the Bot to run a search and check the transcript for a `go-flights -output json` command.

   > Use go-flights to find the cheapest nonstop flight from LAX to MEX 30 days from today. Include the price, currency and Google Flights search link.

If the Bot can't find the skill, open **Connect apps**, select the connected count next to the title, then enable **go-flights** under **Private skills**. The [private skill library](https://docs.grok.com/grok-bot/skills-routines-and-automations) is shared across Bots. If another Bot reports `command not found`, repeat step 1 on that Bot's computer.

## Grok Build

Put the built `go-flights` executable on PATH. Copy [the skill directory](skills/go-flights/SKILL.md) into a [Grok Build skill location](https://github.com/xai-org/grok-build/blob/main/crates/codegen/xai-grok-pager/docs/user-guide/08-skills.md). For personal use run the following from the checkout.

```sh
mkdir -p ~/.grok/skills
cp -R skills/go-flights ~/.grok/skills/
```

Use `.grok/skills/` instead for a single project.

## Tests

Run `go test ./...` offline or `GO_FLIGHTS_LIVE=1 go test ./...` to include a real Google Flights request.

## JSON input

With `-json-input`, send one [Request](internal/cli/request.go) object on stdin. Output is always JSON. Unknown fields, wrong types, extra objects and mixing search flags with the object produce exit 2. Formatting, localization, timeout and cache flags remain available. Use arrays for lists and omit unused filters.

```sh
echo '{"from":"LAX","to":"MEX","date":"2027-01-20","max_stops":0,"sort":["price"],"limit":3}' | ./go-flights -json-input
```
