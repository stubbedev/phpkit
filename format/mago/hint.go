package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) hint(n tree.ID) layout.Doc {
	return p.print(tree.Hint, n, func() layout.Doc {
		switch p.Kind(n) {
		case tree.ParenthesizedHint:
			return p.Sequence(p.punctuation(p.Get(n, tree.RoleOpen)), p.hint(p.Get(n, tree.RoleHint)),
				p.punctuation(p.Get(n, tree.RoleClose)))
		case tree.NullableHint:
			return p.nullableHint(n)
		case tree.UnionHint:
			return p.unionHint(n)
		case tree.IntersectionHint:
			return p.hintPair(n)
		case tree.LocalIdentifier, tree.QualifiedIdentifier, tree.FullyQualifiedIdentifier:
			return p.identifier(n)
		default:
			return p.Text(token.ToLowerASCII(p.source(n)))
		}
	})
}

func (p *printer) hintPair(n tree.ID) layout.Doc {
	return p.Sequence(p.hint(p.Get(n, tree.RoleLeft)), p.punctuation(p.Get(n, tree.RoleOperator)),
		p.hint(p.Get(n, tree.RoleRight)))
}

// isCompoundHint tells whether a type cannot have a question mark before it.
func (p *printer) isCompoundHint(n tree.ID) bool {
	return p.In(n, tree.NullableHint, tree.UnionHint, tree.IntersectionHint, tree.ParenthesizedHint)
}

func (p *printer) nullableHint(n tree.ID) layout.Doc {
	inner := p.Get(n, tree.RoleHint)
	switch p.set.NullTypeHint {
	case NullQuestion:
		if p.parent().kind != tree.Hint && !p.isCompoundHint(inner) {
			return p.Sequence(p.symbol(token.Question), p.hint(inner))
		}
	case NullPipeLast:
		return p.Sequence(p.hint(inner), p.symbol(token.BitwiseOr), p.Text(token.TextNull))
	case NullPipe:
	}
	return p.Sequence(p.Text(token.TextNull), p.symbol(token.BitwiseOr), p.hint(inner))
}

func (p *printer) unionHint(n tree.ID) layout.Doc {
	left, right := p.Get(n, tree.RoleLeft), p.Get(n, tree.RoleRight)
	parent := p.parent()
	if p.set.NullTypeHint == NullQuestion && parent.kind != tree.Hint && !p.isCompoundHint(left) && !p.isCompoundHint(right) {
		if p.Is(left, tree.HintNull) {
			return p.Sequence(p.symbol(token.Question), p.hint(right))
		}
		if p.Is(right, tree.HintNull) {
			return p.Sequence(p.symbol(token.Question), p.hint(left))
		}
	}
	within := parent.kind == tree.Hint && p.Is(parent.node, tree.UnionHint)
	if p.set.NullTypeHint == NullPipe || within || !p.hasNullBeforeEnd(n) {
		return p.hintPair(n)
	}
	docs := p.appendNonNull(nil, n)
	return p.Sequence(append(docs, p.symbol(token.BitwiseOr), p.Text(token.TextNull))...)
}

// hasNullBeforeEnd tells whether a union has a null that is not the last of its types.
func (p *printer) hasNullBeforeEnd(n tree.ID) bool {
	return p.Is(n, tree.UnionHint) &&
		(p.hasNull(p.Get(n, tree.RoleLeft)) || p.hasNullBeforeEnd(p.Get(n, tree.RoleRight)))
}

func (p *printer) hasNull(n tree.ID) bool {
	return p.Is(n, tree.HintNull) ||
		p.Is(n, tree.UnionHint) && (p.hasNull(p.Get(n, tree.RoleLeft)) || p.hasNull(p.Get(n, tree.RoleRight)))
}

// appendNonNull adds the types of a union but for null.
func (p *printer) appendNonNull(docs []layout.Doc, n tree.ID) []layout.Doc {
	switch p.Kind(n) {
	case tree.UnionHint:
		return p.appendNonNull(p.appendNonNull(docs, p.Get(n, tree.RoleLeft)), p.Get(n, tree.RoleRight))
	case tree.HintNull:
		return docs
	default:
		if len(docs) > 0 {
			docs = append(docs, p.symbol(token.BitwiseOr))
		}
		return append(docs, p.hint(n))
	}
}

func (p *printer) returnHint(n tree.ID) layout.Doc {
	return p.print(tree.FunctionLikeReturnTypeHint, n, func() layout.Doc { return p.hintAfterColon(n) })
}

func (p *printer) hintAfterColon(n tree.ID) layout.Doc {
	return p.Group(p.punctuation(p.Get(n, tree.RoleColon)), layout.Space, p.hint(p.Get(n, tree.RoleHint)))
}
