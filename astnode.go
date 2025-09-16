package customtag

import "github.com/yuin/goldmark/ast"

// tagASTNode implements [ast.Node] to represent a custom tag.
type tagASTNode struct {
	ast.BaseBlock
	kind ast.NodeKind
}

// Dump implements [ast.Node].
func (tan *tagASTNode) Dump(source []byte, level int) {
	ast.DumpHelper(tan, source, level, nil, nil)
}

// Kind implements [ast.Node].
func (tan *tagASTNode) Kind() ast.NodeKind {
	return tan.kind
}
