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

// ErrBodyBreaksSection is returned when the new text would change where its own section ends, so that replacing the
// section again would damage the rest of the document.
var ErrBodyBreaksSection = errors.New("text would break its own section")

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

	bodyLines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if err := checkBody(bodyLines, level); err != nil {
		return "", err
	}

	section := append([]string{""}, bodyLines...)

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

// checkBody returns an error when lines contain something that ends a section of the given level, or a code fence that
// is never closed and would hide the headings after the section.
func checkBody(lines []string, level int) error {
	var f fence

	for _, line := range lines {
		if f.contains(line) {
			continue
		}

		if l := directive.HeadingLevel(line); l > 0 && l <= level {
			return fmt.Errorf("%w: heading %q ends a level %d section, use a lower level heading",
				ErrBodyBreaksSection, strings.TrimSpace(line), level)
		}
	}

	if f.marker != "" {
		return fmt.Errorf("%w: code fence %q is never closed", ErrBodyBreaksSection, f.marker)
	}

	return nil
}

// findSection returns the index of the heading line and the index of the first line after the section.
func findSection(lines []string, heading string, level int) (start, end int, err error) {
	start, end = -1, len(lines)

	var f fence

	for i, line := range lines {
		if f.contains(line) {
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

// fence tracks fenced code blocks while going through the lines of a document.
type fence struct {
	// marker is the marker that opened the current block, or empty outside of one.
	marker string
}

// contains reports whether line, the next line of the document, is part of a fenced code block or delimits one.
func (f *fence) contains(line string) bool {
	marker := fenceMarker(line)

	switch {
	case marker == "":
		return f.marker != ""
	case f.marker == "":
		f.marker = marker
	case strings.HasPrefix(marker, f.marker) && strings.TrimSpace(line) == marker:
		f.marker = ""
	}

	return true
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
