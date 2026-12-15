package cli

import (
	"cmp"
	"slices"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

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
