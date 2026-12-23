# Examples

Each folder is a small Go package with directives and the documents they update. The generated output is committed,
so you can compare a comment with its result.

| Folder                  | Shows                                                                          |
| ----------------------- | ------------------------------------------------------------------------------ |
| [markdown](./markdown/) | several declarations copied into sections of one markdown file                 |
| [html](./html/)         | comments rendered into HTML elements, leaving the rest of the page untouched   |
| [combined](./combined/) | one comment with two directives, feeding a markdown file and an HTML page      |

Directive paths are relative to the repository root, so they start with `examples/` here. In your own repository they
would typically be `docs/...`.

Try it from the repository root: edit a comment in one of the Go files, then run

```sh
go run . --dry-run ./examples   # show the change as a diff
go run . ./examples             # write it
```

`just docs-check` and the tests fail when the committed output is out of date.
