package generator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/generator"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path) //nolint:gosec // test reads files it created in a temp dir
	require.NoError(t, err)

	return string(data)
}

func TestRun(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/m\n")
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))
	writeFile(t, filepath.Join(root, "internal", "foo", "foo.go"), `package foo

// Foo does the thing.
//documentit:markdown ./docs/architecture/foo.md "## function help"
func Foo() {}

// Bar does another thing.
//documentit:md /docs/architecture/foo.md "## bar"
func Bar() {}
`)
	writeFile(t, filepath.Join(root, "vendor", "x", "x.go"), "package x\n\n// X\n//documentit:md nope.md \"# Nope\"\nfunc X() {}\n")
	md := filepath.Join(root, "docs", "architecture", "foo.md")
	writeFile(t, md, "# Foo\r\n\r\n## function help\r\n\r\nstale\r\n\r\n## bar\r\n\r\n## other\r\n\r\nkeep me\r\n")

	check, err := generator.Run(generator.Options{Paths: []string{root + "/..."}, DryRun: true})
	require.NoError(t, err)
	assert.Equal(t, 2, check.Directives)
	require.Len(t, check.Changed, 1)
	require.Contains(t, readFile(t, md), "stale", "dry run wrote the markdown file")

	diff := check.Changed[0].Diff()
	assert.Contains(t, diff, "-stale\n")
	assert.Contains(t, diff, "+Foo does the thing.\n")
	assert.NotContains(t, diff, "\r", "diff should normalize line endings")

	_, err = generator.Run(generator.Options{Paths: []string{root}})
	require.NoError(t, err)

	want := "# Foo\r\n\r\n## function help\r\n\r\n" +
		"<!-- go-document-it: generated from internal/foo/foo.go (Foo); edit the Go comment instead of this section -->\r\n\r\n" +
		"Foo does the thing.\r\n\r\n## bar\r\n\r\n" +
		"<!-- go-document-it: generated from internal/foo/foo.go (Bar); edit the Go comment instead of this section -->\r\n\r\n" +
		"Bar does another thing.\r\n\r\n## other\r\n\r\nkeep me\r\n"
	assert.Equal(t, want, readFile(t, md))

	again, err := generator.Run(generator.Options{Paths: []string{root}, DryRun: true})
	require.NoError(t, err)
	assert.Empty(t, again.Changed, "second Run() should not change anything")
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		md   string
		want string
	}{
		{
			name: "missing heading",
			src:  "package p\n\n// A\n//documentit:md doc.md \"## Missing\"\nfunc A() {}\n",
			md:   "## Other\n",
			want: "heading not found",
		},
		{
			name: "missing file",
			src:  "package p\n\n// A\n//documentit:md nope.md \"## A\"\nfunc A() {}\n",
			md:   "",
			want: "nope.md",
		},
		{
			name: "duplicate section",
			src:  "package p\n\n// A\n//documentit:md doc.md \"## A\"\nfunc A() {}\n\n// B\n//documentit:md doc.md \"## A\"\nfunc B() {}\n",
			md:   "## A\n",
			want: "already documented",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o750))
			writeFile(t, filepath.Join(dir, "p.go"), tt.src)

			if tt.md != "" {
				writeFile(t, filepath.Join(dir, "doc.md"), tt.md)
			}

			_, err := generator.Run(generator.Options{Paths: []string{dir}})
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestRunHTML(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))
	writeFile(t, filepath.Join(root, "p.go"), "package p\n\n// Foo does the **thing**.\n//documentit:html docs/index.html \"#foo\"\n//documentit:md docs/foo.md \"## Foo\"\nfunc Foo() {}\n")
	page := filepath.Join(root, "docs", "index.html")
	writeFile(t, page, "<html>\n<body>\n  <section id=\"foo\">\n    <p>old</p>\n  </section>\n</body>\n</html>\n")
	writeFile(t, filepath.Join(root, "docs", "foo.md"), "## Foo\n")

	result, err := generator.Run(generator.Options{Paths: []string{root}})
	require.NoError(t, err)
	require.Len(t, result.Changed, 2)

	want := "<html>\n<body>\n  <section id=\"foo\">\n" +
		"<!-- go-document-it: generated from p.go (Foo); edit the Go comment instead of this section -->\n" +
		"<p>Foo does the <strong>thing</strong>.</p>\n" +
		"  </section>\n</body>\n</html>\n"
	assert.Equal(t, want, readFile(t, page))

	again, err := generator.Run(generator.Options{Paths: []string{root}, DryRun: true})
	require.NoError(t, err)
	assert.Empty(t, again.Changed, "second Run() should not change anything")
}
