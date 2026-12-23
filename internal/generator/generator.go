// Package generator finds document-it directives in Go source and updates the markdown files they point at.
package generator

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/log/v2"
	"github.com/pmezard/go-difflib/difflib"

	"github.com/DaanV2/go-document-it/internal/directive"
	"github.com/DaanV2/go-document-it/internal/htmldoc"
	"github.com/DaanV2/go-document-it/internal/markdown"
)

// Options controls a generator run.
type Options struct {
	// Paths are files or directories to scan. Directories are scanned recursively; a trailing "/..." is accepted.
	Paths []string
	// DryRun computes the changes without writing any file.
	DryRun bool
	// Root is the directory that directive paths are relative to. When empty, it is the nearest parent directory
	// of each Go file containing .git, or go.mod outside a git repository.
	Root string
}

// section is a directive together with the HTML comment that records its source.
type section struct {
	directive.Directive

	comment string
}

// document is a file to update and the sections to replace in it.
type document struct {
	// root is the directory that must contain the file, and path the absolute path of the file.
	root, path string
	sections   []section
}

// Result describes the outcome of a run.
type Result struct {
	// Directives is the number of directives found.
	Directives int
	// Changed lists the markdown files that were (or, in a dry run, would be) updated.
	Changed []Change
}

// Change is the update of a single markdown file.
type Change struct {
	// Path is the markdown file, relative to the working directory when it is inside it.
	Path string
	// Before and After are the file contents before and after the update.
	Before, After string
}

// Diff returns a unified diff of the change. Line endings are normalized to LF.
func (c *Change) Diff() string {
	diff, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
		A:        difflib.SplitLines(strings.ReplaceAll(c.Before, "\r\n", "\n")),
		B:        difflib.SplitLines(strings.ReplaceAll(c.After, "\r\n", "\n")),
		FromFile: "a/" + filepath.ToSlash(c.Path),
		ToFile:   "b/" + filepath.ToSlash(c.Path),
		Context:  3,
	})
	if err != nil {
		// Only writing to the in-memory buffer can fail, which does not happen.
		return ""
	}

	return diff
}

// Run scans opts.Paths for directives and updates the target markdown sections.
func Run(opts Options) (Result, error) {
	resolve, err := newResolver(opts.Root)
	if err != nil {
		return Result{}, err
	}

	files, err := goFiles(opts.Paths)
	if err != nil {
		return Result{}, err
	}

	directives, err := collect(files)
	if err != nil {
		return Result{}, err
	}

	result := Result{Directives: len(directives)}

	var errs []error

	documents := map[string]*document{}
	for i := range directives {
		d := &directives[i]

		root, err := resolve.rootFor(d.Source.Filename)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", d.Source, d.Path, err))

			continue
		}

		path := filepath.Join(root, filepath.FromSlash(d.Path))

		doc, ok := documents[path]
		if !ok {
			doc = &document{root: root, path: path}
			documents[path] = doc
		}

		// Nested repositories can share a document; the innermost root is the strictest.
		if len(root) > len(doc.root) {
			doc.root = root
		}

		doc.sections = append(doc.sections, section{Directive: *d, comment: sourceComment(resolve, d)})
	}

	if err := errors.Join(errs...); err != nil {
		return result, err
	}

	for _, path := range slices.Sorted(maps.Keys(documents)) {
		change, err := apply(documents[path], opts.DryRun)
		if err != nil {
			errs = append(errs, err)

			continue
		}

		if change.Before != change.After {
			result.Changed = append(result.Changed, change)
		}
	}

	return result, errors.Join(errs...)
}

