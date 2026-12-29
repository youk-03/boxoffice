package model

// Zone types, as stored in the database.
const (
	ZoneSeated   = "seated"
	ZoneStanding = "standing"
)

// Zone is a part of a hall, with its price for one show.
type Zone struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`     // ZoneSeated or ZoneStanding
	Capacity   int    `json:"capacity"` // seated: number of seats
	PriceCents int    `json:"price_cents"`
}
