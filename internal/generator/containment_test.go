package generator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/generator"
	"github.com/DaanV2/go-document-it/internal/htmldoc"
	"github.com/DaanV2/go-document-it/internal/markdown"
)

// symlink creates a symbolic link, and skips the test where that is not allowed, such as on Windows without
// developer mode.
func symlink(t *testing.T, target, link string) {
	t.Helper()

	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create symbolic links: %v", err)
	}
}

func TestRunStaysInsideRoot(t *testing.T) {
	tests := []struct {
		name string
		// path is the document named by the directive.
		path string
		// link is created in the repository and leads to target. Both are relative to it.
		link, target string
	}{
		{name: "linked directory", path: "docs/doc.md", link: "docs", target: "../outside"},
		{name: "linked file", path: "doc.md", link: "doc.md", target: "../outside/doc.md"},
	}

	for _, tt := range tests {
		for _, absolute := range []bool{false, true} {
			name := tt.name + " relative"
			if absolute {
				name = tt.name + " absolute"
			}

			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				repo, outside := filepath.Join(dir, "repo"), filepath.Join(dir, "outside", "doc.md")
				writeFile(t, filepath.Join(repo, "p.go"), "package p\n\n// A\n//documentit:md "+tt.path+" \"## A\"\nfunc A() {}\n")
				writeFile(t, outside, rootDoc)
				require.NoError(t, os.Mkdir(filepath.Join(repo, ".git"), 0o750))

				target := filepath.FromSlash(tt.target)
				if absolute {
					target = filepath.Join(repo, target)
				}

				symlink(t, target, filepath.Join(repo, tt.link))

				for _, root := range []string{"", repo} {
					for _, dryRun := range []bool{true, false} {
						_, err := generator.Run(generator.Options{Paths: []string{repo}, Root: root, DryRun: dryRun})
						require.ErrorContains(t, err, "p.go:4:1: ")
						require.ErrorContains(t, err, "within root "+repo)
					}
				}

				assert.Equal(t, rootDoc, readFile(t, outside))
			})
		}
	}
}

func TestRunFollowsLinksInsideRoot(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))
	writeFile(t, filepath.Join(root, "p.go"), rootSource)
	writeFile(t, filepath.Join(root, "docs", "real.md"), rootDoc)
	symlink(t, filepath.Join("docs", "real.md"), filepath.Join(root, "doc.md"))

	_, err := generator.Run(generator.Options{Paths: []string{root}})
	require.NoError(t, err)
	assert.Contains(t, readFile(t, filepath.Join(root, "docs", "real.md")), "A does a thing.\n")
}

func TestRunIgnoresLineComments(t *testing.T) {
	dir := t.TempDir()
	repo, other := filepath.Join(dir, "repo"), filepath.Join(dir, "other")

	for _, root := range []string{repo, other} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, ".git"), 0o750))
		writeFile(t, filepath.Join(root, "doc.md"), rootDoc)
	}

	writeFile(t, filepath.Join(repo, "p.go"), "package p\n\n//line "+filepath.Join(other, "x.go")+
		":1\n\n// A does a thing.\n//documentit:md doc.md \"## A\"\nfunc A() {}\n")

	_, err := generator.Run(generator.Options{Paths: []string{repo}})
	require.NoError(t, err)
	assert.Equal(t, rootDoc, readFile(t, filepath.Join(other, "doc.md")), "a //line comment changed the root")
	assert.Contains(t, readFile(t, filepath.Join(repo, "doc.md")), "generated from p.go (A);")
}

func TestRunRejectsTextThatBreaksItsSection(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))
	writeFile(t, filepath.Join(root, "p.go"), `package p

// A
//
// # Usage
//documentit:md doc.md "## A"
func A() {}

// B
//
// </section>
//documentit:html doc.html "#b"
func B() {}
`)

	const page = "<section id=\"b\"></section>\n"

	writeFile(t, filepath.Join(root, "doc.md"), rootDoc)
	writeFile(t, filepath.Join(root, "doc.html"), page)

	_, err := generator.Run(generator.Options{Paths: []string{root}})
	require.ErrorIs(t, err, markdown.ErrBodyBreaksSection)
	require.ErrorIs(t, err, htmldoc.ErrBodyBreaksElement)
	require.ErrorContains(t, err, "p.go:6:1: ")
	require.ErrorContains(t, err, "p.go:12:1: ")
	assert.Equal(t, rootDoc, readFile(t, filepath.Join(root, "doc.md")))
	assert.Equal(t, page, readFile(t, filepath.Join(root, "doc.html")))
}

func TestRunRejectsAbsoluteLinks(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))
	writeFile(t, filepath.Join(root, "p.go"), rootSource)

	document := filepath.Join(root, "docs", "real.md")
	writeFile(t, document, rootDoc)
	symlink(t, document, filepath.Join(root, "doc.md"))

	// os.Root refuses absolute links even when they point inside the root.
	_, err := generator.Run(generator.Options{Paths: []string{root}})
	require.ErrorContains(t, err, "within root "+root)
	assert.Equal(t, rootDoc, readFile(t, document))
}
