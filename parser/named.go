package parser

import (
	"slices"
	"strings"
	"time"

	"github.com/manwindersingh1712/manu-lang/ast"
)

var namedKinds = []string{"note", "tip", "warning", "take", "aside", "update"}

// namedBlock reads from "::: kind" at lines[i] to its closing ":::" and
// returns the index of the last line it used. A ::: inside a code block
// does not close it.
func (p *parser) namedBlock(lines []line, i int, inNamed bool, out *[]ast.Block) int {
	open := lines[i]
	fields := strings.Fields(strings.TrimSpace(open.text)[3:])
	if inNamed {
		p.errorf(open.num, "named blocks cannot be nested")
	}

	nb := ast.NamedBlock{}
	switch {
	case len(fields) == 0:
		p.errorf(open.num, "write the kind of block after :::, such as ::: note")
	case !slices.Contains(namedKinds, fields[0]):
		p.errorf(open.num, "unknown block ::: %s (known: %s)", fields[0], strings.Join(namedKinds, ", "))
	case fields[0] == "update":
		nb.Kind = "update"
		if len(fields) != 2 {
			p.errorf(open.num, "an update needs its date: ::: update YYYY-MM-DD")
		} else if _, err := time.Parse(time.DateOnly, fields[1]); err != nil {
			p.errorf(open.num, "update date must be a real date written YYYY-MM-DD, not %q", fields[1])
		} else {
			nb.Date = fields[1]
		}
	default:
		nb.Kind = fields[0]
		if len(fields) > 1 {
			p.errorf(open.num, "::: %s takes nothing after it", fields[0])
		}
	}

	var inner []line
	inCode := false
	depth := 0 // blocks wrongly opened inside this one
	for j := i + 1; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j].text)
		switch {
		case inCode:
			inCode = !closesCode(lines[j].text)
		case strings.HasPrefix(t, "```"):
			inCode = true
		case t == ":::" && depth > 0:
			depth--
			continue
		case t == ":::":
			nb.Blocks = p.blocks(inner, true)
			if nb.Kind != "" {
				*out = append(*out, nb)
			}
			return j
		case strings.HasPrefix(t, ":::"):
			p.errorf(lines[j].num, "named blocks cannot be nested")
			depth++
			continue
		}
		inner = append(inner, lines[j])
	}
	p.errorf(open.num, "named block is never closed: add a line with :::")
	p.blocks(inner, true) // still report mistakes inside it
	return len(lines) - 1
}
