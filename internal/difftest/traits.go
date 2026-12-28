package difftest

import (
	"regexp"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const classNamePattern = `[\w\\]+`

var classNames = regexp.MustCompile(classNamePattern)

type TraitBody struct {
	Path  string
	lines Lines
	trait string
	users map[string]bool
}

func TraitBodies(cb *codex.Codebase, files []codextest.File) []TraitBody {
	var bodies []TraitBody
	for _, f := range files {
		for k := range f.Scan.Classes() {
			if k.Kind() != symbols.Trait {
				continue
			}
			users := map[string]bool{}
			for _, u := range cb.TraitUsers(k.Name()) {
				users[token.ToLowerASCII(u.Class.Name())] = true
			}
			bodies = append(bodies, TraitBody{Path: f.Path, lines: linesOf(ast.NewLines(f.Src), k.Span()), trait: k.Name(), users: users})
		}
	}
	return bodies
}

func ShareInTraits(findings []Finding, bodies []TraitBody) {
	byPath := map[string][]TraitBody{}
	for _, body := range bodies {
		byPath[body.Path] = append(byPath[body.Path], body)
	}
	for i := range findings {
		for _, body := range byPath[findings[i].Path] {
			if body.lines.First <= findings[i].Line && findings[i].Line <= body.lines.Last {
				findings[i].shared = body.share(findings[i].Message)
			}
		}
	}
}

func (b TraitBody) share(message string) string {
	return classNames.ReplaceAllStringFunc(message, func(name string) string {
		if b.users[token.ToLowerASCII(name)] {
			return b.trait
		}
		return name
	})
}

func (f Finding) restates(other Finding) bool {
	if f.span == (span{}) || f.span != other.span || f.Line != other.Line {
		return false
	}
	restated, ok := analyzer.PsalmRestated(f.Identifier)
	return ok && other.Identifier == restated ||
		f.Identifier == other.Identifier && f.shared != token.TextNone && f.shared == other.shared
}
