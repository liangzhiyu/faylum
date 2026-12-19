package ui

import (
	"bytes"
	"html"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// Keep raw HTML and unsafe URLs disabled for untrusted model output.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func RenderMarkdown(source string) string {
	var out bytes.Buffer
	if err := markdown.Convert([]byte(source), &out); err != nil {
		return "<p>" + html.EscapeString(source) + "</p>"
	}
	return out.String()
}
