package parser

import (
	"strings"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// codeBlock reads from the opening ``` at lines[i] to the closing one and
// returns the index of the last line it used.
func (p *parser) codeBlock(lines []line, i int, out *[]ast.Block) int {
	open := lines[i]
	lang := strings.TrimSpace(strings.TrimSpace(open.text)[3:])
	if strings.ContainsAny(lang, " \t`") {
		p.errorf(open.num, "a code block's language is one word, such as ```go")
	}
	var code []string
	for j := i + 1; j < len(lines); j++ {
		if closesCode(lines[j].text) {
			*out = append(*out, ast.CodeBlock{Lang: lang, Code: strings.Join(code, "\n")})
			return j
		}
		code = append(code, lines[j].text)
	}
	p.errorf(open.num, "code block is never closed: add a line with ```")
	return len(lines) - 1
}

// closesCode reports whether s closes a code block: exactly three backticks at
// the start of the line. An indented ``` is code, so a code block can show one.
func closesCode(s string) bool {
	return strings.TrimRight(s, " \t") == "```"
}
