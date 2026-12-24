package manu

// Document is a parsed .manu file: its details, then its blocks in the order
// they appear.
type Document struct {
	Details Details
	Blocks  []Block
}

// Details are the ":: key value" lines at the top of a post.
type Details struct {
	Title   string
	Summary string
	Hero    string
	Tags    string
	Date    string
	Status  string
	Author  string
	Slug    string
}

// Block is one piece of a document, such as a paragraph or a heading.
// The unexported method means only this package can define new kinds of block.
type Block interface {
	block()
}

// Paragraph is one block of text, with its lines joined by single spaces.
type Paragraph struct {
	Text string
}

// Heading is a section title. Level is 1 for "=", 2 for "==" and 3 for "===".
// ID is unique within the document, for links such as #why-git.
type Heading struct {
	Level int
	Text  string
	ID    string
}

func (Paragraph) block() {}
func (Heading) block()   {}
