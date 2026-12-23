// Package foo is documented.
//
//documentit:md docs/foo.md "# Foo"
package foo

// Limit caps the number of things.
//
//documentit:md docs/api.md "### Limit"
const Limit = 10

// T does things.
//
// Example:
//
//	T{}.Do()
//
//go:generate echo not part of the text
//documentit:markdown ./docs/api.md "### T"
type T struct{}

/*
Do is documented with a block comment.
*/
//documentit:md /docs/api.md "### Do"
func (T) Do() {}

// Plain has no directive and is not copied anywhere.
func Plain() {}
