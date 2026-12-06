package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/cmd"
)

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o750))
	md := filepath.Join(dir, "doc.md")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n\n// A does a thing.\n//documentit:md doc.md \"## A\"\nfunc A() {}\n"), 0o600))
	require.NoError(t, os.WriteFile(md, []byte("## A\n\nold\n"), 0o600))

	run := func(args ...string) (string, error) {
		var out bytes.Buffer

		root := cmd.NewRootCmd()
		root.SetOut(&out)
		root.SetArgs(args)
		err := root.Execute()

		return out.String(), err
	}

	out, err := run("--dry-run", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "would update: ")
	assert.Contains(t, out, "-old\n")
	assert.Contains(t, out, "+A does a thing.\n")

	data, err := os.ReadFile(md) //nolint:gosec // test reads a file it created in a temp dir
	require.NoError(t, err)
	assert.Equal(t, "## A\n\nold\n", string(data), "dry run wrote the markdown file")

	out, err = run("--check", dir)
	require.ErrorIs(t, err, cmd.ErrStale)
	assert.Contains(t, out, "stale: ")

	out, err = run(dir)
	require.NoError(t, err)
	assert.Contains(t, out, "updated: ")

	_, err = run("--check", dir)
	assert.NoError(t, err, "--check after update")
}
