package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type lambdaNotUsedImport struct{ onAll }

func (lambdaNotUsedImport) fix(f *file) {
	for i := f.Len() - 4; i > 0; i-- {
		if use := f.lambdaUse(i); use != tokens.None {
			f.removeUnusedImports(use)
		}
	}
}

func (f *file) lambdaUse(i int) int {
	if !f.At(i).Is(token.Function) || !f.IsLambda(i) {
		return tokens.None
	}
	open := f.Next(i)
	if f.At(open).Is(tokens.ReturnRef) {
		open = f.Next(open)
	}
	if use := f.Next(f.BlockEnd(open)); f.At(use).Is(tokens.UseLambda) {
		return use
	}
	return tokens.None
}

func (f *file) removeUnusedImports(use int) {
	open := f.NextOf(use, leftParen)
	end := f.BlockEnd(open)
	arguments := f.Arguments(open, end)
	unused := f.unusedImports(f.lambdaImports(arguments), end)
	if len(unused) == 0 {
		return
	}
	if len(unused) == len(arguments) {
		f.removeUse(use, end)
		return
	}
	for _, p := range slices.Backward(unused) {
		f.ClearMerging(p.Index)
		if prev := f.Prev(p.Index); f.At(prev).Is(token.Comma) {
			f.ClearMerging(prev)
		} else if f.At(prev).Is(token.LeftParen) {
			f.ClearMerging(f.Next(p.Index))
		}
	}
}

// lambdaImports gives the variables that a closure takes by value, each once.
func (f *file) lambdaImports(arguments []tokens.Span) []tokens.Parameter {
	imports := make([]tokens.Parameter, 0, len(arguments))
	for _, a := range arguments {
		p := f.Parameter(a)
		if f.At(f.Prev(p.Index)).IsAmpersand() || p.Name == token.TextVariablePrefix+token.TextThis || f.IsSuperGlobal(p.Index) {
			continue
		}
		if at := slices.IndexFunc(imports, func(o tokens.Parameter) bool { return o.Name == p.Name }); at >= 0 {
			imports[at] = p
			continue
		}
		imports = append(imports, p)
	}
	return imports
}

func withoutParameter(all []tokens.Parameter, name string) []tokens.Parameter {
	return slices.DeleteFunc(all, func(p tokens.Parameter) bool { return p.Name == name })
}

var (
	anyVariable   = tokens.SetOf(tokens.DynamicVarOpen, token.Eval, token.Include, token.IncludeOnce, token.Require, token.RequireOnce)
	parenOrBrace  = tokens.SetOf(token.LeftParen, token.LeftBrace)
	useOrBodyOpen = tokens.SetOf(tokens.UseLambda, token.LeftBrace)
)

// unusedImports gives those of the imports that the body of the closure, whose use ends at a place, has
// no use of. There are none when the body could reach every variable.
func (f *file) unusedImports(imports []tokens.Parameter, useEnd int) []tokens.Parameter {
	open := f.NextOf(useEnd, leftBrace)
	end := f.BlockEnd(open)
	for i := open + 1; i < end && len(imports) > 0; i++ {
		switch t := f.At(i); {
		case t.In(anyVariable),
			t.IsWord(token.Identifier, token.TextCompact) && f.IsGlobalCall(i),
			t.Is(token.Dollar) && f.At(f.Next(i)).Is(token.Variable):
			return nil
		case t.Is(token.Variable):
			imports = withoutParameter(imports, t.Text)
		case t.Is(token.StringVarname):
			imports = withoutParameter(imports, token.TextVariablePrefix+t.Text)
		case t.IsClassy():
			at := f.NextOf(i, parenOrBrace)
			if f.At(at).Is(token.LeftParen) {
				imports = f.withoutArguments(imports, at)
				at = f.NextOf(f.BlockEnd(at), leftBrace)
			}
			i = f.BlockEnd(at)
		case t.Is(token.Function):
			imports = f.withoutArguments(imports, f.NextOf(i, leftParen))
			at := f.NextOf(i, useOrBodyOpen)
			if f.At(at).Is(tokens.UseLambda) {
				at = f.NextOf(at, leftParen)
				imports = f.withoutArguments(imports, at)
				at = f.NextOf(f.BlockEnd(at), leftBrace)
			}
			i = f.BlockEnd(at)
		}
	}
	return imports
}

func (f *file) withoutArguments(imports []tokens.Parameter, open int) []tokens.Parameter {
	for _, a := range f.Arguments(open, f.BlockEnd(open)) {
		if p := f.Parameter(a); p.Index != tokens.None {
			imports = withoutParameter(imports, p.Name)
		}
	}
	return imports
}

func (f *file) removeUse(use, end int) {
	for i := end; i >= use; i-- {
		t := f.At(i)
		if t.IsComment() || t.IsWhitespace() && f.At(f.PrevNonSpace(i)).IsComment() {
			continue
		}
		f.ClearMerging(i)
	}
}
