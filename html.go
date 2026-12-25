package manu

import (
	"html"
	"strconv"
	"strings"
)

// HTML writes doc as HTML: the title as <h1>, then the body.
func HTML(doc Document) string {
	var b strings.Builder
	if doc.Details.Title != "" {
		b.WriteString("<h1>" + html.EscapeString(doc.Details.Title) + "</h1>\n")
	}
	writeBlocks(&b, doc.Blocks)
	return b.String()
}

// BodyHTML writes only the blocks of doc, for pages that place the title
// themselves. All text is escaped. Heading levels start at <h2>, because the
// post title is the <h1>.
func BodyHTML(doc Document) string {
	var b strings.Builder
	writeBlocks(&b, doc.Blocks)
	return b.String()
}

var namedLabels = map[string]string{
	"note":    "Note",
	"tip":     "Tip",
	"warning": "Warning",
	"take":    "My take",
	"aside":   "Aside",
	"update":  "Update",
}

func writeBlocks(b *strings.Builder, blocks []Block) {
	for _, block := range blocks {
		switch bl := block.(type) {
		case Paragraph:
			b.WriteString("<p>")
			writeInline(b, bl.Content)
			b.WriteString("</p>\n")
		case Heading:
			tag := "h" + strconv.Itoa(bl.Level+1)
			b.WriteString("<" + tag + ` id="` + html.EscapeString(bl.ID) + `">`)
			b.WriteString(html.EscapeString(bl.Text))
			b.WriteString("</" + tag + ">\n")
		case Divider:
			b.WriteString("<hr>\n")
		case List:
			tag := "ul"
			if bl.Ordered {
				tag = "ol"
			}
			b.WriteString("<" + tag + ">\n")
			for _, item := range bl.Items {
				b.WriteString("<li>")
				writeInline(b, item.Content)
				b.WriteString("</li>\n")
			}
			b.WriteString("</" + tag + ">\n")
		case Quote:
			b.WriteString("<blockquote>\n")
			writeBlocks(b, bl.Blocks)
			b.WriteString("</blockquote>\n")
		case CodeBlock:
			b.WriteString("<pre><code")
			if bl.Lang != "" {
				b.WriteString(` class="language-` + html.EscapeString(bl.Lang) + `"`)
			}
			b.WriteString(">" + html.EscapeString(bl.Code) + "</code></pre>\n")
		case NamedBlock:
			b.WriteString(`<aside class="block block-` + bl.Kind + `">` + "\n")
			b.WriteString(`<div class="block-label">` + namedLabels[bl.Kind])
			if bl.Date != "" {
				b.WriteString(` · <time datetime="` + bl.Date + `">` + bl.Date + "</time>")
			}
			b.WriteString("</div>\n")
			writeBlocks(b, bl.Blocks)
			b.WriteString("</aside>\n")
		case Figure:
			caption := html.EscapeString(bl.Caption)
			b.WriteString("<figure>\n")
			b.WriteString(`<img src="` + html.EscapeString(bl.Src) + `" alt="` + caption + `" loading="lazy">` + "\n")
			b.WriteString("<figcaption>" + caption + "</figcaption>\n")
			b.WriteString("</figure>\n")
		}
	}
}

func writeInline(b *strings.Builder, nodes []Inline) {
	for _, node := range nodes {
		switch n := node.(type) {
		case Text:
			b.WriteString(html.EscapeString(n.Text))
		case Code:
			b.WriteString("<code>" + html.EscapeString(n.Text) + "</code>")
		case Strong:
			b.WriteString("<strong>")
			writeInline(b, n.Content)
			b.WriteString("</strong>")
		case Emphasis:
			b.WriteString("<em>")
			writeInline(b, n.Content)
			b.WriteString("</em>")
		case Link:
			b.WriteString(`<a href="` + html.EscapeString(n.URL) + `">`)
			writeInline(b, n.Content)
			b.WriteString("</a>")
		}
	}
}