// apply updates all sections of doc, writing it unless dryRun is set, and returns the change. All file access goes
// through [os.Root], so that symbolic links cannot lead outside the root.
func apply(doc *document, dryRun bool) (Change, error) {
	source, display := doc.sections[0].Source, relativeToWD(doc.path)

	root, err := os.OpenRoot(doc.root)
	if err != nil {
		return Change{}, fmt.Errorf("%s: %w", source, err)
	}
	defer root.Close() //nolint:errcheck // closing a directory handle loses no data

	name, err := filepath.Rel(doc.root, doc.path)
	if err != nil {
		return Change{}, fmt.Errorf("%s: %w", source, err)
	}

	info, err := root.Stat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return Change{}, fmt.Errorf("%s: file %s does not exist: %w", source, display, fs.ErrNotExist)
	}

	if err != nil {
		return Change{}, fmt.Errorf("%s: opening %s within root %s: %w", source, display, doc.root, err)
	}

	raw, err := root.ReadFile(name)
	if err != nil {
		return Change{}, fmt.Errorf("%s: opening %s within root %s: %w", source, display, doc.root, err)
	}

	change := Change{Path: display, Before: string(raw), After: string(raw)}
	seen := map[string]token.Position{}

	var errs []error

	for i := range doc.sections {
		d := &doc.sections[i]
		if prev, ok := seen[d.Section]; ok {
			errs = append(errs, fmt.Errorf("%s: section %q of %s is already documented by %s", d.Source, d.Section, change.Path, prev))

			continue
		}

		seen[d.Section] = d.Source

		updated, err := replace(change.After, d)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", d.Source, change.Path, err))

			continue
		}

		change.After = updated
	}

	if err := errors.Join(errs...); err != nil {
		return Change{}, err
	}

	if dryRun || change.After == change.Before {
		return change, nil
	}

	if err := root.WriteFile(name, []byte(change.After), info.Mode().Perm()); err != nil {
		return Change{}, fmt.Errorf("writing %s: %w", change.Path, err)
	}

	log.Debug("updated markdown", "file", change.Path, "sections", len(doc.sections))

	return change, nil
}

// replace updates the section of content that d points at, according to the directive's format.
func replace(content string, d *section) (string, error) {
	switch d.Format {
	case directive.FormatHTML:
		rendered, err := htmldoc.Render(d.Text)
		if err != nil {
			return "", err
		}

		return htmldoc.ReplaceElement(content, strings.TrimPrefix(d.Section, "#"), d.comment+"\n"+rendered)
	case directive.FormatMarkdown:
		return markdown.ReplaceSection(content, d.Section, d.comment+"\n\n"+d.Text)
	default:
		return "", fmt.Errorf("unsupported format %q", d.Format)
	}
}

// sourceComment builds the HTML comment that records where a section's text comes from.
func sourceComment(resolve *resolver, d *directive.Directive) string {
	source := resolve.display(d.Source.Filename)
	if d.Symbol != "" {
		source += " (" + d.Symbol + ")"
	}

	return "<!-- go-document-it: generated from " + source + "; edit the Go comment instead of this section -->"
}

func collect(files []string) ([]directive.Directive, error) {
	fset := token.NewFileSet()

	var (
		result []directive.Directive
		errs   []error
	)

	for _, file := range files {
		parsed, err := parser.ParseFile(fset, file, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			errs = append(errs, err)

			continue
		}

		directives, err := directive.FromFile(fset, parsed)
		if err != nil {
			errs = append(errs, err)
		}

		result = append(result, directives...)
	}

	return result, errors.Join(errs...)
}

// goFiles expands paths into the Go source files to scan.
func goFiles(paths []string) ([]string, error) {
	if len(paths) == 0 {
		paths = []string{"."}
	}

	var files []string

	seen := map[string]bool{}
	add := func(file string) {
		key := file
		if abs, err := filepath.Abs(file); err == nil {
			key = abs
		}

		if !seen[key] {
			seen[key] = true
			files = append(files, file)
		}
	}

	for _, p := range paths {
		p = strings.TrimSuffix(strings.TrimSuffix(p, "..."), "/")
		if p == "" {
			p = "."
		}

		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}

		if !info.IsDir() {
			add(p)

			continue
		}

		err = filepath.WalkDir(p, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				if path != p && skipDir(entry.Name()) {
					return filepath.SkipDir
				}

				return nil
			}

			if strings.HasSuffix(path, ".go") {
				add(path)
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return files, nil
}

// skipDir reports whether a directory is ignored, following the go tool's conventions.
func skipDir(name string) bool {
	return name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// relativeToWD returns path relative to the working directory when it is inside it.
func relativeToWD(path string) string {
	wd, err := os.Getwd()
	if err != nil {
		return path
	}

	rel, err := filepath.Rel(wd, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}

	return rel
}
