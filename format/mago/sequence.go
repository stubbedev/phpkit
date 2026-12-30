package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// gap is what is between a statement and the next one.
type gap uint8

const (
	noGap gap = iota
	spaceGap
	lineGap
)

// statementSequence prints the statements of the node being printed.
func (p *printer) statementSequence(statements []tree.ID) []layout.Doc {
	parts := p.List(3 * len(statements))
	row, uses := alignment{}, 0
	if p.set.AlignAssignmentLike {
		row = p.newRow()
	}
	for i := 0; i < len(statements); {
		n := statements[i]
		kept, isKept := p.keptAround(n, statements)
		if !isKept {
			if start, marked := p.takeIgnoreNext(p.Start(n)); marked {
				kept, isKept = ast.Span{Start: start, End: p.End(n)}, true
			}
		}
		if isKept {
			parts = p.appendUses(parts, statements[i-uses:i], lineGap)
			uses = 0
			parts = append(parts, p.preserved(kept.Start, kept.End))
			for i < len(statements) && p.End(statements[i]) <= kept.End {
				i++
			}
			if i < len(statements) {
				parts = append(parts, layout.HardLine)
				if p.isLineEmptyAfter(kept.End) {
					parts = append(parts, layout.HardLine)
				}
			}
			continue
		}
		if p.Is(n, tree.Use) {
			uses++
			i++
			continue
		}
		if uses > 0 {
			parts = p.appendUses(parts, statements[i-uses:i], p.gapAfterUse(statements[i-1], n))
			uses = 0
		}
		if row.table != 0 && p.isAlignable(n) {
			if i > 0 && (p.Kind(statements[i-1]) != p.Kind(n) || p.hasCommentBetween(statements[i-1], n)) {
				row = p.newRow()
			}
			p.alignment = row
		}
		printed := p.spacedStatement(statements, i)
		p.alignment = alignment{}
		i++
		if indent := p.alignedTag(n); indent != token.TextNone {
			if p.Is(n, tree.OpeningTag) {
				rest := statements[i:]
				if last := slices.IndexFunc(rest, p.endsScript); last >= 0 {
					rest = rest[:last+1]
				}
				printed = append(printed, p.statementSequence(rest)...)
				i += len(rest)
			}
			parts = append(parts, p.Group(p.Align(indent, printed...)))
			continue
		}
		parts = append(parts, printed...)
	}
	return p.appendUses(parts, statements[len(statements)-uses:], noGap)
}

func (p *printer) alignedTag(n tree.ID) string {
	if p.In(n, tree.OpeningTag, tree.EchoTag) {
		return p.tagIndent(n)
	}
	return token.TextNone
}

func (p *printer) newRow() alignment { return alignment{table: p.NextID(), adjacent: true} }

// keptAround gives the part around a statement that comments keep as it is, when it has whole statements
// of the sequence.
func (p *printer) keptAround(n tree.ID, statements []tree.ID) (ast.Span, bool) {
	kept, found := p.ignoredAt(p.Start(n))
	if !found {
		return kept, false
	}
	within := p.ancestor(0)
	sequence := p.Span(within.node)
	if within.kind == tree.Program {
		sequence.End = offset(len(p.Src))
	}
	if kept.Start < sequence.Start || kept.End > sequence.End || p.End(n) > kept.End {
		return kept, false
	}
	return kept, !slices.ContainsFunc(statements, func(s tree.ID) bool {
		start, end := p.Start(s), p.End(s)
		return start < kept.Start && kept.Start < end || start < kept.End && kept.End < end
	})
}

func (p *printer) isAlignable(n tree.ID) bool {
	if !p.Is(n, tree.ExpressionStatement) {
		return p.Is(n, tree.Constant)
	}
	expression := p.Get(n, tree.RoleExpression)
	if !p.Is(expression, tree.Assignment) {
		return false
	}
	left := p.Kind(p.Get(expression, tree.RoleLeft))
	return tree.IsVariable(left) || tree.IsAccess(left) || left == tree.ArrayAccess || left == tree.ArrayAppend
}

