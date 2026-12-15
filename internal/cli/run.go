// Package cli translates command-line arguments into Google Flights searches.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/adamascencio/Go-Flights/internal/cache"
	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var res response
	req, o, err := parse(args, stdin, stderr)
	if err == flag.ErrHelp {
		return 0
	}
	if err == nil {
		if o.Timeout == 0 {
			o.Timeout = 30 * time.Second
			if req.DateEnd != nil {
				o.Timeout = 90 * time.Second
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), o.Timeout)
		defer cancel()
		store := cache.Open(schemaVersion, o.CacheTTL)
		res, err = search(ctx, req, fetchDate(gf.NewClient(o.URL), store, o.NoCache, req.Date))
		if err == nil {
			if o.Output == "table" {
				for _, s := range res.ByDate {
					if s.Error != nil {
						fmt.Fprintln(stderr, s.Date, s.Error)
					}
				}
			}
			err = printResults(stdout, res, o)
		}
	}
	if err == nil {
		return 0
	}
	e := classify(err)
	if o.Output == "json" || (o.Output == "" && wantsJSON(args)) {
		envelope := struct {
			Version string    `json:"schema_version"`
			ByDate  []summary `json:"by_date,omitempty"`
			Error   *Error    `json:"error"`
		}{schemaVersion, res.ByDate, e}
		if writeErr := writeJSON(stdout, envelope, o.Pretty); writeErr != nil {
			fmt.Fprintln(stderr, writeErr)
			return 1
		}
	} else {
		fmt.Fprintln(stderr, e)
	}
	return e.exit()
}

// Flag parsing may stop before it reaches the output selector.
func wantsJSON(args []string) bool {
	for i, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		switch strings.TrimLeft(arg, "-") {
		case "output=json", "json-input", "json-input=true", "json-input=1":
			return true
		case "output":
			if i+1 < len(args) && args[i+1] == "json" {
				return true
			}
		}
	}
	return false
}
