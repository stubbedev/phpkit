package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type dateTimeImmutable struct{ onKind }

const (
	classDateTime               = "DateTime"
	classDateTimeImmutable      = "DateTimeImmutable"
	functionDateCreate          = "date_create"
	functionDateCreateFrom      = "date_create_from_format"
	functionDateImmutableCreate = "date_create_immutable"
	functionDateImmutableFrom   = "date_create_immutable_from_format"
)

func immutableFunction(name string) (string, bool) {
	switch token.ToLowerASCII(name) {
	case functionDateCreate:
		return functionDateImmutableCreate, true
	case functionDateCreateFrom:
		return functionDateImmutableFrom, true
	default:
		return token.TextNone, false
	}
}

func (dateTimeImmutable) fix(f *file) {
	inNamespace, imported := false, false
	for i := 0; i < f.Len(); i++ {
		switch t := f.At(i); {
		case t.Is(token.Namespace):
			inNamespace = true
		case inNamespace && t.Is(token.Use):
			name := f.Next(i)
			if token.EqualFoldASCII(f.At(name).Text, classDateTime) {
				i = f.Next(name)
				imported = imported || f.At(i).Is(token.Semicolon)
			}
		case !t.Is(token.Identifier), f.At(f.Prev(i)).Is(token.Function):
		case token.EqualFoldASCII(t.Text, classDateTime):
			f.useImmutable(i, inNamespace, imported)
		default:
			if to, ok := immutableFunction(t.Text); ok && f.IsGlobalCall(i) {
				f.SetText(i, to)
			}
		}
	}
}

func (f *file) useImmutable(i int, inNamespace, imported bool) {
	if operator := f.Next(i); f.At(operator).Is(token.DoubleColon) {
		member := f.Next(operator)
		if f.At(member).Is(token.Identifier) && !f.At(f.Next(member)).Is(token.LeftParen) {
			return
		}
	}
	prev := f.Prev(i)
	switch before := f.At(prev); {
	case before.Is(token.NamespaceSeparator):
		if !f.At(f.Prev(prev)).Is(token.Identifier) {
			f.SetText(i, classDateTimeImmutable)
		}
	case before.Is(token.DoubleColon), before.IsObjectOperator(), inNamespace && !imported:
	default:
		f.SetText(i, classDateTimeImmutable)
		if inNamespace {
			f.Insert(i, tokens.Of(token.NamespaceSeparator))
		}
	}
}
