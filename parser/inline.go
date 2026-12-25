package parser

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// escapable are the characters a backslash makes literal.
const escapable = "\\`*_[]()!:=>-#./"

// inline joins the lines of a paragraph or list item and reads the text
// inside them. Mistakes are reported on the line where they happen.
func (p *parser) inline(lines []line) []ast.Inline {
	var b strings.Builder
	starts := make([]int, len(lines)) // where each line starts in the joined text
	for i, l := range lines {
		if i > 0 {
			b.WriteByte(' ')
		}
		starts[i] = b.Len()
		b.WriteString(l.text)
	}

	ip := &inlineParser{s: b.String()}
	nodes, _ := ip.run(0)
	for _, e := range ip.errs {
		i := sort.SearchInts(starts, e.at+1) - 1
		p.errorf(lines[i].num, "%s", e.msg)
	}
	return nodes
}

type inlineErr struct {
	at  int // byte offset in the joined text
	msg string
}

// inlineParser reads text inside a line in one pass. Markers that are open
// are kept on a stack, so a closing marker can be matched to its opener.
type inlineParser struct {
	s    string
	pos  int
	open []byte // '*', '_' or ']' for each marker that is open
	errs []inlineErr
}

func (p *inlineParser) fail(at int, msg string) {
	p.errs = append(p.errs, inlineErr{at, msg})
}

func (p *inlineParser) isOpen(c byte) bool {
	return strings.IndexByte(string(p.open), c) >= 0
}

// run reads until closer, or to the end of the text when closer is 0.
// closed is false if the text ended, or a marker that belongs to an outer
// level was found, before closer.
func (p *inlineParser) run(closer byte) (nodes []ast.Inline, closed bool) {
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			nodes = append(nodes, ast.Text{Text: text.String()})
			text.Reset()
		}
	}

	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == '\\':
			if p.pos+1 < len(p.s) && strings.IndexByte(escapable, p.s[p.pos+1]) >= 0 {
				text.WriteByte(p.s[p.pos+1])
				p.pos += 2
			} else {
				text.WriteByte('\\')
				p.pos++
			}

		case c == '`':
			end := strings.IndexByte(p.s[p.pos+1:], '`')
			if end < 0 {
				p.fail(p.pos, "` is never closed (write \\` for a literal backtick)")
				text.WriteString(p.s[p.pos:])
				p.pos = len(p.s)
				continue
			}
			if end == 0 {
				p.fail(p.pos, "empty code span ``")
			} else {
				flush()
				nodes = append(nodes, ast.Code{Text: p.s[p.pos+1 : p.pos+1+end]})
			}
			p.pos += end + 2

		case (c == '*' || c == '_') && p.isOpen(c) && p.canClose():
			flush()
			if c == closer {
				p.pos++
				return nodes, true
			}
			return nodes, false // closes an outer marker: leave it for that level

		case c == ']' && p.isOpen(']'):
			flush()
			if c == closer {
				p.pos++
				return nodes, true
			}
			return nodes, false

		case (c == '*' || c == '_') && p.canOpen():
			if p.isOpen(c) {
				p.fail(p.pos, string(c)+" cannot be nested inside "+string(c))
				text.WriteByte(c)
				p.pos++
				continue
			}
			flush()
			start := p.pos
			p.pos++
			inner, ok := p.nested(c)
			if !ok {
				p.fail(start, string(c)+" is never closed (write \\"+string(c)+" for a literal one)")
				nodes = append(nodes, ast.Text{Text: string(c)})
				nodes = append(nodes, inner...)
				continue
			}
			if c == '*' {
				nodes = append(nodes, ast.Strong{Content: inner})
			} else {
				nodes = append(nodes, ast.Emphasis{Content: inner})
			}

		case c == '[':
			if p.isOpen(']') {
				p.fail(p.pos, "links cannot be nested")
				text.WriteByte(c)
				p.pos++
				continue
			}
			flush()
			nodes = append(nodes, p.link()...)

		default:
			text.WriteByte(c)
			p.pos++
		}
	}
	flush()
	return nodes, closer == 0
}

// nested reads the inside of a marker, with the marker pushed on the stack.
func (p *inlineParser) nested(closer byte) ([]ast.Inline, bool) {
	p.open = append(p.open, closer)
	inner, ok := p.run(closer)
	p.open = p.open[:len(p.open)-1]
	return inner, ok
}

// link reads [text](url) from the "[" at p.pos.
func (p *inlineParser) link() []ast.Inline {
	start := p.pos
	p.pos++
	inner, ok := p.nested(']')
	if !ok {
		p.fail(start, "[ is never closed (write \\[ for a literal one)")
		return append([]ast.Inline{ast.Text{Text: "["}}, inner...)
	}
	if p.pos >= len(p.s) || p.s[p.pos] != '(' {
		p.fail(start, "a link needs its address in ( ) right after ] (write \\[ for a literal [)")
		nodes := append([]ast.Inline{ast.Text{Text: "["}}, inner...)
		return append(nodes, ast.Text{Text: "]"})
	}
	end := strings.IndexByte(p.s[p.pos:], ')')
	if end < 0 {
		p.fail(p.pos, "( is never closed")
		p.pos = len(p.s)
		return inner
	}
	url := p.s[p.pos+1 : p.pos+end]
	p.pos += end + 1
	if msg := checkURL(url); msg != "" {
		p.fail(start, "link: "+msg)
	}
	return []ast.Inline{ast.Link{Content: inner, URL: url}}
}

// canOpen reports whether the * or _ at p.pos starts a word: it comes after
// a space, the start, or an opening character, and before a non-space.
func (p *inlineParser) canOpen() bool {
	if p.pos+1 >= len(p.s) {
		return false
	}
	next, _ := utf8.DecodeRuneInString(p.s[p.pos+1:])
	if unicode.IsSpace(next) {
		return false
	}
	if p.pos == 0 {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(p.s[:p.pos])
	return unicode.IsSpace(prev) || strings.ContainsRune("([{\"'/-", prev)
}

// canClose reports whether the * or _ at p.pos ends a word: it comes after a
// non-space, and before a space, the end, or punctuation.
func (p *inlineParser) canClose() bool {
	if p.pos == 0 {
		return false
	}
	prev, _ := utf8.DecodeLastRuneInString(p.s[:p.pos])
	if unicode.IsSpace(prev) {
		return false
	}
	if p.pos+1 >= len(p.s) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(p.s[p.pos+1:])
	return unicode.IsSpace(next) || unicode.IsPunct(next) || unicode.IsSymbol(next)
}
