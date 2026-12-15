package cli

import (
	"context"
	"errors"
	"testing"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestRange(t *testing.T) {
	r := Request{From: "LAX", To: "NYC", Date: day(1), DateEnd: new(day(14)), Sort: []string{"price"}, Limit: new(1)}
	if e := r.Validate(); e != nil || len(r.Queries()) != 14 {
		t.Fatal(e)
	}
	r.DateEnd = new(day(4))
	fetch := func(ctx context.Context, q gf.TFS) dayResult {
		date := *q.Legs[0].DepartureDate
		d := dayResult{url: date}
		switch date {
		case day(1):
			d.flights = []gf.FlightResult{{Date: date, Price: 150}, {Date: date, Price: 120}}
		case day(2):
			d.err = gf.ErrBlocked
		case day(4):
			d.flights = []gf.FlightResult{{Date: date, Price: 99}}
		}
		return d
	}
	v, e := search(context.Background(), r, fetch)
	if e != nil || v.Count != 1 || !v.Truncated || v.TotalFound != 3 || v.Results[0].Date != day(4) || v.SearchURL != day(4) || *v.ByDate[0].MinPrice != 120 || *v.ByDate[0].Count != 2 || !v.ByDate[1].Error.Retryable || *v.ByDate[2].Count != 0 {
		t.Fatal(v, e)
	}
	_, e = search(context.Background(), r, func(context.Context, gf.TFS) dayResult { return dayResult{err: gf.ErrBlocked} })
	if !errors.Is(e, gf.ErrBlocked) {
		t.Fatal(e)
	}
}
