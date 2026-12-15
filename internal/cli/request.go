package cli

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

type Request struct {
	DateEnd               *string  `json:"date_end,omitempty"`
	ReturnDate            *string  `json:"return_date,omitempty"`
	Limit                 *int     `json:"limit,omitempty"`
	From                  string   `json:"from"`
	To                    string   `json:"to"`
	Date                  string   `json:"date"`
	Adults                *int     `json:"adults,omitempty"`
	Children              *int     `json:"children,omitempty"`
	InfantsOnLap          *int     `json:"infants_on_lap,omitempty"`
	InfantsInSeat         *int     `json:"infants_in_seat,omitempty"`
	Cabin                 *string  `json:"cabin,omitempty"`
	MaxStops              *int     `json:"max_stops,omitempty"`
	MaxPrice              *int     `json:"max_price,omitempty"`
	Airlines              []string `json:"airlines,omitempty"`
	ExcludeAirlines       []string `json:"exclude_airlines,omitempty"`
	Connections           []string `json:"connections,omitempty"`
	ExcludeConnections    []string `json:"exclude_connections,omitempty"`
	MaxDurationMinutes    *int     `json:"max_duration_minutes,omitempty"`
	MaxLayoverMinutes     *int     `json:"max_layover_minutes,omitempty"`
	EarliestDepartureHour *int     `json:"earliest_departure_hour,omitempty"`
	LatestDepartureHour   *int     `json:"latest_departure_hour,omitempty"`
	EarliestArrivalHour   *int     `json:"earliest_arrival_hour,omitempty"`
	LatestArrivalHour     *int     `json:"latest_arrival_hour,omitempty"`
	HideSeparateTickets   *bool    `json:"hide_separate_tickets,omitempty"`
	LessEmissions         *bool    `json:"less_emissions,omitempty"`
	Currency              *string  `json:"currency,omitempty"`
	Sort                  []string `json:"sort,omitempty"`
}

func code(raw string, size int) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if len(value) != size {
		return "", fmt.Errorf("expected a %d-character code, got %q", size, raw)
	}
	for _, c := range value {
		if (c < 'A' || c > 'Z') && (size != 2 || c < '0' || c > '9') {
			return "", fmt.Errorf("invalid code %q", raw)
		}
	}
	return value, nil
}

var cabins = map[string]gf.Cabin{"economy": gf.CabinEconomy, "premium-economy": gf.CabinPremiumEconomy, "business": gf.CabinBusiness, "first": gf.CabinFirst}

type passenger struct {
	field string
	count *int
	kind  gf.PassengerType
}

func (r Request) passengers() []passenger {
	return []passenger{{"adults", r.Adults, gf.PassengerAdult}, {"children", r.Children, gf.PassengerChild}, {"infants_on_lap", r.InfantsOnLap, gf.PassengerInfantOnLap}, {"infants_in_seat", r.InfantsInSeat, gf.PassengerInfantInSeat}}
}

// Validate normalizes codes and applies defaults shared by flags and JSON.
func (r *Request) Validate() *Error {
	if r.Adults == nil {
		r.Adults = new(1)
	}
	if r.Currency == nil {
		r.Currency = new("USD")
	}
	if r.Cabin == nil {
		r.Cabin = new("economy")
	}
	for _, c := range []struct {
		name string
		ptr  *string
	}{{"from", &r.From}, {"to", &r.To}, {"currency", r.Currency}} {
		v, err := code(*c.ptr, 3)
		if err != nil {
			return invalid(c.name, "%s: %v", c.name, err)
		}
		*c.ptr = v
	}
	if r.From == r.To {
		return invalid("to", "origin and destination must differ")
	}
	if err := checkDate("date", r.Date); err != nil {
		return err
	}
	if r.DateEnd != nil {
		if r.ReturnDate != nil {
			return invalid("date_end", "date ranges only support one-way trips")
		}
		if err := checkDate("date_end", *r.DateEnd); err != nil {
			return err
		}
		start, _ := time.Parse(time.DateOnly, r.Date)
		if *r.DateEnd < r.Date {
			return invalid("date_end", "date_end precedes date")
		}
		if *r.DateEnd > start.AddDate(0, 0, 13).Format(time.DateOnly) {
			return invalid("date_end", "split the range into blocks of up to 14 dates")
		}
	}
	if r.ReturnDate != nil {
		if err := checkDate("return_date", *r.ReturnDate); err != nil {
			return err
		}
		if *r.ReturnDate < r.Date {
			return invalid("return_date", "return_date precedes date")
		}
	}
	if r.Limit != nil && *r.Limit < 0 {
		return invalid("limit", "limit must be nonnegative")
	}
	total := 0
	for _, p := range r.passengers() {
		if p.count == nil {
			continue
		}
		if *p.count < 0 || *p.count > 9 {
			return invalid(p.field, "%s must be between 0 and 9", p.field)
		}
		total += *p.count
		if total > 9 {
			return invalid(p.field, "provide no more than nine passengers")
		}
	}
	if *r.Adults < 1 {
		return invalid("adults", "provide at least one adult")
	}
	if r.InfantsOnLap != nil && *r.InfantsOnLap > *r.Adults {
		return invalid("infants_on_lap", "infants on laps cannot exceed adults")
	}
	*r.Cabin = strings.ToLower(*r.Cabin)
	if _, ok := cabins[*r.Cabin]; !ok {
		return invalid("cabin", "invalid cabin %q", *r.Cabin)
	}
	for _, n := range []struct {
		name  string
		value *int
		max   int64
	}{
		{"max_stops", r.MaxStops, 2}, {"max_price", r.MaxPrice, math.MaxUint32},
		{"max_duration_minutes", r.MaxDurationMinutes, math.MaxUint32}, {"max_layover_minutes", r.MaxLayoverMinutes, math.MaxUint32},
		{"earliest_departure_hour", r.EarliestDepartureHour, 23}, {"latest_departure_hour", r.LatestDepartureHour, 23},
		{"earliest_arrival_hour", r.EarliestArrivalHour, 23}, {"latest_arrival_hour", r.LatestArrivalHour, 23},
	} {
		if n.value != nil && (*n.value < 0 || int64(*n.value) > n.max) {
			return invalid(n.name, "%s must be between 0 and %d", n.name, n.max)
		}
	}
	if r.EarliestDepartureHour != nil && r.LatestDepartureHour != nil && *r.EarliestDepartureHour > *r.LatestDepartureHour {
		return invalid("latest_departure_hour", "departure start hour exceeds end hour")
	}
	if r.EarliestArrivalHour != nil && r.LatestArrivalHour != nil && *r.EarliestArrivalHour > *r.LatestArrivalHour {
		return invalid("latest_arrival_hour", "arrival start hour exceeds end hour")
	}
	for _, l := range []struct {
		name             string
		values, conflict []string
		size             int
	}{
		{"airlines", r.Airlines, nil, 2}, {"exclude_airlines", r.ExcludeAirlines, r.Airlines, 2},
		{"connections", r.Connections, nil, 3}, {"exclude_connections", r.ExcludeConnections, r.Connections, 3},
	} {
		for i, raw := range l.values {
			v, err := code(raw, l.size)
			if err != nil {
				return invalid(l.name, "%s: %v", l.name, err)
			}
			if slices.Contains(l.conflict, v) {
				return invalid(l.name, "%s cannot be both included and excluded", v)
			}
			l.values[i] = v
		}
	}
	for i, key := range r.Sort {
		key = strings.TrimSpace(key)
		switch key {
		case "departure-time", "arrival-time", "price", "layover-duration":
			r.Sort[i] = key
		default:
			return invalid("sort", "invalid sort field %q", key)
		}
	}
	return nil
}

