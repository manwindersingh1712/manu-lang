package manu

import (
	"html"
	"strconv"
	"strings"
)

// HTML writes doc as HTML, with all text escaped.
// Heading levels start at <h2>, because the post title is the <h1>.
func HTML(doc Document) string {
	var b strings.Builder
	if doc.Details.Title != "" {
		b.WriteString("<h1>")
		b.WriteString(html.EscapeString(doc.Details.Title))
		b.WriteString("</h1>\n")
	}
	for _, block := range doc.Blocks {
		switch bl := block.(type) {
		case Paragraph:
			b.WriteString("<p>")
			b.WriteString(html.EscapeString(bl.Text))
			b.WriteString("</p>\n")
		case Heading:
			tag := "h" + strconv.Itoa(bl.Level+1)
			b.WriteString("<" + tag + ` id="` + html.EscapeString(bl.ID) + `">`)
			b.WriteString(html.EscapeString(bl.Text))
			b.WriteString("</" + tag + ">\n")
		}
	}
	return b.String()
}
