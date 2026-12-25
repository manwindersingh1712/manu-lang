package manu

import (
	"reflect"
	"testing"
)

func TestInline(t *testing.T) {
	type in = []Inline
	tests := []struct {
		name string
		src  string
		want []Inline
	}{
		{"plain", "plain", in{Text{"plain"}}},
		{"code span", "a `code` b", in{Text{"a "}, Code{"code"}, Text{" b"}}},
		{"code is literal", "`*not bold*`", in{Code{"*not bold*"}}},
		{"strong", "*strong*", in{Strong{in{Text{"strong"}}}}},
		{"emphasis", "_em_", in{Emphasis{in{Text{"em"}}}}},
		{"nested", "*very _much_ so*", in{Strong{in{Text{"very "}, Emphasis{in{Text{"much"}}}, Text{" so"}}}}},
		{"snake_case stays", "snake_case_names", in{Text{"snake_case_names"}}},
		{"maths stays", "2 * 3 = 6", in{Text{"2 * 3 = 6"}}},
		{"inside a word stays", "a*b*c", in{Text{"a*b*c"}}},
		{"closes before punctuation", "*bold*, then", in{Strong{in{Text{"bold"}}}, Text{", then"}}},
		{"opens after a bracket", "(*aside*)", in{Text{"("}, Strong{in{Text{"aside"}}}, Text{")"}}},
		{"escaped markers", "\\*literal\\*", in{Text{"*literal*"}}},
		{"escaped backslash", "a \\\\ b", in{Text{"a \\ b"}}},
		{"other backslash kept", "C:\\Users", in{Text{"C:\\Users"}}},
		{"link", "[Go](https://go.dev)", in{Link{in{Text{"Go"}}, "https://go.dev"}}},
		{"formatting in a link", "see [the *docs*](/docs) now", in{
			Text{"see "}, Link{in{Text{"the "}, Strong{in{Text{"docs"}}}}, "/docs"}, Text{" now"},
		}},
		{"brackets alone stay", "a ] b", in{Text{"a ] b"}}},
		{"unicode", "naïve *café*", in{Text{"naïve "}, Strong{in{Text{"café"}}}}},
		{"spans lines", "*one\ntwo*", in{Strong{in{Text{"one two"}}}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src)
			want := []Block{Paragraph{Content: tc.want}}
			if !reflect.DeepEqual(doc.Blocks, want) {
				t.Errorf("Parse(%q) =\n%#v\nwant\n%#v", tc.src, doc.Blocks, want)
			}
		})
	}
}
