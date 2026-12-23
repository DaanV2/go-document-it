# AGENTS.md

Guidance for coding agents working in this repository.

## Project

`go-document-it` is a Go CLI that copies Go comments into sections of markdown and HTML files. A comment carries a
directive:

```go
// Foo does the thing.
//documentit:markdown ./docs/architecture/foo.md "## Foo"
func Foo() {}
```

The tool replaces everything under `## Foo`, up to the next heading of the same or a higher level, with the comment
text. `//documentit:html <path> "#<id>"` instead replaces the contents of the element with that id, rendering the
comment from markdown to HTML. The new content starts with an HTML comment recording the source file and
declaration. The full syntax is in
the package comment of `internal/directive/directive.go`, which is also copied into the README.

## Layout

```
Dockerfile                image published to ghcr.io on release; built and run in CI
main.go                   entrypoint, calls cmd.Execute
cmd/                      cobra root command: flags (--check, --dry-run, --root) and output
internal/directive/       parses //documentit directives and comment text from go/ast
internal/markdown/        finds and replaces a heading's section in a markdown string
internal/htmldoc/         finds and replaces an element's contents in HTML; renders markdown to HTML (goldmark)
internal/generator/       walks paths, resolves the repo root, groups directives per file, writes or diffs
internal/generator/testdata/   golden test cases: <case>/in and <case>/want, see its README.md
examples/                 user-facing examples; their generated docs are committed
infrastructure/logging/   charm log setup
infrastructure/version/   version info injected via -ldflags
```

Keep the boundaries: `directive`, `markdown` and `htmldoc` are pure (no file system access). File I/O and root detection
belong in `generator`.

## Commands

Use `just` (recipes in `.justfile`):

```sh
just test        # go test ./...
just lint        # golangci-lint run
just fmt         # golangci-lint fmt (gofumpt + goimports)
just docs        # regenerate markdown from directives in this repo
just docs-check  # fail if generated docs are stale
just image       # build the Docker image as go-document-it:dev
just ci          # tidy + fmt + lint + docs-check + test + build
```

Before finishing a change, run `just fmt`, `just lint`, `just test` and `just docs-check`. CI runs all of them,
including `go run . --check ./...`, on Linux, macOS and Windows.

## Conventions

- **Linting is strict** (`.golangci.yml`). Every `//nolint` needs a specific linter and a reason:
  `//nolint:gosec // reason`. Expect `nlreturn`, `gocritic` (`hugeParam`, ...) and `gosec` findings, and fix them
  rather than suppress them where possible.
- **Tests** live in `_test` packages (`testpackage`) and use testify: `require` when a failure should stop the test,
  `assert` otherwise. Use `t.TempDir()` for file system tests. Create a `.git` directory in the temp dir when a test
  runs the generator, because every directive path needs a repository root.
- **Golden cases** in `internal/generator/testdata/` cover whole runs. Prefer adding a folder there over building a
  repository in Go code, except for CRLF documents: `.gitattributes` normalizes committed files to LF. Write `want/`
  by hand rather than copying the tool's output.
- **Examples** in `examples/` are scanned by `just docs`, and `.git` wins over a nested `go.mod`, so their directive
  paths start with `examples/`. Run `just docs` after changing one.
- **Errors** carry the directive's source position (`file.go:12:1: ...`) so users can find the offending comment.
  Collect errors with `errors.Join` and report them all instead of stopping at the first.
- **Logging** goes through `charm.land/log/v2`. The standard `log` package is blocked by `depguard`.
- Match the surrounding code: short doc comments on every exported identifier, no comments that restate the code.

## Behavior that must not regress

- **Idempotent:** a second run on unchanged sources produces byte-identical markdown. Tests check this.
- **Line endings:** markdown files keep their LF or CRLF endings. Diffs are shown normalized to LF.
- **Code fences:** headings inside ```` ``` ```` or `~~~` fences are never matched or treated as section ends.
- **HTML splicing:** HTML is tokenized only to find byte offsets, and the new content is spliced in. Never re-render
  the document with `html.Render`: everything outside the target element must stay byte-for-byte the same. Ids in
  comments, scripts and other attributes are not matches; void and self-closing elements and unclosed elements are
  errors.
- **Directive form:** `documentit` has no hyphen on purpose. Go only treats `//[a-z0-9]+:` as a directive, so a
  hyphenated name would be rewritten by gofmt and rejected by `ast.ParseDirective`.
- **Paths:** directive paths are always relative to the repository root (nearest `.git`, else `go.mod`, or
  `--root`). `docs/x.md`, `./docs/x.md` and `/docs/x.md` are equivalent. Paths leaving the root, drive and UNC
  paths are rejected, on every operating system. Use forward slashes.
- **Containment:** documents are only accessed through `os.Root`, so symbolic links and junctions cannot lead outside the
  root; absolute links are always rejected. Never open them with plain `os` functions. Go sources are not confined, they
  are read from the paths the user passes. Root detection ignores `//line` comments.
- **Section guard:** text that would move the end of its own section (a heading of the same or a higher level, an
  unclosed code fence, unbalanced HTML tags) is an error, because the next run would duplicate or delete content.
- **Source marker:** the generated HTML comment names the file and declaration, never a line number, so unrelated
  edits do not make docs stale.
- **Errors:** a missing markdown file, a missing or duplicated heading, two directives aimed at the same section and
  a directive without comment text are all errors.

## Docs

The README's "Directive syntax" section is generated from the `directive` package comment. Edit the Go comment, then
run `just docs`. Do not edit generated sections by hand: `just docs-check` will fail.

## Git

Work on a branch, not `main`. Write commit messages with a short imperative subject and a body that explains why.
