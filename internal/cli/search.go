package cli

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/adamascencio/Go-Flights/internal/cache"
	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

type summary struct {
	Date      string `json:"date"`
	Count     *int   `json:"count,omitempty"`
	MinPrice  *int   `json:"min_price,omitempty"`
	SearchURL string `json:"search_url,omitempty"`
	Error     *Error `json:"error,omitempty"`
}

type dayResult struct {
	url     string
	flights []gf.FlightResult
	meta    metadata
	err     error
}

type fetchFunc func(context.Context, gf.TFS) dayResult

func fetchDate(c *gf.Client, store cache.Store, refresh bool, firstDate string) fetchFunc {
	return func(ctx context.Context, q gf.TFS) dayResult {
		url, err := c.URL(q)
		if err != nil {
			return dayResult{err: err}
		}
		d := dayResult{url: url}
		if !refresh {
			if e, ok := store.Get(url); ok {
				d.flights = e.Results
				d.meta = metadata{Cached: true, FetchedAt: e.FetchedAt}
				return d
			}
		}
		if *q.Legs[0].DepartureDate != firstDate {
			select {
			case <-time.After(time.Duration(50+rand.IntN(150)) * time.Millisecond):
			case <-ctx.Done():
				d.err = fmt.Errorf("%w: %w", gf.ErrUpstream, ctx.Err())
				return d
			}
		}
		d.flights, d.meta.Attempts, d.err = c.Search(ctx, url, *q.Legs[0].DepartureDate)
		if d.err == nil {
			d.meta.FetchedAt = time.Now().UTC()
			store.Put(url, cache.Entry{FetchedAt: d.meta.FetchedAt, Results: d.flights})
		}
		return d
	}
}

func search(ctx context.Context, r Request, fetch fetchFunc) (response, error) {
	queries := r.Queries()
	days := make([]dayResult, len(queries))
	var wg sync.WaitGroup
	// Each worker writes one distinct slot at a time. Merge in calendar order.
	jobs := make(chan int, len(days))
	for i := range days {
		jobs <- i
	}
	close(jobs)
	for range min(2, len(days)) {
		wg.Go(func() {
			for i := range jobs {
				days[i] = fetch(ctx, queries[i])
			}
		})
	}
	wg.Wait()
	res := response{Version: schemaVersion, Query: query{r, "one_way"}, Meta: metadata{Cached: true}}
	if r.ReturnDate != nil {
		res.Query.Trip = "round_trip"
	}
	var flights []gf.FlightResult
	for i, d := range days {
		s := summary{Date: *queries[i].Legs[0].DepartureDate}
		res.Meta.Attempts += d.meta.Attempts
		res.Meta.Cached = res.Meta.Cached && d.meta.Cached
		if d.err != nil {
			s.Error = classify(d.err)
		} else {
			if res.SearchURL == "" {
				res.SearchURL = d.url
			}
			if res.Meta.FetchedAt.IsZero() || d.meta.FetchedAt.Before(res.Meta.FetchedAt) {
				res.Meta.FetchedAt = d.meta.FetchedAt
			}
			s.SearchURL = d.url
			s.Count = new(len(d.flights))
			for _, f := range d.flights {
				if s.MinPrice == nil || f.Price < *s.MinPrice {
					s.MinPrice = new(f.Price)
				}
			}
			flights = append(flights, d.flights...)
		}
		if r.DateEnd != nil {
			res.ByDate = append(res.ByDate, s)
		}
	}
	if res.SearchURL == "" {
		return res, days[0].err
	}
	res.finish(flights)
	for _, s := range res.ByDate {
		if res.Count > 0 && s.Date == res.Results[0].Date {
			res.SearchURL = s.SearchURL
		}
	}
	return res, nil
}
