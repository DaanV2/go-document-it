# Golden test cases

`TestGolden` runs every folder here. To add a case, create:

- `<case>/in/`: a repository, with Go files and the documents they update. The test copies it to a temporary directory
  and adds `.git`, which cannot be committed.
- `<case>/want/`: the documents that must change, at the same paths. Every file in `in/` that is missing here must stay
  byte-for-byte the same.

Git normalizes these files to LF, so tests for CRLF documents build their input in Go code instead.
