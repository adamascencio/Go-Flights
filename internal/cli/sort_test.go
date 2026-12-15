package cli

import (
	"io"
	"reflect"
	"strings"
	"testing"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestSortResults(t *testing.T) {
	flights := []gf.FlightResult{
		{Airlines: []string{"A"}, Date: "12/31", Departure: gf.AirportTime{LocalTime: "12:00"}, Arrival: gf.AirportTime{LocalTime: "2027-01-01T00:05"}, Price: 300, TotalLayoverMinutes: 75},
		{Airlines: []string{"B"}, Date: "12/31", Departure: gf.AirportTime{LocalTime: "00:00"}, Arrival: gf.AirportTime{LocalTime: "2026-12-31T23:00"}, Price: 100, TotalLayoverMinutes: 60},
		{Airlines: []string{"C"}, Date: "12/31", Departure: gf.AirportTime{LocalTime: "09:00"}, Arrival: gf.AirportTime{LocalTime: "2026-12-31T12:00"}, Price: 100},
		{Airlines: []string{"D"}, Date: "12/31", Departure: gf.AirportTime{LocalTime: "22:00"}, Arrival: gf.AirportTime{LocalTime: "2027-01-01T01:00"}, Price: 200, TotalLayoverMinutes: 90},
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
			var fields []string
			if tc.sort != "" {
				fields = strings.Split(strings.ReplaceAll(tc.sort, " ", ""), ",")
			}
			sortResults(results, fields)
			var got []string
			for _, flight := range results {
				got = append(got, flight.Airlines[0])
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
			request, _, err := Parse([]string{"-from", "LAX", "-to", "MEX", "-date", "2026-11-10", "-sort", value}, io.Discard)
			if value == "invalid" || value == "price,invalid" || value == "price," || value == ",price" {
				if err == nil {
					t.Fatal("expected invalid sort to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(request.Sort, ",") != value {
				t.Fatalf("got sort %q, want %q", strings.Join(request.Sort, ","), value)
			}
		})
	}
}

func TestSortResultsMultipleFields(t *testing.T) {
	flights := []gf.FlightResult{
		{Airlines: []string{"A"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "10:00"}, Price: 200},
		{Airlines: []string{"B"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "09:00"}, Price: 100},
		{Airlines: []string{"C"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "08:00"}, Price: 100},
		{Airlines: []string{"D"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "08:00"}, Price: 100},
		{Airlines: []string{"E"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "07:00"}, Price: 1, TotalLayoverMinutes: 60},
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
			var fields []string
			if tc.sort != "" {
				fields = strings.Split(strings.ReplaceAll(tc.sort, " ", ""), ",")
			}
			sortResults(results, fields)
			var got []string
			for _, flight := range results {
				got = append(got, flight.Airlines[0])
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
