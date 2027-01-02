package soundness

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	comparedScript = "testdata/generated/compared.php"
	comparedFile   = "file "
	leastChanged   = 100
	// reorderedShare is how many generated programs there are for each that is reordered.
	reorderedShare = 5
	// mostReduced is how many wrong programs are looked into.
	mostReduced = 8

	errReordered  = "program %d prints something else:\n%s\n%s"
	errTooFew     = "only %d pieces of code were run twice or left out and %d moved"
	logReordered  = "%d pieces of code run twice or left out, %d moved"
	changeSwapped = "swapped %q and %q"
	changeLeft    = "left out %q"
	changeTwice   = "ran %q twice"
	twice         = "[%[1]s, %[1]s][1]"
	lineOff       = "- %s\n+ %s\n"
)

// reordering is one change of a program that what its code does allows.
type reordering struct {
	edits ast.TextEdits
	said  string
}

// TestEffectsAllowReordering runs expressions of generated programs twice that do nothing, leaves out such statements and
// swaps those next to each other that can change places, and compares what PHP prints before and after.
func TestEffectsAllowReordering(t *testing.T) {
	php, g := phpref.ImagePHP(t), readGrammar(t)
	for _, kind := range profiles {
		t.Run(kind.name, func(t *testing.T) {
			t.Parallel()
			kind.reordered(t, php, g)
		})
	}
}

func (k profile) reordered(t *testing.T, php phpref.PHP, g grammar) {
	dir := t.TempDir()
	paths := make([]string, *programs/reorderedShare)
	for i := range paths {
		name := fmt.Sprintf(generatedName, i)
		paths[i] = filepath.Join(dir, name+token.TextSourceExtension)
		if err := os.WriteFile(paths[i], []byte(g.program(*seed, uint64(i), k.context...).text(name)), fileMode); err != nil {
			t.Fatal(err)
		}
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: php.Version}, analyzer.Configure(analyzer.DefaultLevel))
	if err != nil {
		t.Fatal(err)
	}
	was := printedBy(t, php, paths)
	left, moved, wrong := 0, 0, 0
	all := make([][]reordering, len(paths))
	for i, path := range paths {
		var l, m int
		all[i], l, m = reorderings(t, s, path, i%2 == 0)
		left, moved = left+l, moved+m
		reorder(t, s, path, all[i])
	}
	t.Logf(logReordered, left, moved)
	if left < leastChanged || moved < leastChanged {
		t.Errorf(errTooFew, left, moved)
	}
	now := printedBy(t, php, paths)
	for i, path := range paths {
		name := filepath.Base(path)
		if was[name] == now[name] {
			continue
		}
		if wrong++; wrong > mostReduced {
			break
		}
		t.Errorf(errReordered, i, blamed(t, s, php, path, all[i], was[name]), firstChange(was[name], now[name]))
	}
}

// blamed gives the first change that by itself makes a program print something else.
func blamed(t *testing.T, s *session.Session, php phpref.PHP, path string, made []reordering, was string) string {
	t.Helper()
	for _, one := range made {
		reorder(t, s, path, []reordering{one})
		if printedBy(t, php, []string{path})[filepath.Base(path)] != was {
			return one.said
		}
	}
	return token.TextNone
}

// reorder writes a program with some changes made.
func reorder(t *testing.T, s *session.Session, path string, made []reordering) {
	t.Helper()
	src, err := s.Source(path)
	if err != nil {
		t.Fatal(err)
	}
	var edits ast.TextEdits
	for _, one := range made {
		edits = append(edits, one.edits...)
	}
	out, err := edits.Apply(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(out), fileMode); err != nil {
		t.Fatal(err)
	}
}

// reorderings gives the changes that a program allows, which do not overlap: of its statements or of its expressions.
func reorderings(t *testing.T, s *session.Session, path string, ofStatements bool) (found []reordering, left, moved int) {
	t.Helper()
	seen, err := s.InspectUses(path)
	if err != nil {
		t.Fatal(err)
	}
	doings := s.Doings(path, seen)
	doing := func(n ast.Node) session.Doing {
		does, err := doings.Of(t.Context(), n)
		if err != nil {
			t.Fatal(err)
		}
		return does
	}
	text := func(n ast.Node) string { return n.Span().Text(seen.Src) }
	repeat := func(e ast.Expr) {
		if e.IsNil() || e.Kind() == ast.KindLiteral || e.Kind() == ast.KindVariable || !doing(e.Node()).Nothing() {
			return
		}
		left++
		found = append(found, reordering{ast.TextEdits{{Span: e.Span(), Text: fmt.Sprintf(twice, text(e.Node()))}}, fmt.Sprintf(changeTwice, text(e.Node()))})
	}
	repeats := func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindAssign:
			if as := ast.Narrow[ast.Assign](n); !as.ByRef() {
				repeat(as.Value())
				return false
			}
		case ast.KindReturn:
			repeat(ast.Narrow[ast.Return](n).Value())
			return false
		case ast.KindIf:
			repeat(ast.Narrow[ast.If](n).Cond())
		}
		return true
	}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if ast.ReturnsReference(n) {
			return false
		}
		if !ofStatements {
			return repeats(n)
		}
		block, ok := ast.As[ast.Block](n)
		if !ok {
			return true
		}
		taken := len(found)
		stmts := block.Stmts()
		for i := 0; i < stmts.Len(); i++ {
			a := stmts.At(i).Node()
			does := doing(a)
			if does.Nothing() {
				left++
				found = append(found, reordering{ast.TextEdits{{Span: a.Span()}}, fmt.Sprintf(changeLeft, text(a))})
				continue
			}
			if i+1 == stmts.Len() {
				continue
			}
			b := stmts.At(i + 1).Node()
			if text(a) != text(b) && does.Swaps(doing(b)) {
				moved++
				found = append(found, reordering{ast.TextEdits{{Span: a.Span(), Text: text(b)}, {Span: b.Span(), Text: text(a)}}, fmt.Sprintf(changeSwapped, text(a), text(b))})
				i++
			}
		}
		return len(found) == taken
	})
	return found, left, moved
}

// printedBy runs programs and gives what each of them prints, by its name.
func printedBy(t *testing.T, php phpref.PHP, paths []string) map[string]string {
	t.Helper()
	script, err := filepath.Abs(comparedScript)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), php.Command[0], slices.Concat(php.Command[1:], []string{script}, paths)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	printed := map[string]string{}
	for part := range strings.SplitSeq(token.TextNewline+string(out), token.TextNewline+comparedFile) {
		name, text, _ := strings.Cut(part, token.TextNewline)
		printed[name] = strings.TrimSpace(text)
	}
	return printed
}

func firstChange(was, now string) string {
	a, b := strings.Split(was, token.TextNewline), strings.Split(now, token.TextNewline)
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return fmt.Sprintf(lineOff, a[i], b[i])
		}
	}
	return fmt.Sprintf(lineOff, strconv.Itoa(len(a)), strconv.Itoa(len(b)))
}
