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

Spaces around the heading text are removed, and the text is escaped like
paragraph text.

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
