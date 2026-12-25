// Package parser reads .manu text into an ast.Document.
//
// It reads a file in one pass, with no backtracking, and never guesses: every
// mistake is an Error with the file and line, and all of them are returned
// together as an ErrorList.
//
// The work is split by kind of block: details.go reads the ":: key value"
// lines, blocks.go is the main loop, and list.go, code.go, named.go,
// heading.go and figure.go each read one kind of block. inline.go reads the
// text inside a line.
package parser
