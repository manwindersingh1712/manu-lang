package manu

import "testing"

func TestHTML(t *testing.T) {
	tests := []struct {
		name string
		doc  Document
		want string
	}{
		{"empty", Document{}, ""},
		{"one paragraph", Document{[]Paragraph{{"hello"}}}, "<p>hello</p>\n"},
		{"two paragraphs", Document{[]Paragraph{{"one"}, {"two"}}}, "<p>one</p>\n<p>two</p>\n"},
		{"special characters", Document{[]Paragraph{{`Tom & Jerry <3 "hi" it's`}}},
			"<p>Tom &amp; Jerry &lt;3 &#34;hi&#34; it&#39;s</p>\n"},
		{"tags stay text", Document{[]Paragraph{{"<script>alert(1)</script>"}}},
			"<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>\n"},
		{"already escaped", Document{[]Paragraph{{"&amp;"}}}, "<p>&amp;amp;</p>\n"},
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
