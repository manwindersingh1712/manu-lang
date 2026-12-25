package ast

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
