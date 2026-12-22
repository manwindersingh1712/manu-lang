package manu

import (
	"html"
	"strings"
)

// HTML writes doc as HTML, one <p> per paragraph, with all text escaped.
func HTML(doc Document) string {
	var b strings.Builder
	for _, p := range doc.Paragraphs {
		b.WriteString("<p>")
		b.WriteString(html.EscapeString(p.Text))
		b.WriteString("</p>\n")
	}
	return b.String()
}
