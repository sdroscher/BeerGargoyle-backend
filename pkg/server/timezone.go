package server

import (
	"errors"
	"fmt"
	"time"
)

// localZoneName is the name time.LoadLocation gives the server-local zone, which clients must not send.
const localZoneName = "Local"

var errNotIANAZone = errors.New("not an IANA time zone name")

// loadTimeZone loads an IANA time zone sent by a client. An empty name is UTC.
func loadTimeZone(name string) (*time.Location, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNotIANAZone, err)
	}

	if loc.String() == localZoneName {
		return nil, errNotIANAZone
	}

	return loc, nil
}

// calendarDay returns the date it is in loc at instant, in the form advent calendar days are stored:
// midnight UTC of that date.
func calendarDay(instant time.Time, loc *time.Location) time.Time {
	year, month, day := instant.In(loc).Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
