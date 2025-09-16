package customtag

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// newPrefixParser creates a new [parser.BlockParser] to parse custom tags that
// begin with the given prefix.
func newPrefixParser(prefix string, astKind ast.NodeKind) parser.BlockParser {
	return &tagParser{
		prefix:  []byte(prefix),
		astKind: astKind,
	}
}

// tagParser implements [parser.BlockParser] to parse a custom tag block, which
// looks like this (assuming the prefix is "::"):
// :: **Note:** this is a custom tag!
// :: It can last for multiple lines, like a blockquote.
// :: The difference is, it generates a different tag.
type tagParser struct {
	prefix  []byte
	astKind ast.NodeKind
}

// Trigger implements [parser.BlockParser].
func (ap *tagParser) Trigger() []byte {
	return ap.prefix[0:1]
}

// Open implements [parser.BlockParser].
func (ap *tagParser) Open(_ ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	res := ap.parseLine(reader)
	if res == parser.HasChildren {
		return &tagASTNode{
			kind: ap.astKind,
		}, res
	}
	return nil, res
}

// Continue implements [parser.BlockParser].
func (ap *tagParser) Continue(_ ast.Node, reader text.Reader, _ parser.Context) parser.State {
	res := ap.parseLine(reader)
	if res == parser.HasChildren {
		return parser.HasChildren | parser.Continue
	}
	return parser.Close
}

// Close implements [parser.BlockParser].
func (*tagParser) Close(_ ast.Node, _ text.Reader, _ parser.Context) {}

// CanAcceptIndentedLine implements [parser.BlockParser].
func (*tagParser) CanAcceptIndentedLine() bool {
	return false
}

// CanInterruptParagraph implements [parser.BlockParser].
func (*tagParser) CanInterruptParagraph() bool {
	return true
}

// parseLine maybe parses a line from the provided [text.Reader] representing
// a custom tag. If it parsed a line successfully, it returns
// [parser.HasChildren], and otherwise [parser.NoChildren].
func (ap *tagParser) parseLine(reader text.Reader) parser.State {
	line, _ := reader.PeekLine()

	// Find and advance past the sentinel (the first character of the prefix).
	pos := 0
	for {
		// If the line ended before we found the sentinel, it's not a match.
		if pos >= len(line) || line[pos] == '\n' {
			return parser.NoChildren
		}

		// Advance past all spaces.
		if util.IsSpace(line[pos]) {
			pos++
			continue
		}

		// If we find the sentinel, proceed.
		if line[pos] == ap.prefix[0] {
			break
		}

		// If we find a non-space non-sentinel character, it's not a match.
		return parser.NoChildren
	}

	// Find every character in the required prefix, quitting as soon as it
	// isn't found.
	for _, c := range ap.prefix {
		if pos >= len(line) || line[pos] != c {
			return parser.NoChildren
		}
		pos++
	}

	reader.Advance(pos)
	return parser.HasChildren
}
