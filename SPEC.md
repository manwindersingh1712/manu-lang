# Manu specification

Manu files use the `.manu` extension and UTF-8 text. This document is the
source of truth: every example here is also a test.

## Design principles

1. **One way to write each thing.** There is a single syntax for each kind of
   text.
2. **Read in one pass.** Every block is known from its first line. Nothing
   needs backtracking.
3. **Errors, not guesses.** Anything unfinished or unclear is an error with a
   file and line number.
4. **No raw HTML.** Text is always text. Anything that needs more is a named
   block.
5. **Readable as plain text.** A `.manu` file should read well in a terminal or
   on GitHub without being rendered.

## Paragraphs

Lines that are next to each other form one paragraph. They are joined with a
single space.

```
one
two
```

→ `<p>one two</p>`

A blank line ends a paragraph. A line that holds only spaces or tabs counts as
blank. Extra blank lines never make empty paragraphs.

```
one

two
```

→

```html
<p>one</p>
<p>two</p>
```

Spaces and tabs at the start and end of each line are removed. Windows line
endings (`\r\n`) are read the same as `\n`.

### Output

Each paragraph is written as `<p>…</p>` followed by a newline. The characters
`&`, `<`, `>`, `"` and `'` are escaped, so text can never become HTML.

```
Tom & Jerry <3
```

→ `<p>Tom &amp; Jerry &lt;3</p>`

## Headings

A line that starts with `= ` is a section, `== ` a subsection and `=== ` a
sub-subsection. The space after the `=` signs is required, and there are only
three levels. The post title is the page's `<h1>`, so headings render as `<h2>`
to `<h4>`.

```
= Why git
== The short answer
=== A detail
```

→

```html
<h2>Why git</h2>
<h3>The short answer</h3>
<h4>A detail</h4>
```

A heading is always one line. It ends the paragraph before it, with no blank
line needed:

```
some text
= Next
```

→

```html
<p>some text</p>
<h2>Next</h2>
```

Spaces around the heading text are removed. Heading text is plain: `*`, `_`
and the other markers inside it stay as typed. It is escaped like paragraph
text.

Four or more `=` signs, no space after them, and a heading with no text are
errors. A paragraph line that starts with `=` must be written `\=`.

### Heading links

Every heading gets an `id`, so it can be linked to as `#id`. The id is made
from the heading text:

- Letters are made lowercase. Letters from any language are kept.
- Digits are kept.
- Spaces and hyphens become a single `-`, with none at the start or end.
- Everything else is dropped.

```
= Why git
== Q&A: what's new?
=== Café 🌍
```

→

```html
<h2 id="why-git">Why git</h2>
<h3 id="qa-whats-new">Q&amp;A: what&#39;s new?</h3>
<h4 id="café">Café 🌍</h4>
```

Ids are unique within a post. A repeated id gets `-2`, `-3` and so on, skipping
any id already used:

```
= Notes
= Notes
= Notes
```

→ `notes`, `notes-2`, `notes-3`

A heading whose text leaves nothing for an id, such as `= !!!`, is an error.

## Details

A post starts with its details: lines that begin with `:: `, then a key, then
the value. Blank lines between them are allowed. The first line that is not a
detail starts the body.

```
:: title   Why I keep my blog in git
:: summary Every edit, versioned forever.
:: date    2026-12-24

The body starts here.
```

The key is the first word after `:: `. The value is the rest of the line, with
spaces around it removed. Keys are lowercase. These are the keys:

| Key | Meaning |
|---|---|
| `title` | **Required.** The post title |
| `summary` | One line, used on the homepage and in feeds |
| `hero` | The picture at the top of the post |
| `tags` | Comma-separated, such as `git, writing`. Each tag is written like a slug |
| `date` | `YYYY-MM-DD`. Overrides the date taken from git |
| `status` | `draft` or `published` (the default) |
| `author` | Overrides the site author |
| `slug` | Overrides the address of the post |

The title is written as the page's `<h1>`, before the body, and escaped like
any other text:

```
:: title Why git

Hello.
```

→

```html
<h1>Why git</h1>
<p>Hello.</p>
```

These are errors: a missing title, a key that is repeated, unknown or not
lowercase, a detail with no value, and a `::` line after the body has started.
A tag that is empty, repeated, or uses anything but `a-z`, `0-9` and single
hyphens inside is an error, because each tag becomes an address.

## Comments and dividers

A line that starts with `//` is a comment. It never reaches the page, and it
does not end a paragraph.

`---` on its own line is a divider: `<hr>`. Any other line of only dashes,
such as `----`, is an error.

## Text inside a line

| Write | Get |
|---|---|
| `*strong*` | `<strong>strong</strong>` |
| `_emphasis_` | `<em>emphasis</em>` |
| `` `code` `` | `<code>code</code>`, with its text kept exactly as typed |
| `[text](https://go.dev)` | `<a href="https://go.dev">text</a>` |
| `\*` | a literal `*` |

