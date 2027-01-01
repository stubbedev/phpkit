package refactor_test

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/refactor"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir       = "testdata/project"
	written          = "testdata/refactored.txt"
	mainScript       = "run.php"
	errApply         = "%s: %q at %q: %v\n%s"
	errNew           = "%s: %q at %q gives rise to %s\n%s"
	errOutput        = "%s: %q at %q makes the program print something else: %v\n%s\n%s"
	errName          = "%s: %q at %q has its name at %q"
	errNone          = "nothing of the kind %s was tried"
	lineTried        = "%s: %s: %s at %s\n%s\n"
	lineEdit         = "  %s:%d: %q becomes %q\n"
	lineFile         = "new %s\n%s"
	lineIssue        = "%s %s"
	filePerm         = 0o644
	dirPerm          = 0o755
	shown            = 60
	corpus           = "../analyzer/testdata"
	corpusFile       = "Corpus.php"
	phpFiles         = ".php"
	shards           = 4
	patternAnonymous = `\.php:\d+`
	everywhere       = 1 << 20
	// sampled is how many places are tried of each file of the corpus.
	sampled  = 12
	atOffset = "%v\x00%s\x00%v\x00%v"
)

var anonymousAt = regexp.MustCompile(patternAnonymous)

func opened(t *testing.T, use ...plugins.Plugin) (root string, s *session.Session) {
	t.Helper()
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	at := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}
	s, err = session.Open(at, analyzer.Configure(analyzer.MaxLevel), use...)
	if err != nil {
		t.Fatal(err)
	}
	return dir, s
}

// spans are the places of a file to ask about: each expression, each run of statements, and
// a cursor at the start of each node.
func spans(tree *ast.File) []ast.Span {
	found := map[ast.Span]bool{}
	run := func(stmts ast.Nodes[ast.Stmt]) {
		for i, from := range stmts.All() {
			for j := i; j < stmts.Len(); j++ {
				found[ast.Span{Start: from.Span().Start, End: stmts.At(j).Span().End}] = true
			}
		}
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		found[ast.Span{Start: n.Span().Start, End: n.Span().Start}] = true
		found[n.Span()] = true
		if block, ok := ast.As[ast.Block](n); ok {
			run(block.Stmts())
		}
		if c, ok := ast.As[ast.Case](n); ok {
			run(c.Stmts())
		}
		return true
	})
	return slices.SortedFunc(maps.Keys(found), func(x, y ast.Span) int {
		if x.Start != y.Start {
			return int(x.Start) - int(y.Start)
		}
		return int(x.End) - int(y.End)
	})
}

// follows are the rules that may have more to say after a refactoring: of what no other code
// calls any more, of code by itself that does nothing, of a number that may be too large for an
// int where it is now returned, and of a match, which compares more strictly than a switch.
var follows = map[analyzer.Code]bool{
	analyzer.UnusedMethod: true, analyzer.VoidWithoutEffects: true, analyzer.PossiblyInvalidReturnStatement: true, analyzer.RedundantCondition: true,
}

// wrong are the rules that speak up if a refactoring did not take over what the code needs. Those
// that also do when less is known of a value are not among them.
var wrong = map[analyzer.Code]bool{
	analyzer.UndefinedVariable: true, analyzer.NonExistentFunction: true,
	analyzer.NonExistentConstant: true, analyzer.NonExistentClassConstant: true, analyzer.TooFewArguments: true, analyzer.TooManyArguments: true,
	analyzer.InvalidDocblock: true, analyzer.MissingParameterType: true, analyzer.MissingReturnType: true,
	analyzer.UnknownVarTagVariable: true, analyzer.UnusedExpression: true,
}

func told(issues []analyzer.Issue) map[string]int {
	count := map[string]int{}
	for _, issue := range issues {
		if follows[issue.Code] {
			continue
		}
		count[fmt.Sprintf(lineIssue, issue.Code, anonymousAt.ReplaceAllString(issue.Message(), token.TextNone))]++
	}
	return count
}

func toldWrong(issues []analyzer.Issue) map[string]int {
	return told(slices.DeleteFunc(slices.Clone(issues), func(issue analyzer.Issue) bool { return !wrong[issue.Code] }))
}

// try is one refactoring with the sources it gives.
type try struct {
	refactor.Refactoring
	path, name, at string
	sources        map[string]string
	diff           string
	// gone are the files that are no longer there.
	gone []string
}

// tries asks for the refactorings of a file, each of them once, at some places all over it.
func tries(t *testing.T, s *session.Session, path, name string, most int) (found []try) {
	t.Helper()
	seen, err := s.InspectUses(path)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	places := spans(seen.Tree)
	step := max(1, len(places)/most)
	for i := len(seen.Src) % step; i < len(places); i += step {
		span := places[i]
		for _, r := range refactor.At(s, path, seen, span) {
			key := fmt.Sprintf(atOffset, r.Kind, r.Title, r.Edits, r.Files)
			if known[key] {
				continue
			}
			known[key] = true
			at := seen.Src[span.Start:]
			if span.Start < span.End {
				at = span.Text(seen.Src)
			}
			at, _, _ = strings.Cut(at, token.TextNewline)
			one := try{r, path, name, at[:min(len(at), shown)], maps.Clone(r.Files), token.TextNone, nil}
			if one.sources == nil {
				one.sources = map[string]string{}
			}
			for _, file := range slices.Sorted(maps.Keys(r.Edits)) {
				src, err := s.Source(file)
				if err != nil {
					t.Fatal(err)
				}
				out, err := r.Edits[file].Apply(src)
				if err != nil {
					t.Errorf(errApply, name, r.Title, one.at, err, src)
				}
				one.sources[file] = out
				one.diff += edited(filepath.Base(file), src, r.Edits[file])
			}
			if r.Name.Start < r.Name.End && !lexer.IsLabel(r.Name.Text(one.sources[path])) {
				t.Errorf(errName, name, r.Title, one.at, one.sources[path])
			}
			found = append(found, one)
		}
	}
	return found
}

