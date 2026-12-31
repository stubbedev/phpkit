package refactor

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	fileStarts      = token.TextOpenTag + token.TextNewline + token.TextNewline
	namespaceStarts = token.TextNamespace + phpedit.Space
	namespaceEnds   = ";" + token.TextNewline + token.TextNewline
	classStarts     = token.TextClass + phpedit.Space
	classBody       = "\n{\n}\n"
)

// NewFile gives what a new file at a path starts with: the class of its name, in the namespace of
// the directory. There is none where the autoloader of the project looks for no class of that name.
func NewFile(rules composer.RootRules, path string, version token.Version) (src string, ok bool) {
	name, isPHP := strings.CutSuffix(filepath.Base(path), phpExtension)
	if !isPHP || !lexer.IsLabel(name) || token.IsReservedClassName(name, version) {
		return token.TextNone, false
	}
	namespace, ok := rules.Namespace(filepath.Dir(path))
	if !ok {
		return token.TextNone, false
	}
	src = fileStarts
	if namespace != token.TextNone {
		src += namespaceStarts + namespace + namespaceEnds
	}
	return src + classStarts + name + classBody, true
}

// Renamed is a file or a directory with its new path.
type Renamed struct{ From, To string }

// Follow gives what Move is to be asked for when files and directories get other paths: each of
// some files that is renamed or in a directory that is, where the autoloader finds classes by the
// new path.
func Follow(rules composer.RootRules, files []string, renamed []Renamed) (moving []Moving) {
	for _, path := range files {
		for _, r := range renamed {
			below, within := hostfs.Within(r.From, path)
			if !within && path != r.From {
				continue
			}
			to := filepath.Join(r.To, below)
			if namespace, ok := rules.Namespace(filepath.Dir(to)); ok && filepath.Ext(to) == phpExtension {
				moving = append(moving, Moving{From: path, To: to, Namespace: namespace})
			}
			break
		}
	}
	return moving
}

// StillUsed is something that code would miss, with the number of places that name or use it.
type StillUsed struct {
	session.Symbol
	Places int
}

// Missed gives the classes, functions and constants that files declare which are gone, and that
// others still use. What only may be a use is left out. The error is that of ctx.
func Missed(ctx context.Context, s *session.Session, gone func(path string) bool) (missed []StillUsed, err error) {
	var declared []declaration
	s.Read(func(in session.Declarations) {
		for file := range in.Files() {
			if gone(file.Path()) {
				declared = append(declared, declarationsOf(file)...)
			}
		}
	})
	for _, of := range declared {
		found, err := s.References(ctx, session.SearchEvery, of.Symbol)
		if err != nil {
			return nil, err
		}
		places := 0
		for _, r := range found {
			if r.Kind != session.ReferenceMayName && !gone(r.Path) {
				places++
			}
		}
		if places > 0 {
			missed = append(missed, StillUsed{Symbol: of.Symbol, Places: places})
		}
	}
	return missed, nil
}
