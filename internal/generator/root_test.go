package generator_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/generator"
)

const (
	rootSource = "package p\n\n// A does a thing.\n//documentit:md doc.md \"## A\"\nfunc A() {}\n"
	rootDoc    = "## A\n"
)

func TestRunFindsRoot(t *testing.T) {
	tests := []struct {
		name string
		// files are created next to the Go file sub/pkg/p.go; names ending in "/" are directories.
		files []string
		// root is passed as the Root option, relative to the temporary directory, when not empty.
		root string
		// want is the directory whose doc.md is updated.
		want string
		// source is the Go file as named in the generated comment.
		source string
	}{
		{name: "git directory", files: []string{".git/"}, want: ".", source: "sub/pkg/p.go"},
		{name: "git file, as in a worktree", files: []string{".git"}, want: ".", source: "sub/pkg/p.go"},
		{name: "go.mod without git", files: []string{"sub/go.mod"}, want: "sub", source: "pkg/p.go"},
		{name: "nearest go.mod", files: []string{"go.mod", "sub/go.mod"}, want: "sub", source: "pkg/p.go"},
		{name: "git wins over a nearer go.mod", files: []string{".git/", "sub/go.mod"}, want: ".", source: "sub/pkg/p.go"},
		{name: "nearest git", files: []string{".git/", "sub/.git"}, want: "sub", source: "pkg/p.go"},
		{name: "root option wins", files: []string{".git/"}, root: "sub", want: "sub", source: "pkg/p.go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "sub", "pkg", "p.go"), rootSource)

			for _, doc := range []string{".", "sub"} {
				writeFile(t, filepath.Join(dir, doc, "doc.md"), rootDoc)
			}

			for _, file := range tt.files {
				path := filepath.Join(dir, file)
				if file[len(file)-1] == '/' {
					require.NoError(t, os.MkdirAll(path, 0o750))
				} else {
					writeFile(t, path, "")
				}
			}

			opts := generator.Options{Paths: []string{dir}}
			if tt.root != "" {
				opts.Root = filepath.Join(dir, tt.root)
			}

			result, err := generator.Run(opts)
			require.NoError(t, err)
			require.Len(t, result.Changed, 1)
			assert.Equal(t, filepath.Join(dir, tt.want, "doc.md"), result.Changed[0].Path)
			assert.Contains(t, readFile(t, result.Changed[0].Path), "generated from "+tt.source+" (A);")
		})
	}
}

func TestRunRootErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "p.go")
	writeFile(t, file, rootSource)
	writeFile(t, filepath.Join(dir, "doc.md"), rootDoc)

	_, err := generator.Run(generator.Options{Paths: []string{dir}})
	require.ErrorIs(t, err, generator.ErrNoRoot)
	require.ErrorContains(t, err, "p.go:4:1: ")

	_, err = generator.Run(generator.Options{Paths: []string{dir}, Root: filepath.Join(dir, "missing")})
	require.ErrorIs(t, err, fs.ErrNotExist)

	_, err = generator.Run(generator.Options{Paths: []string{dir}, Root: file})
	require.ErrorContains(t, err, "is not a directory")

	assert.Equal(t, rootDoc, readFile(t, filepath.Join(dir, "doc.md")))
}
