package manu

import (
	"errors"
	"reflect"
	"testing"
)

// para is a paragraph holding only plain text.
func para(s string) Paragraph { return Paragraph{Content: []Inline{Text{s}}} }

// item is a list item holding only plain text.
func item(s string) ListItem { return ListItem{Content: []Inline{Text{s}}} }

func mustParse(t *testing.T, src string) Document {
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
		want []Block
	}{
		// Paragraphs
		{"empty", "", nil},
		{"whitespace only", " \n\t\n", nil},
		{"one line", "hello", []Block{para("hello")}},
		{"lines join with a space", "one\ntwo", []Block{para("one two")}},
		{"blank line splits", "one\n\ntwo", []Block{para("one"), para("two")}},
		{"extra blank lines", "\n\none\n\n\n\ntwo\n\n", []Block{para("one"), para("two")}},
		{"spaces-only line is blank", "one\n  \t\ntwo", []Block{para("one"), para("two")}},
		{"surrounding spaces trimmed", "  one  \n\ttwo", []Block{para("one two")}},
		{"windows line endings", "one\r\ntwo\r\n\r\nthree\r\n", []Block{para("one two"), para("three")}},
		{"unicode kept", "naïve café 🌍", []Block{para("naïve café 🌍")}},

		// Headings
		{"section", "= Why git", []Block{Heading{Level: 1, Text: "Why git", ID: "why-git"}}},
		{"subsection", "== The short answer", []Block{Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}},
		{"sub-subsection", "=== A detail", []Block{Heading{Level: 3, Text: "A detail", ID: "a-detail"}}},
		{"heading text trimmed", "=   Spaced out  ", []Block{Heading{Level: 1, Text: "Spaced out", ID: "spaced-out"}}},
		{"heading ends a paragraph", "some text\n= Next", []Block{para("some text"), Heading{Level: 1, Text: "Next", ID: "next"}}},
		{"heading then paragraph", "= Title\nbody text", []Block{Heading{Level: 1, Text: "Title", ID: "title"}, para("body text")}},
		{"heading is plain text", "= Why *not*", []Block{Heading{Level: 1, Text: "Why *not*", ID: "why-not"}}},
		{"mixed in order", "= A\n\none\n\n== B\ntwo\nthree", []Block{
			Heading{Level: 1, Text: "A", ID: "a"},
			para("one"),
			Heading{Level: 2, Text: "B", ID: "b"},
			para("two three"),
		}},

		// Heading links: ids are unique within a post
		{"repeated headings numbered", "= Notes\n= Notes\n= Notes", []Block{
			Heading{Level: 1, Text: "Notes", ID: "notes"},
			Heading{Level: 1, Text: "Notes", ID: "notes-2"},
			Heading{Level: 1, Text: "Notes", ID: "notes-3"},
		}},
		{"repeats counted across levels", "= Notes\n== Notes", []Block{
			Heading{Level: 1, Text: "Notes", ID: "notes"},
			Heading{Level: 2, Text: "Notes", ID: "notes-2"},
		}},
		{"numbering skips a used id", "= A\n= A 2\n= A", []Block{
			Heading{Level: 1, Text: "A", ID: "a"},
			Heading{Level: 1, Text: "A 2", ID: "a-2"},
			Heading{Level: 1, Text: "A", ID: "a-3"},
		}},

		// Comments and dividers
		{"comment skipped", "// note to self\nhello", []Block{para("hello")}},
		{"comment inside a paragraph", "one\n// note\ntwo", []Block{para("one two")}},
		{"only a comment", "// nothing", nil},
		{"divider", "one\n---\ntwo", []Block{para("one"), Divider{}, para("two")}},

		// Lists
		{"bullet list", "- a\n- b", []Block{List{Items: []ListItem{item("a"), item("b")}}}},
		{"numbered list", "1. a\n2. b", []Block{List{Ordered: true, Items: []ListItem{item("a"), item("b")}}}},
		{"item continues when indented", "- a\n  continued\n- b", []Block{
			List{Items: []ListItem{item("a continued"), item("b")}},
		}},
		{"list ends a paragraph", "text\n- a", []Block{para("text"), List{Items: []ListItem{item("a")}}}},
		{"blank line ends a list", "- a\n\n- b", []Block{
			List{Items: []ListItem{item("a")}},
			List{Items: []ListItem{item("b")}},
		}},
		{"kind change starts a new list", "- a\n1. b", []Block{
			List{Items: []ListItem{item("a")}},
			List{Ordered: true, Items: []ListItem{item("b")}},
		}},
		{"inline text in an item", "- *bold* item", []Block{
			List{Items: []ListItem{{Content: []Inline{Strong{[]Inline{Text{"bold"}}}, Text{" item"}}}}},
		}},

		// Quotes
		{"quote", "> one\n> two", []Block{Quote{Blocks: []Block{para("one two")}}}},
		{"quote with two paragraphs", "> one\n>\n> two", []Block{Quote{Blocks: []Block{para("one"), para("two")}}}},
		{"quote holding a list", "> - a\n> - b", []Block{
			Quote{Blocks: []Block{List{Items: []ListItem{item("a"), item("b")}}}},
		}},

		// Code blocks
		{"code block", "```go\nfmt.Println(\"hi\")\n  indented\n```", []Block{
			CodeBlock{Lang: "go", Code: "fmt.Println(\"hi\")\n  indented"},
		}},
		{"code is literal", "```\n*not* bold\n= not a heading\n```", []Block{
			CodeBlock{Code: "*not* bold\n= not a heading"},
		}},
		{"empty code block", "```\n```", []Block{CodeBlock{}}},
		{"indented fence is code", "```\n  ```go\n  x\n  ```\n```", []Block{
			CodeBlock{Code: "  ```go\n  x\n  ```"},
		}},
		{"closing fence may have trailing spaces", "```\nx\n```  ", []Block{CodeBlock{Code: "x"}}},

		// Named blocks
		{"note", "::: note\nHello.\n:::", []Block{NamedBlock{Kind: "note", Blocks: []Block{para("Hello.")}}}},
		{"update", "::: update 2027-01-10\nFixed.\n:::", []Block{
			NamedBlock{Kind: "update", Date: "2027-01-10", Blocks: []Block{para("Fixed.")}},
		}},
		{"::: inside code does not close", "::: tip\n```\n:::\n```\n:::", []Block{
			NamedBlock{Kind: "tip", Blocks: []Block{CodeBlock{Code: ":::"}}},
		}},
		{"indented fence inside a named block is code", "::: tip\n```\n  ```\n:::\n```\n:::", []Block{
			NamedBlock{Kind: "tip", Blocks: []Block{CodeBlock{Code: "  ```\n:::"}}},
		}},

		// Pictures
		{"picture", "![A diagram](diagram.png)", []Block{Figure{Caption: "A diagram", Src: "diagram.png", Line: 1}}},
		{"picture ends a paragraph", "text\n![Cap](a.png)", []Block{para("text"), Figure{Caption: "Cap", Src: "a.png", Line: 2}}},

		// A backslash makes a line plain text
		{"escaped heading", "\\= not a heading", []Block{para("= not a heading")}},
		{"escaped list", "\\- not a list", []Block{para("- not a list")}},
		{"escaped number", "2026\\. was a year", []Block{para("2026. was a year")}},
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

func TestHeadingID(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"Why git", "why-git"},
		{"Q&A: what's new?", "qa-whats-new"},
		{"Café 🌍", "café"},
		{"Version 2", "version-2"},
		{"one - two", "one-two"},
		{"  -lots   of   space-  ", "lots-of-space"},
		{"ÜBER", "über"},
		{"snake_case", "snakecase"},
		{"!!!", ""},
	}

	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			if got := headingID(tc.text); got != tc.want {
				t.Errorf("headingID(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestParseDetails(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		wantDetails Details
		wantBlocks  []Block
	}{
		{"no details", "Hello.", Details{}, []Block{para("Hello.")}},
		{"title only", ":: title Why git\n\nHello.",
			Details{Title: "Why git"}, []Block{para("Hello.")}},
		{"all keys", ":: title T\n:: summary S\n:: hero h.png\n:: tags git, writing\n" +
			":: date 2026-12-24\n:: status draft\n:: author M\n:: slug my-post",
			Details{Title: "T", Summary: "S", Hero: "h.png", HeroLine: 3, Tags: "git, writing",
				Date: "2026-12-24", Status: "draft", Author: "M", Slug: "my-post"}, nil},
		{"aligned values", ":: title   Why git\n:: summary Every edit.",
			Details{Title: "Why git", Summary: "Every edit."}, nil},
		{"inner spaces kept", ":: title  Two  spaces  ",
			Details{Title: "Two  spaces"}, nil},
		{"blank lines between details", "\n:: title T\n\n\n:: date 2026-12-24\n\nBody",
			Details{Title: "T", Date: "2026-12-24"}, []Block{para("Body")}},
		{"comment between details", ":: title T\n// draft idea\n:: status draft",
			Details{Title: "T", Status: "draft"}, nil},
		{"body straight after details", ":: title T\nBody",
			Details{Title: "T"}, []Block{para("Body")}},
		{"heading after details", ":: title T\n\n= Start",
			Details{Title: "T"}, []Block{Heading{Level: 1, Text: "Start", ID: "start"}}},
		{"windows line endings", ":: title T\r\n:: date 2026-12-24\r\n\r\nBody\r\n",
			Details{Title: "T", Date: "2026-12-24"}, []Block{para("Body")}},
		{"named block is not a detail", ":: title T\n::: note\nx\n:::",
			Details{Title: "T"}, []Block{NamedBlock{Kind: "note", Blocks: []Block{para("x")}}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mustParse(t, tc.src)
			if got.Details != tc.wantDetails {
				t.Errorf("Parse(%q).Details = %+v, want %+v", tc.src, got.Details, tc.wantDetails)
			}
			if !reflect.DeepEqual(got.Blocks, tc.wantBlocks) {
				t.Errorf("Parse(%q).Blocks = %#v, want %#v", tc.src, got.Blocks, tc.wantBlocks)
			}
		})
	}
}

func TestTagList(t *testing.T) {
	d := Details{Tags: "git, writing ,go"}
	want := []string{"git", "writing", "go"}
	if got := d.TagList(); !reflect.DeepEqual(got, want) {
		t.Errorf("TagList() = %q, want %q", got, want)
	}
	if got := (Details{}).TagList(); got != nil {
		t.Errorf("TagList() of no tags = %q, want nil", got)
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

func TestParseNoErrorIsNil(t *testing.T) {
	// An empty ErrorList inside an error is not nil; Parse must return a real nil.
	if _, err := Parse("f.manu", "hello"); err != nil {
		t.Errorf("Parse of valid text returned %#v, want nil", err)
	}
}

func TestErrorListSorted(t *testing.T) {
	list := ErrorList{
		{File: "b.manu", Line: 1, Msg: "x"},
		{File: "a.manu", Line: 9, Msg: "y"},
		{File: "a.manu", Line: 2, Msg: "z"},
	}
	want := "a.manu:2: z\na.manu:9: y\nb.manu:1: x"
	if got := list.Err().Error(); got != want {
		t.Errorf("Err() =\n%s\nwant\n%s", got, want)
	}
}
