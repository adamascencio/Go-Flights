package cli

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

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

func sortResults(results []gf.FlightResult, fields []string) {
	slices.SortStableFunc(results, func(a, b gf.FlightResult) int {
		for _, field := range fields {
			var n int
			switch field {
			case "departure-time":
				n = cmp.Compare(a.Departure.LocalTime, b.Departure.LocalTime)
			case "arrival-time":
				n = cmp.Compare(a.Arrival.LocalTime, b.Arrival.LocalTime)
			case "price":
				n = cmp.Compare(a.Price, b.Price)
			case "layover-duration":
				n = cmp.Compare(a.TotalLayoverMinutes, b.TotalLayoverMinutes)
			}
			if n != 0 {
				return n
			}
		}
		return 0
	})
}
