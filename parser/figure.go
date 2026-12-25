package parser

import (
	"strings"
	"unicode"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// figure reads a "![caption](file)" line.
func (p *parser) figure(num int, t string) (ast.Figure, bool) {
	mid := strings.Index(t, "](")
	if mid < 0 || !strings.HasSuffix(t, ")") {
		p.errorf(num, "a picture is written ![caption](file) on its own line")
		return ast.Figure{}, false
	}
	caption := strings.TrimSpace(t[2:mid])
	src := t[mid+2 : len(t)-1]
	ok := true
	if caption == "" {
		p.errorf(num, "a picture needs a caption between [ and ]")
		ok = false
	}
	if msg := checkURL(src); msg != "" {
		p.errorf(num, "picture: %s", msg)
		ok = false
	}
	return ast.Figure{Caption: caption, Src: src, Line: num}, ok
}

// checkURL returns a message if url cannot be used as an address, or "".
func checkURL(url string) string {
	if url == "" {
		return "the address is empty"
	}
	for _, r := range url {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "an address cannot contain spaces"
		}
	}
	lower := strings.ToLower(url)
	for _, scheme := range []string{"javascript:", "vbscript:", "data:"} {
		if strings.HasPrefix(lower, scheme) {
			return scheme + " addresses are not allowed"
		}
	}
	return ""
}
