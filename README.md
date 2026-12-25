# Manu

[![CI](https://github.com/manwindersingh1712/manu-lang/actions/workflows/ci.yml/badge.svg)](https://github.com/manwindersingh1712/manu-lang/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/manwindersingh1712/manu-lang.svg)](https://pkg.go.dev/github.com/manwindersingh1712/manu-lang)

Manu is a small, strict markup language for blogs kept in git, and a `manu`
command that turns `.manu` files into a static website.

**Live example:** https://manwindersingh1712.github.io/manu-lang/, built from
[`examples/blog`](examples/blog) on every push to `main`.

[![A Manu post: centred title, author, date, reading time and tags above a dot globe](docs/screenshot.png)](https://manwindersingh1712.github.io/manu-lang/syntax/)

## Why

I wanted my own blog that covers what Markdown is missing, and reads more like
a manuscript than a page of notes. Something as minimal as Markdown to write,
but as rich as a Medium post to read: callouts, asides, dated updates, pictures
with captions.

I also want the posts to work well for AI agents. Most blogs bury their writing
in layout and scripts. A Manu post has a strict structure with nothing
ambiguous in it, so a program can read it as reliably as a person can.

To get there, Manu is strict where Markdown is loose:

- **One way to write each thing.** One syntax for headings, one for strong text,
  one for lists.
- **Errors, not guesses.** A mistake is reported with a file and line number,
  for example `post.manu:12: unclosed *`.
- **Read in one pass.** Every block is known from its first line.
- **No raw HTML.** Anything that needs more than text is a named block.
- **Readable as plain text.** A `.manu` file should read well in a terminal or
  on GitHub.

## Example

```
:: title Why I keep my blog in git

Every edit is versioned, every post is a plain file,
and the history is the changelog.
```

## Install

Manu needs Go 1.27 or later, and nothing else: it uses only the standard
library.

```sh
go install github.com/manwindersingh1712/manu-lang/cmd/manu@latest
```

## Use

```sh

manu new "My first post"        # starts posts/my-first-post/post.manu as a draft
manu check .                    # reports every mistake, with file and line
manu build -drafts -o public .  # builds the site, drafts included
manu md -w posts/my-first-post/post.manu   # a README.md copy for GitHub
manu ast posts/my-first-post/post.manu     # the parsed post as JSON
```

A blog is a folder with `site.manu` and a `posts` folder. See
[`examples/blog`](examples/blog) and [`SPEC.md`](SPEC.md).
[`examples/publish.yml`](examples/publish.yml) publishes it to GitHub Pages.

## Use it from Go

```go
doc, err := parser.Parse("post.manu", src) // every mistake, with its line
if err != nil {
	log.Fatal(err)
}
page := render.HTML(doc)
```

## Layout

| Folder | What it does |
|---|---|
| [`ast`](ast) | The parsed post: its details, blocks and inline text. Data only, plus JSON. |
| [`parser`](parser) | Reads `.manu` text into an `ast.Document`, one file per kind of block. |
| [`render`](render) | Turns a document into HTML or Markdown. |
| [`site`](site) | Builds the static site: pages, tags, feed, pictures and dates from git. |
| [`cmd/manu`](cmd/manu) | The `manu` command, one file per subcommand. |

Each step only knows the one before it: `parser` and `render` depend on `ast`,
`site` puts them together, and `cmd/manu` is a thin layer over `site`.

## Develop

```sh
gofmt -l .        # must print nothing
go vet ./...
go test ./...
go test ./parser -run '^$' -fuzz FuzzParse -fuzztime 1m   # look for crashes
```

CI runs the same checks on Linux and macOS, with the race detector, plus a
short fuzz run.

## Status

Every feature in the plan is built. Next: publishing the blog.

## How it was made

I prototyped Manu with Claude. I'm now rebuilding it from scratch, step by
step, to learn Go and to understand every line.

## Licence

MIT
