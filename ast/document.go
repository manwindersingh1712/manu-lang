package ast

// Document is a parsed .manu file: its details, then its blocks in the order
// they appear.
type Document struct {
	Details Details `json:"details"`
	Blocks  []Block `json:"blocks"`
}

// Details are the ":: key value" lines at the top of a post.
type Details struct {
	Title   string   `json:"title,omitempty"`
	Summary string   `json:"summary,omitempty"`
	Hero    string   `json:"hero,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Date    string   `json:"date,omitempty"`
	Status  string   `json:"status,omitempty"`
	Author  string   `json:"author,omitempty"`
	Slug    string   `json:"slug,omitempty"`

	// HeroLine is the line of the hero detail, so a missing hero file can be
	// reported where it was written.
	HeroLine int `json:"-"`
}
