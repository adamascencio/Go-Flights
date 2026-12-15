package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestParseSingleDateSearch(t *testing.T) {
	request, _, err := Parse([]string{"-from", "lax", "-to", "mex", "-date", day(5), "-nonstop"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	query := request.Queries()[0]
	if query.TripType == nil || *query.TripType != gf.TripOneWay {
		t.Fatal("expected a one-way search")
	}
	if len(query.Legs) != 1 {
		t.Fatalf("expected one leg, got %d", len(query.Legs))
	}
	leg := query.Legs[0]
	if *leg.DepartureDate != day(5) || *leg.Origin.EntityID != "LAX" || *leg.Destination.EntityID != "MEX" {
		t.Fatalf("unexpected route or date: %+v", leg)
	}
	if leg.MaxStops == nil || *leg.MaxStops != 0 {
		t.Fatal("expected the nonstop filter to be retained")
	}
}

func TestRoundTrip(t *testing.T) {
	r, _, err := Parse(strings.Fields("-from LAX -to NYC -date "+day(2)+" -return "+day(5)+" -max-stops 0 -earliest-arrival-hour 8 -airlines aa"), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	q := r.Queries()[0]
	back := q.Legs[1]
	if *q.TripType != gf.TripRoundTrip || back.ArrivalStartHour != nil || *q.Legs[0].ArrivalStartHour != 8 || *back.Origin.EntityID != "NYC" || *back.Destination.EntityID != "LAX" || *back.DepartureDate != day(5) || *back.MaxStops != 0 || back.IncludeAirlines[0] != "AA" {
		t.Fatal(q)
	}
}

func TestHelp(t *testing.T) {
	var output bytes.Buffer
	if code := Run([]string{"-help"}, nil, io.Discard, &output); code != 0 {
		t.Fatal(code)
	}
	for _, removed := range []string{"-tfu", "-leg", "multi-city"} {
		if strings.Contains(output.String(), removed) {
			t.Fatalf("help still advertises %q", removed)
		}
	}
}

func day(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly) }
func TestErrors(t *testing.T) {
	for i, e := range []error{errors.New("oops"), invalid("x", "oops"), gf.ErrRouteNotFound, gf.ErrBlocked, gf.ErrUpstream, gf.ErrUnrecognizedPage} {
		if x := classify(e); x.exit() != i+1 || x.Retryable != (i == 3 || i == 4) {
			t.Fatal(x)
		}
	}
	for _, tc := range []struct{ args, field string }{
		{"-date " + day(-2), "date"},
		{"-date " + day(332), "date"},
		{"-date bad", "date"},
		{"-adults 0", "adults"},
		{"-children 9", "children"},
		{"-infants-on-lap 2", "infants_on_lap"},
		{"-infants-in-seat -1", "infants_in_seat"},
		{"-from 123", "from"},
		{"-to lax", "to"},
		{"-currency 123", "currency"},
		{"-cabin bad", "cabin"},
		{"-max-stops 3", "max_stops"},
		{"-limit -1", "limit"},
		{"-sort none", "sort"},
		{"-earliest-departure-hour 12 -latest-departure-hour 1", "latest_departure_hour"},
		{"-latest-arrival-hour 24", "latest_arrival_hour"},
		{"-max-price x", "max_price"},
		{"-airlines aa -exclude-airlines AA", "exclude_airlines"},
		{"-connections ABC -exclude-connections abc", "exclude_connections"},
		{"-tfu x", "tfu"},
		{"-cache-ttl 241h", "cache_ttl"},
		{"-timeout 0s", "timeout"},
		{"-max-layover -2", "max_layover_minutes"},
		{"-max-duration 4294967296", "max_duration_minutes"},
		{"-earliest-arrival-hour 20 -latest-arrival-hour 3", "latest_arrival_hour"},
		{"-nonstop -max-stops 2", "max_stops"},
		{"-region=", "region"},
		{"-language=", "language"},
		{"-airlines AA,XXX", "airlines"},
		{"-connections YY", "connections"},
		{"-adults -1", "adults"},
		{"-max-price -2", "max_price"},
		{"-date-end " + day(15), "date_end"},
		{"-date-end " + day(2) + " -return " + day(3), "date_end"},
		{"-return " + day(0), "return_date"},
		{"-date-end " + day(0), "date_end"},
	} {
		var out, stderr bytes.Buffer
		args := strings.Fields("-from LAX -to MEX -date " + day(1) + " " + tc.args + " -output json")
		status := Run(args, nil, &out, &stderr)
		var v struct {
			Error   Error
			Version string `json:"schema_version"`
		}
		if status != 2 || stderr.Len() != 0 || json.Unmarshal(out.Bytes(), &v) != nil || v.Version != "1" || v.Error.Code != "invalid_argument" || v.Error.Field != tc.field {
			t.Errorf("%s: %d %s %s", tc.args, status, out.String(), stderr.String())
		}
	}
}

func TestDeadlineAndTableErrors(t *testing.T) {
	var out, stderr bytes.Buffer
	args := []string{"-output", "json", "-from", "LAX", "-to", "MEX", "-date", day(2), "-no-cache", "-timeout", "1ns"}
	if code := Run(args, nil, &out, &stderr); code != 5 || !strings.Contains(out.String(), `"code":"upstream_error"`) || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	out.Reset()
	if code := Run([]string{"-from", "x"}, nil, &out, &stderr); code != 2 || out.Len() != 0 || !strings.Contains(stderr.String(), "from") {
		t.Fatal(code, out.String(), stderr.String())
	}
}
