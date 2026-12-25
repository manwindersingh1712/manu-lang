package ast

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