`*` and `_` open only at the start of a word (after a space, the start of the
text, or one of `( [ { " ' / -`) and before a non-space. They close only at the
end of a word: after a non-space, and before a space, the end, or punctuation.
So `snake_case_names` and `2 * 3` stay as typed.

Markers nest: `*very _much_ so*` → `<strong>very <em>much</em> so</strong>`.
The same marker cannot be nested in itself, and links cannot be nested.

A backslash makes the next character literal when it is one of
``\ ` * _ [ ] ( ) ! : = > - # . /``. Any other backslash is kept, so
`C:\Users` stays as typed.

These are errors: a `*`, `_`, `` ` `` or `[` that is never closed, an empty
code span, `[text]` with no `(address)` after it, an address with spaces in
it, and an address that starts with `javascript:`, `vbscript:` or `data:`
(in any case).

## Lists

```
- a bullet item
- another, which continues
  on the next line when indented by two spaces

1. a numbered item
2. numbers count up from 1
```

A blank line ends a list. Each item is one line of text, continued by
indented lines. These are errors: numbers that do not count up from 1, an item
with no text, a nested list, and an unindented line straight after an item.

## Quotes

Lines that start with `> ` form a quote; a line of just `>` is a blank line
inside it. The inside of a quote is read as blocks, so it can hold paragraphs
and lists. `>` with no space after it is an error.

## Code blocks

A line that starts with three backticks opens a code block, optionally with
one word for the language. A line of exactly three backticks closes it. The
lines between are kept exactly as typed, spaces included.

````
```go
fmt.Println("hi")
```
````

→ `<pre><code class="language-go">fmt.Println(&#34;hi&#34;)</code></pre>`

A code block that is never closed is an error.

## Named blocks

```
::: take
Version history is the most underrated feature a blog can have.
:::
```

`::: kind` opens a block and a line of exactly `:::` closes it. The inside is
read as blocks. The kinds are `note`, `tip`, `warning`, `take` (the author's
own opinion), `aside`, and `update YYYY-MM-DD` (a dated correction).

```html
<aside class="block block-take">
<div class="block-label">My take</div>
<p>Version history is the most underrated feature a blog can have.</p>
</aside>
```

A `:::` line inside a code block does not close the named block. These are
errors: an unknown kind, an update with no date or a date that does not exist,
anything after another kind, a named block inside a named block, a block that
is never closed, and a `:::` with nothing open.

## Pictures

```
![A diagram of the build](diagram.png)
```

A picture is on a line of its own. The text in brackets is its caption and
its alt text, and is required.

```html
<figure>
<img src="diagram.png" alt="A diagram of the build" loading="lazy">
<figcaption>A diagram of the build</figcaption>
</figure>
```

The file must be in the post's folder, or be an `https://` address. `manu
check` and `manu build` report a picture or hero file that does not exist.

## Errors

Every mistake is an error with the file and line, such as
`posts/why-git/post.manu:12: * is never closed (write \* for a literal one)`.
Every mistake in a file is reported, not just the first, sorted by line.
A post with no `:: title` is an error when it is checked or built.

## Outputs

One `.manu` file becomes:

- **HTML** for the website (`manu build`).
- **Markdown** for reading on GitHub (`manu md`). Named blocks become GitHub
  alerts such as `> [!NOTE]`.
- **JSON**, the parsed post (`manu ast`). Every block and piece of text has a
  `"type"`, so search tools and AI agents can read the structure.

## Sites

```
blog/
  site.manu            :: title, url (required), author, description, repo, branch
  posts/
    why-git/
      post.manu
      diagram.png
```

A post's address is its folder name, or `:: slug`. `manu build` writes the
homepage, one folder per post with its pictures, and `feed.xml`. Every link
between pages is relative, so the site works under any path, such as
`https://manwindersingh1712.github.io/manu-lang`. Drafts are left out unless `-drafts` is
given, and are never in the feed.

Each tag gets a page at `tags/<tag>/`, listing its posts newest first. A
post's date line links to its tags, and the feed lists them as categories.
`tags` cannot be a post's address.

Every page tells search engines and answer engines what it is, using the
site's `url` for full addresses:

- A `canonical` link, plus Open Graph and Twitter card tags (title, summary,
  address, site name; on a post also its dates, author, tags and hero).
- schema.org data as JSON-LD: a `BlogPosting` on each post (headline,
  summary, dates, author, tags, word count, hero, the blog it belongs to) and
  a `Blog` on the homepage listing its posts.
- `sitemap.xml`, listing the homepage, every post with its updated date, and
  every tag page. Drafts are never in it.
- A draft built with `-drafts` or on its own asks not to be indexed.

A post built on its own has no site `url`, so it gets no canonical link.

Dates come from git, so they are never written by hand:

- **Published** is `:: date` if set, otherwise the date of the file's first
  commit, following renames.
- **Updated** is the date of the file's latest commit.
- A file that is not in git uses its modification time.

When `repo` is set, each post links to its history on GitHub.

A post's author is `:: author`, or the site's `author` if the post has none.
It is shown before the date.
