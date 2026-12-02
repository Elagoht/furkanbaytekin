package sections

// projectsView is the work shown on a page, in groups one under the other: each
// led by its large cards, two to a row, with smaller cards under them.
type projectsView struct {
	Label  string         `json:"label"`
	Groups []projectGroup `json:"groups"`
}

type projectGroup struct {
	Title    string    `json:"title"`
	Icon     string    `json:"icon"`
	Featured []project `json:"featured"`
	Items    []project `json:"items"`
}

type project struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	// Href is where the card leads; a card without one is not a link.
	Href string `json:"href"`
	// External opens the link in a new tab.
	External bool `json:"external"`
	// Role is Furkan's part in it, when it is not his alone.
	Role string `json:"role"`
	// Icon stands in for a missing image.
	Icon   string   `json:"icon"`
	Image  image    `json:"image"`
	Tags   []string `json:"tags"`
	Badges []string `json:"badges"`
}
