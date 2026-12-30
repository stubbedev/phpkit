package mago

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// printBlockOfNodes prints nodes in braces, each on a line of its own.
func (p *printer) printBlockOfNodes(open tree.ID, nodes []tree.ID, closing tree.ID, inlineEmpty bool, print func(tree.ID) layout.Doc) layout.Doc {
	contents := append(p.List(7), p.symbol(token.LeftBrace), p.trailingComments(p.Span(open)))
	if len(nodes) > 0 {
		printed := append(p.List(3*len(nodes)), layout.HardLine)
		for i, n := range nodes {
			printed = append(printed, print(n))
			if i == len(nodes)-1 {
				break
			}
			printed = append(printed, layout.HardLine)
			end := p.End(n)
			if p.ancestor(0).kind == tree.SwitchBraceDelimitedBody {
				end = p.endWithComments(end)
			}
			if p.isLineEmptyAfter(end) {
				printed = append(printed, layout.HardLine)
			}
		}
		contents = append(contents, p.Indent(printed...))
	}
	if comments := p.danglingComments(p.End(closing), true); comments != layout.Empty {
		if len(nodes) > 0 && p.set.EmptyLineBeforeDanglingComments {
			contents = append(contents, layout.SoftLine)
		}
		contents = append(contents, comments)
	} else if len(nodes) > 0 || !inlineEmpty {
		contents = append(contents, layout.HardLine)
	}
	return p.Group(append(contents, p.symbol(token.RightBrace), p.trailingComments(p.Span(closing)))...)
}

func (p *printer) printBlock(open tree.ID, statements []tree.ID, closing tree.ID) layout.Doc {
	contents := append(p.List(9), p.symbol(token.LeftBrace), p.trailingComments(p.Span(open)))
	hasStatements := p.hasStatements(statements)
	last := len(statements) - 1
	isInline := hasStatements && p.Is(statements[0], tree.ClosingTag) && p.Is(statements[last], tree.OpeningTag)
	breaks := hasStatements || !p.isBlockEmpty(open, closing)
	if hasStatements {
		first := layout.HardLine
		if isInline {
			first = layout.Space
		}
		contents = append(contents, p.Indent(first, p.Sequence(p.statementSequence(statements)...)))
	} else if !breaks {
		breaks = p.breaksEmptyBlock()
	}
	brace := p.Span(closing)
	ofNextBranch, hasNextBranch := uint32(0), false
	if last >= 0 && !isInline {
		ofNextBranch, hasNextBranch = p.commentOfNextBranch(p.Span(statements[last]), brace)
	}
	end := brace.End
	if hasNextBranch {
		end = ofNextBranch
	}
	if comments := p.danglingComments(end, true); comments != layout.Empty {
		if hasStatements && p.set.EmptyLineBeforeDanglingComments {
			contents = append(contents, layout.SoftLine)
		}
		contents = append(contents, comments)
	} else if isInline {
		contents = append(contents, layout.Space)
	} else if breaks {
		contents = append(contents, layout.SoftLine)
	}
	if hasNextBranch {
		if p.isPreviousLineEmpty(ofNextBranch) {
			contents = append(contents, layout.HardLine)
		}
		contents = append(contents, p.danglingComments(brace.End, false))
	}
	contents = append(contents, p.symbol(token.RightBrace), p.trailingComments(brace))
	mode := layout.Auto
	if breaks {
		mode = layout.Force
	}
	return p.GroupOf(layout.Group{Mode: mode}, contents...)
}

// breaksEmptyBlock tells whether the braces of an empty block are on lines of their own.
func (p *printer) breaksEmptyBlock() bool {
	switch parent := p.parent(); parent.kind {
	case tree.Method:
		if token.EqualFoldASCII(p.source(p.Get(parent.node, tree.RoleName)), token.TextConstructor) {
			return !p.set.InlineEmptyConstructorBraces
		}
		return !p.set.InlineEmptyMethodBraces
	case tree.PropertyHookConcreteBody:
		return !p.set.InlineEmptyMethodBraces
	case tree.Closure:
		return !p.set.InlineEmptyClosureBraces
	case tree.Function:
		return !p.set.InlineEmptyFunctionBraces
	case tree.Try, tree.TryCatchClause, tree.TryFinallyClause:
		return true
	case tree.Statement:
		switch p.ancestor(2).kind {
		case tree.ForBody, tree.WhileBody, tree.DoWhile, tree.If, tree.IfStatementBody, tree.IfStatementBodyElseClause,
			tree.IfStatementBodyElseIfClause, tree.ForeachBody:
			return !p.set.InlineEmptyControlBraces
		}
	}
	return false
}

// hasStatements tells whether there is more than semicolons.
func (p *printer) hasStatements(statements []tree.ID) bool {
	return slices.ContainsFunc(statements, func(n tree.ID) bool { return !p.Is(n, tree.Noop) })
}

func (p *printer) printBlockBody(statements []tree.ID) layout.Doc {
	if !p.hasStatements(statements) {
		return layout.Empty
	}
	return p.Sequence(p.statementSequence(statements)...)
}

func (p *printer) isBlockEmpty(open, closing tree.ID) bool {
	return strings.Trim(p.Src[p.End(open):p.Start(closing)], asciiSpaces) == token.TextNone
}

// block prints a node that has statements in braces.
func (p *printer) block(n tree.ID) layout.Doc {
	return p.print(tree.Block, n, func() layout.Doc {
		return p.printBlock(p.Get(n, tree.RoleOpen), p.run(n, tree.RoleStatement), p.Get(n, tree.RoleClose))
	})
}

// bodyBehindColon prints statements behind a colon, on its line when they start with a closing tag.
func (p *printer) bodyBehindColon(statements []tree.ID) layout.Doc {
	switch printed := p.statementSequence(statements); {
	case len(printed) == 0:
		return layout.Empty
	case p.Is(statements[0], tree.ClosingTag):
		return p.Sequence(p.Text(oneSpace), p.Sequence(printed...))
	default:
		return p.Indent(layout.HardLine, p.Sequence(printed...))
	}
}

func (p *printer) endsWithOpeningTag(statements []tree.ID) bool {
	return len(statements) > 0 && p.Is(statements[len(statements)-1], tree.OpeningTag)
}

func (p *printer) colonDelimitedBody(statements []tree.ID, end, terminator tree.ID) layout.Doc {
	parts := append(p.List(5), p.symbol(token.Colon), p.bodyBehindColon(statements))
	if comments := p.danglingComments(p.End(terminator), true); comments != layout.Empty {
		parts = append(parts, comments)
	} else if p.endsWithOpeningTag(statements) {
		parts = append(parts, p.Text(oneSpace))
	} else {
		parts = append(parts, layout.HardLine)
	}
	return p.GroupOf(layout.Group{Mode: layout.Force}, append(parts, p.keyword(end), p.terminator(terminator))...)
}

// colonBody prints the body of a loop or a declare that a keyword such as endwhile ends.
func (p *printer) colonBody(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		return p.colonDelimitedBody(p.run(n, tree.RoleStatement), p.Get(n, tree.RoleEnd), p.lastTerminator(n))
	})
}
