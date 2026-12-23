package generator_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/generator"
)

// readTree returns the contents of all files below dir, keyed by their slash-separated relative path.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()

	files := map[string]string{}
	fsys := os.DirFS(dir)

	require.NoError(t, fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := fs.ReadFile(fsys, path)
		files[path] = string(data)

		return err
	}))

	return files
}

// subDirs returns the names of the directories in dir, and fails the test when there are none.
func subDirs(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	var names []string

	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}

	require.NotEmpty(t, names, "no directories in %s", dir)

	return names
}

// TestGolden runs the generator on each case in testdata; see testdata/README.md for their layout.
func TestGolden(t *testing.T) {
	for _, name := range subDirs(t, "testdata") {
		t.Run(name, func(t *testing.T) {
			in := filepath.Join("testdata", name, "in")
			changes := readTree(t, filepath.Join("testdata", name, "want"))
			require.NotEmpty(t, changes, "case has no want files")

			before := readTree(t, in)
			want := maps.Clone(before)
			maps.Copy(want, changes)

			root := t.TempDir()
			require.NoError(t, os.CopyFS(root, os.DirFS(in)))
			require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o750))

			dry, err := generator.Run(generator.Options{Paths: []string{root}, DryRun: true})
			require.NoError(t, err)
			assert.Len(t, dry.Changed, len(changes), "changed files in dry run")
			require.Equal(t, before, readTree(t, root), "dry run wrote files")

			result, err := generator.Run(generator.Options{Paths: []string{root}})
			require.NoError(t, err)
			assert.Equal(t, dry, result, "dry run reported something else than the real run")
			assert.Equal(t, want, readTree(t, root))

			again, err := generator.Run(generator.Options{Paths: []string{root}})
			require.NoError(t, err)
			assert.Empty(t, again.Changed, "second run changed files")
			assert.Equal(t, want, readTree(t, root), "second run wrote files")
		})
	}
}

// TestExamples checks that the committed documents in the examples folder are up to date.
func TestExamples(t *testing.T) {
	examples := filepath.Join("..", "..", "examples")

	for _, name := range subDirs(t, examples) {
		t.Run(name, func(t *testing.T) {
			result, err := generator.Run(generator.Options{Paths: []string{filepath.Join(examples, name)}, DryRun: true})
			require.NoError(t, err)
			assert.Positive(t, result.Directives, "example has no directives")

			for i := range result.Changed {
				assert.Fail(t, "example is out of date, run `just docs`", result.Changed[i].Diff())
			}
		})
	}
}
