package sections

// recordsView is a shelf of vinyl records: each a sleeve with its disc showing,
// and where to listen to it.
type recordsView struct {
	Label string   `json:"label"`
	Intro string   `json:"intro"`
	Items []record `json:"items"`
}

type record struct {
	Artist string `json:"artist"`
	Album  string `json:"album"`
	// Cover is the sleeve's front, which the disc's label shows too.
	Cover   image  `json:"cover"`
	Spotify string `json:"spotify"`
	YouTube string `json:"youtube"`
}
