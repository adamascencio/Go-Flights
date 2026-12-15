// Package cli translates command-line arguments into a Google Flights query.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

// Run fetches and prints flights for a single departure date.
func Run(args []string, stdout, stderr io.Writer) error {
	query, options, err := Parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	client := gf.NewClient(options.URL)
	body, err := client.Fetch(context.Background(), query)
	if err != nil {
		return err
	}

	flightResults, err := gf.ParseResults(body, *query.Legs[0].DepartureDate, options.URL.Currency)
	if err != nil {
		return err
	}

	fields, _ := parseSortFields(options.Sort)
	sortResults(flightResults, fields)

	return printResults(stdout, flightResults, options.Output)
}

// Options contains URL settings, local result sorting, and output formatting.
type Options struct {
	URL    gf.URLOptions
	Sort   string
	Output string
}

// Parse validates flags and builds TFS and the separate URL options.
// Optional filters retain presence, including explicitly supplied zero values.
func Parse(args []string, output io.Writer) (gf.TFS, Options, error) {
	fs := flag.NewFlagSet("go-flights", flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		fmt.Fprintln(output, "Usage: go-flights -from LAX -to MEX -date YYYY-MM-DD [options]")
		fs.PrintDefaults()
	}
	from := fs.String("from", "", "origin airport IATA code (required)")
	to := fs.String("to", "", "destination airport IATA code (required)")
	date := fs.String("date", "", "departure date (YYYY-MM-DD)")
	adults := fs.Int("adults", 1, "adult passengers")
	children := fs.Int("children", 0, "child passengers")
	lapInfants := fs.Int("infants-on-lap", 0, "infants traveling on an adult's lap")
	seatInfants := fs.Int("infants-in-seat", 0, "infants occupying their own seat")
	cabin := fs.String("cabin", "economy", "economy, premium-economy, business, or first")
	nonstop := fs.Bool("nonstop", false, "nonstop flights only; conflicts with positive -max-stops")
	stops := fs.Int64("max-stops", -1, "maximum stops (0-2); -1 means unrestricted")
	maxPrice := fs.Int64("max-price", -1, "maximum price in selected currency; -1 means unrestricted")
	airlines := fs.String("airlines", "", "comma-separated included airline IATA codes")
	excludeAirlines := fs.String("exclude-airlines", "", "comma-separated excluded airline IATA codes")
	connections := fs.String("connections", "", "comma-separated included connection airport IATA codes")
	excludeConnections := fs.String("exclude-connections", "", "comma-separated excluded connection airport IATA codes")
	duration := fs.Int64("max-duration", -1, "maximum leg duration in minutes; -1 means unrestricted")
	layover := fs.Int64("max-layover", -1, "maximum layover duration in minutes; -1 means unrestricted")
	departureStart := fs.Int64("departure-start-hour", -1, "earliest departure hour (0-23)")
	departureEnd := fs.Int64("departure-end-hour", -1, "last included departure hour (0-23); 19 includes the 19:00 hour")
	arrivalStart := fs.Int64("arrival-start-hour", -1, "earliest arrival hour (0-23)")
	arrivalEnd := fs.Int64("arrival-end-hour", -1, "last included arrival hour (0-23)")
	emissions := fs.Bool("less-emissions", false, "enable the less-emissions filter")
	hideSeparate := fs.Bool("hide-separate-tickets", false, "hide separate and self-transfer tickets")
	language := fs.String("language", "en", "display language (hl)")
	region := fs.String("region", "us", "display region (gl)")
	currency := fs.String("currency", "USD", "three-letter display currency (curr)")
	sortBy := fs.String("sort", "", "comma-separated ascending sort fields in priority order: departure-time, arrival-time, price, layover-duration; default: Google order")
	outputFormat := fs.String("output", "table", "result output format: json or table")
	tfu := fs.String("tfu", "", "optional already-encoded UI state")
	if err := fs.Parse(args); err != nil {
		return gf.TFS{}, Options{}, err
	}
	fail := func(format string, a ...any) (gf.TFS, Options, error) {
		return gf.TFS{}, Options{}, fmt.Errorf(format, a...)
	}
	if len(fs.Args()) > 0 {
		return fail("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if *outputFormat != "json" && *outputFormat != "table" {
		return fail("invalid -output %q; use json or table", *outputFormat)
	}
	fields, err := parseSortFields(*sortBy)
	if err != nil {
		return fail("%v", err)
	}
	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })

	query := gf.NewTFS()
	parseLeg := func(origin, destination, departure string) (gf.FlightLeg, error) {
		o, err := code(origin, 3)
		if err != nil {
			return gf.FlightLeg{}, fmt.Errorf("origin: %w", err)
		}
		d, err := code(destination, 3)
		if err != nil {
			return gf.FlightLeg{}, fmt.Errorf("destination: %w", err)
		}
		if _, err := time.Parse(time.DateOnly, departure); err != nil {
			return gf.FlightLeg{}, fmt.Errorf("invalid date %q; use YYYY-MM-DD", departure)
		}
		if o == d {
			return gf.FlightLeg{}, fmt.Errorf("origin and destination must differ")
		}
		return gf.FlightLeg{
			DepartureDate: gf.Ptr(departure),
			Origin:        &gf.Place{EntityType: gf.Ptr(uint32(1)), EntityID: gf.Ptr(o)},
			Destination:   &gf.Place{EntityType: gf.Ptr(uint32(1)), EntityID: gf.Ptr(d)},
		}, nil
	}
	if *from == "" || *to == "" || *date == "" {
		return fail("-from, -to, and -date are required")
	}
	leg, err := parseLeg(*from, *to, *date)
	if err != nil {
		return fail("%v", err)
	}
	query.Legs = []gf.FlightLeg{leg}
	counts := []struct {
		name  string
		count int
		kind  gf.PassengerType
	}{
		{"adults", *adults, gf.PassengerAdult}, {"children", *children, gf.PassengerChild},
		{"infants-on-lap", *lapInfants, gf.PassengerInfantOnLap}, {"infants-in-seat", *seatInfants, gf.PassengerInfantInSeat},
	}
	total := 0
	for _, p := range counts {
		if p.count < 0 || p.count > 9 {
			return fail("-%s must be between 0 and 9", p.name)
		}
		total += p.count
	}
	if *adults < 1 || total > 9 {
		return fail("provide at least one adult and no more than nine passengers")
	}
	if *lapInfants > *adults {
		return fail("infants on laps cannot exceed adults")
	}
	query.Passengers = nil
	for _, p := range counts {
		for i := 0; i < p.count; i++ {
			query.Passengers = append(query.Passengers, p.kind)
		}
	}
	cabins := map[string]gf.Cabin{"economy": gf.CabinEconomy, "premium-economy": gf.CabinPremiumEconomy, "business": gf.CabinBusiness, "first": gf.CabinFirst}
	class, ok := cabins[strings.ToLower(*cabin)]
	if !ok {
		return fail("invalid -cabin %q", *cabin)
	}
	query.Cabin = gf.Ptr(class)
	if *stops < -1 || *stops > 2 {
		return fail("-max-stops must be -1, 0, 1, or 2")
	}
	if *nonstop && *stops > 0 {
		return fail("-nonstop conflicts with -max-stops greater than zero")
	}
	if *nonstop {
		*stops = 0
	}
	var filter gf.FlightLeg
	numeric := []struct {
		name   string
		value  int64
		max    int64
		target **uint32
	}{
		{"max-stops", *stops, 2, &filter.MaxStops},
		{"max-price", *maxPrice, math.MaxUint32, &query.MaxPriceAmount},
		{"max-duration", *duration, math.MaxUint32, &filter.MaxDurationMinutes},
		{"max-layover", *layover, math.MaxUint32, &filter.MaxLayoverMinutes},
		{"departure-start-hour", *departureStart, 23, &filter.DepartureStartHour},
		{"departure-end-hour", *departureEnd, 23, &filter.DepartureEndHourInclusive},
		{"arrival-start-hour", *arrivalStart, 23, &filter.ArrivalStartHour},
		{"arrival-end-hour", *arrivalEnd, 23, &filter.ArrivalEndHourInclusive},
	}
	for _, n := range numeric {
		if n.value < -1 || n.value > n.max {
			return fail("-%s must be between 0 and %d, or -1 to omit", n.name, n.max)
		}
		if n.value >= 0 {
			*n.target = gf.Ptr(uint32(n.value))
		}
	}
	if *departureStart >= 0 && *departureEnd >= 0 && *departureStart > *departureEnd {
		return fail("departure start hour must not exceed end hour")
	}
	if *arrivalStart >= 0 && *arrivalEnd >= 0 && *arrivalStart > *arrivalEnd {
		return fail("arrival start hour must not exceed end hour")
	}
	lists := []struct {
		name, value string
		size        int
		target      *[]string
	}{
		{"airlines", *airlines, 2, &filter.IncludeAirlines}, {"exclude-airlines", *excludeAirlines, 2, &filter.ExcludeAirlines},
		{"connections", *connections, 3, &filter.IncludeConnectionAirports}, {"exclude-connections", *excludeConnections, 3, &filter.ExcludeConnectionAirports},
	}
	for _, l := range lists {
		if !visited[l.name] {
			continue
		}
		for _, raw := range strings.Split(l.value, ",") {
			normalized, err := code(raw, l.size)
			if err != nil {
				return fail("-%s: %v", l.name, err)
			}
			*l.target = append(*l.target, normalized)
		}
	}
	for _, pair := range [][2][]string{{filter.IncludeAirlines, filter.ExcludeAirlines}, {filter.IncludeConnectionAirports, filter.ExcludeConnectionAirports}} {
		for _, included := range pair[0] {
			for _, excluded := range pair[1] {
				if included == excluded {
					return fail("%s cannot be both included and excluded", included)
				}
			}
		}
	}
	if *emissions {
		filter.EmissionsFlags = []uint32{1}
	}
	if visited["hide-separate-tickets"] {
		query.HideSeparateSelfTransferTickets = gf.Ptr(*hideSeparate)
	}
	filter.DepartureDate, filter.Origin, filter.Destination = leg.DepartureDate, leg.Origin, leg.Destination
	query.Legs[0] = filter
	curr, err := code(*currency, 3)
	if err != nil {
		return fail("-currency: %v", err)
	}
	for _, c := range curr {
		if c < 'A' || c > 'Z' {
			return fail("-currency must contain three letters")
		}
	}
	if strings.TrimSpace(*language) == "" || strings.TrimSpace(*region) == "" {
		return fail("-language and -region must not be empty")
	}
	return query, Options{URL: gf.URLOptions{Language: strings.TrimSpace(*language), Region: strings.ToLower(strings.TrimSpace(*region)), Currency: curr, TFU: *tfu}, Sort: strings.Join(fields, ","), Output: *outputFormat}, nil
}

func code(raw string, size int) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if len(value) != size {
		return "", fmt.Errorf("expected a %d-character code, got %q", size, raw)
	}
	for _, c := range value {
		if (c < 'A' || c > 'Z') && (size != 2 || c < '0' || c > '9') {
			return "", fmt.Errorf("invalid code %q", raw)
		}
	}
	return value, nil
}
