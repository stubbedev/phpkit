package soundness

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	flowsDir           = "testdata/flows"
	restoringDir       = "testdata/restoring"
	markedText         = `^[\w %.,;-]*$`
	marker             = "qz%dkw"
	markerPattern      = `(?i)qz(\d+)kw`
	unfollowedBackward = "%s/%s:%d:%d %s has %s of %s:%d, which Origins does not tell"
	unfollowedForward  = "%s/%s:%d:%d %s has %s of %s:%d, which Reaches does not tell"
	logFollowed        = "%s: %d literals seen %d times: %d ways told from either end, %d lead to something not known instead"
	errNoMarks         = "%s: no marked value was seen"
)

var (
	markable = regexp.MustCompile(markedText)
	marks    = regexp.MustCompile(markerPattern)
	// namesTaken are the functions whose arguments are names.
	namesTaken = []string{token.TextCompact, token.TextDefine, token.TextConstantFunction, token.TextDefined}
)

// place is a node of a file of the program.
type place struct{ file, node int }

type marked struct {
	*program
	flow  *session.Flow
	marks []place
}

// TestFlowsHoldAtRunTime gives each literal a text that no other has, runs the program and
// checks that each expression that gets such a text is one that Flow leads to its literal, and the
// literal to it, or that Flow tells of something that is not known on the way.
func TestFlowsHoldAtRunTime(t *testing.T) {
	php := phpref.ImagePHP(t)
	dirs := []string{flowsDir, restoringDir}
	for _, project := range projects {
		dirs = append(dirs, filepath.Join(projectsDir, project))
	}
	for _, dir := range dirs {
		name := filepath.Base(dir)
		t.Run(name, func(t *testing.T) {
			m := markProgram(t, php, name, dir)
			m.write()
			m.run()
			m.follow()
		})
	}
}

func markProgram(t *testing.T, php phpref.PHP, name, dir string) *marked {
	t.Helper()
	cb, plain := codextest.LoadAt(t, dir, php.Version)
	m, root := &marked{}, t.TempDir()
	m.program = &program{t: t, dir: root}
	m.copy(appManifest, filepath.Join(flowsDir, appManifest))
	for i, f := range plain {
		m.save(codextest.Base(f), m.markFile(cb, i, f))
	}
	cb, files := codextest.LoadAt(t, root, php.Version)
	m.program = newProgram(t, php, name, cb, files)
	usual, _ := configurations()
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: root, Version: php.Version}, usual)
	if err != nil {
		t.Fatal(err)
	}
	m.flow = s.Flow()
	return m
}

// markFile adds a mark to the literals that are no names, so that the program stays the same
// but for their text. One that names its own file may read them from there.
func (m *marked) markFile(cb *codex.Codebase, file int, f codextest.File) string {
	if readsItself(f) {
		return f.Src
	}
	in := &instrumenter{src: f.Src}
	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		switch n.Kind() {
		case ast.KindDeclareDirective, ast.KindInclude, ast.KindEval:
			return
		case ast.KindBinary:
			switch ast.Narrow[ast.Binary](n).Op() {
			case token.Ampersand, token.AmpersandFollowedByVarOrVararg, token.AmpersandNotFollowedByVarOrVararg, token.BitwiseOr, token.BitwiseXor:
				return
			}
		case ast.KindArrayDimFetch:
			visit(ast.Narrow[ast.ArrayDimFetch](n).Array().Node())
			return
		case ast.KindArrayItem:
			if item := ast.Narrow[ast.ArrayItem](n); !item.IsNil() {
				visit(item.Value().Node())
			}
			return
		case ast.KindCall:
			callee := ast.Narrow[ast.Call](n).Callee()
			if slices.Contains(namesTaken, strings.TrimPrefix(callee.Span().Text(f.Src), token.TextNamespaceSeparator)) {
				return
			}
		}
		if e, ok := ast.As[ast.Expr](n); ok {
			if text, ok := ast.StringValue(e, f.Src); ok && markable.MatchString(text) && !names(cb, text) {
				in.opened = append(in.opened, insertion{n.Span().End - 1, fmt.Sprintf(marker, len(m.marks))})
				m.marks = append(m.marks, place{file, int(n.ID())})
			}
		}
		ast.Children(n, visit)
	}
	visit(f.Tree.Program().Node())
	return in.rewritten()
}

