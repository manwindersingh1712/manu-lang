package manu

// Document is a parsed .manu file.
type Document struct {
	Paragraphs []Paragraph
}

// Paragraph is one block of text, with its lines joined by single spaces.
type Paragraph struct {
	Text string
}
