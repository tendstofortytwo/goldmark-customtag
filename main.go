package customtag

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// New creates a new custom tag extension that replaces lines beginning with
// the provided prefix with the provided tag name.
func New(prefix string, tagName string) goldmark.Extender {
	return &tagExtension{
		prefix:  prefix,
		tagName: tagName,
		astKind: ast.NewNodeKind(tagName),
	}
}

type tagExtension struct {
	prefix  string
	tagName string
	astKind ast.NodeKind
}

// Extend implements [goldmark.Extender].
func (te *tagExtension) Extend(m goldmark.Markdown) {
	// TODO: figure out what these priorities do?
	m.Parser().AddOptions(
		parser.WithBlockParsers(
			util.Prioritized(newPrefixParser(te.prefix, te.astKind), 4242),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(newTagRenderer(te.astKind, te.tagName), 4242),
		),
	)
}
