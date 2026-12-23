package markdown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/markdown"
)

func TestReplaceSection(t *testing.T) {
	tests := []struct {
		name    string
		content string
		heading string
		body    string
		want    string
	}{
		{
			name:    "middle section",
			content: "# Title\n\n## A\n\nold a\n\n## B\n\nold b\n",
			heading: "## A",
			body:    "new a",
			want:    "# Title\n\n## A\n\nnew a\n\n## B\n\nold b\n",
		},
		{
			name:    "last section",
			content: "# Title\n\n## A\nold a\nmore\n",
			heading: "## A",
			body:    "new a",
			want:    "# Title\n\n## A\n\nnew a\n",
		},
		{
			name:    "subheadings are replaced, higher level ends section",
			content: "## A\n\nold\n\n### A.1\n\nsub\n\n# Next\n",
			heading: "## A",
			body:    "new",
			want:    "## A\n\nnew\n\n# Next\n",
		},
		{
			name:    "headings in code fences are ignored",
			content: "## A\n\n```md\n## B\n```\n\n~~~\n# C\n~~~\n\n## B\n\nkeep\n",
			heading: "## B",
			body:    "new",
			want:    "## A\n\n```md\n## B\n```\n\n~~~\n# C\n~~~\n\n## B\n\nnew\n",
		},
		{
			name:    "empty section",
			content: "## A\n## B\n",
			heading: "## A",
			body:    "new",
			want:    "## A\n\nnew\n\n## B\n",
		},
		{
			name:    "crlf preserved",
			content: "## A\r\n\r\nold\r\n\r\n## B\r\n",
			heading: "## A",
			body:    "line 1\nline 2",
			want:    "## A\r\n\r\nline 1\r\nline 2\r\n\r\n## B\r\n",
		},
		{
			name:    "no trailing newline",
			content: "## A\nold",
			heading: "## A",
			body:    "new",
			want:    "## A\n\nnew",
		},
		{
			name:    "shorter and other fences do not close a fence",
			content: "````\n```\n## A\n~~~~\n````\n\n## A\n\nold\n",
			heading: "## A",
			body:    "new",
			want:    "````\n```\n## A\n~~~~\n````\n\n## A\n\nnew\n",
		},
		{
			name:    "fence inside the section does not end it",
			content: "## A\n\n```sh\n# comment\n```\n\nold\n\n## B\n",
			heading: "## A",
			body:    "new",
			want:    "## A\n\nnew\n\n## B\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := markdown.ReplaceSection(tt.content, tt.heading, tt.body)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)

			again, err := markdown.ReplaceSection(got, tt.heading, tt.body)
			require.NoError(t, err)
			assert.Equal(t, got, again, "ReplaceSection() is not idempotent")
		})
	}
}

func TestReplaceSectionErrors(t *testing.T) {
	_, err := markdown.ReplaceSection("## A\n", "## Missing", "x")
	require.ErrorIs(t, err, markdown.ErrHeadingNotFound, "missing heading")

	_, err = markdown.ReplaceSection("```\n## A\n```\n", "## A", "x")
	require.ErrorIs(t, err, markdown.ErrHeadingNotFound, "heading only in code fence")

	_, err = markdown.ReplaceSection("## A\n\n## A\n", "## A", "x")
	require.ErrorContains(t, err, "appears more than once")
}

func TestReplaceSectionBody(t *testing.T) {
	const content = "# Title\n\n## A\n\nold\n\n## B\n\nkeep\n"

	rejected := map[string]string{
		"same level heading":              "text\n\n## Usage",
		"higher level heading":            "text\n\n# Usage\n\nmore",
		"heading after a fence":           "```\ncode\n```\n# Usage",
		"unclosed fence":                  "text\n\n```go\ncode",
		"fence closed by another marker":  "```\ncode\n~~~",
		"fence closed by a shorter fence": "````\ncode\n```",
		"crlf":                            "text\r\n\r\n## Usage\r\n",
	}

	for name, body := range rejected {
		t.Run(name, func(t *testing.T) {
			_, err := markdown.ReplaceSection(content, "## A", body)
			require.ErrorIs(t, err, markdown.ErrBodyBreaksSection)

			// The last section is rejected as well: a section can be added after it later.
			_, err = markdown.ReplaceSection("## A\n", "## A", body)
			require.ErrorIs(t, err, markdown.ErrBodyBreaksSection)
		})
	}

	accepted := map[string]string{
		"lower level heading":   "text\n\n### Usage\n\nmore",
		"heading in a fence":    "```sh\n# comment\n```",
		"heading in code block": "text\n\n\t# comment\n\n    # comment",
		"hashtag":               "#hashtag and #1",
	}

	for name, body := range accepted {
		t.Run(name, func(t *testing.T) {
			got, err := markdown.ReplaceSection(content, "## A", body)
			require.NoError(t, err)
			assert.Equal(t, "# Title\n\n## A\n\n"+body+"\n\n## B\n\nkeep\n", got)

			again, err := markdown.ReplaceSection(got, "## A", body)
			require.NoError(t, err)
			assert.Equal(t, got, again, "ReplaceSection() is not idempotent")
		})
	}
}
