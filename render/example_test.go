package render_test

import (
	"fmt"

	"github.com/manwindersingh1712/manu-lang/parser"
	"github.com/manwindersingh1712/manu-lang/render"
)

func ExampleHTML() {
	doc, _ := parser.Parse("post.manu", ":: title Why git\n\n::: tip\nCommit *often*.\n:::")
	fmt.Print(render.HTML(doc))
	// Output:
	// <h1>Why git</h1>
	// <aside class="block block-tip">
	// <div class="block-label">Tip</div>
	// <p>Commit <strong>often</strong>.</p>
	// </aside>
}

func ExampleMarkdown() {
	doc, _ := parser.Parse("post.manu", ":: title Why git\n\n::: tip\nCommit *often*.\n:::")
	fmt.Print(render.Markdown(doc))
	// Output:
	// # Why git
	//
	// > [!TIP]
	// >
	// > Commit **often**.
}
