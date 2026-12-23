// Package htmldoc replaces the contents of an element in an HTML document and renders markdown to HTML.
package htmldoc

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
)

// ErrElementNotFound is returned when no element has the requested id.
var ErrElementNotFound = errors.New("element not found")

// ErrBodyBreaksElement is returned when the new contents would change where their own element ends, so that replacing
// them again would damage the rest of the document.
var ErrBodyBreaksElement = errors.New("contents would break their own element")

// voidElements cannot have content, so they can never be a target.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true,
}

var renderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	// The text comes from comments in the repository itself, so raw HTML in it is trusted.
	goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
)

// Render converts markdown to HTML.
func Render(markdown string) (string, error) {
	var buf bytes.Buffer
	if err := renderer.Convert([]byte(markdown), &buf); err != nil {
		return "", fmt.Errorf("rendering markdown: %w", err)
	}

	return buf.String(), nil
}

// ReplaceElement replaces everything between the start and end tag of the element whose id attribute is id with
// body, on lines of its own. The rest of content is left byte-for-byte unchanged, and the line endings of content
// (LF or CRLF) are used for body.
func ReplaceElement(content, id, body string) (string, error) {
	start, end, err := findElement(content, id)
	if err != nil {
		return "", err
	}

	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}

	body = strings.TrimRight(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	inner := newline + strings.ReplaceAll(body, "\n", newline) + newline + indentOf(content, start.tag)

	result := content[:start.content] + inner + content[end:]

	_, newEnd, err := findElement(result, id)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrBodyBreaksElement, err)
	}

	if newEnd != start.content+len(inner) {
		return "", fmt.Errorf("%w: unbalanced tags move the end of #%s", ErrBodyBreaksElement, id)
	}

	return result, nil
}

// elementStart holds the offsets of the start tag and of the content that follows it.
type elementStart struct {
	tag, content int
}

// elementFinder tracks the target element while the document is tokenized.
type elementFinder struct {
	id    string
	start elementStart
	end   int
	name  string
	depth int
}

// findElement returns where the element with the given id starts and the offset of its end tag.
func findElement(content, id string) (elementStart, int, error) {
	f := elementFinder{id: id, start: elementStart{tag: -1}, end: -1}
	tokenizer := html.NewTokenizer(strings.NewReader(content))
	offset := 0

	for {
		tt := tokenizer.Next()
		if tt == html.ErrorToken {
			if err := tokenizer.Err(); !errors.Is(err, io.EOF) {
				return f.start, 0, fmt.Errorf("parsing HTML: %w", err)
			}

			break
		}

		size := len(tokenizer.Raw())
		token := tokenizer.Token()

		var err error

		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			err = f.startTag(tt, &token, offset, size)
		case html.EndTagToken:
			f.endTag(&token, offset)
		case html.ErrorToken, html.TextToken, html.CommentToken, html.DoctypeToken:
		}

		if err != nil {
			return f.start, 0, err
		}

		offset += size
	}

	if f.start.tag < 0 {
		return f.start, 0, fmt.Errorf("%w: #%s", ErrElementNotFound, id)
	}

	if f.end < 0 {
		return f.start, 0, fmt.Errorf("element <%s id=%q> has no closing </%s> tag", f.name, id, f.name)
	}

	return f.start, f.end, nil
}

// inside reports whether the tokenizer is between the target's start tag and its end tag.
func (f *elementFinder) inside() bool {
	return f.start.tag >= 0 && f.end < 0
}

func (f *elementFinder) startTag(tt html.TokenType, token *html.Token, offset, size int) error {
	if !hasID(token, f.id) {
		if tt == html.StartTagToken && f.inside() && token.Data == f.name {
			f.depth++
		}

		return nil
	}

	if f.start.tag >= 0 {
		return fmt.Errorf("id %q appears more than once", f.id)
	}

	if tt == html.SelfClosingTagToken || voidElements[token.Data] {
		return fmt.Errorf("element <%s id=%q> cannot have content", token.Data, f.id)
	}

	f.start = elementStart{tag: offset, content: offset + size}
	f.name, f.depth = token.Data, 1

	return nil
}

func (f *elementFinder) endTag(token *html.Token, offset int) {
	if !f.inside() || token.Data != f.name {
		return
	}

	f.depth--
	if f.depth == 0 {
		f.end = offset
	}
}

func hasID(token *html.Token, id string) bool {
	for _, attr := range token.Attr {
		if attr.Key == "id" && attr.Val == id {
			return true
		}
	}

	return false
}

// indentOf returns the whitespace before the tag at offset when the tag is the first thing on its line.
func indentOf(content string, offset int) string {
	lineStart := strings.LastIndexByte(content[:offset], '\n') + 1
	prefix := content[lineStart:offset]

	if strings.TrimLeft(prefix, " \t") != "" {
		return ""
	}

	return prefix
}
