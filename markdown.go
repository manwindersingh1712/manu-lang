package manu

import (
	"strconv"
	"strings"
)

// Markdown writes doc as GitHub-flavoured Markdown, so a post reads well when
// browsing the repository. Named blocks become GitHub alerts.
func Markdown(doc Document) string {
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
func mdBlocks(blocks []Block) []string {
	var parts []string
	for _, block := range blocks {
		switch bl := block.(type) {
		case Paragraph:
			parts = append(parts, mdInline(bl.Content, true))
		case Heading:
			parts = append(parts, strings.Repeat("#", bl.Level+1)+" "+mdEscape(bl.Text, false))
		case Divider:
			parts = append(parts, "---")
		case List:
			var lines []string
			for i, item := range bl.Items {
				marker := "- "
				if bl.Ordered {
					marker = strconv.Itoa(i+1) + ". "
				}
				lines = append(lines, marker+mdInline(item.Content, false))
			}
			parts = append(parts, strings.Join(lines, "\n"))
		case Quote:
			parts = append(parts, quoteMD(strings.Join(mdBlocks(bl.Blocks), "\n\n")))
		case CodeBlock:
			fence := "```"
			for strings.Contains(bl.Code, fence) {
				fence += "`"
			}
			parts = append(parts, fence+bl.Lang+"\n"+bl.Code+"\n"+fence)
		case NamedBlock:
			head := mdAlerts[bl.Kind]
			if bl.Kind == "update" {
				head = "> **Update " + bl.Date + "**"
			}
			inner := strings.Join(mdBlocks(bl.Blocks), "\n\n")
			parts = append(parts, head+"\n>\n"+quoteMD(inner))
		case Figure:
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

func mdInline(nodes []Inline, lineStart bool) string {
	var b strings.Builder
	for i, node := range nodes {
		switch n := node.(type) {
		case Text:
			b.WriteString(mdEscape(n.Text, lineStart && i == 0))
		case Code:
			b.WriteString("`" + n.Text + "`")
		case Strong:
			b.WriteString("**" + mdInline(n.Content, false) + "**")
		case Emphasis:
			b.WriteString("_" + mdInline(n.Content, false) + "_")
		case Link:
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
			if _, _, _, ok := listMarker(out); ok {
				dot := strings.IndexByte(out, '.')
				out = out[:dot] + "\\" + out[dot:]
			}
		}
	}
	return out
}
