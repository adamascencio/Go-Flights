package googleflights

import "errors"

var (
	ErrBlocked          = errors.New("Google Flights requested verification")
	ErrRouteNotFound    = errors.New("route not recognized, check the airport or metro codes")
	ErrUnrecognizedPage = errors.New("unrecognized Google Flights page or flight summaries")
	ErrUpstream         = errors.New("Google Flights request failed")
)
