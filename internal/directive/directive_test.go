package directive_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/directive"
)

func parse(t *testing.T, src string) ([]directive.Directive, error) {
	t.Helper()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, filepath.Join("pkg", "foo.go"), src, parser.ParseComments)
	require.NoError(t, err)

	return directive.FromFile(fset, file)
}

func TestFromFile(t *testing.T) {
	src := `// Package foo is documented.
//
//documentit:md docs/pkg.md "# Foo"
package foo

// Foo does a thing.
//
// Example:
//
//	Foo()
//
//go:generate echo hi
//documentit:markdown ./docs/foo.md "## Foo help"
//documentit:md "docs/sub/../other file.md" ` + "`### Also here`" + `
func Foo() {}

// Bar is not exported to docs.
func Bar() {}

// Do is a method.
//documentit:md docs/foo.md "## Do"
//documentit:html docs/index.html "#do"
func (*T[K]) Do() {}

type T[K any] struct{}

/*
Free floating block.
*/
//documentit:md /docs/foo.md "## Block"
`

	got, err := parse(t, src)
	require.NoError(t, err)

	// "document-it" is not a valid directive tool name, and gofmt adds a space to "//documentit:" lines
	// it cannot recognize; neither is a directive.
	ignored, err := parse(t, "// X\n//document-it:md a.md \"# A\"\n// documentit:md a.md \"# A\"\npackage p\n")
	require.NoError(t, err)
	assert.Empty(t, ignored, "non-directives")

	want := []directive.Directive{
		{Format: directive.FormatMarkdown, Path: "docs/pkg.md", Section: "# Foo", Text: "Package foo is documented.", Symbol: "package foo"},
		{Format: directive.FormatMarkdown, Path: "docs/foo.md", Section: "## Foo help", Text: "Foo does a thing.\n\nExample:\n\n\tFoo()", Symbol: "Foo"},
		{Format: directive.FormatMarkdown, Path: "docs/other file.md", Section: "### Also here", Text: "Foo does a thing.\n\nExample:\n\n\tFoo()", Symbol: "Foo"},
		{Format: directive.FormatMarkdown, Path: "docs/foo.md", Section: "## Do", Text: "Do is a method.", Symbol: "T.Do"},
		{Format: directive.FormatHTML, Path: "docs/index.html", Section: "#do", Text: "Do is a method.", Symbol: "T.Do"},
		{Format: directive.FormatMarkdown, Path: "docs/foo.md", Section: "## Block", Text: "Free floating block.", Symbol: ""},
	}

	require.Len(t, got, len(want))

	for i, w := range want {
		g := got[i]
		assert.Equal(t, w.Path, g.Path, "directive %d path", i)
		assert.Equal(t, w.Section, g.Section, "directive %d section", i)
		assert.Equal(t, w.Format, g.Format, "directive %d format", i)
		assert.Equal(t, w.Text, g.Text, "directive %d text", i)
		assert.Equal(t, w.Symbol, g.Symbol, "directive %d symbol", i)
	}
}

func TestFromFileErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "unknown kind", src: "// x\n//documentit:rst a.md \"# A\"\npackage p\n", want: "unknown directive"},
		{name: "missing heading", src: "// x\n//documentit:md a.md\npackage p\n", want: "got 1 argument"},
		{name: "not a heading", src: "// x\n//documentit:md a.md \"Title\"\npackage p\n", want: "not a markdown heading"},
		{name: "bad quote", src: "// x\n//documentit:md a.md \"# A\npackage p\n", want: "invalid quoted string"},
		{name: "no text", src: "//documentit:md a.md \"# A\"\npackage p\n", want: "no comment text"},
		{name: "html without hash", src: "// x\n//documentit:html a.html \"usage\"\npackage p\n", want: "not an element id selector"},
		{name: "html empty id", src: "// x\n//documentit:html a.html \"#\"\npackage p\n", want: "not an element id selector"},
		{name: "html missing selector", src: "// x\n//documentit:html a.html\npackage p\n", want: `"#<id>", got 1 argument`},
		{name: "escapes root", src: "// x\n//documentit:md ../a.md \"# A\"\npackage p\n", want: "inside the repository root"},
		{name: "escapes root after clean", src: "// x\n//documentit:md /docs/../../a.md \"# A\"\npackage p\n", want: "inside the repository root"},
		{name: "root itself", src: "// x\n//documentit:md ./ \"# A\"\npackage p\n", want: "inside the repository root"},
		{name: "unc path", src: "// x\n//documentit:md //server/a.md \"# A\"\npackage p\n", want: "relative to the repository root"},
		{name: "backslash unc path", src: "// x\n//documentit:md \\\\server\\a.md \"# A\"\npackage p\n", want: "relative to the repository root"},
		{name: "drive path", src: "// x\n//documentit:md C:/a.md \"# A\"\npackage p\n", want: "relative to the repository root"},
		{name: "drive-relative path", src: "// x\n//documentit:md c:a.md \"# A\"\npackage p\n", want: "relative to the repository root"},
		{name: "html id with space", src: "// x\n//documentit:html a.html \"#a b\"\npackage p\n", want: "not an element id selector"},
		{name: "too many arguments", src: "// x\n//documentit:md a.md \"# A\" extra\npackage p\n", want: "got 3 argument"},
		{name: "position", src: "package p\n\n// x\n//documentit:md a.md\nfunc A() {}\n", want: filepath.Join("pkg", "foo.go") + ":4:1: "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(t, tt.src)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestHeadingLevel(t *testing.T) {
	tests := map[string]int{
		"# A":       1,
		"### A":     3,
		"###### A":  6,
		"####### A": 0,
		"#A":        0,
		"##":        2,
		"   ## A":   2,
		"    ## A":  0,
		"text":      0,
	}

	for line, want := range tests {
		assert.Equal(t, want, directive.HeadingLevel(line), "HeadingLevel(%q)", line)
	}
}

func TestFromFileReportsAllErrors(t *testing.T) {
	_, err := parse(t, "package p\n\n// A\n//documentit:md a.md\n//documentit:rst a.rst \"# A\"\nfunc A() {}\n\n// B\n//documentit:md b.md \"B\"\nfunc B() {}\n")
	require.ErrorContains(t, err, "foo.go:4:1: ")
	require.ErrorContains(t, err, "foo.go:5:1: ")
	require.ErrorContains(t, err, "foo.go:9:1: ")
}

func TestFromFileSymbols(t *testing.T) {
	const doc = "// Text.\n//documentit:md a.md \"# A\"\n"

	tests := []struct {
		name string
		decl string
		want string
	}{
		{name: "type", decl: doc + "type A struct{}", want: "A"},
		{name: "type in group", decl: "type (\n" + doc + "A struct{}\nB struct{}\n)", want: "A"},
		{name: "const", decl: doc + "const A = 1", want: "A"},
		{name: "const in group", decl: "const (\nA = 1\n" + doc + "B = 2\n)", want: "B"},
		{name: "const group", decl: doc + "const (\nA = 1\nB = 2\n)", want: ""},
		{name: "several variables", decl: doc + "var a, b = 1, 2", want: "a, b"},
		{name: "import", decl: doc + "import \"fmt\"", want: ""},
		{name: "method", decl: doc + "func (a A) Do() {}", want: "A.Do"},
		{name: "pointer method", decl: doc + "func (a *A) Do() {}", want: "A.Do"},
		{name: "generic method", decl: doc + "func (a *A[K, V]) Do() {}", want: "A.Do"},
		{name: "inside function", decl: "func A() {\n" + doc + "}", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parse(t, "package p\n\n"+tt.decl+"\n")
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.want, got[0].Symbol)
		})
	}
}

func TestFromFileText(t *testing.T) {
	const line = "//documentit:md a.md \"# A\"\n"

	tests := []struct {
		name    string
		comment string
		want    string
	}{
		{name: "block comment", comment: "/*\nOne.\n\n\tindented\n*/\n" + line, want: "One.\n\n\tindented"},
		{name: "directive before text", comment: line + "// One.\n", want: "One."},
		{name: "directive between text", comment: "// One.\n" + line + "// Two.\n", want: "One.\nTwo."},
		{name: "other directives", comment: "// One.\n//export A\n//nolint:all // reason\n//go:noinline\n" + line, want: "One."},
		{name: "only one space is stripped", comment: "//   One.  \n//Two.\n" + line, want: "  One.\nTwo."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parse(t, "package p\n\n"+tt.comment+"func A() {}\n")
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.want, got[0].Text)
		})
	}
}
