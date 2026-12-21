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
