# Go-Flights

Search Google Flights for one route and one departure date per run. The CLI fetches and prints one-way flight results. Return and multi-city searches are not supported.

```sh
go run . -from LAX -to MEX -date 2026-11-16 -nonstop -sort price
go run . -from LAX -to MEX -date 2026-11-16 -adults 2 -cabin business -sort layover-duration,price
go run . -from LAX -to MEX -date 2026-11-16 -output json
```

Run `go run . -help` for all flags. Flags must come before any positional arguments; no positional arguments are supported.

| Flags | Purpose |
| --- | --- |
| `-from`, `-to`, `-date` | Required one-way route and departure date |
| `-sort` | Comma-separated `departure-time`, `arrival-time`, `price`, or `layover-duration`; ascending order, first field has highest priority |
| `-output` | `table` (default) for aligned columns, or `json` for a JSON array of complete flight results |
| `-adults`, `-children`, `-infants-on-lap`, `-infants-in-seat` | Passenger counts; defaults to one adult |
| `-cabin` | `economy`, `premium-economy`, `business`, or `first` |
| `-nonstop`, `-max-stops` | Nonstop or maximum stops; omitted means unrestricted |
| `-max-price` | Price ceiling in the selected currency |
| `-airlines`, `-exclude-airlines` | Comma-separated airline IATA codes |
| `-connections`, `-exclude-connections` | Comma-separated connection airport IATA codes |
| `-max-duration`, `-max-layover` | Limits in minutes |
| `-departure-start-hour`, `-departure-end-hour` | Departure hours, 0–23; end is the last included hour bucket |
| `-arrival-start-hour`, `-arrival-end-hour` | Arrival hours, 0–23; end is the last included hour bucket |
| `-less-emissions` | Enable the emissions filter |
| `-hide-separate-tickets` | Hide separate and self-transfer tickets |
| `-language`, `-region`, `-currency` | URL localization; defaults to `en`, `us`, `USD` |
| `-tfu` | Optional already-encoded UI-state payload |

Without `-sort`, results keep Google’s order. Time sorting uses local dates and times, including next-day arrivals. Layover sorting sums all connection durations; nonstop flights count as zero. Use `-sort layover-duration,price` to sort by total layover duration first, then by price when layover totals match. Add more fields to break further ties. Flights equal on all selected fields retain their original order.

Filters apply to the selected route. Optional numeric filters use `-1` to omit the field, while `0` is encoded explicitly. Airport and airline codes are normalized to uppercase. The departure date must use `YYYY-MM-DD`. The CLI accepts one to nine passengers with at least one adult; lap infants cannot exceed adults.

The TFS schema is reverse-engineered. Emissions settings are encoded according to that schema; their behavior has not been verified against the live site. Uncertain baggage and internal protocol fields are not exposed as CLI flags.

```sh
go test ./...
```
