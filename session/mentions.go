package session

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// mentioned gives the functions and members that the docblocks of a file point at, as with @see,
// and where they are declared. A member is named without the $ of a property.
func mentioned(seen Inspection, in Declarations) iter.Seq2[ast.Span, codex.Lookup] {
	return func(yield func(ast.Span, codex.Lookup) bool) {
		for comment := range seen.Tree.Docs() {
			for m := range phpdoc.Mentions(seen.Src, comment.Doc) {
				if m.Member.Start == m.Member.End {
					continue
				}
				k, ok := in.Class(classMentioned(seen, m.Name.Text(seen.Src), comment.Next))
				if !ok {
					continue
				}
				at := withoutDollar(m.Member, seen.Src)
				if look, ok := pointedAt(k, at.Text(seen.Src), m, at != m.Member); ok && !yield(at, look) {
					return
				}
			}
		}
	}
}

// classMentioned gives the class that a name at an offset is of, which self and static have there.
func classMentioned(seen Inspection, written string, at uint32) string {
	if strings.EqualFold(written, token.TextSelf) || strings.EqualFold(written, token.TextStatic) {
		if around, _ := seen.Scan.Around(at); around != (codex.ClassLike{}) {
			return around.Name()
		}
	}
	return seen.Names.Class(written, at)
}

// pointedAt finds a member by how it is written: name(), $name, or name for any of them.
func pointedAt(k codex.Class, name string, m phpdoc.Mention, property bool) (codex.Lookup, bool) {
	if property {
		return k.Property(name)
	}
	if look, ok := k.Method(name); ok || m.Call {
		return look, ok
	}
	if look, ok := k.Constant(name); ok {
		return look, true
	}
	if look, ok := k.Case(name); ok {
		return look, true
	}
	return k.Property(name)
}

// functionsMentioned gives the functions that the docblocks of a file point at.
func functionsMentioned(seen Inspection, in Declarations) iter.Seq2[ast.Span, string] {
	return func(yield func(ast.Span, string) bool) {
		for comment := range seen.Tree.Docs() {
			for m := range phpdoc.Mentions(seen.Src, comment.Doc) {
				if !m.Call || m.Member.Start < m.Member.End {
					continue
				}
				if name, ok := functionNamed(seen, in, m.Name.Text(seen.Src), comment.Next); ok && !yield(m.Name, name) {
					return
				}
			}
		}
	}
}

// functionNamed gives the full name of the function that a name written at an offset is of.
func functionNamed(seen Inspection, in Declarations, written string, at uint32) (string, bool) {
	full, imported := seen.Names.Imported(names.Function, written, at)
	tried := []string{full, lexer.TrimLeadingSeparator(written)}
	if space := seen.Names.Namespace(at); !imported && space != token.TextNone && written[0] != token.CharBackslash {
		tried[0] = space + token.TextNamespaceSeparator + written
	}
	for _, name := range tried {
		if f, ok := in.Function(name); ok && name != token.TextNone {
			return f.Name(), true
		}
	}
	return token.TextNone, false
}