func edited(name, src string, edits ast.TextEdits) string {
	var out strings.Builder
	lines := ast.NewLines(src)
	for _, edit := range edits {
		line, _ := lines.Position(edit.Span.Start)
		fmt.Fprintf(&out, lineEdit, name, line+1, edit.Span.Text(src), edit.Text)
	}
	return out.String()
}

// inspected gives the issues of some files with the sources of a refactoring in place of theirs.
func inspected(t *testing.T, s *session.Session, one try, count func([]analyzer.Issue) map[string]int, files ...string) map[string]int {
	t.Helper()
	all := map[string]int{}
	before := map[string]string{}
	for _, path := range one.gone {
		before[path], _ = s.Source(path)
		if _, err := s.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	files = slices.DeleteFunc(files, func(path string) bool {
		_, there := one.sources[path]
		return !there && slices.Contains(one.gone, path)
	})
	for path, src := range one.sources {
		if _, known := before[path]; !known {
			if was, err := s.Source(path); err == nil {
				before[path] = was
			}
		}
		if _, err := s.Set(path, src); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range files {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := seen.Tree.Err(path, seen.Src); err != nil {
			t.Errorf(errApply, one.name, one.Title, one.at, err, one.diff)
		}
		for issue, n := range count(seen.Issues()) {
			all[issue] += n
		}
	}
	for path := range one.sources {
		if _, ok := before[path]; !ok {
			if _, err := s.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	for path, was := range before {
		if _, err := s.Set(path, was); err != nil {
			t.Fatal(err)
		}
	}
	return all
}

func newIssues(t *testing.T, one try, before, after map[string]int) {
	t.Helper()
	for issue, n := range after {
		if n > before[issue] {
			t.Errorf(errNew, one.name, one.Title, one.at, issue, one.diff)
		}
	}
}

// printed gives what the program prints with a refactoring made.
func printed(t *testing.T, php phpref.PHP, root string, one try) (string, error) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(root)); err != nil {
		return token.TextNone, err
	}
	for _, path := range one.gone {
		if err := os.Remove(filepath.Join(dir, strings.TrimPrefix(path, root))); err != nil {
			return token.TextNone, err
		}
	}
	for path, src := range one.sources {
		at := filepath.Join(dir, strings.TrimPrefix(path, root))
		if err := os.MkdirAll(filepath.Dir(at), dirPerm); err != nil {
			return token.TextNone, err
		}
		if err := os.WriteFile(at, []byte(src), filePerm); err != nil {
			return token.TextNone, err
		}
	}
	args := append(slices.Clone(php.Command[1:]), filepath.Join(dir, mainScript))
	out, err := exec.CommandContext(t.Context(), php.Command[0], args...).CombinedOutput()
	return strings.ReplaceAll(string(out), dir, token.TextNone), err
}

// changed gives the lines of an output that are not in another.
func changed(got, want string) string {
	known := strings.Split(want, token.TextNewline)
	return strings.Join(slices.DeleteFunc(strings.Split(got, token.TextNewline), func(line string) bool { return slices.Contains(known, line) }), token.TextNewline)
}

// ran runs the program with each refactoring made.
func ran(t *testing.T, root string, all []try) {
	t.Helper()
	php := phpref.LocalPHP(t, token.PHP85)
	want, err := printed(t, php, root, try{})
	if err != nil {
		t.Fatal(err, want)
	}
	var group sync.WaitGroup
	free := make(chan struct{}, runtime.GOMAXPROCS(0)/2+1)
	for _, one := range all {
		free <- struct{}{}
		group.Go(func() {
			defer func() { <-free }()
			got, err := printed(t, php, root, one)
			if err != nil || got != want {
				t.Errorf(errOutput, one.name, one.Title, one.at, err, changed(got, want), one.diff)
			}
		})
	}
	group.Wait()
}

func TestRefactorings(t *testing.T) {
	root, s := opened(t)
	before := inspected(t, s, try{}, told, s.Files()...)
	used := map[refactor.Kind]bool{}
	var out strings.Builder
	var all []try
	for _, path := range s.Files() {
		name := filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
		if name != mainScript {
			all = append(all, tries(t, s, path, name, everywhere)...)
		}
	}
	for _, one := range all {
		used[one.Kind] = true
		fmt.Fprintf(&out, lineTried, one.name, one.Kind, one.Title, one.at, one.diff)
		for _, path := range slices.Sorted(maps.Keys(one.Files)) {
			fmt.Fprintf(&out, lineFile, filepath.ToSlash(strings.TrimPrefix(path, root)), one.Files[path])
		}
		newIssues(t, one, before, inspected(t, s, one, told, s.Files()...))
	}
	golden.Check(t, written, out.String())
	for _, kind := range []refactor.Kind{refactor.Extract, refactor.Inline, refactor.MoveCode, refactor.Rewrite} {
		if !used[kind] {
			t.Errorf(errNone, kind)
		}
	}
	ran(t, root, all)
}

// TestRefactoringsOfCorpus asks for the refactorings of all code that the analyzer is tested
// with, at some of its places.
func TestRefactoringsOfCorpus(t *testing.T) {
	var files []string
	err := filepath.WalkDir(corpus, func(path string, d fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(path) == phpFiles {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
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
				before := toldWrong(seen.Issues())
				for _, one := range tries(t, s, path, files[i], sampled) {
					newIssues(t, one, before, inspected(t, s, one, toldWrong, path))
				}
			}
		})
	}
}
