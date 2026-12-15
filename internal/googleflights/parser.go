package googleflights

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type FlightResult struct {
	Airline        string
	DepartureTime  string
	DepartureDate  string
	ArrivalTime    string
	ArrivalDate    string
	FlightDuration string
	Price          int
	Currency       string
	PriceBasis     string
	Layovers       []string
}

var monthMap = map[string]string{
	"January":   "01",
	"February":  "02",
	"March":     "03",
	"April":     "04",
	"May":       "05",
	"June":      "06",
	"July":      "07",
	"August":    "08",
	"September": "09",
	"October":   "10",
	"November":  "11",
	"December":  "12",
}

var flightSummaryEnglishRoundTripRE = regexp.MustCompile(
	`^From ([0-9,]+) US dollars (.+?)\. ` +
		`.*?flights? with (.+?)\. ` +
		`Leaves (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?) ` +
		`and arrives at (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?)\. ` +
		`Total duration (.+?)\.(?:\s+(Layover .*))?`,
)

var flightSummaryEnglishOneWayRE = regexp.MustCompile(
	`^From ([0-9,]+) US dollars\.\s*` +
		`.*?flights? with (.+?)\. ` +
		`Leaves (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?) ` +
		`and arrives at (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?)\. ` +
		`Total duration (.+?)\.(?:\s+(Layover .*))?`,
)

var layoverStartRE = regexp.MustCompile(`Layover \(\d+ of \d+\) is `)

func parseLayovers(summary string) []string {
	summary = strings.TrimSpace(strings.TrimSuffix(summary, "Select flight"))
	starts := layoverStartRE.FindAllStringIndex(summary, -1)
	var layovers []string
	for i, start := range starts {
		end := len(summary)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		layovers = append(layovers, strings.TrimSpace(summary[start[0]:end]))
	}
	return layovers
}

func parseDate(date string) (error, string) {
	parts := strings.Split(date, " ")
	partsLength := len(parts)
	day := parts[partsLength-1]

	if len(day) > 2 {
		return fmt.Errorf("invalid date format %s", date), ""
	}
	month := parts[partsLength-2]
	monthNum, ok := monthMap[month]
	if !ok {
		return fmt.Errorf("invalid date format %s", date), ""
	}
	return nil, fmt.Sprintf("%s/%s", monthNum, day)
}

func parseAirline(airline string) string {
	if !strings.Contains(airline, ".") {
		return airline
	}
	parts := strings.Split(airline, ".")
	return parts[0]
}

func ParseResults(body []byte) ([]FlightResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var results []FlightResult
	var parseErr error
	seen := make(map[string]bool)

	doc.Find(`[role="link"][aria-label^="From "]`).
		EachWithBreak(func(_ int, s *goquery.Selection) bool {
			label, _ := s.Attr("aria-label")
			// Google uses Unicode spaces, including U+202F before AM and PM.
			label = strings.Join(strings.Fields(label), " ")
			if seen[label] {
				return true
			}

			m := flightSummaryEnglishRoundTripRE.FindStringSubmatch(label)
			if m == nil {
				if oneWay := flightSummaryEnglishOneWayRE.FindStringSubmatch(label); oneWay != nil {
					// One-way labels omit the price basis; align their captures with round-trip labels.
					m = append([]string{oneWay[0], oneWay[1], "one way"}, oneWay[2:]...)
				}
			}
			if m == nil {
				parseErr = fmt.Errorf(
					"unrecognized flight summary: %q", label,
				)
				return false
			}

			price, err := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			if err != nil {
				parseErr = fmt.Errorf("failed to parse price: %w", err)
				return false
			}

			err, departureDate := parseDate(m[6])
			if err != nil {
				parseErr = fmt.Errorf("failed to parse departure date: %w", err)
				return false
			}
			err, arrivalDate := parseDate(m[9])
			if err != nil {
				parseErr = fmt.Errorf("failed to parse arrival date: %w", err)
				return false
			}

			seen[label] = true
			results = append(results, FlightResult{
				Airline:        parseAirline(m[3]),
				DepartureTime:  m[5],
				DepartureDate:  departureDate,
				ArrivalTime:    m[8],
				ArrivalDate:    arrivalDate,
				FlightDuration: m[10],
				Price:          price,
				Currency:       "USD",
				PriceBasis:     m[2],
				Layovers:       parseLayovers(m[11]),
			})
			return true
		})

	if parseErr != nil {
		return nil, parseErr
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no matching flight summaries found")
	}

	return results, nil
}
