package cli

import (
	"fmt"
	"sort"
	"strings"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func layoverDurations(layovers []string) []string {
	var durations []string
	for _, layover := range layovers {
		_, details, ok := strings.Cut(layover, " is a ")
		if !ok {
			continue
		}
		if duration, _, ok := strings.Cut(details, " layover"); ok {
			durations = append(durations, duration)
		}
	}
	return durations
}

func parseSortFields(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	fields := strings.Split(value, ",")
	for i, field := range fields {
		field = strings.TrimSpace(field)
		switch field {
		case "departure-time", "arrival-time", "price", "layover-duration":
			fields[i] = field
		default:
			return nil, fmt.Errorf("invalid -sort field %q; use departure-time, arrival-time, price, or layover-duration", field)
		}
	}
	return fields, nil
}

func sortResults(results []gf.FlightResult, sortBy, departureDate string) error {
	fields, err := parseSortFields(sortBy)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		return nil
	}
	searchDate, err := time.Parse(time.DateOnly, departureDate)
	if err != nil {
		return err
	}
	type keyedFlight struct {
		flight gf.FlightResult
		keys   []int64
	}
	keyed := make([]keyedFlight, len(results))
	for i, flight := range results {
		keys := make([]int64, len(fields))
		for j, field := range fields {
			var key int64
			switch field {
			case "departure-time", "arrival-time":
				date, clock := flight.DepartureDate, flight.DepartureTime
				if field == "arrival-time" {
					date, clock = flight.ArrivalDate, flight.ArrivalTime
				}
				// Summaries omit the year. Dates before the search date belong to the next year.
				moment, err := time.Parse("2006/1/2 3:04 PM", fmt.Sprintf("%d/%s %s", searchDate.Year(), date, clock))
				if err != nil {
					return fmt.Errorf("failed to sort %s for %s: %w", field, flight.Airline, err)
				}
				if moment.Before(searchDate) {
					moment = moment.AddDate(1, 0, 0)
				}
				key = moment.Unix()
			case "price":
				key = int64(flight.Price)
			case "layover-duration":
				durations := layoverDurations(flight.Layovers)
				if len(durations) != len(flight.Layovers) {
					return fmt.Errorf("failed to parse layover duration for %s", flight.Airline)
				}
				for _, duration := range durations {
					compact := strings.ReplaceAll(strings.ReplaceAll(duration, "hr", "h"), "min", "m")
					parsed, err := time.ParseDuration(strings.Join(strings.Fields(compact), ""))
					if err != nil {
						return fmt.Errorf("failed to parse layover duration %q: %w", duration, err)
					}
					key += int64(parsed / time.Minute)
				}
			default:
				return fmt.Errorf("invalid sort %q", field)
			}
			keys[j] = key
		}
		keyed[i] = keyedFlight{flight: flight, keys: keys}
	}
	sort.SliceStable(keyed, func(i, j int) bool {
		for k := range fields {
			if keyed[i].keys[k] != keyed[j].keys[k] {
				return keyed[i].keys[k] < keyed[j].keys[k]
			}
		}
		return false
	})
	for i := range results {
		results[i] = keyed[i].flight
	}
	return nil
}
