package htmldoc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/internal/htmldoc"
)

func TestReplaceElement(t *testing.T) {
	tests := []struct {
		name    string
		content string
		id      string
		body    string
		want    string
	}{
		{
			name:    "indented element",
			content: "<body>\n  <section id=\"a\">\n    <p>old</p>\n  </section>\n  <p>keep</p>\n</body>\n",
			id:      "a",
			body:    "<p>new</p>\n",
			want:    "<body>\n  <section id=\"a\">\n<p>new</p>\n  </section>\n  <p>keep</p>\n</body>\n",
		},
		{
			name:    "inline element",
			content: "<p>Intro <span id='x'>old</span> outro</p>",
			id:      "x",
			body:    "new",
			want:    "<p>Intro <span id='x'>\nnew\n</span> outro</p>",
		},
		{
			name:    "nested same tag",
			content: "<div id=\"a\"><div>inner</div><div>more</div></div><div>after</div>",
			id:      "a",
			body:    "new",
			want:    "<div id=\"a\">\nnew\n</div><div>after</div>",
		},
		{
			name:    "ids in comments, scripts and attributes are ignored",
			content: "<!-- <div id=\"a\"></div> -->\n<script>let s = '<div id=\"a\">';</script>\n<div data-id=\"a\"></div>\n<div id=\"a\">old</div>\n",
			id:      "a",
			body:    "new",
			want:    "<!-- <div id=\"a\"></div> -->\n<script>let s = '<div id=\"a\">';</script>\n<div data-id=\"a\"></div>\n<div id=\"a\">\nnew\n</div>\n",
		},
		{
			name:    "crlf preserved",
			content: "<main>\r\n\t<div id=\"a\">\r\n\t\told\r\n\t</div>\r\n</main>\r\n",
			id:      "a",
			body:    "line 1\nline 2\n",
			want:    "<main>\r\n\t<div id=\"a\">\r\nline 1\r\nline 2\r\n\t</div>\r\n</main>\r\n",
		},
		{
			name:    "uppercase tags",
			content: "<DIV ID=\"a\">old</DIV>",
			id:      "a",
			body:    "new",
			want:    "<DIV ID=\"a\">\nnew\n</DIV>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := htmldoc.ReplaceElement(tt.content, tt.id, tt.body)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)

			again, err := htmldoc.ReplaceElement(got, tt.id, tt.body)
			require.NoError(t, err)
			assert.Equal(t, got, again, "ReplaceElement() is not idempotent")
		})
	}
}

func TestReplaceElementErrors(t *testing.T) {
	_, err := htmldoc.ReplaceElement("<div id=\"b\"></div>", "a", "x")
	require.ErrorIs(t, err, htmldoc.ErrElementNotFound)

	tests := map[string]struct{ content, want string }{
		"duplicate id":  {content: "<div id=\"a\"></div><p id=\"a\"></p>", want: "more than once"},
		"void element":  {content: "<img id=\"a\" src=\"x.png\">", want: "cannot have content"},
		"self closing":  {content: "<div id=\"a\"/>", want: "cannot have content"},
		"never closed":  {content: "<div id=\"a\"><div></div>", want: "no closing </div> tag"},
		"other closing": {content: "<div id=\"a\"></span>", want: "no closing </div> tag"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := htmldoc.ReplaceElement(tt.content, "a", "x")
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestRender(t *testing.T) {
	got, err := htmldoc.Render("Foo does the **thing**.\n\n- one\n- two\n\nExample:\n\n\tcode()\n\nA <kbd>key</kbd> & more.")
	require.NoError(t, err)
	assert.Equal(t, "<p>Foo does the <strong>thing</strong>.</p>\n<ul>\n<li>one</li>\n<li>two</li>\n</ul>\n"+
		"<p>Example:</p>\n<pre><code>code()\n</code></pre>\n<p>A <kbd>key</kbd> &amp; more.</p>\n", got)
}
