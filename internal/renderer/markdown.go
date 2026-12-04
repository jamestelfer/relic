package renderer

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/jamestelfer/relic/internal/highlight"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	goldmarkRenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

func newMarkdownConverter() (*htmlSanitizer, goldmark.Markdown) {
	s := &htmlSanitizer{}
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			goldmarkRenderer.WithNodeRenderers(
				util.Prioritized(s, 0),
				util.Prioritized(fencedCodeHighlighter{}, 200),
			),
		),
	)
	return s, md
}

type fencedCodeHighlighter struct{}

func (h fencedCodeHighlighter) RegisterFuncs(reg goldmarkRenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, h.renderFencedCodeBlock)
}

func (h fencedCodeHighlighter) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)

	var code strings.Builder
	for i := range n.Lines().Len() {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}

	lang := string(n.Language(source))
	highlighted, err := highlight.Highlight(code.String(), lang, "")
	if err != nil {
		highlighted = template.HTML(fmt.Sprintf("<pre><code>%s</code></pre>", template.HTMLEscapeString(code.String()))) //nolint:gosec
	}
	if _, err := w.WriteString(string(highlighted)); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, nil
}

func renderMarkdown(text string) template.HTML {
	s, md := newMarkdownConverter()
	var buf bytes.Buffer
	if err := md.Convert([]byte(text), &buf); err != nil {
		return template.HTML(template.HTMLEscapeString(text)) //nolint:gosec
	}
	s.closeUnclosed(&buf)
	out := injectCopyButtons(buf.String())
	return template.HTML(out) //nolint:gosec
}

func injectCopyButtons(html string) string {
	const button = `<button class="copy-btn">copy</button>`
	var result strings.Builder
	remaining := html
	for {
		start := strings.Index(remaining, "<pre")
		if start < 0 {
			result.WriteString(remaining)
			break
		}
		result.WriteString(remaining[:start])
		end := strings.Index(remaining[start:], ">")
		if end < 0 {
			result.WriteString(remaining[start:])
			break
		}
		end += start + 1
		result.WriteString(remaining[start:end])
		result.WriteString(button)
		remaining = remaining[end:]
	}
	return result.String()
}
