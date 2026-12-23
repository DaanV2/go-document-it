# go-document-it

Keep markdown and HTML docs in sync with the comments in your Go code.

Add a directive to a comment, and `go-document-it` copies that comment into a section of a markdown file:

```go
// Some comment
//
// It can contain **markdown**.
//documentit:markdown ./docs/architecture/foo.md "## function help"
func Foo() {}
```

Running `go-document-it` replaces the `## function help` section of `docs/architecture/foo.md`:

```markdown
## function help

<!-- go-document-it: generated from pkg/foo.go (Foo); edit the Go comment instead of this section -->

Some comment

It can contain **markdown**.
```

HTML pages work the same way, targeting an element by id. The comment is rendered from markdown to HTML, and the rest
of the page is left untouched:

```go
// Some comment
//documentit:html ./docs/index.html "#function-help"
func Foo() {}
```

```html
<section id="function-help">
<!-- go-document-it: generated from pkg/foo.go (Foo); edit the Go comment instead of this section -->
<p>Some comment</p>
</section>
```

See [examples](./examples/) for complete packages with the documents they generate.

## Install

```sh
go install github.com/DaanV2/go-document-it@latest
```

Or use the Docker image, `ghcr.io/daanv2/go-document-it`, for `linux/amd64` and `linux/arm64`. Mount the repository
root, including `.git`, on `/work`:

```sh
docker run --rm -v "$PWD:/work" ghcr.io/daanv2/go-document-it --check ./...
```

## Usage

```sh
go-document-it              # scan the current directory recursively and update docs
go-document-it ./internal   # scan specific files or directories (./... is accepted too)
go-document-it --dry-run    # show what would change as a unified diff, without writing (-n)
go-document-it --check      # list stale docs and exit non-zero, without writing (for CI)
go-document-it --root dir   # resolve directive paths from dir instead of the repository root
```

Paths in directives are always relative to the repository root, wherever the Go file lives: the nearest parent
directory containing `.git`, or `go.mod` outside a git repository. `--root` overrides that. `docs/foo.md`,
`./docs/foo.md` and `/docs/foo.md` are equivalent. Documents outside the root are never read or written: `../foo.md` is
rejected, and so are symbolic links that are absolute or lead out of the root. Go files are read from any path you pass.

`vendor`, `testdata` and directories starting with `.` or `_` are skipped.

It also works from `go generate`:

```go
//go:generate go run github.com/DaanV2/go-document-it@latest
```

## GitHub Actions

The Docker image runs as a workflow step, without installing Go. Docker steps need a Linux runner; on Windows and macOS
runners, use `go install` instead.

### Check for stale docs

Save this as `.github/workflows/docs.yml` to fail pull requests whose docs no longer match the Go comments:

```yaml
name: Docs

on:
  pull_request:

permissions:
  contents: read

jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: docker://ghcr.io/daanv2/go-document-it:latest
        with:
          args: --check --dry-run ./...
```

`--check` lists the stale files and fails the job, and `--dry-run` adds a diff of what would change to the log. To fix a
failure, run `go-document-it` locally and commit the result.

### Update docs automatically

Without `--check`, the step updates the docs in the checkout. This workflow commits them back to the branch:

```yaml
name: Update docs

on:
  push:
    branches-ignore: [main]

permissions:
  contents: write # Push the updated docs

jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: docker://ghcr.io/daanv2/go-document-it:latest
        with:
          args: ./...
      - name: Commit updated docs
        run: |
          if ! git diff --quiet; then
            git config user.name "github-actions[bot]"
            git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
            git commit -am "docs: update generated docs"
            git push
          fi
```

GitHub does not start other workflows for commits pushed with the default token, so checks do not run on the new commit
by themselves.

### Options

- **Arguments:** `args` takes the same flags and paths as the command line, e.g. `args: --check ./internal ./cmd`. See
  [Usage](#usage).
- **Version:** release `v1.2.3` is tagged `1.2.3`, `1.2` and `latest`. Pin one, e.g.
  `docker://ghcr.io/daanv2/go-document-it:1.2.3`, so that a new release cannot change your results.

## Directive syntax

<!-- go-document-it: generated from internal/directive/directive.go (package directive); edit the Go comment instead of this section -->

Package directive extracts documentit directives and their comment text from Go source files.

A directive is a [Go directive comment] of one of these forms:

	//documentit:markdown <path> "<heading>"
	//documentit:md <path> "<heading>"
	//documentit:html <path> "#<id>"

- `<path>` is the file to update, relative to the repository root: the nearest parent
directory of the Go file containing `.git` (or `go.mod` outside a git repository), or the directory
given with `--root`. `docs/foo.md`, `./docs/foo.md` and `/docs/foo.md` are equivalent.
Documents outside that directory are never read or written; absolute symbolic links are rejected too.
Quote it (`"..."` or a back-quoted string) when it contains spaces.
- `<heading>` is the full ATX heading line, including the `#` characters, e.g. `"## Usage"`.
It must appear exactly once in the file, outside of code fences.
- `#<id>` names the HTML element whose contents are replaced, e.g. `"#usage"` for `<section id="usage">`.
The id must appear exactly once, on an element with a closing tag.

The rest of the comment group, minus comment markers, this directive and other directives such as
`//go:generate`, is the text. It is treated as markdown: copied verbatim into markdown files and
rendered to HTML for HTML files. One comment can carry several directives to copy the same text to
several places.

In markdown, the section runs from the heading to the next heading of the same or a higher level
(or the end of the file) and is replaced as a whole, sub-headings included. In HTML, everything
between the element's start and end tags is replaced; the rest of the file is left untouched.
Either way, the new content starts with an HTML comment naming the Go file and declaration the text
came from, and the file's line endings (LF or CRLF) are preserved.

The text must not change where its own section ends, because the next run would then damage the
rest of the document. In markdown, headings in the text must be of a lower level than the
directive's heading and code fences must be closed. In HTML, raw tags must be balanced and must
not repeat the element's id.

[Go directive comment]: https://go.dev/doc/comment#directives

## Development

```sh
just          # list recipes
just onboard  # go install golangci-lint and goreleaser
just test     # go test ./...
just lint     # golangci-lint run
just docs     # run go-document-it on this repo
just ci       # tidy + lint + test + build
```

## Layout

```
Dockerfile                    image published to ghcr.io on release
main.go                       entrypoint, calls cmd.Execute
cmd/                          cobra root command
internal/directive/           parses //documentit directives from Go comments
internal/markdown/            replaces heading sections in markdown files
internal/htmldoc/             replaces element contents in HTML files
internal/generator/           scans paths and applies directives
examples/                     example packages with the docs they generate
infrastructure/logging/       charm log setup
infrastructure/version/       version info injected via -ldflags
```
