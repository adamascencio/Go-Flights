package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestParseSingleDateSearch(t *testing.T) {
	request, _, err := Parse([]string{"-from", "lax", "-to", "mex", "-date", "2026-11-10", "-nonstop"}, io.Discard)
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
	if *leg.DepartureDate != "2026-11-10" || *leg.Origin.EntityID != "LAX" || *leg.Destination.EntityID != "MEX" {
		t.Fatalf("unexpected route or date: %+v", leg)
	}
	if leg.MaxStops == nil || *leg.MaxStops != 0 {
		t.Fatal("expected the nonstop filter to be retained")
	}
}

func TestParseRejectsMultipleLegFlags(t *testing.T) {
	for _, flag := range []string{"-return", "-leg"} {
		t.Run(flag, func(t *testing.T) {
			args := []string{"-from", "LAX", "-to", "MEX", "-date", "2026-11-10", flag, "2026-12-01"}
			_, _, err := Parse(args, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
				t.Fatalf("expected an unsupported flag error, got %v", err)
			}
		})
	}
}

func TestHelpOnlyAdvertisesSingleDateSearch(t *testing.T) {
	var output bytes.Buffer
	if err := Run([]string{"-help"}, io.Discard, &output); err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"-return", "-leg", "multi-city"} {
		if strings.Contains(output.String(), removed) {
			t.Fatalf("help still advertises %q", removed)
		}
	}
}
