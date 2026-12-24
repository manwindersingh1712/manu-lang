package manu

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Block
	}{
		// Paragraphs
		{"empty", "", nil},
		{"whitespace only", " \n\t\n", nil},
		{"one line", "hello", []Block{Paragraph{"hello"}}},
		{"lines join with a space", "one\ntwo", []Block{Paragraph{"one two"}}},
		{"blank line splits", "one\n\ntwo", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"extra blank lines", "\n\none\n\n\n\ntwo\n\n", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"spaces-only line is blank", "one\n  \t\ntwo", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"surrounding spaces trimmed", "  one  \n\ttwo", []Block{Paragraph{"one two"}}},
		{"windows line endings", "one\r\ntwo\r\n\r\nthree\r\n", []Block{Paragraph{"one two"}, Paragraph{"three"}}},
		{"unicode kept", "naïve café 🌍", []Block{Paragraph{"naïve café 🌍"}}},

		// Headings
		{"section", "= Why git", []Block{Heading{Level: 1, Text: "Why git", ID: "why-git"}}},
		{"subsection", "== The short answer", []Block{Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}},
		{"sub-subsection", "=== A detail", []Block{Heading{Level: 3, Text: "A detail", ID: "a-detail"}}},
		{"heading text trimmed", "=   Spaced out  ", []Block{Heading{Level: 1, Text: "Spaced out", ID: "spaced-out"}}},
		{"heading ends a paragraph", "some text\n= Next", []Block{Paragraph{"some text"}, Heading{Level: 1, Text: "Next", ID: "next"}}},
		{"heading then paragraph", "= Title\nbody text", []Block{Heading{Level: 1, Text: "Title", ID: "title"}, Paragraph{"body text"}}},
		{"mixed in order", "= A\n\none\n\n== B\ntwo\nthree", []Block{
			Heading{Level: 1, Text: "A", ID: "a"},
			Paragraph{"one"},
			Heading{Level: 2, Text: "B", ID: "b"},
			Paragraph{"two three"},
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
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.src)
			if !slices.Equal(got.Blocks, tc.want) {
				t.Errorf("Parse(%q).Blocks = %#v, want %#v", tc.src, got.Blocks, tc.want)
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
		{"no details", "Hello.", Details{}, []Block{Paragraph{"Hello."}}},
		{"title only", ":: title Why git\n\nHello.",
			Details{Title: "Why git"}, []Block{Paragraph{"Hello."}}},
		{"all keys", ":: title T\n:: summary S\n:: hero h.png\n:: tags git, writing\n" +
			":: date 2026-12-24\n:: status draft\n:: author M\n:: slug my-post",
			Details{Title: "T", Summary: "S", Hero: "h.png", Tags: "git, writing",
				Date: "2026-12-24", Status: "draft", Author: "M", Slug: "my-post"}, nil},
		{"aligned values", ":: title   Why git\n:: summary Every edit.",
			Details{Title: "Why git", Summary: "Every edit."}, nil},
		{"inner spaces kept", ":: title  Two  spaces  ",
			Details{Title: "Two  spaces"}, nil},
		{"blank lines between details", "\n:: title T\n\n\n:: date 2026-12-24\n\nBody",
			Details{Title: "T", Date: "2026-12-24"}, []Block{Paragraph{"Body"}}},
		{"body straight after details", ":: title T\nBody",
			Details{Title: "T"}, []Block{Paragraph{"Body"}}},
		{"heading after details", ":: title T\n\n= Start",
			Details{Title: "T"}, []Block{Heading{Level: 1, Text: "Start", ID: "start"}}},
		{"windows line endings", ":: title T\r\n:: date 2026-12-24\r\n\r\nBody\r\n",
			Details{Title: "T", Date: "2026-12-24"}, []Block{Paragraph{"Body"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.src)
			if got.Details != tc.wantDetails {
				t.Errorf("Parse(%q).Details = %+v, want %+v", tc.src, got.Details, tc.wantDetails)
			}
			if !slices.Equal(got.Blocks, tc.wantBlocks) {
				t.Errorf("Parse(%q).Blocks = %#v, want %#v", tc.src, got.Blocks, tc.wantBlocks)
			}
		})
	}
}
