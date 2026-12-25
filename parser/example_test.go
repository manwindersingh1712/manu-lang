package parser_test

import (
	"fmt"

	"github.com/manwindersingh1712/manu-lang/parser"
)

func ExampleParse() {
	doc, err := parser.Parse("hello.manu", ":: title Hello\n\n= First steps\nSome *bold* text.")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(doc.Details.Title)
	fmt.Printf("%d blocks\n", len(doc.Blocks))
	// Output:
	// Hello
	// 2 blocks
}

func ExampleParse_errors() {
	_, err := parser.Parse("hello.manu", ":: title Hello\n\nThis *never closes.\n\n==== Too deep")
	fmt.Println(err)
	// Output:
	// hello.manu:3: * is never closed (write \* for a literal one)
	// hello.manu:5: a heading has at most three = signs
}
