package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

const schemaVersion = "1"

type query struct {
	Request
	Trip string `json:"trip"`
}

type metadata struct {
	Cached    bool      `json:"cached"`
	Attempts  int       `json:"attempts"`
	FetchedAt time.Time `json:"fetched_at"`
}

type price struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
	Basis    string `json:"basis"`
}

type result struct {
	Date                string         `json:"date"`
	Airlines            []string       `json:"airlines"`
	Departure           gf.AirportTime `json:"departure"`
	Arrival             gf.AirportTime `json:"arrival"`
	DurationMinutes     int            `json:"duration_minutes"`
	Stops               int            `json:"stops"`
	Layovers            []gf.Layover   `json:"layovers"`
	TotalLayoverMinutes int            `json:"total_layover_minutes"`
	Price               price          `json:"price"`
	FareNotes           []string       `json:"fare_notes"`
}

type response struct {
	Version    string    `json:"schema_version"`
	Query      query     `json:"query"`
	SearchURL  string    `json:"search_url"`
	Count      int       `json:"count"`
	TotalFound int       `json:"total_found"`
	Truncated  bool      `json:"truncated"`
	Meta       metadata  `json:"meta"`
	ByDate     []summary `json:"by_date,omitempty"`
	Results    []result  `json:"results"`
}

func (r *response) finish(flights []gf.FlightResult) {
	sortResults(flights, r.Query.Sort)
	r.TotalFound = len(flights)
	if n := r.Query.Limit; n != nil && *n > 0 && *n < len(flights) {
		flights = flights[:*n]
	}
	r.Count = len(flights)
	r.Truncated = r.TotalFound > r.Count
	r.Results = make([]result, len(flights))
	for i, f := range flights {
		r.Results[i] = result{
			Date:                f.Date,
			Airlines:            f.Airlines,
			Departure:           f.Departure,
			Arrival:             f.Arrival,
			DurationMinutes:     f.DurationMinutes,
			Stops:               len(f.Layovers),
			Layovers:            f.Layovers,
			TotalLayoverMinutes: f.TotalLayoverMinutes,
			Price:               price{f.Price, f.Currency, f.PriceBasis},
			FareNotes:           f.FareNotes,
		}
	}
}

func writeJSON(w io.Writer, v any, pretty bool) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

func printResults(w io.Writer, r response, o Options) error {
	if o.Output == "json" {
		return writeJSON(w, r, o.Pretty)
	}
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(table, "Airline\tDeparture Date\tDeparture Time\tArrival Time\tPrice\tLayovers"); err != nil {
		return err
	}
	for _, f := range r.Results {
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%d %s\t%d min\n",
			strings.Join(f.Airlines, ", "), f.Date,
			strings.TrimPrefix(f.Departure.LocalTime, f.Date+"T"),
			strings.TrimPrefix(f.Arrival.LocalTime, f.Date+"T"),
			f.Price.Amount, f.Price.Currency, f.TotalLayoverMinutes); err != nil {
			return err
		}
	}
	return table.Flush()
}
