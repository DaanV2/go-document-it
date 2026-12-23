// Package directive extracts documentit directives and their comment text from Go source files.
//
// A directive is a [Go directive comment] of one of these forms:
//
//	//documentit:markdown <path> "<heading>"
//	//documentit:md <path> "<heading>"
//	//documentit:html <path> "#<id>"
//
// - `<path>` is the file to update, relative to the repository root: the nearest parent
// directory of the Go file containing `.git` (or `go.mod` outside a git repository), or the directory
// given with `--root`. `docs/foo.md`, `./docs/foo.md` and `/docs/foo.md` are equivalent.
// Documents outside that directory are never read or written; absolute symbolic links are rejected too.
// Quote it (`"..."` or a back-quoted string) when it contains spaces.
// - `<heading>` is the full ATX heading line, including the `#` characters, e.g. `"## Usage"`.
// It must appear exactly once in the file, outside of code fences.
// - `#<id>` names the HTML element whose contents are replaced, e.g. `"#usage"` for `<section id="usage">`.
// The id must appear exactly once, on an element with a closing tag.
//
// The rest of the comment group, minus comment markers, this directive and other directives such as
// `//go:generate`, is the text. It is treated as markdown: copied verbatim into markdown files and
// rendered to HTML for HTML files. One comment can carry several directives to copy the same text to
// several places.
//
// In markdown, the section runs from the heading to the next heading of the same or a higher level
// (or the end of the file) and is replaced as a whole, sub-headings included. In HTML, everything
// between the element's start and end tags is replaced; the rest of the file is left untouched.
// Either way, the new content starts with an HTML comment naming the Go file and declaration the text
// came from, and the file's line endings (LF or CRLF) are preserved.
//
// The text must not change where its own section ends, because the next run would then damage the
// rest of the document. In markdown, headings in the text must be of a lower level than the
// directive's heading and code fences must be closed. In HTML, raw tags must be balanced and must
// not repeat the element's id.
//
// [Go directive comment]: https://go.dev/doc/comment#directives
//
//documentit:md /README.md "## Directive syntax"
package directive

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	pathpkg "path"
	"path/filepath"
	"strings"
	"unicode"
)

// Tool is the tool name of documentit directives, the part before the colon.
const Tool = "documentit"

// Names of documentit directives, the part after the colon.
const (
	NameMarkdown = "markdown"
	NameMD       = "md"
	NameHTML     = "html"
)

// Format is the kind of document a directive updates.
type Format string

// Supported formats.
const (
	FormatMarkdown Format = "markdown"
	FormatHTML     Format = "html"
)

// Directive is a single //documentit:<name> instruction found in a comment group.
type Directive struct {
	// Format is the kind of document Path is.
	Format Format
	// Path is the document to update, relative to the repository root. It is cleaned, uses forward slashes
	// and never starts with "/" or "..".
	Path string
	// Section identifies the part of the document that is replaced: a markdown heading line (e.g. "## Usage")
	// or an HTML element id selector (e.g. "#usage").
	Section string
	// Text is the comment text without comment markers and directive lines.
	Text string
	// Source is the position of the directive in the Go source.
	Source token.Position
	// Symbol is the name of the declaration the comment documents, if any.
	Symbol string
}

// FromFile returns all directives in the parsed file. The file must have been parsed with [parser.ParseComments].
func FromFile(fset *token.FileSet, file *ast.File) ([]Directive, error) {
	symbols := docSymbols(file)

	var (
		result []Directive
		errs   []error
	)

	for _, group := range file.Comments {
		directives, err := fromGroup(fset, group, symbols[group])
		if err != nil {
			errs = append(errs, err)

			continue
		}

		result = append(result, directives...)
	}

	return result, errors.Join(errs...)
}

func fromGroup(fset *token.FileSet, group *ast.CommentGroup, symbol string) ([]Directive, error) {
	var (
		result []Directive
		lines  []string
		errs   []error
	)

	for _, c := range group.List {
		if dir, ok := ast.ParseDirective(c.Slash, c.Text); ok {
			if dir.Tool != Tool {
				// Other tools' directives (//go:generate, //nolint:x, ...) are not part of the text.
				continue
			}

			d, err := parse(fset, &dir)
			if err != nil {
				errs = append(errs, err)

				continue
			}

			d.Symbol = symbol
			result = append(result, d)

			continue
		}

		switch {
		case isLegacyDirective(c.Text):
			// Not part of the documentation.
		case strings.HasPrefix(c.Text, "//"):
			line := strings.TrimPrefix(c.Text, "//")
			line = strings.TrimPrefix(line, " ")
			lines = append(lines, line)
		default:
			body := strings.TrimSuffix(strings.TrimPrefix(c.Text, "/*"), "*/")
			lines = append(lines, strings.Split(body, "\n")...)
		}
	}

	if err := errors.Join(errs...); err != nil || len(result) == 0 {
		return nil, err
	}

	text := cleanText(lines)
	if text == "" {
		return nil, fmt.Errorf("%s: documentit directive has no comment text to copy", result[0].Source)
	}

	for i := range result {
		result[i].Text = text
	}

	return result, nil
}

