package parser

import (
	"fmt"
	"strings"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// line is one line of the source, with its line number for errors.
type line struct {
	num  int
	text string
}

// parser holds what is shared while reading one file.
type parser struct {
	file string
	errs ErrorList
	used map[string]bool // heading ids already given out
}

func (p *parser) errorf(num int, format string, args ...any) {
	p.errs = append(p.errs, &Error{File: p.file, Line: num, Msg: fmt.Sprintf(format, args...)})
}

// Parse reads the .manu text src in one pass. file is used in error messages.
// Every mistake is collected; if there are any, the error is an ErrorList.
func Parse(file, src string) (ast.Document, error) {
	p := &parser{file: file, used: map[string]bool{}}

	raw := strings.Split(src, "\n")
	lines := make([]line, len(raw))
	for i, r := range raw {
		lines[i] = line{num: i + 1, text: strings.TrimSuffix(r, "\r")}
	}

	var doc ast.Document
	body := p.details(&doc.Details, lines)
	doc.Blocks = p.blocks(body, false)
	return doc, p.errs.Err()
}
