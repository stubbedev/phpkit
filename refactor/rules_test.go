package refactor_test

import (
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	simpleDir   = "testdata/simple"
	simplified  = "testdata/simplified.txt"
	rulesListed = "testdata/rules.txt"
	lineRule    = "%s %v\n"
	lineRound   = "%s: %d\n%s"
	mostRounds  = 50
	errRuleOf   = "%s does not give itself by its name"
	errRuleCode = "%s is also the name of an issue"
	errEndless  = "%s: there is still something to simplify after %d times"
	errSimpler  = "%s: %q does not make it simpler: %v becomes %v\n%s"
	errParse    = "%s: %v\n%s"
	errNotFound = "%s: In gives %q, and At %q"
	errWithin   = "%s: %v is not in %v"
	placeOf     = "%s %v %v"
)

func TestRules(t *testing.T) {
	var out strings.Builder
	for _, r := range refactor.Rules() {
		if got, ok := refactor.RuleOf(r.String()); !ok || got != r {
			t.Errorf(errRuleOf, r)
		}
		if _, ok := analyzer.ParseCode(r.String()); ok {
			t.Errorf(errRuleCode, r)
		}
		var in []string
		for _, p := range refactor.Presets() {
			if p.Rules().Has(r) {
				in = append(in, p.String())
			}
		}
		fmt.Fprintf(&out, lineRule, r, in)
	}
	golden.Check(t, rulesListed, out.String())
	for _, p := range refactor.Presets() {
		if got, ok := refactor.PresetOf(p.String()); !ok || got != p {
			t.Errorf(errRuleOf, p)
		}
	}
	if _, ok := refactor.RuleOf(token.TextNone); ok {
		t.Errorf(errRuleOf, token.TextNone)
	}
}

// measure is how much there is to read in code: the ways it may take, how deep each of its
// statements is in others, and its nodes. The earlier counts for more.
type measure [3]int

func (m measure) compare(other measure) int { return slices.Compare(m[:], other[:]) }

func measured(tree *ast.File) (m measure) {
	var walk func(n ast.Node, depth int)
	walk = func(n ast.Node, depth int) {
		m[2]++
		if i, ok := ast.As[ast.If](n); ok && !i.Else().IsNil() {
			m[0]++
		}
		switch n.Kind() {
		case ast.KindElseIf, ast.KindIf, ast.KindCase, ast.KindMatchArm, ast.KindTernary, ast.KindForeach, ast.KindFor, ast.KindWhile, ast.KindDoWhile, ast.KindCatch:
			m[0]++
		case ast.KindBlock:
			depth++
		}
		if _, is := ast.As[ast.Stmt](n); is {
			m[1] += depth
		}
		ast.Children(n, func(c ast.Node) { walk(c, depth) })
	}
	walk(tree.Program().Node(), 0)
	return m
}

