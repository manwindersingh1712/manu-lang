package render

import (
	"testing"

	"github.com/manwindersingh1712/manu-lang/ast"
	"github.com/manwindersingh1712/manu-lang/parser"
)

// para is a paragraph holding only plain text.
func para(s string) ast.Paragraph {
	return ast.Paragraph{Content: []ast.Inline{ast.Text{Text: s}}}
}

// item is a list item holding only plain text.
func item(s string) ast.ListItem {
	return ast.ListItem{Content: []ast.Inline{ast.Text{Text: s}}}
}

// mustParse parses src, failing the test on any mistake.
func mustParse(t *testing.T, src string) ast.Document {
	t.Helper()
	doc, err := parser.Parse("f.manu", src)
	if err != nil {
		t.Fatalf("Parse(%q) failed:\n%v", src, err)
	}
	return doc
}
