package cmd_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/cmd"
)

const (
	// source updates doc.md and doc.html, whose outdated contents are oldMD and oldHTML.
	source  = "package p\n\n// A does a thing.\n//documentit:md doc.md \"## A\"\n//documentit:html doc.html \"#a\"\nfunc A() {}\n"
	oldMD   = "## A\n\nold\n"
	oldHTML = "<p id=\"a\">old</p>\n"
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

// newRepo creates a repository with a Go file and the outdated documents it updates.
func newRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o750))
	writeFile(t, filepath.Join(dir, "p.go"), source)
	writeFile(t, filepath.Join(dir, "doc.md"), oldMD)
	writeFile(t, filepath.Join(dir, "doc.html"), oldHTML)

	return dir
}

// run executes the root command and returns what it wrote to stdout.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var out, stderr bytes.Buffer

	root := cmd.NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&stderr)
	root.SetArgs(args)
	err := root.Execute()

	return out.String(), err
}

func TestRoot(t *testing.T) {
	dir := newRepo(t)
	md, page := filepath.Join(dir, "doc.md"), filepath.Join(dir, "doc.html")

	for _, flag := range []string{"--dry-run", "-n"} {
		out, err := run(t, flag, dir)
		require.NoError(t, err)
		assert.Contains(t, out, "would update: "+md+"\n")
		assert.Contains(t, out, "would update: "+page+"\n")
		assert.Contains(t, out, "-old\n")
		assert.Contains(t, out, "+A does a thing.\n")
		assert.Contains(t, out, "+<p>A does a thing.</p>\n")
	}

	out, err := run(t, "--check", dir)
	require.ErrorIs(t, err, cmd.ErrStale)
	require.ErrorContains(t, err, md)
	require.ErrorContains(t, err, page)
	assert.Equal(t, "stale: "+page+"\nstale: "+md+"\n", out, "--check should list files without a diff")

	out, err = run(t, "--check", "--dry-run", dir)
	require.ErrorIs(t, err, cmd.ErrStale)
	assert.Contains(t, out, "stale: ")
	assert.Contains(t, out, "-old\n", "--check --dry-run should print the diff")

	assert.Equal(t, oldMD, readFile(t, md), "--dry-run or --check wrote the markdown file")
	assert.Equal(t, oldHTML, readFile(t, page), "--dry-run or --check wrote the HTML file")

	out, err = run(t, dir)
	require.NoError(t, err)
	assert.Equal(t, "updated: "+page+"\nupdated: "+md+"\n", out)
	assert.Contains(t, readFile(t, md), "A does a thing.\n")
	assert.Contains(t, readFile(t, page), "<p>A does a thing.</p>\n")

	for _, args := range [][]string{{"--check", dir}, {"--dry-run", dir}, {dir}} {
		out, err = run(t, args...)
		require.NoError(t, err)
		assert.Empty(t, out, "output of %v without changes", args)
	}
}

func TestRootFlag(t *testing.T) {
	dir := newRepo(t)
	other := t.TempDir()
	writeFile(t, filepath.Join(other, "doc.md"), oldMD)
	writeFile(t, filepath.Join(other, "doc.html"), oldHTML)

	_, err := run(t, "--root", other, dir)
	require.NoError(t, err)
	assert.Contains(t, readFile(t, filepath.Join(other, "doc.md")), "A does a thing.\n")
	assert.Equal(t, oldMD, readFile(t, filepath.Join(dir, "doc.md")), "--root should replace the detected root")
}

func TestRootErrors(t *testing.T) {
	dir := newRepo(t)

	_, err := run(t, "--log-level", "loud", dir)
	require.ErrorContains(t, err, "invalid log level")

	_, err = run(t, "--log-format", "xml", dir)
	require.ErrorContains(t, err, "invalid log format")

	_, err = run(t, "--nope", dir)
	require.ErrorContains(t, err, "unknown flag")

	assert.Equal(t, oldMD, readFile(t, filepath.Join(dir, "doc.md")), "an invalid flag should stop the run")

	_, err = run(t, filepath.Join(dir, "missing"))
	require.ErrorIs(t, err, fs.ErrNotExist)

	require.NoError(t, os.Remove(filepath.Join(dir, "doc.md")))

	_, err = run(t, "--check", dir)
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.NotErrorIs(t, err, cmd.ErrStale, "a broken directive is not a stale document")
}
