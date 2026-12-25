package render

import (
	"strconv"
	"strings"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// Markdown writes doc as GitHub-flavoured Markdown, so a post reads well when
// browsing the repository. Named blocks become GitHub alerts.
func Markdown(doc ast.Document) string {
	var parts []string
	if doc.Details.Title != "" {
		parts = append(parts, "# "+mdEscape(doc.Details.Title, true))
	}
	if doc.Details.Summary != "" {
		parts = append(parts, "_"+mdEscape(doc.Details.Summary, false)+"_")
	}
	parts = append(parts, mdBlocks(doc.Blocks)...)
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "\n\n") + "\n"
}

var mdAlerts = map[string]string{
	"note":    "> [!NOTE]",
	"tip":     "> [!TIP]",
	"warning": "> [!WARNING]",
	"take":    "> [!IMPORTANT]\n> **My take**",
	"aside":   "> **Aside**",
}

// mdBlocks returns each block as Markdown text. Blocks are joined by a blank
// line.
func mdBlocks(blocks []ast.Block) []string {
	var parts []string
	for _, block := range blocks {
		switch bl := block.(type) {
		case ast.Paragraph:
			parts = append(parts, mdInline(bl.Content, true))
		case ast.Heading:
			parts = append(parts, strings.Repeat("#", bl.Level+1)+" "+mdEscape(bl.Text, false))
		case ast.Divider:
			parts = append(parts, "---")
		case ast.List:
			var lines []string
			for i, item := range bl.Items {
				marker := "- "
				if bl.Ordered {
					marker = strconv.Itoa(i+1) + ". "
				}
				lines = append(lines, marker+mdInline(item.Content, false))
			}
			parts = append(parts, strings.Join(lines, "\n"))
		case ast.Quote:
			parts = append(parts, quoteMD(strings.Join(mdBlocks(bl.Blocks), "\n\n")))
		case ast.CodeBlock:
			fence := "```"
			for strings.Contains(bl.Code, fence) {
				fence += "`"
			}
			parts = append(parts, fence+bl.Lang+"\n"+bl.Code+"\n"+fence)
		case ast.NamedBlock:
			head := mdAlerts[bl.Kind]
			if bl.Kind == "update" {
				head = "> **Update " + bl.Date + "**"
			}
			inner := strings.Join(mdBlocks(bl.Blocks), "\n\n")
			parts = append(parts, head+"\n>\n"+quoteMD(inner))
		case ast.Figure:
			parts = append(parts, "!["+mdEscape(bl.Caption, false)+"]("+bl.Src+")")
		}
	}
	return parts
}

// quoteMD puts "> " in front of every line of s.
func quoteMD(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l == "" {
			lines[i] = ">"
		} else {
			lines[i] = "> " + l
		}
	}
	return strings.Join(lines, "\n")
}

func mdInline(nodes []ast.Inline, lineStart bool) string {
	var b strings.Builder
	for i, node := range nodes {
		switch n := node.(type) {
		case ast.Text:
			b.WriteString(mdEscape(n.Text, lineStart && i == 0))
		case ast.Code:
			b.WriteString("`" + n.Text + "`")
		case ast.Strong:
			b.WriteString("**" + mdInline(n.Content, false) + "**")
		case ast.Emphasis:
			b.WriteString("_" + mdInline(n.Content, false) + "_")
		case ast.Link:
			b.WriteString("[" + mdInline(n.Content, false) + "](" + n.URL + ")")
		}
	}
	return b.String()
}

// mdEscape puts a backslash before characters Markdown would treat as
// formatting. At the start of a line it also escapes characters that would
// start a heading, list or quote.
func mdEscape(s string, lineStart bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if strings.IndexByte("\\`*_[]<>|", c) >= 0 {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	out := b.String()
	if lineStart && out != "" {
		switch {
		case strings.IndexByte("#-+=", out[0]) >= 0:
			out = "\\" + out
		default:
			if dot, ok := numberedListStart(out); ok {
				out = out[:dot] + "\\" + out[dot:]
			}
		}
	}
	return out
}

// numberedListStart reports whether s starts the way a Markdown numbered list
// item does, digits then a dot then a space or the end, and where the dot is.
func numberedListStart(s string) (dot int, ok bool) {
	digits := 0
	for digits < len(s) && s[digits] >= '0' && s[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits == len(s) || s[digits] != '.' {
		return 0, false
	}
	if digits+1 < len(s) && s[digits+1] != ' ' {
		return 0, false
	}
	return digits, true
}
