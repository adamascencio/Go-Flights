package cli

import (
	"io"
	"reflect"
	"testing"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestSortResults(t *testing.T) {
	flights := []gf.FlightResult{
		{Airline: "A", DepartureDate: "12/31", DepartureTime: "12:00 PM", ArrivalDate: "01/1", ArrivalTime: "12:05 AM", Price: 300, Layovers: []string{"Layover (1 of 2) is a 30 min layover at X.", "Layover (2 of 2) is a 45 min layover at Y."}},
		{Airline: "B", DepartureDate: "12/31", DepartureTime: "12:00 AM", ArrivalDate: "12/31", ArrivalTime: "11:00 PM", Price: 100, Layovers: []string{"Layover (1 of 1) is a 1 hr layover at X."}},
		{Airline: "C", DepartureDate: "12/31", DepartureTime: "9:00 AM", ArrivalDate: "12/31", ArrivalTime: "12:00 PM", Price: 100},
		{Airline: "D", DepartureDate: "12/31", DepartureTime: "10:00 PM", ArrivalDate: "01/1", ArrivalTime: "1:00 AM", Price: 200, Layovers: []string{"Layover (1 of 1) is a 1 hr 30 min layover at X."}},
	}
	for _, tc := range []struct {
		sort string
		want []string
	}{
		{"", []string{"A", "B", "C", "D"}},
		{"departure-time", []string{"B", "C", "A", "D"}},
		{"arrival-time", []string{"C", "B", "A", "D"}},
		{"price", []string{"B", "C", "D", "A"}},
		{"layover-duration", []string{"C", "B", "A", "D"}},
	} {
		t.Run(tc.sort, func(t *testing.T) {
			results := append([]gf.FlightResult(nil), flights...)
			if err := sortResults(results, tc.sort, "2026-12-31"); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, flight := range results {
				got = append(got, flight.Airline)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseSortFlag(t *testing.T) {
	for _, value := range []string{"departure-time", "arrival-time", "price", "layover-duration", "layover-duration,price", "price,arrival-time,departure-time", "invalid", "price,invalid", "price,", ",price"} {
		t.Run(value, func(t *testing.T) {
			_, options, err := Parse([]string{"-from", "LAX", "-to", "MEX", "-date", "2026-11-10", "-sort", value}, io.Discard)
			if value == "invalid" || value == "price,invalid" || value == "price," || value == ",price" {
				if err == nil {
					t.Fatal("expected invalid sort to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if options.Sort != value {
				t.Fatalf("got sort %q, want %q", options.Sort, value)
			}
		})
	}
}

func TestSortResultsMultipleFields(t *testing.T) {
	flights := []gf.FlightResult{
		{Airline: "A", DepartureDate: "11/10", DepartureTime: "10:00 AM", Price: 200},
		{Airline: "B", DepartureDate: "11/10", DepartureTime: "9:00 AM", Price: 100},
		{Airline: "C", DepartureDate: "11/10", DepartureTime: "8:00 AM", Price: 100},
		{Airline: "D", DepartureDate: "11/10", DepartureTime: "8:00 AM", Price: 100},
		{Airline: "E", DepartureDate: "11/10", DepartureTime: "7:00 AM", Price: 1, Layovers: []string{"Layover (1 of 1) is a 1 hr layover at X."}},
	}
	for _, tc := range []struct {
		sort string
		want []string
	}{
		{"layover-duration,price", []string{"B", "C", "D", "A", "E"}},
		{"price,layover-duration", []string{"E", "B", "C", "D", "A"}},
		{"layover-duration,price,departure-time", []string{"C", "D", "B", "A", "E"}},
		{"layover-duration, price", []string{"B", "C", "D", "A", "E"}},
	} {
		t.Run(tc.sort, func(t *testing.T) {
			results := append([]gf.FlightResult(nil), flights...)
			if err := sortResults(results, tc.sort, "2026-11-10"); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, flight := range results {
				got = append(got, flight.Airline)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSortResultsRejectsMalformedValues(t *testing.T) {
	for _, tc := range []struct {
		sort   string
		flight gf.FlightResult
	}{
		{"departure-time", gf.FlightResult{DepartureDate: "11/10", DepartureTime: "invalid"}},
		{"layover-duration", gf.FlightResult{Layovers: []string{"Layover (1 of 1) is a unknown layover at X."}}},
		{"layover-duration", gf.FlightResult{Layovers: []string{"invalid"}}},
	} {
		if err := sortResults([]gf.FlightResult{tc.flight}, tc.sort, "2026-11-10"); err == nil {
			t.Fatalf("expected error for %+v", tc)
		}
	}
}
