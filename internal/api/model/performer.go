package model

// Performer is an artist or a group playing in a show.
type Performer struct {
	Name string `json:"name"`
	Type string `json:"type"` // e.g. "band", "singer"
}
