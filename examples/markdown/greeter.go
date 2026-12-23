// Package greeter builds greetings.
//
// It is the smallest useful example: every directive below updates its own section of the same file.
//
//documentit:markdown ./examples/markdown/docs/greeter.md "## Overview"
package greeter

// DefaultName is greeted when [Greeter.Greet] is called without a name.
//
//documentit:md examples/markdown/docs/greeter.md "### Default name"
const DefaultName = "world"

// Greeter greets people by name. The zero value is not useful; set `Greeting` first:
//
//	g := greeter.Greeter{Greeting: "Hello"}
//
//documentit:md examples/markdown/docs/greeter.md "### The Greeter type"
type Greeter struct {
	// Greeting is the word placed before the name.
	Greeting string
}

// Greet returns the greeting for name:
//
// - `Greet("Ada")` returns `Hello, Ada!`
// - `Greet("")` falls back to the default name
//
//documentit:md examples/markdown/docs/greeter.md "### Greeting someone"
func (g Greeter) Greet(name string) string {
	if name == "" {
		name = DefaultName
	}

	return g.Greeting + ", " + name + "!"
}