// parse turns a //documentit:<name> <path> "<section>" directive into a [Directive].
func parse(fset *token.FileSet, dir *ast.Directive) (Directive, error) {
	// Ignore //line comments: the root is detected from this file name, so they could point it at another repository.
	pos := fset.PositionFor(dir.Slash, false)

	var (
		format Format
		usage  string
	)

	switch dir.Name {
	case NameMarkdown, NameMD:
		format, usage = FormatMarkdown, `<path> "<heading>"`
	case NameHTML:
		format, usage = FormatHTML, `<path> "#<id>"`
	default:
		return Directive{}, fmt.Errorf("%s: unknown directive //%s:%s (expected //%s:%s, //%s:%s or //%s:%s)",
			pos, Tool, dir.Name, Tool, NameMarkdown, Tool, NameMD, Tool, NameHTML)
	}

	args, err := dir.ParseArgs()
	if err != nil {
		return Directive{}, fmt.Errorf("%s: %w", pos, err)
	}

	if len(args) != 2 {
		return Directive{}, fmt.Errorf("%s: expected //%s:%s %s, got %d argument(s)", pos, Tool, dir.Name, usage, len(args))
	}

	section := strings.TrimSpace(args[1].Arg)
	if err := validateSection(format, section); err != nil {
		return Directive{}, fmt.Errorf("%s: %w", pos, err)
	}

	path, err := cleanPath(args[0].Arg)
	if err != nil {
		return Directive{}, fmt.Errorf("%s: %w", pos, err)
	}

	return Directive{
		Format:  format,
		Path:    path,
		Section: section,
		Source:  pos,
	}, nil
}

// validateSection checks that section is a markdown heading or an HTML id selector, depending on format.
func validateSection(format Format, section string) error {
	switch format {
	case FormatMarkdown:
		if !IsHeading(section) {
			return fmt.Errorf("%q is not a markdown heading (expected something like \"## Title\")", section)
		}
	case FormatHTML:
		id, ok := strings.CutPrefix(section, "#")
		if !ok || id == "" || strings.ContainsFunc(id, unicode.IsSpace) {
			return fmt.Errorf("%q is not an element id selector (expected something like \"#usage\")", section)
		}
	}

	return nil
}

// cleanPath normalizes a repository-root-relative directive path and rejects paths that leave the root.
func cleanPath(raw string) (string, error) {
	slashed := filepath.ToSlash(raw)
	if hasDrive(raw) || strings.HasPrefix(slashed, "//") || strings.HasPrefix(raw, `\\`) {
		return "", fmt.Errorf("path %q must be relative to the repository root", raw)
	}

	path := pathpkg.Clean(strings.TrimPrefix(slashed, "/"))
	if path == "." || path == ".." || strings.HasPrefix(path, "../") {
		return "", fmt.Errorf("path %q must name a file inside the repository root", raw)
	}

	return path, nil
}

// hasDrive reports whether path starts with a Windows drive such as "C:". Unlike [filepath.VolumeName], it gives the
// same answer on every operating system.
func hasDrive(path string) bool {
	if len(path) < 2 || path[1] != ':' {
		return false
	}

	letter := path[0] | 0x20 // lower case

	return 'a' <= letter && letter <= 'z'
}

// isLegacyDirective reports whether comment is one of the old-style directives that predate the //tool:name form
// and that [ast.ParseDirective] does not recognize.
func isLegacyDirective(comment string) bool {
	for _, prefix := range []string{"//line ", "//extern ", "//export "} {
		if strings.HasPrefix(comment, prefix) {
			return true
		}
	}

	return false
}

// IsHeading reports whether line is an ATX markdown heading such as "## Title".
func IsHeading(line string) bool {
	return HeadingLevel(line) > 0
}

// HeadingLevel returns the level of an ATX markdown heading (1 for "#", 2 for "##", ...), or 0 if line is not a heading.
func HeadingLevel(line string) int {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return 0
	}

	level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
	if level < 1 || level > 6 {
		return 0
	}

	if len(trimmed) > level && trimmed[level] != ' ' && trimmed[level] != '\t' {
		return 0
	}

	return level
}

// cleanText trims trailing whitespace from each line and drops leading and trailing blank lines.
func cleanText(lines []string) string {
	for i, line := range lines {
		lines[i] = strings.TrimRightFunc(line, unicode.IsSpace)
	}

	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}

	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return strings.Join(lines, "\n")
}

// docSymbols maps doc comment groups to the name of the declaration they document.
func docSymbols(file *ast.File) map[*ast.CommentGroup]string {
	symbols := map[*ast.CommentGroup]string{}
	if file.Doc != nil {
		symbols[file.Doc] = "package " + file.Name.Name
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Doc != nil {
				symbols[d.Doc] = funcName(d)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				name := specName(spec)
				if doc := specDoc(spec); doc != nil {
					symbols[doc] = name
				}

				if d.Doc != nil && len(d.Specs) == 1 {
					symbols[d.Doc] = name
				}
			}
		}
	}

	return symbols
}

func funcName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}

	recv := d.Recv.List[0].Type
	for {
		switch t := recv.(type) {
		case *ast.StarExpr:
			recv = t.X
		case *ast.IndexExpr:
			recv = t.X
		case *ast.IndexListExpr:
			recv = t.X
		case *ast.Ident:
			return t.Name + "." + d.Name.Name
		default:
			return d.Name.Name
		}
	}
}

func specName(spec ast.Spec) string {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return s.Name.Name
	case *ast.ValueSpec:
		names := make([]string, 0, len(s.Names))
		for _, n := range s.Names {
			names = append(names, n.Name)
		}

		return strings.Join(names, ", ")
	default:
		return ""
	}
}

func specDoc(spec ast.Spec) *ast.CommentGroup {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return s.Doc
	case *ast.ValueSpec:
		return s.Doc
	default:
		return nil
	}
}
