// Package markdown renders CMS markdown to sanitized HTML. Content is written
// by the owner only, but it is still sanitized: a stolen session should not be
// able to turn the portfolio into a script host.
package markdown

import (
	"bytes"
	stdhtml "html"
	"io"
	"regexp"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// ChromaStyle is the syntax theme; its CSS is generated into the UI by
// `dragonprincess generate chroma-css`.
const ChromaStyle = "github-dark"

var (
	md = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
			callouts{},
			highlighting.NewHighlighting(
				highlighting.WithStyle(ChromaStyle),
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()), // raw HTML is allowed, then sanitized
	)
	policy = func() *bluemonday.Policy {
		p := bluemonday.UGCPolicy()
		p.AllowAttrs("class").Matching(regexp.MustCompile(`^[a-zA-Z0-9 _-]+$`)).
			OnElements("code", "pre", "span", "div", "sup", "li", "a", "section", "ol", "blockquote", "p")
		p.AllowAttrs("id").Matching(regexp.MustCompile(`^[a-zA-Z0-9_:-]+$`)).
			OnElements("h1", "h2", "h3", "h4", "h5", "h6", "li", "sup", "div", "section")
		// GFM task lists: read-only checkboxes.
		p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
		p.AllowAttrs("checked", "disabled").Matching(regexp.MustCompile(`^$`)).OnElements("input")
		p.AllowAttrs("loading").Matching(regexp.MustCompile(`^lazy$`)).OnElements("img")
		p.AllowURLSchemes("http", "https", "mailto")
		p.RequireNoReferrerOnLinks(false)
		p.AddTargetBlankToFullyQualifiedLinks(true)
		return p
	}()
)

// Render converts markdown to sanitized HTML.
func Render(src string) string {
	if src == "" {
		return ""
	}
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return ""
	}
	return policy.Sanitize(buf.String())
}

var (
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	spaceRe = regexp.MustCompile(`\s+`)
)

// PlainText renders markdown and strips it to at most limit runes of text:
// used for meta descriptions, which the template escapes again on output.
func PlainText(src string, limit int) string {
	text := stdhtml.UnescapeString(tagRe.ReplaceAllString(Render(src), " "))
	r := []rune(strings.TrimSpace(spaceRe.ReplaceAllString(text, " ")))
	if len(r) > limit {
		r = append(r[:limit-1], '…')
	}
	return string(r)
}

// WriteCSS writes the stylesheet for the syntax theme.
func WriteCSS(w io.Writer) error {
	return chromahtml.New(chromahtml.WithClasses(true)).WriteCSS(w, styles.Get(ChromaStyle))
}
