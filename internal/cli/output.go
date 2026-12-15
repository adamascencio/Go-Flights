package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func printResults(output io.Writer, results []gf.FlightResult, format string) error {
	switch format {
	case "json":
		if results == nil {
			results = []gf.FlightResult{}
		}
		encoder := json.NewEncoder(output)
		encoder.SetIndent("", "  ")
		return encoder.Encode(results)
	case "table":
		table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
		if _, err := fmt.Fprintln(table, "Airline\tDeparture Date\tDeparture Time\tArrival Time\tPrice\tLayovers"); err != nil {
			return err
		}
		for _, flight := range results {
			if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%d\t%s\n",
				strings.Join(flight.Airlines, ", "), flight.Date, flight.Departure.LocalTime,
				flight.Arrival.LocalTime, flight.Price, fmt.Sprintf("%d min", flight.TotalLayoverMinutes)); err != nil {
				return err
			}
		}
		return table.Flush()
	default:
		return fmt.Errorf("invalid -output %q; use json or table", format)
	}
}
