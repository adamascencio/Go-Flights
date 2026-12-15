package googleflights

import (
	"os"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for _, tc := range []struct {
		name, curr string
		n          int
		err        error
	}{
		{"USD", "USD", 2, nil},
		{"EUR", "EUR", 1, nil},
		{"metro", "USD", 2, nil},
		{"round", "USD", 2, nil},
		{"empty", "USD", 0, nil},
		{"blocked", "USD", 0, ErrBlocked},
		{"home", "USD", 0, ErrRouteNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, e := os.ReadFile("testdata/" + tc.name + ".html")
			if e != nil {
				t.Fatal(e)
			}
			r, e := ParseResults(b, "2027-01-20", tc.curr)
			if e != tc.err || len(r) != tc.n {
				t.Fatalf("%+v %v", r, e)
			}
			if tc.n == 0 {
				return
			}
			f := r[0]
			if f.Currency != tc.curr || f.Departure.LocalTime[:10] != f.Date || len(f.FareNotes) == 0 || (f.PriceBasis == "round_trip_total") != (tc.name == "round") {
				t.Fatal(f)
			}
			if tc.name == "USD" && (r[1].TotalLayoverMinutes != 431 || r[1].Layovers[0].City != "Las Vegas" || len(r[1].Airlines) != 2 || r[1].DurationMinutes != 730) {
				t.Fatal(r)
			}
			if tc.name == "metro" && f.Arrival.AirportName == r[1].Arrival.AirportName {
				t.Fatal(r)
			}
		})
	}
	for _, html := range []string{"unknown", `<title>A to B | Google Flights</title><a role="link" aria-label="From broken"></a>`} {
		if _, e := ParseResults([]byte(html), "2027-01-20", "USD"); e != ErrUnrecognizedPage {
			t.Fatal(e)
		}
	}
}

func TestYearAndLayovers(t *testing.T) {
	b, _ := os.ReadFile("testdata/EUR.html")
	s := strings.Replace(string(b), "January 20", "December 31", 1)
	s = strings.Replace(s, "January 20", "January 1", 1)
	s = strings.Replace(s, "Select flight", "Layover (2 of 2) is a 30 min layover at St. Louis Airport. Select flight", 1)
	r, e := ParseResults([]byte(s), "2026-12-31", "EUR")
	if e != nil || r[0].Arrival.LocalTime != "2027-01-01T22:10" || r[0].TotalLayoverMinutes != 120 || r[0].Layovers[1].AirportName != "St. Louis Airport" {
		t.Fatal(r, e)
	}
}
