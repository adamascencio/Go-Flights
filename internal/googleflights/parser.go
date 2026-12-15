package googleflights

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type FlightResult struct {
	Date                                 string
	Airlines                             []string
	Departure, Arrival                   AirportTime
	DurationMinutes, TotalLayoverMinutes int
	Price                                int
	Currency, PriceBasis                 string
	Layovers                             []Layover
	FareNotes                            []string
}

type AirportTime struct {
	AirportName string `json:"airport_name"`
	LocalTime   string `json:"local_time"`
}

type Layover struct {
	Minutes     int    `json:"minutes"`
	AirportName string `json:"airport_name"`
	City        string `json:"city,omitempty"`
}

var (
	summaryRE = regexp.MustCompile(
		`^From ([0-9,]+) [^.]+?( round trip total)?\.\s*(.*?)(?:Nonstop|[0-9]+ stops?) flights? with (.+?)\. ` +
			`Leaves (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?) ` +
			`and arrives at (.+?) at (\d{1,2}:\d{2} [AP]M) on (.+?)\. ` +
			`Total duration (.+?)\.(.*)$`)
	carriersRE = regexp.MustCompile(`,? and |, `)
	// Keep the next layover or baggage note separate from names such as St. Louis.
	layoverRE = regexp.MustCompile(`^Layover \(\d+ of \d+\) is an? (.+?) layover at (.+?)\.( Layover| [0-9]|$)`)
)

func minutes(s string) (int, error) {
	compact := strings.NewReplacer("hr", "h", "min", "m", " ", "").Replace(s)
	d, err := time.ParseDuration(compact)
	return int(d / time.Minute), err
}

// Labels omit years. Choose the closest calendar date, including flights
// crossing New Year or arriving a day earlier across the date line.
func localTime(search time.Time, date, clock string) (string, error) {
	if _, rest, ok := strings.Cut(date, ", "); ok {
		date = rest
	}
	for _, offset := range []int{0, 1, -1} {
		t, err := time.Parse("2006 January 2 3:04 PM", fmt.Sprintf("%d %s %s", search.Year()+offset, date, clock))
		if err == nil && t.Sub(search).Abs() < 183*24*time.Hour {
			return t.Format("2006-01-02T15:04"), nil
		}
	}
	return "", ErrUnrecognizedPage
}

func notes(s string) []string {
	out := []string{}
	for _, part := range strings.SplitAfter(s, ".") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func parseSummary(label string, search time.Time, currency string) (FlightResult, error) {
	f := FlightResult{Date: search.Format(time.DateOnly), Currency: currency, PriceBasis: "one_way", Layovers: []Layover{}}
	m := summaryRE.FindStringSubmatch(label)
	if m == nil {
		return f, ErrUnrecognizedPage
	}
	var err error
	f.Price, err = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	if err != nil {
		return f, err
	}
	if m[2] != "" {
		f.PriceBasis = "round_trip_total"
	}
	f.FareNotes = notes(m[3])
	f.Airlines = carriersRE.Split(m[4], -1)
	f.Departure.AirportName = m[5]
	f.Departure.LocalTime, err = localTime(search, m[7], m[6])
	if err != nil {
		return f, err
	}
	f.Arrival.AirportName = m[8]
	f.Arrival.LocalTime, err = localTime(search, m[10], m[9])
	if err != nil {
		return f, err
	}
	f.DurationMinutes, err = minutes(m[11])
	if err != nil {
		return f, err
	}
	tail := strings.TrimSpace(strings.TrimSuffix(m[12], "Select flight"))
	for strings.HasPrefix(tail, "Layover") {
		l := layoverRE.FindStringSubmatch(tail)
		if l == nil {
			return f, ErrUnrecognizedPage
		}
		dur, err := minutes(l[1])
		if err != nil {
			return f, err
		}
		name, city, _ := strings.Cut(l[2], " in ")
		f.Layovers = append(f.Layovers, Layover{dur, name, city})
		f.TotalLayoverMinutes += dur
		tail = strings.TrimSpace(tail[len(l[0])-len(l[3]):])
	}
	f.FareNotes = append(f.FareNotes, notes(tail)...)
	return f, nil
}

func ParseResults(body []byte, date, currency string) ([]FlightResult, error) {
	search, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, ErrUnrecognizedPage
	}
	title := strings.TrimSpace(doc.Find("title").First().Text())
	switch {
	case strings.HasPrefix(title, "Verifying"):
		return nil, ErrBlocked
	case strings.HasPrefix(title, "Find Cheap Flights Worldwide"):
		return nil, ErrRouteNotFound
	case !strings.Contains(title, " to ") || !strings.HasSuffix(title, " | Google Flights"):
		return nil, ErrUnrecognizedPage
	}
	results := []FlightResult{}
	seen := map[string]bool{}
	cards := doc.Find(`[role="link"][aria-label^="From "], [role="link"][aria-label*="Select flight"]`)
	cards.Each(func(_ int, s *goquery.Selection) {
		label := strings.Join(strings.Fields(s.AttrOr("aria-label", "")), " ")
		if seen[label] {
			return
		}
		seen[label] = true
		if f, err := parseSummary(label, search, currency); err == nil {
			results = append(results, f)
		}
	})
	if cards.Length() > 0 && len(results) == 0 {
		return nil, ErrUnrecognizedPage
	}
	return results, nil
}
