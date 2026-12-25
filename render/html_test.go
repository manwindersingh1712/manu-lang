package render

import (
	"testing"

	"github.com/manwindersingh1712/manu-lang/ast"
)

func TestHTML(t *testing.T) {
	tests := []struct {
		name string
		doc  ast.Document
		want string
	}{
		// Paragraphs
		{"empty", ast.Document{}, ""},
		{"one paragraph", ast.Document{Blocks: []ast.Block{para("hello")}}, "<p>hello</p>\n"},
		{"two paragraphs", ast.Document{Blocks: []ast.Block{para("one"), para("two")}}, "<p>one</p>\n<p>two</p>\n"},
		{"special characters", ast.Document{Blocks: []ast.Block{para(`Tom & Jerry <3 "hi" it's`)}},
			"<p>Tom &amp; Jerry &lt;3 &#34;hi&#34; it&#39;s</p>\n"},
		{"tags stay text", ast.Document{Blocks: []ast.Block{para("<script>alert(1)</script>")}},
			"<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>\n"},
		{"already escaped", ast.Document{Blocks: []ast.Block{para("&amp;")}}, "<p>&amp;amp;</p>\n"},

		// Headings: level 1 is <h2>, because the post title is the <h1>
		{"section", ast.Document{Blocks: []ast.Block{ast.Heading{Level: 1, Text: "Why git", ID: "why-git"}}}, "<h2 id=\"why-git\">Why git</h2>\n"},
		{"subsection", ast.Document{Blocks: []ast.Block{ast.Heading{Level: 2, Text: "The short answer", ID: "the-short-answer"}}}, "<h3 id=\"the-short-answer\">The short answer</h3>\n"},
		{"sub-subsection", ast.Document{Blocks: []ast.Block{ast.Heading{Level: 3, Text: "A detail", ID: "a-detail"}}}, "<h4 id=\"a-detail\">A detail</h4>\n"},
		{"heading escaped", ast.Document{Blocks: []ast.Block{ast.Heading{Level: 1, Text: "Q&A <live>", ID: "qa-live"}}}, "<h2 id=\"qa-live\">Q&amp;A &lt;live&gt;</h2>\n"},
		{"heading then paragraph", ast.Document{Blocks: []ast.Block{ast.Heading{Level: 1, Text: "Next", ID: "next"}, para("text")}},
			"<h2 id=\"next\">Next</h2>\n<p>text</p>\n"},

		// Details: the title is the page's <h1>, written before the body
		{"title first", ast.Document{Details: ast.Details{Title: "Why git"}, Blocks: []ast.Block{para("Hello.")}},
			"<h1>Why git</h1>\n<p>Hello.</p>\n"},
		{"title escaped", ast.Document{Details: ast.Details{Title: "Q&A <live>"}}, "<h1>Q&amp;A &lt;live&gt;</h1>\n"},
		{"other details not written", ast.Document{Details: ast.Details{Summary: "S", Date: "2026-12-24"}}, ""},

		// Other blocks
		{"divider", ast.Document{Blocks: []ast.Block{ast.Divider{}}}, "<hr>\n"},
		{"bullet list", ast.Document{Blocks: []ast.Block{ast.List{Items: []ast.ListItem{item("a"), item("b")}}}},
			"<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n"},
		{"numbered list", ast.Document{Blocks: []ast.Block{ast.List{Ordered: true, Items: []ast.ListItem{item("a")}}}},
			"<ol>\n<li>a</li>\n</ol>\n"},
		{"quote", ast.Document{Blocks: []ast.Block{ast.Quote{Blocks: []ast.Block{para("wise")}}}},
			"<blockquote>\n<p>wise</p>\n</blockquote>\n"},
		{"code block", ast.Document{Blocks: []ast.Block{ast.CodeBlock{Lang: "go", Code: "if a < b {\n\treturn\n}"}}},
			"<pre><code class=\"language-go\">if a &lt; b {\n\treturn\n}</code></pre>\n"},
		{"code block with no language", ast.Document{Blocks: []ast.Block{ast.CodeBlock{Code: "x"}}},
			"<pre><code>x</code></pre>\n"},
		{"note", ast.Document{Blocks: []ast.Block{ast.NamedBlock{Kind: "note", Blocks: []ast.Block{para("Hi.")}}}},
			"<aside class=\"block block-note\">\n<div class=\"block-label\">Note</div>\n<p>Hi.</p>\n</aside>\n"},
		{"take", ast.Document{Blocks: []ast.Block{ast.NamedBlock{Kind: "take", Blocks: []ast.Block{para("Hi.")}}}},
			"<aside class=\"block block-take\">\n<div class=\"block-label\">My take</div>\n<p>Hi.</p>\n</aside>\n"},
		{"update", ast.Document{Blocks: []ast.Block{ast.NamedBlock{Kind: "update", Date: "2027-01-10", Blocks: []ast.Block{para("Fixed.")}}}},
			"<aside class=\"block block-update\">\n<div class=\"block-label\">Update · <time datetime=\"2027-01-10\">2027-01-10</time></div>\n<p>Fixed.</p>\n</aside>\n"},
		{"picture", ast.Document{Blocks: []ast.Block{ast.Figure{Caption: "A \"diagram\"", Src: "d.png"}}},
			"<figure>\n<img src=\"d.png\" alt=\"A &#34;diagram&#34;\" loading=\"lazy\">\n<figcaption>A &#34;diagram&#34;</figcaption>\n</figure>\n"},

		// Text inside a line
		{"inline", ast.Document{Blocks: []ast.Block{ast.Paragraph{Content: []ast.Inline{
			ast.Strong{Content: []ast.Inline{ast.Text{Text: "a"}}}, ast.Text{Text: " "}, ast.Emphasis{Content: []ast.Inline{ast.Text{Text: "b"}}}, ast.Text{Text: " "},
			ast.Code{Text: "<c>"}, ast.Text{Text: " "}, ast.Link{Content: []ast.Inline{ast.Text{Text: "d"}}, URL: "https://x.dev/?a=1&b=2"},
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
	doc := ast.Document{Details: ast.Details{Title: "T"}, Blocks: []ast.Block{para("x")}}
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
