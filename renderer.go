package customtag

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

func newTagRenderer(astKind ast.NodeKind, tagName string, opts ...html.Option) renderer.NodeRenderer {
	ar := &tagRenderer{
		Config:  html.NewConfig(),
		astKind: astKind,
		tagName: tagName,
	}
	for _, opt := range opts {
		opt.SetHTMLOption(&ar.Config)
	}
	return ar
}

// tagRenderer is a [renderer.NodeRenderer] that registers [renderTag] to
// render the given AST node kind into the given tag name.
type tagRenderer struct {
	html.Config
	astKind ast.NodeKind
	tagName string
}

// RegisterFuncs implements [renderer.NodeRenderer].
func (tr *tagRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(tr.astKind, tr.renderTag)
}

// renderTag renders custom tag AST nodes with the provided tag.
func (tr *tagRenderer) renderTag(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	w.WriteByte('<')
	if !entering {
		w.WriteByte('/')
	}
	w.WriteString(tr.tagName)
	w.WriteByte('>')
	return ast.WalkContinue, nil
}
