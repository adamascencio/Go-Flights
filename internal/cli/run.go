// Package cli translates command-line arguments into Google Flights searches.
package cli

import (
	"context"
	"flag"
	"fmt"
	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
	"io"
	"strings"
	"time"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	req, o, err := Parse(args, stderr)
	if err == flag.ErrHelp {
		return 0
	}
	if err == nil {
		var res response
		res, err = search(context.Background(), req, gf.NewClient(o.URL))
		if err == nil {
			err = printResults(stdout, res, o)
		}
	}
	if err == nil {
		return 0
	}
	e := classify(err)
	if o.Output == "json" || wantsJSON(args) {
		envelope := struct {
			Version string `json:"schema_version"`
			Error   *Error `json:"error"`
		}{schemaVersion, e}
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
		switch strings.TrimLeft(arg, "-") {
		case "output=json":
			return true
		case "output":
			if i+1 < len(args) && args[i+1] == "json" {
				return true
			}
		}
	}
	return false
}

func search(ctx context.Context, r Request, c *gf.Client) (response, error) {
	q := r.Queries()[0]
	res := response{Version: schemaVersion, Query: query{r, "one_way"}}
	u, err := gf.BuildURL(q, c.Options)
	if err != nil {
		return res, err
	}
	res.SearchURL = u.String()
	body, err := c.Fetch(ctx, q)
	if err != nil {
		return res, err
	}
	flights, err := gf.ParseResults(body, r.Date, *r.Currency)
	if err != nil {
		return res, err
	}
	res.Meta = metadata{Attempts: 1, FetchedAt: time.Now().UTC()}
	res.finish(flights)
	return res, nil
}
