package parser

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// heading reads a line that starts with "=".
func (p *parser) heading(num int, t string) (ast.Heading, bool) {
	level := 0
	for level < len(t) && t[level] == '=' {
		level++
	}
	switch {
	case level > 3:
		p.errorf(num, "a heading has at most three = signs")
		return ast.Heading{}, false
	case level == len(t):
		p.errorf(num, "heading has no text")
		return ast.Heading{}, false
	case t[level] != ' ':
		p.errorf(num, "write a space after the = signs (or \\= for a literal =)")
		return ast.Heading{}, false
	}
	text := strings.TrimSpace(t[level:])
	id := headingID(text)
	if id == "" {
		p.errorf(num, "heading needs a letter or digit, to make its link")
		return ast.Heading{}, false
	}
	return ast.Heading{Level: level, Text: text, ID: uniqueID(id, p.used)}, true
}

// headingID makes a link id from heading text: lowercase letters and digits,
// with spaces and hyphens turned into single hyphens. Everything else is dropped.
func headingID(text string) string {
	var b strings.Builder
	pending := false
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if pending && b.Len() > 0 {
				b.WriteByte('-')
			}
			pending = false
			b.WriteRune(unicode.ToLower(r))
		case r == ' ' || r == '-':
			pending = true
		}
	}
	return b.String()
}

// uniqueID returns id, or id-2, id-3 and so on if it is taken, and marks the
// result as used.
func uniqueID(id string, used map[string]bool) string {
	result := id
	for n := 2; used[result]; n++ {
		result = id + "-" + strconv.Itoa(n)
	}
	used[result] = true
	return result
}
