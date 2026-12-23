// Package retry shows one comment that documents two places.
package retry

// Do calls fn until it succeeds, at most `attempts` times, and returns the last error.
//
// It does **not** wait between attempts.
//
//documentit:md examples/combined/docs/retry.md "## Usage"
//documentit:html examples/combined/docs/retry.html "#usage"
func Do(attempts int, fn func() error) error {
	var err error

	for range attempts {
		if err = fn(); err == nil {
			return nil
		}
	}

	return err
}