// simplify makes all that the preset finds in a file until nothing is left, and gives the source.
func simplify(t *testing.T, s *session.Session, path, name string, use func(round int, diff string)) string {
	t.Helper()
	set := refactor.Simplify.Rules()
	for round := 1; ; round++ {
		seen, err := s.InspectUses(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := seen.Tree.Err(name, seen.Src); err != nil && round > 1 {
			t.Fatalf(errParse, name, err, seen.Src)
		}
		found := refactor.In(s, path, seen, ast.Span{End: uint32(len(seen.Src))}, set)
		if len(found) == 0 {
			return seen.Src
		}
		if round > mostRounds {
			t.Fatalf(errEndless, name, mostRounds)
		}
		was := measured(seen.Tree)
		for _, f := range found {
			out, err := f.Edits[path].Apply(seen.Src)
			if err != nil {
				t.Fatalf(errParse, name, err, f.Title)
			}
			if tree, err := parser.Parse(out, seen.Tree.Version); err != nil {
				t.Errorf(errParse, name, err, edited(name, seen.Src, f.Edits[path]))
			} else if is := measured(tree); is.compare(was) >= 0 {
				t.Errorf(errSimpler, name, f.Rule, was, is, edited(name, seen.Src, f.Edits[path]))
			}
		}
		var edits ast.TextEdits
		for _, f := range refactor.Apart(found) {
			edits = append(edits, f.Edits[path]...)
		}
		use(round, edited(name, seen.Src, edits))
		out, err := edits.Apply(seen.Src)
		if err != nil {
			t.Fatalf(errParse, name, err, edited(name, seen.Src, edits))
		}
		if _, err := s.Set(path, out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSimplify(t *testing.T) {
	var out strings.Builder
	for _, dir := range []string{projectDir, simpleDir} {
		root, s := openedIn(t, dir)
		before := inspected(t, s, try{}, told, s.Files()...)
		all := try{Title: refactor.Simplify.String(), name: dir, sources: map[string]string{}}
		name := func(path string) string {
			return filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
		}
		var tried []try
		for _, path := range s.Files() {
			tried = append(tried, triesOf(t, s, path, name(path))...)
		}
		for _, one := range tried {
			newIssues(t, one, before, inspected(t, s, one, told, s.Files()...))
		}
		for _, path := range s.Files() {
			all.sources[path] = simplify(t, s, path, name(path), func(round int, diff string) {
				fmt.Fprintf(&out, lineRound, name(path), round, diff)
				all.diff += diff
			})
		}
		newIssues(t, all, before, inspected(t, s, all, told, s.Files()...))
		ran(t, root, append(tried, all))
	}
	golden.Check(t, simplified, out.String())
}

// triesOf gives all that the preset finds in a file, each by itself.
func triesOf(t *testing.T, s *session.Session, path, name string) (found []try) {
	t.Helper()
	seen, err := s.InspectUses(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range refactor.In(s, path, seen, ast.Span{End: uint32(len(seen.Src))}, refactor.Simplify.Rules()) {
		out, err := r.Edits[path].Apply(seen.Src)
		if err != nil {
			t.Fatalf(errParse, name, err, r.Title)
		}
		found = append(found, try{Refactoring: r, path: path, name: name, at: r.Span.Text(seen.Src), sources: map[string]string{path: out}, diff: edited(name, seen.Src, r.Edits[path])})
	}
	return found
}

// TestIn finds the same as At does all over a file, and in a part of it no more.
func TestIn(t *testing.T) {
	_, s := openedIn(t, simpleDir)
	var all refactor.RuleSet
	for _, r := range refactor.Rules() {
		all = all.With(r)
	}
	for _, path := range s.Files() {
		seen, err := s.InspectUses(path)
		if err != nil {
			t.Fatal(err)
		}
		at := map[string]bool{}
		for _, span := range spans(seen.Tree) {
			if span.Start == span.End {
				for _, r := range refactor.At(s, path, seen, span) {
					at[fmt.Sprintf(placeOf, r.Rule, r.Edits, r.Files)] = true
				}
			}
		}
		in := map[string]bool{}
		whole := refactor.In(s, path, seen, ast.Span{End: uint32(len(seen.Src))}, all)
		for _, r := range whole {
			in[fmt.Sprintf(placeOf, r.Rule, r.Edits, r.Files)] = true
			part := refactor.In(s, path, seen, r.Span, refactor.RuleSet(0).With(r.Rule))
			if !slices.ContainsFunc(part, func(p refactor.Refactoring) bool { return p.Span == r.Span }) {
				t.Errorf(errWithin, path, r.Rule, r.Span)
			}
		}
		if got, want := slices.Sorted(maps.Keys(in)), slices.Sorted(maps.Keys(at)); !slices.Equal(got, want) {
			t.Errorf(errNotFound, path, got, want)
		}
		if !slices.IsSortedFunc(whole, func(x, y refactor.Refactoring) int { return cmp.Compare(x.Span.Start, y.Span.Start) }) {
			t.Errorf(errWithin, path, whole, seen.Tree.Program().Span())
		}
	}
}

// TestSimplifyCorpus simplifies all code that the analyzer is tested with until nothing is left.
func TestSimplifyCorpus(t *testing.T) {
	files := corpusFiles(t)
	for shard := range shards {
		t.Run(strconv.Itoa(shard), func(t *testing.T) {
			t.Parallel()
			root, s := opened(t)
			path := filepath.Join(root, corpusFile)
			for i := shard; i < len(files); i += shards {
				src, err := os.ReadFile(files[i])
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.Set(path, string(src)); err != nil {
					t.Fatal(err)
				}
				seen, err := s.Inspect(path)
				if err != nil {
					t.Fatal(err)
				}
				if !seen.Tree.Clean() {
					continue
				}
				one := try{Title: refactor.Simplify.String(), path: path, name: files[i]}
				before := toldWrong(seen.Issues())
				simplify(t, s, path, files[i], func(_ int, diff string) { one.diff += diff })
				if one.diff != token.TextNone {
					newIssues(t, one, before, inspected(t, s, one, toldWrong, path))
				}
			}
		})
	}
}

func corpusFiles(t *testing.T) (files []string) {
	t.Helper()
	err := filepath.WalkDir(corpus, func(path string, d fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(path) == phpFiles {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
