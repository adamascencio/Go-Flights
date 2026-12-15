package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"strings"
	"testing"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestParseOutput(t *testing.T) {
	for _, format := range []string{"", "json", "table", "xml", "JSON"} {
		t.Run("format="+format, func(t *testing.T) {
			args := []string{"-from", "LAX", "-to", "MEX", "-date", day(5)}
			if format != "" {
				args = append(args, "-output", format)
			}
			_, options, err := Parse(args, io.Discard)
			if format == "xml" || format == "JSON" {
				if err == nil || !strings.Contains(err.Error(), "invalid -output") {
					t.Fatalf("expected invalid output error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := format
			if want == "" {
				want = "table"
			}
			if options.Output != want {
				t.Fatalf("output = %q, want %q", options.Output, want)
			}
		})
	}
}

func TestPrintResultsJSON(t *testing.T) {
	results := []gf.FlightResult{{
		Airlines: []string{"Airline <Example>"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "9:00 AM"},
		Arrival: gf.AirportTime{LocalTime: "11/11 1:00 AM"}, DurationMinutes: 960,
		Price: 123, Currency: "USD", PriceBasis: "one way",
		TotalLayoverMinutes: 120,
	}}
	var output bytes.Buffer
	res := response{Version: schemaVersion}
	res.finish(results)
	if err := printResults(&output, res, Options{Output: "json"}); err != nil {
		t.Fatal(err)
	}
	var decoded response
	if json.Unmarshal(output.Bytes(), &decoded) != nil || decoded.Count != 1 || decoded.Results[0].Price.Amount != 123 || strings.Count(output.String(), "\n") != 1 {
		t.Fatal(output.String())
	}
	output.Reset()
	res.finish(nil)
	if err := printResults(&output, res, Options{Output: "json", Pretty: true}); err != nil || !strings.Contains(output.String(), `"results": []`) {
		t.Fatal(output.String())
	}
}

func TestPrintResultsTableAlignment(t *testing.T) {
	results := []gf.FlightResult{
		{Airlines: []string{"A"}, Date: "11/10", Departure: gf.AirportTime{LocalTime: "9:00 AM"}, Arrival: gf.AirportTime{LocalTime: "1:00 PM"}, Price: 9},
		{Airlines: []string{"A much longer airline"}, Date: "11/11", Departure: gf.AirportTime{LocalTime: "11:00 AM"}, Arrival: gf.AirportTime{LocalTime: "11:00 PM"}, Price: 1234,
			TotalLayoverMinutes: 135},
	}
	var output bytes.Buffer
	var res response
	res.finish(results)
	if err := printResults(&output, res, Options{Output: "table"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(output.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected header and two rows, got %q", output.String())
	}
	columns := [][]string{
		{"Departure Date", "11/10", "11/11"},
		{"Departure Time", "9:00 AM", "11:00 AM"},
		{"Arrival Time", "1:00 PM", "11:00 PM"},
		{"Price", "9", "1234"},
	}
	for _, column := range columns {
		want := strings.Index(lines[0], column[0])
		for i := 1; i < len(lines); i++ {
			if got := strings.LastIndex(lines[i], column[i]); got != want {
				t.Errorf("column %q starts at %d in row %d, want %d", column[0], got, i, want)
			}
		}
	}
	if !strings.Contains(lines[2], "135 min") || strings.Contains(output.String(), "\t") {
		t.Fatalf("unexpected table rendering: %q", output.String())
	}
}

type failingOutput struct{ err error }

func (w failingOutput) Write([]byte) (int, error) { return 0, w.err }

func TestPrintResultsWriteError(t *testing.T) {
	want := errors.New("output unavailable")
	for _, format := range []string{"json", "table"} {
		if err := printResults(failingOutput{want}, response{}, Options{Output: format}); !errors.Is(err, want) {
			t.Errorf("%s output error = %v, want %v", format, err, want)
		}
	}
}
