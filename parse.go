package manu

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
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
func Parse(file, src string) (Document, error) {
	p := &parser{file: file, used: map[string]bool{}}

	raw := strings.Split(src, "\n")
	lines := make([]line, len(raw))
	for i, r := range raw {
		lines[i] = line{num: i + 1, text: strings.TrimSuffix(r, "\r")}
	}

	var doc Document
	body := p.details(&doc.Details, lines)
	doc.Blocks = p.blocks(body, false)
	return doc, p.errs.Err()
}

// details reads the ":: key value" lines at the top and returns the lines
// after them.
func (p *parser) details(d *Details, lines []line) []line {
	seen := map[string]bool{}
	for i, ln := range lines {
		t := strings.TrimSpace(ln.text)
		switch {
		case t == "" || strings.HasPrefix(t, "//"):
			continue
		case strings.HasPrefix(t, "::") && !strings.HasPrefix(t, ":::"):
			p.detail(d, ln.num, t, seen)
		default:
			return lines[i:]
		}
	}
	return nil
}

var detailKeys = []string{"title", "summary", "hero", "tags", "date", "status", "author", "slug"}

func (p *parser) detail(d *Details, num int, t string, seen map[string]bool) {
	if !strings.HasPrefix(t, ":: ") {
		p.errorf(num, "write a space after ::")
		return
	}
	key, value, _ := strings.Cut(strings.TrimSpace(t[3:]), " ")
	value = strings.TrimSpace(value)

	lower := strings.ToLower(key)
	switch {
	case key != lower:
		p.errorf(num, "detail keys are lowercase: write %q", lower)
		return
	case !slices.Contains(detailKeys, key):
		p.errorf(num, "unknown detail %q (known: %s)", key, strings.Join(detailKeys, ", "))
		return
	case seen[key]:
		p.errorf(num, "%s is set twice", key)
		return
	case value == "":
		p.errorf(num, "%s has no value", key)
		return
	}
	seen[key] = true

	switch key {
	case "title":
		d.Title = value
	case "summary":
		d.Summary = value
	case "hero":
		d.Hero = value
		d.HeroLine = num
		if msg := checkURL(value); msg != "" {
			p.errorf(num, "hero: %s", msg)
		}
	case "tags":
		d.Tags = value
		seenTag := map[string]bool{}
		for _, tag := range d.TagList() {
			switch {
			case tag == "":
				p.errorf(num, "tags has an empty tag between commas")
			case !ValidSlug(tag):
				p.errorf(num, "tag may use only a-z, 0-9 and single hyphens inside, not %q", tag)
			case seenTag[tag]:
				p.errorf(num, "tag %q is repeated", tag)
			}
			seenTag[tag] = true
		}
	case "date":
		d.Date = value
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			p.errorf(num, "date must be a real date written YYYY-MM-DD, not %q", value)
		}
	case "status":
		d.Status = value
		if value != "draft" && value != "published" {
			p.errorf(num, "status must be draft or published, not %q", value)
		}
	case "author":
		d.Author = value
	case "slug":
		d.Slug = value
		if !ValidSlug(value) {
			p.errorf(num, "slug may use only a-z, 0-9 and single hyphens inside, not %q", value)
		}
	}
}

