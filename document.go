package manu

import "strings"

// Document is a parsed .manu file: its details, then its blocks in the order
// they appear.
type Document struct {
	Details Details `json:"details"`
	Blocks  []Block `json:"blocks"`
}

// Details are the ":: key value" lines at the top of a post.
type Details struct {
	Title   string `json:"title,omitempty"`
	Summary string `json:"summary,omitempty"`
	Hero    string `json:"hero,omitempty"`
	Tags    string `json:"tags,omitempty"`
	Date    string `json:"date,omitempty"`
	Status  string `json:"status,omitempty"`
	Author  string `json:"author,omitempty"`
	Slug    string `json:"slug,omitempty"`

	// HeroLine is the line of the hero detail, so a missing hero file can be
	// reported where it was written.
	HeroLine int `json:"-"`
}

// TagList returns the tags as a list, with spaces around each tag removed.
func (d Details) TagList() []string {
	if d.Tags == "" {
		return nil
	}
	var tags []string
	for _, t := range strings.Split(d.Tags, ",") {
		tags = append(tags, strings.TrimSpace(t))
	}
	return tags
}

// Block is one piece of a document, such as a paragraph or a heading.
// The unexported method means only this package can define new kinds of block.
type Block interface {
	block()
}

// Paragraph is one block of text, with its lines joined by single spaces.
type Paragraph struct {
	Content []Inline
}

// Heading is a section title. Level is 1 for "=", 2 for "==" and 3 for "===".
// ID is unique within the document, for links such as #why-git.
type Heading struct {
	Level int
	Text  string
	ID    string
}

// Divider is a "---" line.
type Divider struct{}

// List is a bullet list ("- ") or a numbered list ("1. ").
type List struct {
	Ordered bool
	Items   []ListItem
}

// ListItem is one entry of a list: a single paragraph of inline text.
type ListItem struct {
	Content []Inline
}

// Quote holds the blocks written after "> ".
type Quote struct {
	Blocks []Block
}

// CodeBlock is the text between two ``` lines, kept exactly as written.
type CodeBlock struct {
	Lang string
	Code string
}

// NamedBlock is a "::: kind" block such as a note or a dated update.
// Date is set only for updates.
type NamedBlock struct {
	Kind   string
	Date   string
	Blocks []Block
}

// Figure is a picture on its own line, with its caption.
type Figure struct {
	Caption string
	Src     string
	Line    int
}

func (Paragraph) block()  {}
func (Heading) block()    {}
func (Divider) block()    {}
func (List) block()       {}
func (Quote) block()      {}
func (CodeBlock) block()  {}
func (NamedBlock) block() {}
func (Figure) block()     {}

// Inline is a piece of text inside a paragraph or list item.
type Inline interface {
	inline()
}

// Text is plain text.
type Text struct {
	Text string
}

// Code is a `code` span. Its text is kept exactly as written.
type Code struct {
	Text string
}

// Strong is *strong* text.
type Strong struct {
	Content []Inline
}

// Emphasis is _emphasised_ text.
type Emphasis struct {
	Content []Inline
}

// Link is [text](url).
type Link struct {
	Content []Inline
	URL     string
}

func (Text) inline()     {}
func (Code) inline()     {}
func (Strong) inline()   {}
func (Emphasis) inline() {}
func (Link) inline()     {}