func uintFilter(n *int) *uint32 {
	if n == nil {
		return nil
	}
	return new(uint32(*n))
}

// Queries builds the encoded search inputs after validation.
func (r Request) Queries() []gf.TFS {
	q := gf.NewTFS()
	q.Passengers = nil
	for _, p := range r.passengers() {
		if p.count != nil {
			for range *p.count {
				q.Passengers = append(q.Passengers, p.kind)
			}
		}
	}
	q.Cabin = new(cabins[*r.Cabin])
	q.MaxPriceAmount = uintFilter(r.MaxPrice)
	q.HideSeparateSelfTransferTickets = r.HideSeparateTickets
	leg := gf.FlightLeg{
		DepartureDate:             &r.Date,
		Origin:                    &gf.Place{EntityType: new(uint32(1)), EntityID: &r.From},
		Destination:               &gf.Place{EntityType: new(uint32(1)), EntityID: &r.To},
		MaxStops:                  uintFilter(r.MaxStops),
		MaxDurationMinutes:        uintFilter(r.MaxDurationMinutes),
		MaxLayoverMinutes:         uintFilter(r.MaxLayoverMinutes),
		IncludeAirlines:           r.Airlines,
		ExcludeAirlines:           r.ExcludeAirlines,
		IncludeConnectionAirports: r.Connections,
		ExcludeConnectionAirports: r.ExcludeConnections,
		DepartureStartHour:        uintFilter(r.EarliestDepartureHour),
		DepartureEndHourInclusive: uintFilter(r.LatestDepartureHour),
		ArrivalStartHour:          uintFilter(r.EarliestArrivalHour),
		ArrivalEndHourInclusive:   uintFilter(r.LatestArrivalHour),
	}
	if r.LessEmissions != nil && *r.LessEmissions {
		leg.EmissionsFlags = []uint32{1}
	}
	q.Legs = []gf.FlightLeg{leg}
	if r.ReturnDate != nil {
		q.TripType = new(gf.TripRoundTrip)
		back := leg
		back.Origin, back.Destination = leg.Destination, leg.Origin
		back.DepartureDate = r.ReturnDate
		back.DepartureStartHour, back.DepartureEndHourInclusive = nil, nil
		back.ArrivalStartHour, back.ArrivalEndHourInclusive = nil, nil
		q.Legs = append(q.Legs, back)
	}
	queries := []gf.TFS{q}
	if r.DateEnd != nil {
		d, _ := time.Parse(time.DateOnly, r.Date)
		for *leg.DepartureDate < *r.DateEnd {
			d = d.AddDate(0, 0, 1)
			leg.DepartureDate = new(d.Format(time.DateOnly))
			q.Legs = []gf.FlightLeg{leg}
			queries = append(queries, q)
		}
	}
	return queries
}

func checkDate(field, date string) *Error {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return invalid(field, "invalid %s %q, use YYYY-MM-DD", field, date)
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if d.Before(today.AddDate(0, 0, -1)) {
		return invalid(field, "%s %s is in the past", field, date)
	}
	if d.After(today.AddDate(0, 0, 331)) {
		return invalid(field, "%s must be within 331 days", field)
	}
	return nil
}
