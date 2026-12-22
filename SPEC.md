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
