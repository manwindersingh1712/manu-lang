package parser

import (
	"strings"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// blocks reads lines into blocks. It is called again for the inside of
// quotes and named blocks; inNamed is true inside a named block.
func (p *parser) blocks(lines []line, inNamed bool) []ast.Block {
	var out []ast.Block
	var para []line    // lines of the paragraph being read
	var list *ast.List // the list being read, or nil
	var item []line    // lines of the list item being read

	endPara := func() {
		if len(para) > 0 {
			out = append(out, ast.Paragraph{Content: p.inline(para)})
			para = nil
		}
	}
	endItem := func() {
		if len(item) > 0 {
			list.Items = append(list.Items, ast.ListItem{Content: p.inline(item)})
			item = nil
		}
	}
	endList := func() {
		if list != nil {
			endItem()
			out = append(out, *list)
			list = nil
		}
	}
	endAll := func() {
		endPara()
		endList()
	}

	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		t := strings.TrimSpace(ln.text)

		switch {
		case t == "":
			endAll()

		case strings.HasPrefix(t, "//"):
			// A comment: not part of the output, and it ends nothing.

		case list != nil && indented(ln.text):
			if _, _, _, ok := listMarker(t); ok {
				p.errorf(ln.num, "lists cannot be nested")
				continue
			}
			item = append(item, line{ln.num, t})

		case strings.HasPrefix(t, "```"):
			endAll()
			i = p.codeBlock(lines, i, &out)

		case strings.HasPrefix(t, ":::"):
			endAll()
			if t == ":::" {
				p.errorf(ln.num, "::: closes a named block, but none is open")
				continue
			}
			i = p.namedBlock(lines, i, inNamed, &out)

		case strings.HasPrefix(t, "::"):
			endAll()
			p.errorf(ln.num, "details (::) must come before the body")

		case t[0] == '=':
			endAll()
			if h, ok := p.heading(ln.num, t); ok {
				out = append(out, h)
			}

		case strings.Trim(t, "-") == "" && len(t) >= 3:
			endAll()
			if t != "---" {
				p.errorf(ln.num, "a divider is exactly ---")
				continue
			}
			out = append(out, ast.Divider{})

		case t[0] == '>':
			endAll()
			var inner []line
			j := i
			for ; j < len(lines); j++ {
				tt := strings.TrimSpace(lines[j].text)
				if tt == "" || tt[0] != '>' {
					break
				}
				inner = append(inner, line{lines[j].num, p.quoteText(lines[j])})
			}
			out = append(out, ast.Quote{Blocks: p.blocks(inner, inNamed)})
			i = j - 1

		case strings.HasPrefix(t, "!["):
			endAll()
			if f, ok := p.figure(ln.num, t); ok {
				out = append(out, f)
			}

		default:
			if ordered, num, text, ok := listMarker(t); ok {
				endPara()
				if list != nil && list.Ordered != ordered {
					endList()
				}
				if list == nil {
					list = &ast.List{Ordered: ordered}
				}
				endItem()
				if want := len(list.Items) + 1; ordered && num != want {
					p.errorf(ln.num, "this list item should be numbered %d", want)
				}
				if text == "" {
					p.errorf(ln.num, "list item has no text")
					list.Items = append(list.Items, ast.ListItem{})
					continue
				}
				item = []line{{ln.num, text}}
				continue
			}
			if list != nil {
				p.errorf(ln.num, "indent this line by two spaces to continue the list item, or leave a blank line before it")
				endList()
			}
			para = append(para, line{ln.num, t})
		}
	}
	endAll()
	return out
}

// quoteText removes the "> " from a quote line, keeping the rest as written.
func (p *parser) quoteText(ln line) string {
	s := strings.TrimLeft(ln.text, " \t")[1:]
	if s == "" {
		return ""
	}
	if s[0] != ' ' {
		p.errorf(ln.num, "write a space after >")
		return s
	}
	return s[1:]
}