func readsItself(f codextest.File) (found bool) {
	ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
		magic, ok := ast.As[ast.MagicConst](n)
		found = found || ok && magic.Token() == token.FileConst
		return !found
	})
	return found
}

func names(cb *codex.Codebase, text string) bool {
	_, function := cb.Function(text)
	_, class := cb.Class(text)
	return function || class
}

// marksIn gives the marks that a value has.
func marksIn(v value, visit func(int)) {
	for _, found := range marks.FindAllStringSubmatch(v.text, -1) {
		of, _ := strconv.Atoi(found[1])
		visit(of)
	}
	for i := range v.keys {
		marksIn(v.keys[i], visit)
		marksIn(v.values[i], visit)
	}
}

func (m *marked) follow() {
	seen := map[place]map[int]bool{}
	byLiteral := map[int][]place{}
	sightings := 0
	for i, f := range m.files {
		name := codextest.Base(f)
		for id, values := range m.seen(name, m.read(name+seenSuffix)) {
			at := place{i, int(id)}
			for _, v := range values {
				marksIn(v, func(of int) {
					if seen[at] == nil {
						seen[at] = map[int]bool{}
					}
					if !seen[at][of] {
						seen[at][of] = true
						byLiteral[of] = append(byLiteral[of], at)
						sightings++
					}
				})
			}
		}
	}
	if sightings == 0 {
		m.t.Errorf(errNoMarks, m.project)
	}
	var told, open int
	check := func(format string, at place, of int, reached map[place]bool, by place, unknown bool) {
		switch {
		case reached[by]:
			told++
		case unknown:
			open++
		default:
			m.unfollowed(format, at, of)
		}
	}
	for _, at := range slices.SortedFunc(maps.Keys(seen), byMark) {
		reached, unknown := m.walk(at, m.flow.Origins)
		for _, of := range slices.Sorted(maps.Keys(seen[at])) {
			check(unfollowedBackward, at, of, reached, m.marks[of], unknown)
		}
	}
	for _, of := range slices.Sorted(maps.Keys(byLiteral)) {
		reached, unknown := m.walk(m.marks[of], m.flow.Reaches)
		for _, at := range slices.SortedFunc(slices.Values(byLiteral[of]), byMark) {
			check(unfollowedForward, at, of, reached, at, unknown)
		}
	}
	m.t.Logf(logFollowed, m.project, len(byLiteral), sightings, told, open)
}

func byMark(x, y place) int {
	if x.file != y.file {
		return x.file - y.file
	}
	return x.node - y.node
}

func (m *marked) walk(from place, ask func(context.Context, string, ast.NodeID, func(session.FlowStep) bool) (session.FlowWalk, error)) (reached map[place]bool, open bool) {
	walk, err := ask(m.t.Context(), m.files[from.file].Path, ast.NodeID(from.node), nil)
	if err != nil {
		m.t.Fatal(err)
	}
	files := map[string]int{}
	for i, f := range m.files {
		files[f.Path] = i
	}
	reached = map[place]bool{}
	for _, step := range walk.Steps {
		if step.Node != 0 {
			reached[place{files[step.Path], int(step.Node)}] = true
		}
	}
	return reached, len(walk.Open) > 0
}

func (m *marked) unfollowed(format string, at place, of int) {
	m.t.Helper()
	located := func(k place) (f codextest.File, n ast.Node, line, column int) {
		f = m.files[k.file]
		n = f.Tree.Node(ast.NodeID(k.node))
		line, column = ast.NewLines(f.Src).Position(n.Span().Start)
		return f, n, line + 1, column + 1
	}
	f, n, line, column := located(at)
	from, literal, origin, _ := located(m.marks[of])
	text := strings.Join(strings.Fields(n.Span().Text(f.Src)), fieldJoin)
	m.t.Errorf(format, m.project, codextest.Base(f), line, column, text, literal.Span().Text(from.Src), codextest.Base(from), origin)
}
