package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/adamascencio/Go-Flights/internal/cache"
	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

// Options contains URL settings, local result sorting, and output formatting.
type Options struct {
	URL               gf.URLOptions
	Timeout, CacheTTL time.Duration
	NoCache           bool
	Output            string
	Pretty            bool
}

// Parse validates a flag-based search.
// Optional filters retain presence, including explicitly supplied zero values.
func Parse(args []string, output io.Writer) (Request, Options, error) {
	return parse(args, nil, output)
}

func parse(args []string, stdin io.Reader, output io.Writer) (Request, Options, error) {
	fs := flag.NewFlagSet("go-flights", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	jsonInput := fs.Bool("json-input", false, "read one request object from stdin and emit JSON")
	from := fs.String("from", "", "origin airport or metro IATA code (required)")
	to := fs.String("to", "", "destination airport or metro IATA code (required)")
	date := fs.String("date", "", "departure date (YYYY-MM-DD)")
	end := fs.String("date-end", "", "last one-way departure date (inclusive, up to 14 dates)")
	ret := fs.String("return", "", "round-trip return date (YYYY-MM-DD), hour filters apply to outbound only")
	adults := fs.Int("adults", 1, "adult passengers")
	children := fs.Int("children", 0, "child passengers")
	lapInfants := fs.Int("infants-on-lap", 0, "infants traveling on an adult's lap")
	seatInfants := fs.Int("infants-in-seat", 0, "infants occupying their own seat")
	cabin := fs.String("cabin", "economy", "economy, premium-economy, business, or first")
	nonstop := fs.Bool("nonstop", false, "nonstop flights only; conflicts with positive -max-stops")
	stops := fs.Int("max-stops", -1, "maximum stops (0-2); -1 means unrestricted")
	maxPrice := fs.Int("max-price", -1, "maximum price in selected currency; -1 means unrestricted")
	airlines := fs.String("airlines", "", "comma-separated included airline IATA codes")
	excludeAirlines := fs.String("exclude-airlines", "", "comma-separated excluded airline IATA codes")
	connections := fs.String("connections", "", "comma-separated included connection airport IATA codes")
	excludeConnections := fs.String("exclude-connections", "", "comma-separated excluded connection airport IATA codes")
	duration := fs.Int("max-duration", -1, "maximum leg duration in minutes; -1 means unrestricted")
	layover := fs.Int("max-layover", -1, "maximum layover duration in minutes; -1 means unrestricted")
	departureStart := fs.Int("departure-start-hour", -1, "earliest departure hour (0-23)")
	departureEnd := fs.Int("departure-end-hour", -1, "last included departure hour (0-23); 19 includes the 19:00 hour")
	arrivalStart := fs.Int("arrival-start-hour", -1, "earliest arrival hour (0-23)")
	arrivalEnd := fs.Int("arrival-end-hour", -1, "last included arrival hour (0-23)")
	emissions := fs.Bool("less-emissions", false, "enable the less-emissions filter")
	hideSeparate := fs.Bool("hide-separate-tickets", false, "hide separate and self-transfer tickets")
	language := fs.String("language", "en", "display language (hl)")
	region := fs.String("region", "us", "display region (gl)")
	currency := fs.String("currency", "USD", "three-letter display currency (curr)")
	sortBy := fs.String("sort", "", "comma-separated ascending sort fields in priority order: departure-time, arrival-time, price, layover-duration; default: Google order")
	outputFormat := fs.String("output", "table", "result output format: json or table")
	fs.IntVar(departureStart, "earliest-departure-hour", -1, "first included departure hour (0-23)")
	fs.IntVar(departureEnd, "latest-departure-hour", -1, "last included departure hour (0-23)")
	fs.IntVar(arrivalStart, "earliest-arrival-hour", -1, "first included arrival hour (0-23)")
	fs.IntVar(arrivalEnd, "latest-arrival-hour", -1, "last included arrival hour (0-23)")
	timeout := fs.Duration("timeout", 0, "overall deadline (default 30s, 90s for a range)")
	ttl := fs.Duration("cache-ttl", 10*time.Minute, "reuse cached searches for up to this duration (max 240h)")
	noCache := fs.Bool("no-cache", false, "refresh cached results without reading them")
	pretty := fs.Bool("pretty", false, "indent JSON output")
	limit := fs.Int("limit", 0, "maximum results after sorting (0 for all)")
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(output, "Usage: go-flights -from LAX -to MEX -date YYYY-MM-DD [options]")
			fs.SetOutput(output)
			fs.PrintDefaults()
			return Request{}, Options{}, err
		}
		return Request{}, Options{Pretty: *pretty}, invalid(flagField(err), "%v", err)
	}
	o := Options{
		Timeout: *timeout, CacheTTL: *ttl, NoCache: *noCache,
		Pretty: *pretty, Output: *outputFormat,
		URL: gf.URLOptions{Language: strings.TrimSpace(*language), Region: strings.ToLower(strings.TrimSpace(*region))},
	}
	if *jsonInput {
		o.Output = "json"
	}
	var r Request
	if fs.NArg() > 0 {
		return r, o, invalid("args", "unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if o.Output != "json" && o.Output != "table" {
		return r, o, invalid("output", "invalid -output %q, use json or table", o.Output)
	}
	if o.URL.Language == "" {
		return r, o, invalid("language", "language must not be empty")
	}
	if o.URL.Region == "" {
		return r, o, invalid("region", "region must not be empty")
	}
	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })
	if visited["timeout"] && *timeout <= 0 {
		return r, o, invalid("timeout", "timeout must be positive")
	}
	if *ttl < 0 || *ttl > cache.MaxAge {
		return r, o, invalid("cache_ttl", "cache TTL must be between 0 and 240h")
	}
	if *jsonInput {
		var conflict string
		fs.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "json-input", "output", "language", "region", "pretty", "cache-ttl", "timeout", "no-cache":
			default:
				conflict = f.Name
			}
		})
		if conflict != "" {
			return r, o, invalid("json_input", "put -%s in the JSON request instead of mixing search flags with -json-input", conflict)
		}
		if err := readRequest(stdin, &r); err != nil {
			return r, o, err
		}
	} else {
		list := func(name string, v *string) []string {
			if !visited[name] {
				return nil
			}
			return strings.Split(*v, ",")
		}
		optional := func(v *int) *int {
			if *v == -1 {
				return nil
			}
			return v
		}
		r = Request{
			From: *from, To: *to, Date: *date, Adults: adults, Cabin: cabin, Currency: currency,
			MaxStops:              optional(stops),
			MaxPrice:              optional(maxPrice),
			MaxDurationMinutes:    optional(duration),
			MaxLayoverMinutes:     optional(layover),
			EarliestDepartureHour: optional(departureStart),
			LatestDepartureHour:   optional(departureEnd),
			EarliestArrivalHour:   optional(arrivalStart),
			LatestArrivalHour:     optional(arrivalEnd),
			Airlines:              list("airlines", airlines),
			ExcludeAirlines:       list("exclude-airlines", excludeAirlines),
			Connections:           list("connections", connections),
			ExcludeConnections:    list("exclude-connections", excludeConnections),
			Sort:                  list("sort", sortBy),
		}
		if visited["date-end"] {
			r.DateEnd = end
		}
		if visited["return"] {
			r.ReturnDate = ret
		}
		if visited["limit"] {
			r.Limit = limit
		}
		if visited["children"] {
			r.Children = children
		}
		if visited["infants-on-lap"] {
			r.InfantsOnLap = lapInfants
		}
		if visited["infants-in-seat"] {
			r.InfantsInSeat = seatInfants
		}
		if visited["less-emissions"] {
			r.LessEmissions = emissions
		}
		if visited["hide-separate-tickets"] {
			r.HideSeparateTickets = hideSeparate
		}
		if *nonstop {
			if *stops != -1 && *stops != 0 {
				return r, o, invalid("max_stops", "-nonstop conflicts with -max-stops")
			}
			r.MaxStops = new(0)
		}
	}
	if err := r.Validate(); err != nil {
		return r, o, err
	}
	o.URL.Currency = *r.Currency
	return r, o, nil
}

func flagField(err error) string {
	for _, word := range strings.Fields(err.Error()) {
		if strings.HasPrefix(word, "-") {
			name := strings.Trim(word, "-:")
			switch name {
			case "return":
				return "return_date"
			case "max-duration", "max-layover":
				name += "-minutes"
			case "departure-start-hour":
				return "earliest_departure_hour"
			case "departure-end-hour":
				return "latest_departure_hour"
			case "arrival-start-hour":
				return "earliest_arrival_hour"
			case "arrival-end-hour":
				return "latest_arrival_hour"
			}
			return strings.ReplaceAll(name, "-", "_")
		}
	}
	return "args"
}
