package generator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DaanV2/go-document-it/internal/directive"
)

// ErrNoRoot is returned when a root-relative path is used but no repository root can be found.
var ErrNoRoot = errors.New("no repository root found (no .git or go.mod in any parent directory); pass --root")

// resolver turns directive paths into file paths and finds the repository root of source files.
type resolver struct {
	// root is the root directory given by the user; empty means detect it per source file.
	root  string
	cache map[string]string
}

func newResolver(root string) (*resolver, error) {
	r := &resolver{cache: map[string]string{}}
	if root == "" {
		return r, nil
	}

	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("root %s: %w", root, err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("root: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("root %s is not a directory", root)
	}

	r.root = abs

	return r, nil
}

// target returns the markdown file a directive points at.
func (r *resolver) target(d *directive.Directive) (string, error) {
	root, err := r.rootFor(d.Source.Filename)
	if err != nil {
		return "", fmt.Errorf("%s: %s: %w", d.Source, d.Path, err)
	}

	return filepath.Join(root, filepath.FromSlash(d.Path)), nil
}

// display returns filename with forward slashes, relative to its repository root when one is found.
func (r *resolver) display(filename string) string {
	abs, err := filepath.Abs(filename)
	if err != nil {
		return filepath.ToSlash(filename)
	}

	root, err := r.rootFor(abs)
	if err != nil {
		return filepath.ToSlash(filename)
	}

	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return filepath.ToSlash(filename)
	}

	return filepath.ToSlash(rel)
}

// rootFor returns the root for a source file: the configured root, else the nearest parent directory
// containing .git, else the nearest one containing go.mod.
func (r *resolver) rootFor(filename string) (string, error) {
	if r.root != "" {
		return r.root, nil
	}

	abs, err := filepath.Abs(filename)
	if err != nil {
		return "", err
	}

	start := filepath.Dir(abs)
	if root, ok := r.cache[start]; ok {
		return root, nil
	}

	module := ""

	for dir := start; ; dir = filepath.Dir(dir) {
		// .git is a directory in a normal clone and a file in worktrees and submodules.
		if exists(filepath.Join(dir, ".git")) {
			r.cache[start] = dir

			return dir, nil
		}

		if module == "" && exists(filepath.Join(dir, "go.mod")) {
			module = dir
		}

		if filepath.Dir(dir) == dir {
			break
		}
	}

	if module == "" {
		return "", ErrNoRoot
	}

	r.cache[start] = module

	return module, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}
