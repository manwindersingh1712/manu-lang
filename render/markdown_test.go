package render

import "testing"

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "", ""},
		{"title and summary", ":: title Why git\n:: summary Every edit.\n\nHello.",
			"# Why git\n\n_Every edit._\n\nHello.\n"},
		{"headings", "= A\n== B\n=== C", "## A\n\n### B\n\n#### C\n"},
		{"inline", "*a* _b_ `c` [d](https://x.dev)", "**a** _b_ `c` [d](https://x.dev)\n"},
		{"markers escaped", "2 * 3 and snake_case", "2 \\* 3 and snake\\_case\n"},
		{"line start escaped", "\\# not a heading", "\\# not a heading\n"},
		{"number escaped", "2026\\. was a year", "2026\\. was a year\n"},
		{"lists", "- a\n- b\n\n1. c\n2. d", "- a\n- b\n\n1. c\n2. d\n"},
		{"quote", "> one\n>\n> two", "> one\n>\n> two\n"},
		{"code", "```go\nx := 1\n```", "```go\nx := 1\n```\n"},
		{"divider", "a\n\n---\n\nb", "a\n\n---\n\nb\n"},
		{"note", "::: note\nHi.\n:::", "> [!NOTE]\n>\n> Hi.\n"},
		{"take", "::: take\nHi.\n:::", "> [!IMPORTANT]\n> **My take**\n>\n> Hi.\n"},
		{"update", "::: update 2027-01-10\nFixed.\n:::", "> **Update 2027-01-10**\n>\n> Fixed.\n"},
		{"picture", "![A diagram](d.png)", "![A diagram](d.png)\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Markdown(mustParse(t, tc.src))
			if got != tc.want {
				t.Errorf("Markdown(%q) =\n%q\nwant\n%q", tc.src, got, tc.want)
			}
		})
	}
}
