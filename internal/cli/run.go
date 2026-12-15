// Package cli translates command-line arguments into a Google Flights query.
package cli

import (
	"context"
	"errors"
	"flag"

	"io"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

// Run fetches and prints flights for a single departure date.
func Run(args []string, stdout, stderr io.Writer) error {
	request, options, err := Parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	query := request.Queries()[0]
	client := gf.NewClient(options.URL)
	body, err := client.Fetch(context.Background(), query)
	if err != nil {
		return err
	}

	flightResults, err := gf.ParseResults(body, *query.Legs[0].DepartureDate, options.URL.Currency)
	if err != nil {
		return err
	}

	fields := request.Sort
	sortResults(flightResults, fields)

	return printResults(stdout, flightResults, options.Output)
}
