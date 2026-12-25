package parser

import (
	"reflect"
	"testing"

	"github.com/manwindersingh1712/manu-lang/ast"
)

func TestInline(t *testing.T) {
	type in = []ast.Inline
	tests := []struct {
		name string
		src  string
		want []ast.Inline
	}{
		{"plain", "plain", in{ast.Text{Text: "plain"}}},
		{"code span", "a `code` b", in{ast.Text{Text: "a "}, ast.Code{Text: "code"}, ast.Text{Text: " b"}}},
		{"code is literal", "`*not bold*`", in{ast.Code{Text: "*not bold*"}}},
		{"strong", "*strong*", in{ast.Strong{Content: in{ast.Text{Text: "strong"}}}}},
		{"emphasis", "_em_", in{ast.Emphasis{Content: in{ast.Text{Text: "em"}}}}},
		{"nested", "*very _much_ so*", in{ast.Strong{Content: in{ast.Text{Text: "very "}, ast.Emphasis{Content: in{ast.Text{Text: "much"}}}, ast.Text{Text: " so"}}}}},
		{"snake_case stays", "snake_case_names", in{ast.Text{Text: "snake_case_names"}}},
		{"maths stays", "2 * 3 = 6", in{ast.Text{Text: "2 * 3 = 6"}}},
		{"inside a word stays", "a*b*c", in{ast.Text{Text: "a*b*c"}}},
		{"closes before punctuation", "*bold*, then", in{ast.Strong{Content: in{ast.Text{Text: "bold"}}}, ast.Text{Text: ", then"}}},
		{"opens after a bracket", "(*aside*)", in{ast.Text{Text: "("}, ast.Strong{Content: in{ast.Text{Text: "aside"}}}, ast.Text{Text: ")"}}},
		{"escaped markers", "\\*literal\\*", in{ast.Text{Text: "*literal*"}}},
		{"escaped backslash", "a \\\\ b", in{ast.Text{Text: "a \\ b"}}},
		{"other backslash kept", "C:\\Users", in{ast.Text{Text: "C:\\Users"}}},
		{"link", "[Go](https://go.dev)", in{ast.Link{Content: in{ast.Text{Text: "Go"}}, URL: "https://go.dev"}}},
		{"formatting in a link", "see [the *docs*](/docs) now", in{
			ast.Text{Text: "see "}, ast.Link{Content: in{ast.Text{Text: "the "}, ast.Strong{Content: in{ast.Text{Text: "docs"}}}}, URL: "/docs"}, ast.Text{Text: " now"},
		}},
		{"brackets alone stay", "a ] b", in{ast.Text{Text: "a ] b"}}},
		{"unicode", "naïve *café*", in{ast.Text{Text: "naïve "}, ast.Strong{Content: in{ast.Text{Text: "café"}}}}},
		{"spans lines", "*one\ntwo*", in{ast.Strong{Content: in{ast.Text{Text: "one two"}}}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src)
			want := []ast.Block{ast.Paragraph{Content: tc.want}}
			if !reflect.DeepEqual(doc.Blocks, want) {
				t.Errorf("Parse(%q) =\n%#v\nwant\n%#v", tc.src, doc.Blocks, want)
			}
		})
	}
}