// spacedStatement prints a statement with what is between it and the next one.
func (p *printer) spacedStatement(statements []tree.ID, i int) []layout.Doc {
	n, last := statements[i], len(statements)-1
	next := tree.None
	if i < last {
		next = statements[i+1]
	}
	after := p.gapAfter(n, next, statements)
	parts := p.List(6)
	doc := p.statement(n)
	if i > 0 && p.hasEmptyLineBefore(n) {
		parts = append(parts, layout.TrimNewlines, layout.HardLine, layout.HardLine)
	}
	parts = append(parts, doc)
	if i == last {
		return parts
	}
	switch after {
	case spaceGap:
		parts = append(parts, layout.Space)
	case lineGap:
		parts = append(parts, layout.HardLine)
		if p.hasEmptyLineAfter(n) && (p.set.EmptyLineBetweenSameSymbols || !p.isSymbol(n) || p.Kind(n) != p.Kind(next)) ||
			p.isNextLineEmpty(n) {
			parts = append(parts, layout.HardLine)
		}
	}
	return parts
}

func (p *printer) hasEmptyLineAfter(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.OpeningTag:
		return p.set.EmptyLineAfterOpeningTag
	case tree.Namespace:
		return p.set.EmptyLineAfterNamespace
	case tree.Declare:
		return p.set.EmptyLineAfterDeclare
	case tree.Try, tree.Foreach, tree.For, tree.While, tree.DoWhile, tree.If, tree.Switch:
		return p.set.EmptyLineAfterControlStructure
	default:
		return p.isSymbol(n) && p.set.EmptyLineAfterSymbols
	}
}

func (p *printer) hasEmptyLineBefore(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.Return:
		return p.set.EmptyLineBeforeReturn
	case tree.ClosingTag:
		return p.set.RemoveTrailingCloseTag && p.endsFile(n)
	default:
		return false
	}
}

func (p *printer) isSymbol(n tree.ID) bool {
	return p.In(n, tree.Constant, tree.Function, tree.Class, tree.Interface, tree.Trait, tree.Enum)
}

func (p *printer) gapAfter(n, next tree.ID, statements []tree.ID) gap {
	if p.endsScript(n) {
		return noGap
	}
	switch p.Kind(n) {
	case tree.Inline, tree.InlineShebang:
		return noGap
	case tree.Constant:
		if p.closesTag(n) {
			return noGap
		}
	case tree.Declare:
		body := p.Get(n, tree.RoleBody)
		if p.Is(body, tree.DeclareColonDelimitedBody) {
			return lineGap
		}
		return p.gapAfter(body, next, statements)
	case tree.OpeningTag:
		return p.gapAfterTag(n, next, statements)
	}
	return p.gapBefore(n, next)
}

func (p *printer) gapAfterTag(n, next tree.ID, statements []tree.ID) gap {
	if p.set.CombineOpeningTagAndDeclare && p.Is(next, tree.Declare) &&
		!p.hasComment(p.Span(n), trailingComment) && !p.hasCommentBetween(n, next) {
		return spaceGap
	}
	if p.set.OpeningTagOnOwnLine && !p.isTemplate(statements) {
		return lineGap
	}
	if at := p.skipInlineComment(p.skip(int(p.End(n)), isGapChar)); at != noOffset && p.newlineAt(offset(at)) {
		return lineGap
	}
	return p.spaceUnlessComment(n)
}

func (p *printer) spaceUnlessComment(n tree.ID) gap {
	if p.hasComment(p.Span(n), trailingComment) {
		return noGap
	}
	return spaceGap
}

func (p *printer) gapBefore(n, next tree.ID) gap {
	if !p.newlineAt(p.End(n)) && p.Is(next, tree.ClosingTag) {
		return p.spaceUnlessComment(n)
	}
	return lineGap
}

func (p *printer) gapAfterUse(use, next tree.ID) gap {
	if p.closesTag(use) {
		return noGap
	}
	return p.gapBefore(use, next)
}
