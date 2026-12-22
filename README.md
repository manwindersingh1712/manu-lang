# Manu

Manu is a small, strict markup language for blogs kept in git, and a `manu`
command that turns `.manu` files into a static website.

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

## Status

Early and in progress. I am building it piece by piece: paragraphs first, then
headings, inline text, bigger blocks, the command, and the theme.

## How it was made

I prototyped Manu with Claude. I'm now rebuilding it from scratch, step by
step, to learn Go and to understand every line.

## Licence

MIT
