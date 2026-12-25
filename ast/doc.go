// Package ast defines a parsed .manu post: its details, then its blocks, and
// the text inside them.
//
// The types hold data only. Reading text into them is the job of package
// parser; turning them into a page is the job of package render. Every block
// and inline type marshals to JSON with a "type" field, so programs and AI
// agents can read a post's structure.
package ast
