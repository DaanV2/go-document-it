// Package markdown replaces the body of a heading's section in a markdown document.
package markdown

import (
	"errors"
	"fmt"
	"strings"

	"github.com/DaanV2/go-document-it/internal/directive"
)

// ErrHeadingNotFound is returned when the requested heading does not exist in the document.
var ErrHeadingNotFound = errors.New("heading not found")

// ReplaceSection replaces everything between the line matching heading and the next heading of the same or
// a higher level (or the end of the document) with body. Headings inside fenced code blocks are ignored.
// The line endings of content (LF or CRLF) are preserved.
func ReplaceSection(content, heading, body string) (string, error) {
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	heading = strings.TrimSpace(heading)
	level := directive.HeadingLevel(heading)

	start, end, err := findSection(lines, heading, level)
	if err != nil {
		return "", err
	}

	section := []string{""}
	section = append(section, strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")...)

	if end < len(lines) {
		section = append(section, "")
	} else if content == "" || strings.HasSuffix(content, "\n") {
		section = append(section, "")
	}

	out := make([]string, 0, len(lines)+len(section))
	out = append(out, lines[:start+1]...)
	out = append(out, section...)
	out = append(out, lines[end:]...)

	return strings.Join(out, newline), nil
}

// findSection returns the index of the heading line and the index of the first line after the section.
func findSection(lines []string, heading string, level int) (start, end int, err error) {
	start, end = -1, len(lines)
	fence := ""

	for i, line := range lines {
		if marker := fenceMarker(line); marker != "" {
			switch {
			case fence == "":
				fence = marker
			case strings.HasPrefix(marker, fence) && strings.TrimSpace(line) == marker:
				fence = ""
			}

			continue
		}

		if fence != "" {
			continue
		}

		switch {
		case strings.TrimSpace(line) == heading:
			if start >= 0 {
				return 0, 0, fmt.Errorf("heading %q appears more than once (lines %d and %d)", heading, start+1, i+1)
			}

			start = i
		case start >= 0 && end == len(lines):
			if l := directive.HeadingLevel(line); l > 0 && l <= level {
				end = i
			}
		}
	}

	if start < 0 {
		return 0, 0, fmt.Errorf("%w: %q", ErrHeadingNotFound, heading)
	}

	return start, end, nil
}

// fenceMarker returns the opening run of backticks or tildes if line starts a code fence.
func fenceMarker(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) < 3 {
		return ""
	}

	c := trimmed[0]
	if c != '`' && c != '~' {
		return ""
	}

	n := len(trimmed) - len(strings.TrimLeft(trimmed, string(c)))
	if n < 3 {
		return ""
	}

	return trimmed[:n]
}
