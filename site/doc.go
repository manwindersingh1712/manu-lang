// Package site turns a folder of .manu posts into a static website: a
// homepage, one page per post with its pictures, a page per tag and an RSS
// feed. Dates come from git.
//
// build.go runs the steps, post.go and config.go read the input, pages.go,
// theme.go and feed.go write the output, and files.go and git.go are helpers.
package site
