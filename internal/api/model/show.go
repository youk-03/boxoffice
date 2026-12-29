// Package model defines the data types used by the api.
package model

import "time"

// Show is one event, as returned by the public API.
type Show struct {
	ID         int       `json:"id"`
	Name       string    `json:"name"`
	StartTime  time.Time `json:"start_time"`
	Performers []string  `json:"performers"`
	Hall       string    `json:"hall"`
}

// ShowDetails is one show with everything its detail page needs.
// It is a separate type from Show, because the list and the details evolve
// differently (see the decision log in docs/design.md).
type ShowDetails struct {
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	StartTime  time.Time   `json:"start_time"`
	Performers []Performer `json:"performers"`
	Hall       Hall        `json:"hall"`
	Zones      []Zone      `json:"zones"` // only the zones sold for this show
}
