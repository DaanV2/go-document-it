# Greeter

This introduction is written by hand and is never touched.

## Overview

<!-- go-document-it: generated from examples/markdown/greeter.go (package greeter); edit the Go comment instead of this section -->

Package greeter builds greetings.

It is the smallest useful example: every directive below updates its own section of the same file.

## Reference

### The Greeter type

<!-- go-document-it: generated from examples/markdown/greeter.go (Greeter); edit the Go comment instead of this section -->

Greeter greets people by name. The zero value is not useful; set `Greeting` first:

	g := greeter.Greeter{Greeting: "Hello"}

### Greeting someone

<!-- go-document-it: generated from examples/markdown/greeter.go (Greeter.Greet); edit the Go comment instead of this section -->

Greet returns the greeting for name:

- `Greet("Ada")` returns `Hello, Ada!`
- `Greet("")` falls back to the default name

### Default name

<!-- go-document-it: generated from examples/markdown/greeter.go (DefaultName); edit the Go comment instead of this section -->

DefaultName is greeted when [Greeter.Greet] is called without a name.

## Notes

Written by hand as well. A generated section ends at the next heading of the same or a higher level, so this text is
kept.
