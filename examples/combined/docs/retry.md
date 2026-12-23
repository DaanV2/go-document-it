# Retry

## Usage

<!-- go-document-it: generated from examples/combined/retry.go (Do); edit the Go comment instead of this section -->

Do calls fn until it succeeds, at most `attempts` times, and returns the last error.

It does **not** wait between attempts.
