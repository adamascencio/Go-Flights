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

func TestParseRejectsMultipleLegFlags(t *testing.T) {
	for _, flag := range []string{"-return", "-leg"} {
		t.Run(flag, func(t *testing.T) {
			args := []string{"-from", "LAX", "-to", "MEX", "-date", day(5), flag, "2026-12-01"}
			_, _, err := Parse(args, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
				t.Fatalf("expected an unsupported flag error, got %v", err)
			}
		})
	}
}

func TestHelpOnlyAdvertisesSingleDateSearch(t *testing.T) {
	var output bytes.Buffer
	if code := Run([]string{"-help"}, nil, io.Discard, &output); code != 0 {
		t.Fatal(code)
	}
	for _, removed := range []string{"-return", "-leg", "multi-city"} {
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
		{"-date " + day(-2), "date"}, {"-date " + day(332), "date"}, {"-date bad", "date"}, {"-adults 0", "adults"}, {"-children 9", "children"}, {"-infants-on-lap 2", "infants_on_lap"}, {"-infants-in-seat -1", "infants_in_seat"}, {"-from 123", "from"}, {"-to lax", "to"}, {"-currency 123", "currency"}, {"-cabin bad", "cabin"}, {"-max-stops 3", "max_stops"}, {"-limit -1", "limit"}, {"-sort none", "sort"}, {"-earliest-departure-hour 12 -latest-departure-hour 1", "latest_departure_hour"}, {"-latest-arrival-hour 24", "latest_arrival_hour"}, {"-max-price x", "max_price"}, {"-airlines aa -exclude-airlines AA", "exclude_airlines"}, {"-connections ABC -exclude-connections abc", "exclude_connections"}, {"-tfu x", "tfu"},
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
