package markdown

import (
	"regexp"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Callouts turns GitHub-style alerts into labelled asides:
//
//	> [!TIP]
//	> Body text.
//
// renders as <blockquote class="callout callout-tip"> with a visible title
// paragraph, so the label is real text rather than CSS-generated content.
var calloutLabels = map[string]string{
	"NOTE":      "Note",
	"TIP":       "Tip",
	"IMPORTANT": "Key point",
	"WARNING":   "Watch out",
	"CAUTION":   "Caution",
}

var calloutRe = regexp.MustCompile(`^\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*$`)

type callouts struct{}

func (callouts) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(callouts{}, 500)))
}

func (callouts) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if bq, ok := n.(*ast.Blockquote); ok && entering {
			quotes = append(quotes, bq)
		}
		return ast.WalkContinue, nil
	})

	for _, bq := range quotes {
		p, ok := bq.FirstChild().(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			continue
		}
		first := p.Lines().At(0)
		m := calloutRe.FindSubmatch(first.Value(src))
		if m == nil {
			continue
		}
		kind := string(m[1])

		// Drop the inline nodes that came from the marker line.
		for c := p.FirstChild(); c != nil; {
			next := c.NextSibling()
			if t, ok := c.(*ast.Text); ok && t.Segment.Stop <= first.Stop {
				p.RemoveChild(p, c)
			}
			c = next
		}
		if p.ChildCount() == 0 {
			bq.RemoveChild(bq, p)
		}

		title := ast.NewParagraph()
		title.SetAttributeString("class", []byte("callout-title"))
		title.AppendChild(title, ast.NewString([]byte(calloutLabels[kind])))
		if fc := bq.FirstChild(); fc != nil {
			bq.InsertBefore(bq, fc, title)
		} else {
			bq.AppendChild(bq, title)
		}
		bq.SetAttributeString("class", []byte("callout callout-"+lower(kind)))
	}
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
