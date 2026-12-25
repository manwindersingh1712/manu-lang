package parser

import (
	"errors"
	"reflect"
	"testing"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// para is a paragraph holding only plain text.
func para(s string) ast.Paragraph { return ast.Paragraph{Content: []ast.Inline{ast.Text{Text: s}}} }

// item is a list item holding only plain text.
func item(s string) ast.ListItem { return ast.ListItem{Content: []ast.Inline{ast.Text{Text: s}}} }

func mustParse(t *testing.T, src string) ast.Document {
	t.Helper()
	doc, err := Parse("f.manu", src)
	if err != nil {
		t.Fatalf("Parse(%q) failed:\n%v", src, err)
	}
	return doc
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []ast.Block
	}{
		// Paragraphs
		{"empty", "", nil},
		{"whitespace only", " \n\t\n", nil},
		{"one line", "hello", []ast.Block{para("hello")}},
		{"lines join with a space", "one\ntwo", []ast.Block{para("one two")}},
		{"blank line splits", "one\n\ntwo", []ast.Block{para("one"), para("two")}},
		{"extra blank lines", "\n\none\n\n\n\ntwo\n\n", []ast.Block{para("one"), para("two")}},
		{"spaces-only line is blank", "one\n  \t\ntwo", []ast.Block{para("one"), para("two")}},
		{"surrounding spaces trimmed", "  one  \n\ttwo", []ast.Block{para("one two")}},
		{"windows line endings", "one\r\ntwo\r\n\r\nthree\r\n", []ast.Block{para("one two"), para("three")}},
		{"unicode kept", "naïve café 🌍", []ast.Block{para("naïve café 🌍")}},

		// Headings
		{"section", "= Why git", []ast.Block{ast.Heading{Level: 1, Text: "Why git", ID: "why-git"}}},
		{"subsection", "== The short answer", []ast.Block{ast.Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}},
		{"sub-subsection", "=== A detail", []ast.Block{ast.Heading{Level: 3, Text: "A detail", ID: "a-detail"}}},
		{"heading text trimmed", "=   Spaced out  ", []ast.Block{ast.Heading{Level: 1, Text: "Spaced out", ID: "spaced-out"}}},
		{"heading ends a paragraph", "some text\n= Next", []ast.Block{para("some text"), ast.Heading{Level: 1, Text: "Next", ID: "next"}}},
		{"heading then paragraph", "= Title\nbody text", []ast.Block{ast.Heading{Level: 1, Text: "Title", ID: "title"}, para("body text")}},
		{"heading is plain text", "= Why *not*", []ast.Block{ast.Heading{Level: 1, Text: "Why *not*", ID: "why-not"}}},
		{"mixed in order", "= A\n\none\n\n== B\ntwo\nthree", []ast.Block{
			ast.Heading{Level: 1, Text: "A", ID: "a"},
			para("one"),
			ast.Heading{Level: 2, Text: "B", ID: "b"},
			para("two three"),
		}},

		// Heading links: ids are unique within a post
		{"repeated headings numbered", "= Notes\n= Notes\n= Notes", []ast.Block{
			ast.Heading{Level: 1, Text: "Notes", ID: "notes"},
			ast.Heading{Level: 1, Text: "Notes", ID: "notes-2"},
			ast.Heading{Level: 1, Text: "Notes", ID: "notes-3"},
		}},
		{"repeats counted across levels", "= Notes\n== Notes", []ast.Block{
			ast.Heading{Level: 1, Text: "Notes", ID: "notes"},
			ast.Heading{Level: 2, Text: "Notes", ID: "notes-2"},
		}},
		{"numbering skips a used id", "= A\n= A 2\n= A", []ast.Block{
			ast.Heading{Level: 1, Text: "A", ID: "a"},
			ast.Heading{Level: 1, Text: "A 2", ID: "a-2"},
			ast.Heading{Level: 1, Text: "A", ID: "a-3"},
		}},

		// Comments and dividers
		{"comment skipped", "// note to self\nhello", []ast.Block{para("hello")}},
		{"comment inside a paragraph", "one\n// note\ntwo", []ast.Block{para("one two")}},
		{"only a comment", "// nothing", nil},
		{"divider", "one\n---\ntwo", []ast.Block{para("one"), ast.Divider{}, para("two")}},

		// Lists
		{"bullet list", "- a\n- b", []ast.Block{ast.List{Items: []ast.ListItem{item("a"), item("b")}}}},
		{"numbered list", "1. a\n2. b", []ast.Block{ast.List{Ordered: true, Items: []ast.ListItem{item("a"), item("b")}}}},
		{"item continues when indented", "- a\n  continued\n- b", []ast.Block{
			ast.List{Items: []ast.ListItem{item("a continued"), item("b")}},
		}},
		{"list ends a paragraph", "text\n- a", []ast.Block{para("text"), ast.List{Items: []ast.ListItem{item("a")}}}},
		{"blank line ends a list", "- a\n\n- b", []ast.Block{
			ast.List{Items: []ast.ListItem{item("a")}},
			ast.List{Items: []ast.ListItem{item("b")}},
		}},
		{"kind change starts a new list", "- a\n1. b", []ast.Block{
			ast.List{Items: []ast.ListItem{item("a")}},
			ast.List{Ordered: true, Items: []ast.ListItem{item("b")}},
		}},
		{"inline text in an item", "- *bold* item", []ast.Block{
			ast.List{Items: []ast.ListItem{{Content: []ast.Inline{ast.Strong{Content: []ast.Inline{ast.Text{Text: "bold"}}}, ast.Text{Text: " item"}}}}},
		}},

		// Quotes
		{"quote", "> one\n> two", []ast.Block{ast.Quote{Blocks: []ast.Block{para("one two")}}}},
		{"quote with two paragraphs", "> one\n>\n> two", []ast.Block{ast.Quote{Blocks: []ast.Block{para("one"), para("two")}}}},
		{"quote holding a list", "> - a\n> - b", []ast.Block{
			ast.Quote{Blocks: []ast.Block{ast.List{Items: []ast.ListItem{item("a"), item("b")}}}},
		}},

		// Code blocks
		{"code block", "```go\nfmt.Println(\"hi\")\n  indented\n```", []ast.Block{
			ast.CodeBlock{Lang: "go", Code: "fmt.Println(\"hi\")\n  indented"},
		}},
		{"code is literal", "```\n*not* bold\n= not a heading\n```", []ast.Block{
			ast.CodeBlock{Code: "*not* bold\n= not a heading"},
		}},
		{"empty code block", "```\n```", []ast.Block{ast.CodeBlock{}}},
		{"indented fence is code", "```\n  ```go\n  x\n  ```\n```", []ast.Block{
			ast.CodeBlock{Code: "  ```go\n  x\n  ```"},
		}},
		{"closing fence may have trailing spaces", "```\nx\n```  ", []ast.Block{ast.CodeBlock{Code: "x"}}},

		// Named blocks
		{"note", "::: note\nHello.\n:::", []ast.Block{ast.NamedBlock{Kind: "note", Blocks: []ast.Block{para("Hello.")}}}},
		{"update", "::: update 2027-01-10\nFixed.\n:::", []ast.Block{
			ast.NamedBlock{Kind: "update", Date: "2027-01-10", Blocks: []ast.Block{para("Fixed.")}},
		}},
		{"::: inside code does not close", "::: tip\n```\n:::\n```\n:::", []ast.Block{
			ast.NamedBlock{Kind: "tip", Blocks: []ast.Block{ast.CodeBlock{Code: ":::"}}},
		}},
		{"indented fence inside a named block is code", "::: tip\n```\n  ```\n:::\n```\n:::", []ast.Block{
			ast.NamedBlock{Kind: "tip", Blocks: []ast.Block{ast.CodeBlock{Code: "  ```\n:::"}}},
		}},

		// Pictures
		{"picture", "![A diagram](diagram.png)", []ast.Block{ast.Figure{Caption: "A diagram", Src: "diagram.png", Line: 1}}},
		{"picture ends a paragraph", "text\n![Cap](a.png)", []ast.Block{para("text"), ast.Figure{Caption: "Cap", Src: "a.png", Line: 2}}},

		// A backslash makes a line plain text
		{"escaped heading", "\\= not a heading", []ast.Block{para("= not a heading")}},
		{"escaped list", "\\- not a list", []ast.Block{para("- not a list")}},
		{"escaped number", "2026\\. was a year", []ast.Block{para("2026. was a year")}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mustParse(t, tc.src)
			if !reflect.DeepEqual(got.Blocks, tc.want) {
				t.Errorf("Parse(%q).Blocks =\n%#v\nwant\n%#v", tc.src, got.Blocks, tc.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		// Headings
		{"too many levels", "==== Too deep", []string{"f.manu:1: a heading has at most three = signs"}},
		{"no space", "=No space", []string{"f.manu:1: write a space after the = signs (or \\= for a literal =)"}},
		{"no text", "=", []string{"f.manu:1: heading has no text"}},
		{"nothing for an id", "= !!!", []string{"f.manu:1: heading needs a letter or digit, to make its link"}},

		// Details
		{"capital key", ":: Title X", []string{`f.manu:1: detail keys are lowercase: write "title"`}},
		{"unknown key", ":: titel X", []string{`f.manu:1: unknown detail "titel" (known: title, summary, hero, tags, date, status, author, slug)`}},
		{"repeated key", ":: title A\n:: title B", []string{"f.manu:2: title is set twice"}},
		{"no value", ":: title", []string{"f.manu:1: title has no value"}},
		{"no space after ::", "::title X", []string{"f.manu:1: write a space after ::"}},
		{"bad date", ":: date 2026-13-40", []string{`f.manu:1: date must be a real date written YYYY-MM-DD, not "2026-13-40"`}},
		{"bad status", ":: status done", []string{`f.manu:1: status must be draft or published, not "done"`}},
		{"bad slug", ":: slug My_Post", []string{`f.manu:1: slug may use only a-z, 0-9 and single hyphens inside, not "My_Post"`}},
		{"empty tag", ":: tags a,,b", []string{"f.manu:1: tags has an empty tag between commas"}},
		{"tag with capitals", ":: tags Go", []string{`f.manu:1: tag may use only a-z, 0-9 and single hyphens inside, not "Go"`}},
		{"tag with a space", ":: tags open source", []string{`f.manu:1: tag may use only a-z, 0-9 and single hyphens inside, not "open source"`}},
		{"repeated tag", ":: tags go, git, go", []string{`f.manu:1: tag "go" is repeated`}},
		{"unsafe hero", ":: hero javascript:x", []string{"f.manu:1: hero: javascript: addresses are not allowed"}},
		{"detail after body", "Body\n:: title X", []string{"f.manu:2: details (::) must come before the body"}},

		// Text inside a line
		{"unclosed strong", "*never closed", []string{"f.manu:1: * is never closed (write \\* for a literal one)"}},
		{"unclosed on its own line", "one\n_two", []string{"f.manu:2: _ is never closed (write \\_ for a literal one)"}},
		{"unclosed code", "a `code", []string{"f.manu:1: ` is never closed (write \\` for a literal backtick)"}},
		{"empty code span", "a `` b", []string{"f.manu:1: empty code span ``"}},
		{"unclosed link", "[text", []string{"f.manu:1: [ is never closed (write \\[ for a literal one)"}},
		{"link with no address", "[text] here", []string{"f.manu:1: a link needs its address in ( ) right after ] (write \\[ for a literal [)"}},
		{"javascript link", "[x](javascript:alert)", []string{"f.manu:1: link: javascript: addresses are not allowed"}},
		{"javascript in capitals", "[x](JavaScript:alert)", []string{"f.manu:1: link: javascript: addresses are not allowed"}},
		{"space in address", "[x](a b)", []string{"f.manu:1: link: an address cannot contain spaces"}},
		{"nested strong", "*a *b* c*", []string{"f.manu:1: * cannot be nested inside *"}},
		{"nested link", "[a [b](x)](y)", []string{"f.manu:1: links cannot be nested"}},

		// Blocks
		{"unclosed code block", "```go\ncode", []string{"f.manu:1: code block is never closed: add a line with ```"}},
		{"two-word language", "```go js\nx\n```", []string{"f.manu:1: a code block's language is one word, such as ```go"}},
		{"unclosed named block", "::: note\ntext", []string{"f.manu:1: named block is never closed: add a line with :::"}},
		{"stray close", ":::", []string{"f.manu:1: ::: closes a named block, but none is open"}},
		{"unknown kind", "::: shout\nx\n:::", []string{"f.manu:1: unknown block ::: shout (known: note, tip, warning, take, aside, update)"}},
		{"update with no date", "::: update\nx\n:::", []string{"f.manu:1: an update needs its date: ::: update YYYY-MM-DD"}},
		{"update with bad date", "::: update 2027-02-30\nx\n:::", []string{`f.manu:1: update date must be a real date written YYYY-MM-DD, not "2027-02-30"`}},
		{"argument on a note", "::: note extra\nx\n:::", []string{"f.manu:1: ::: note takes nothing after it"}},
		{"nested named blocks", "::: note\n::: tip\nx\n:::\n:::", []string{"f.manu:2: named blocks cannot be nested"}},
		{"numbering skips", "1. a\n3. b", []string{"f.manu:2: this list item should be numbered 2"}},
		{"numbering starts at 1", "2. a", []string{"f.manu:1: this list item should be numbered 1"}},
		{"unindented after item", "- a\nnot indented", []string{"f.manu:2: indent this line by two spaces to continue the list item, or leave a blank line before it"}},
		{"nested list", "- a\n  - b", []string{"f.manu:2: lists cannot be nested"}},
		{"empty item", "-", []string{"f.manu:1: list item has no text"}},
		{"no space after >", ">quote", []string{"f.manu:1: write a space after >"}},
		{"long divider", "----", []string{"f.manu:1: a divider is exactly ---"}},
		{"picture with no caption", "![](a.png)", []string{"f.manu:1: a picture needs a caption between [ and ]"}},
		{"picture not alone", "![Cap](a.png) more", []string{"f.manu:1: a picture is written ![caption](file) on its own line"}},
		{"unsafe picture", "![Cap](javascript:x)", []string{"f.manu:1: picture: javascript: addresses are not allowed"}},

		// Every mistake is reported, sorted by line
		{"all errors collected", "==== a\n\n*b\n\n:: title x", []string{
			"f.manu:1: a heading has at most three = signs",
			"f.manu:3: * is never closed (write \\* for a literal one)",
			"f.manu:5: details (::) must come before the body",
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse("f.manu", tc.src)
			var list ErrorList
			if !errors.As(err, &list) {
				t.Fatalf("Parse(%q) error = %v, want an ErrorList", tc.src, err)
			}
			var got []string
			for _, e := range list {
				got = append(got, e.Error())
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Parse(%q) errors =\n%q\nwant\n%q", tc.src, got, tc.want)
			}
		})
	}
}