// ValidSlug reports whether s can be used as the address of a post:
// lowercase ASCII letters and digits, with single hyphens between them.
func ValidSlug(s string) bool {
	if s == "" || s[0] == '-' || s[len(s)-1] == '-' || strings.Contains(s, "--") {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// blocks reads lines into blocks. It is called again for the inside of
// quotes and named blocks; inNamed is true inside a named block.
func (p *parser) blocks(lines []line, inNamed bool) []Block {
	var out []Block
	var para []line // lines of the paragraph being read
	var list *List  // the list being read, or nil
	var item []line // lines of the list item being read

	endPara := func() {
		if len(para) > 0 {
			out = append(out, Paragraph{Content: p.inline(para)})
			para = nil
		}
	}
	endItem := func() {
		if len(item) > 0 {
			list.Items = append(list.Items, ListItem{Content: p.inline(item)})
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
			out = append(out, Divider{})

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
			out = append(out, Quote{Blocks: p.blocks(inner, inNamed)})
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
					list = &List{Ordered: ordered}
				}
				endItem()
				if want := len(list.Items) + 1; ordered && num != want {
					p.errorf(ln.num, "this list item should be numbered %d", want)
				}
				if text == "" {
					p.errorf(ln.num, "list item has no text")
					list.Items = append(list.Items, ListItem{})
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

// indented reports whether a line starts with at least two spaces or a tab.
func indented(s string) bool {
	return strings.HasPrefix(s, "  ") || strings.HasPrefix(s, "\t")
}

// listMarker reads "- text" or "N. text". num is set for numbered items.
func listMarker(t string) (ordered bool, num int, text string, ok bool) {
	if t == "-" || strings.HasPrefix(t, "- ") {
		return false, 0, strings.TrimSpace(t[1:]), true
	}
	digits := 0
	for digits < len(t) && t[digits] >= '0' && t[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits == len(t) || t[digits] != '.' {
		return false, 0, "", false
	}
	rest := t[digits+1:]
	if rest != "" && rest[0] != ' ' {
		return false, 0, "", false
	}
	n, err := strconv.Atoi(t[:digits])
	if err != nil {
		return false, 0, "", false
	}
	return true, n, strings.TrimSpace(rest), true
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

// codeBlock reads from the opening ``` at lines[i] to the closing one and
// returns the index of the last line it used.
func (p *parser) codeBlock(lines []line, i int, out *[]Block) int {
	open := lines[i]
	lang := strings.TrimSpace(strings.TrimSpace(open.text)[3:])
	if strings.ContainsAny(lang, " \t`") {
		p.errorf(open.num, "a code block's language is one word, such as ```go")
	}
	var code []string
	for j := i + 1; j < len(lines); j++ {
		if closesCode(lines[j].text) {
			*out = append(*out, CodeBlock{Lang: lang, Code: strings.Join(code, "\n")})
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

var namedKinds = []string{"note", "tip", "warning", "take", "aside", "update"}

// namedBlock reads from "::: kind" at lines[i] to its closing ":::" and
// returns the index of the last line it used. A ::: inside a code block
// does not close it.
func (p *parser) namedBlock(lines []line, i int, inNamed bool, out *[]Block) int {
	open := lines[i]
	fields := strings.Fields(strings.TrimSpace(open.text)[3:])
	if inNamed {
		p.errorf(open.num, "named blocks cannot be nested")
	}

	nb := NamedBlock{}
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

// heading reads a line that starts with "=".
func (p *parser) heading(num int, t string) (Heading, bool) {
	level := 0
	for level < len(t) && t[level] == '=' {
		level++
	}
	switch {
	case level > 3:
		p.errorf(num, "a heading has at most three = signs")
		return Heading{}, false
	case level == len(t):
		p.errorf(num, "heading has no text")
		return Heading{}, false
	case t[level] != ' ':
		p.errorf(num, "write a space after the = signs (or \\= for a literal =)")
		return Heading{}, false
	}
	text := strings.TrimSpace(t[level:])
	id := headingID(text)
	if id == "" {
		p.errorf(num, "heading needs a letter or digit, to make its link")
		return Heading{}, false
	}
	return Heading{Level: level, Text: text, ID: uniqueID(id, p.used)}, true
}

// figure reads a "![caption](file)" line.
func (p *parser) figure(num int, t string) (Figure, bool) {
	mid := strings.Index(t, "](")
	if mid < 0 || !strings.HasSuffix(t, ")") {
		p.errorf(num, "a picture is written ![caption](file) on its own line")
		return Figure{}, false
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
	return Figure{Caption: caption, Src: src, Line: num}, ok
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
