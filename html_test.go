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
		{"one paragraph", Document{Blocks: []Block{para("hello")}}, "<p>hello</p>\n"},
		{"two paragraphs", Document{Blocks: []Block{para("one"), para("two")}}, "<p>one</p>\n<p>two</p>\n"},
		{"special characters", Document{Blocks: []Block{para(`Tom & Jerry <3 "hi" it's`)}},
			"<p>Tom &amp; Jerry &lt;3 &#34;hi&#34; it&#39;s</p>\n"},
		{"tags stay text", Document{Blocks: []Block{para("<script>alert(1)</script>")}},
			"<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>\n"},
		{"already escaped", Document{Blocks: []Block{para("&amp;")}}, "<p>&amp;amp;</p>\n"},

		// Headings: level 1 is <h2>, because the post title is the <h1>
		{"section", Document{Blocks: []Block{Heading{Level: 1, Text: "Why git", ID: "why-git"}}}, "<h2 id=\"why-git\">Why git</h2>\n"},
		{"subsection", Document{Blocks: []Block{Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}}, "<h3 id=\"the-short-answer\">The short answer</h3>\n"},
		{"sub-subsection", Document{Blocks: []Block{Heading{Level: 3, Text: "A detail", ID: "a-detail"}}}, "<h4 id=\"a-detail\">A detail</h4>\n"},
		{"heading escaped", Document{Blocks: []Block{Heading{Level: 1, Text: "Q&A <live>", ID: "qa-live"}}}, "<h2 id=\"qa-live\">Q&amp;A &lt;live&gt;</h2>\n"},
		{"heading then paragraph", Document{Blocks: []Block{Heading{Level: 1, Text: "Next", ID: "next"}, para("text")}},
			"<h2 id=\"next\">Next</h2>\n<p>text</p>\n"},

		// Details: the title is the page's <h1>, written before the body
		{"title first", Document{Details: Details{Title: "Why git"}, Blocks: []Block{para("Hello.")}},
			"<h1>Why git</h1>\n<p>Hello.</p>\n"},
		{"title escaped", Document{Details: Details{Title: "Q&A <live>"}}, "<h1>Q&amp;A &lt;live&gt;</h1>\n"},
		{"other details not written", Document{Details: Details{Summary: "S", Date: "2026-12-24"}}, ""},

		// Other blocks
		{"divider", Document{Blocks: []Block{Divider{}}}, "<hr>\n"},
		{"bullet list", Document{Blocks: []Block{List{Items: []ListItem{item("a"), item("b")}}}},
			"<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n"},
		{"numbered list", Document{Blocks: []Block{List{Ordered: true, Items: []ListItem{item("a")}}}},
			"<ol>\n<li>a</li>\n</ol>\n"},
		{"quote", Document{Blocks: []Block{Quote{Blocks: []Block{para("wise")}}}},
			"<blockquote>\n<p>wise</p>\n</blockquote>\n"},
		{"code block", Document{Blocks: []Block{CodeBlock{Lang: "go", Code: "if a < b {\n\treturn\n}"}}},
			"<pre><code class=\"language-go\">if a &lt; b {\n\treturn\n}</code></pre>\n"},
		{"code block with no language", Document{Blocks: []Block{CodeBlock{Code: "x"}}},
			"<pre><code>x</code></pre>\n"},
		{"note", Document{Blocks: []Block{NamedBlock{Kind: "note", Blocks: []Block{para("Hi.")}}}},
			"<aside class=\"block block-note\">\n<div class=\"block-label\">Note</div>\n<p>Hi.</p>\n</aside>\n"},
		{"take", Document{Blocks: []Block{NamedBlock{Kind: "take", Blocks: []Block{para("Hi.")}}}},
			"<aside class=\"block block-take\">\n<div class=\"block-label\">My take</div>\n<p>Hi.</p>\n</aside>\n"},
		{"update", Document{Blocks: []Block{NamedBlock{Kind: "update", Date: "2027-01-10", Blocks: []Block{para("Fixed.")}}}},
			"<aside class=\"block block-update\">\n<div class=\"block-label\">Update · <time datetime=\"2027-01-10\">2027-01-10</time></div>\n<p>Fixed.</p>\n</aside>\n"},
		{"picture", Document{Blocks: []Block{Figure{Caption: "A \"diagram\"", Src: "d.png"}}},
			"<figure>\n<img src=\"d.png\" alt=\"A &#34;diagram&#34;\" loading=\"lazy\">\n<figcaption>A &#34;diagram&#34;</figcaption>\n</figure>\n"},

		// Text inside a line
		{"inline", Document{Blocks: []Block{Paragraph{Content: []Inline{
			Strong{[]Inline{Text{"a"}}}, Text{" "}, Emphasis{[]Inline{Text{"b"}}}, Text{" "},
			Code{"<c>"}, Text{" "}, Link{[]Inline{Text{"d"}}, "https://x.dev/?a=1&b=2"},
		}}}}, "<p><strong>a</strong> <em>b</em> <code>&lt;c&gt;</code> <a href=\"https://x.dev/?a=1&amp;b=2\">d</a></p>\n"},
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

func TestBodyHTMLLeavesOutTitle(t *testing.T) {
	doc := Document{Details: Details{Title: "T"}, Blocks: []Block{para("x")}}
	if got, want := BodyHTML(doc), "<p>x</p>\n"; got != want {
		t.Errorf("BodyHTML() = %q, want %q", got, want)
	}
}

// TestParseThenHTML runs a whole post through both steps.
func TestParseThenHTML(t *testing.T) {
	src := ":: title Hello\n\n= Start\nSome *bold* text.\n\n- one\n- two\n"
	want := "<h1>Hello</h1>\n<h2 id=\"start\">Start</h2>\n<p>Some <strong>bold</strong> text.</p>\n<ul>\n<li>one</li>\n<li>two</li>\n</ul>\n"
	if got := HTML(mustParse(t, src)); got != want {
		t.Errorf("HTML(Parse(...)) =\n%s\nwant\n%s", got, want)
	}
}
