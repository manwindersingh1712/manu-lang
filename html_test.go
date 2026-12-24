package manu

import "testing"

func TestHTML(t *testing.T) {
	tests := []struct {
		name string
		doc  Document
		want string
	}{
		// Paragraphs
		{"empty", Document{}, ""},
		{"one paragraph", Document{Blocks: []Block{Paragraph{"hello"}}}, "<p>hello</p>\n"},
		{"two paragraphs", Document{Blocks: []Block{Paragraph{"one"}, Paragraph{"two"}}}, "<p>one</p>\n<p>two</p>\n"},
		{"special characters", Document{Blocks: []Block{Paragraph{`Tom & Jerry <3 "hi" it's`}}},
			"<p>Tom &amp; Jerry &lt;3 &#34;hi&#34; it&#39;s</p>\n"},
		{"tags stay text", Document{Blocks: []Block{Paragraph{"<script>alert(1)</script>"}}},
			"<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>\n"},
		{"already escaped", Document{Blocks: []Block{Paragraph{"&amp;"}}}, "<p>&amp;amp;</p>\n"},

		// Headings: level 1 is <h2>, because the post title is the <h1>
		{"section", Document{Blocks: []Block{Heading{Level: 1, Text: "Why git", ID: "why-git"}}}, "<h2 id=\"why-git\">Why git</h2>\n"},
		{"subsection", Document{Blocks: []Block{Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}}, "<h3 id=\"the-short-answer\">The short answer</h3>\n"},
		{"sub-subsection", Document{Blocks: []Block{Heading{Level: 3, Text: "A detail", ID: "a-detail"}}}, "<h4 id=\"a-detail\">A detail</h4>\n"},
		{"heading escaped", Document{Blocks: []Block{Heading{Level: 1, Text: "Q&A <live>", ID: "qa-live"}}}, "<h2 id=\"qa-live\">Q&amp;A &lt;live&gt;</h2>\n"},
		{"heading then paragraph", Document{Blocks: []Block{Heading{Level: 1, Text: "Next", ID: "next"}, Paragraph{"text"}}},
			"<h2 id=\"next\">Next</h2>\n<p>text</p>\n"},

		// Details: the title is the page's <h1>, written before the body
		{"title first", Document{Details: Details{Title: "Why git"}, Blocks: []Block{Paragraph{"Hello."}}},
			"<h1>Why git</h1>\n<p>Hello.</p>\n"},
		{"title escaped", Document{Details: Details{Title: "Q&A <live>"}}, "<h1>Q&amp;A &lt;live&gt;</h1>\n"},
		{"other details not written", Document{Details: Details{Summary: "S", Date: "2026-12-24"}}, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HTML(tc.doc)
			if got != tc.want {
				t.Errorf("HTML() = %q, want %q", got, tc.want)
			}
		})
	}
}
