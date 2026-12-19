package ui

import (
	"strings"
	"testing"
)

func TestMarkdownRendering(t *testing.T) {
	source := "## 标题\n\n**重点** 和 `code`\n\n- 第一项\n- 第二项\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n```go\nfmt.Println(\"hi\")\n```\n"
	got := RenderMarkdown(source)
	for _, fragment := range []string{"<h2>标题</h2>", "<strong>重点</strong>", "<code>code</code>", "<ul>", "<table>", `<code class="language-go">`} {
		if !strings.Contains(got, fragment) {
			t.Errorf("missing %q in %s", fragment, got)
		}
	}
	// Every prefix is valid during streaming, including an unclosed fence.
	for i := range source {
		_ = RenderMarkdown(source[:i])
	}
	if got := RenderMarkdown("```go\nhello"); !strings.Contains(got, "hello\n</code></pre>") {
		t.Fatal(got)
	}
}

func TestMarkdownUntrustedOutput(t *testing.T) {
	got := RenderMarkdown("<script>alert(1)</script>\n\n<img src=x onerror=alert(1)>\n\n[bad](javascript:alert%281%29)\n\n<iframe src=\"https://example.com\"></iframe>")
	for _, unsafe := range []string{"<script", "<img", "<iframe", `href="javascript:`} {
		if strings.Contains(got, unsafe) {
			t.Fatalf("unsafe %q in %s", unsafe, got)
		}
	}
}
