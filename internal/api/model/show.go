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

// HardcodedShows stands in for the database until step 2.
var HardcodedShows = []Show{
	{
		ID:         1,
		Name:       "Rock Night",
		StartTime:  time.Date(2027, time.March, 12, 19, 30, 0, 0, time.UTC),
		Performers: []string{"The Foxes", "Luna"},
		Hall:       "Olympia",
	},
	{
		ID:         2,
		Name:       "Jazz Evening",
		StartTime:  time.Date(2027, time.April, 3, 18, 0, 0, 0, time.UTC),
		Performers: []string{"Luna"},
		Hall:       "Le Trianon",
	},
}
