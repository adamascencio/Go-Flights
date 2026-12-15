package googleflights

import (
	"fmt"
	"html"
	"reflect"
	"testing"
)

func TestParseResultsLayovers(t *testing.T) {
	for _, basis := range []string{"", " round trip total"} {
		for _, tc := range []struct {
			name     string
			layovers []string
		}{
			{name: "nonstop"},
			{name: "one layover", layovers: []string{"Layover (1 of 1) is a 9 hr layover at George Bush Intercontinental Airport in Houston."}},
			{name: "multiple layovers", layovers: []string{
				"Layover (1 of 2) is a 1 hr 30 min layover at St. Louis Lambert International Airport.",
				"Layover (2 of 2) is a 2 hr layover at George Bush Intercontinental Airport in Houston.",
			}},
		} {
			t.Run(basis+"/"+tc.name, func(t *testing.T) {
				label := "From 189 US dollars" + basis + ". 1 stop flight with Frontier and Volaris. Leaves Los Angeles International Airport at 6:00 AM on Tuesday, November 10 and arrives at Mexico City International Airport at 10:55 PM on Tuesday, November 10. Total duration 14 hr 55 min."
				for _, layover := range tc.layovers {
					label += "  " + layover
				}
				label += " Select flight"
				body := []byte(fmt.Sprintf(`<div role="link" aria-label="%s"></div>`, html.EscapeString(label)))
				results, err := ParseResults(body)
				if err != nil {
					t.Fatal(err)
				}
				if len(results) != 1 {
					t.Fatalf("expected one result, got %d", len(results))
				}
				if !reflect.DeepEqual(results[0].Layovers, tc.layovers) {
					t.Fatalf("layovers = %#v, want %#v", results[0].Layovers, tc.layovers)
				}
				if results[0].FlightDuration != "14 hr 55 min" {
					t.Fatalf("unexpected duration %q", results[0].FlightDuration)
				}
			})
		}
	}
}
