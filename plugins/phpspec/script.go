package phpspec

import (
	"crypto/sha1" //nolint:gosec // PHPSpec names its examples by this hash
	"encoding/hex"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/declaring"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	callIt         = "it"
	callIts        = "its"
	callSkippedIt  = "xit"
	callFocusedIt  = "fit"
	callDescribe   = "describe"
	callContext    = "context"
	callXDescribe  = "xdescribe"
	callXContext   = "xcontext"
	callFDescribe  = "fdescribe"
	callFContext   = "fcontext"
	callBeforeAll  = "beforeall"
	callBeforeEach = "beforeeach"
	callAfterEach  = "aftereach"
	callAfterAll   = "afterall"
	argTitle       = "title"
	argContext     = "context"
	argExamples    = "examples"
	examplesAt     = 1
	titleJoin      = " > "
	titleNumber    = " #"
	hashDigits     = 12
	lineEnd        = "\n"
)

// block is a call of describe() that is open. Its counts tell examples and blocks with the same
// title apart.
type block struct {
	title           string
	within          ast.Span
	examples, below map[string]int
	unread          bool
}

func newBlock(title string, within ast.Span, unread bool) block {
	return block{title: title, within: within, examples: map[string]int{}, below: map[string]int{}, unread: unread}
}

// numbered gives a title with its number among those that are the same.
func numbered(counts map[string]int, title string) string {
	counts[title]++
	if count := counts[title]; count > 1 {
		return title + titleNumber + strconv.Itoa(count)
	}
	return title
}

type script struct {
	*declaring.Script
	finder *finder
	dst    *tests.Table
	// blocks has the file itself as the first.
	blocks []block
	// targets are what the outermost call of describe() names.
	targets []tests.Target
	shown   string
}

func (f *finder) script(dst *tests.Table, path string) error {
	file, err := f.files.File(path)
	if err != nil {
		return err
	}
	s := script{Script: declaring.New(f.cb, file), finder: f, dst: dst, blocks: []block{newBlock(token.TextNone, ast.Span{}, false)}, shown: features.Relative(f.lines.Project, path)}
	s.Run(f.lines.Project.Version, s.expression)
	return nil
}

func (s *script) expression(e ast.Expr, eval *consteval.Evaluator) bool {
	call, ok := ast.As[ast.Call](e)
	if !ok {
		return false
	}
	called, ok := s.Function(call)
	if !ok {
		return false
	}
	at := tests.Place{File: s.File.Path, Span: e.Span()}
	switch token.ToLowerASCII(called) {
	case callIt, callIts, callSkippedIt, callFocusedIt:
		s.example(at, call.Args(), eval)
	case callDescribe, callContext, callXDescribe, callXContext, callFDescribe, callFContext:
		s.describe(call.Args(), eval)
	case callBeforeAll:
		s.hook(at, tests.BeforeAll)
	case callBeforeEach:
		s.hook(at, tests.BeforeEach)
	case callAfterEach:
		s.hook(at, tests.AfterEach)
	case callAfterAll:
		s.hook(at, tests.AfterAll)
	default:
		return false
	}
	return true
}

func (s *script) hook(at tests.Place, kind tests.HookKind) {
	s.dst.Hooks = append(s.dst.Hooks, tests.Hook{Place: at, Kind: kind, Within: s.blocks[len(s.blocks)-1].within})
}

func (s *script) describe(args ast.ArgList, eval *consteval.Evaluator) {
	title, known := s.Text(args, 0, argContext, eval)
	closure, ok := args.Find(examplesAt, argExamples, s.File.Src)
	if !ok {
		return
	}
	in := s.blocks[len(s.blocks)-1]
	if len(s.blocks) == 1 {
		s.targets = s.finder.target(title)
	}
	s.blocks = append(s.blocks, newBlock(numbered(in.below, title), closure.Span(), in.unread || !known))
	inner := eval.Fork()
	s.Body(closure, &inner, s.expression)
	s.blocks = s.blocks[:len(s.blocks)-1]
	if len(s.blocks) == 1 {
		s.targets = nil
	}
}

func (s *script) example(at tests.Place, args ast.ArgList, eval *consteval.Evaluator) {
	in := s.blocks[len(s.blocks)-1]
	title, known := s.Text(args, 0, argTitle, eval)
	if !known || in.unread {
		s.dst.Unread = append(s.dst.Unread, tests.Unread{Place: at, Part: tests.PartName})
		return
	}
	titles := make([]string, 0, len(s.blocks))
	for _, above := range s.blocks[1:] {
		titles = append(titles, above.title)
	}
	full := strings.Join(append(titles, numbered(in.examples, title)), titleJoin)
	s.dst.Tests = append(s.dst.Tests, tests.Test{Class: s.shown, Name: hashOf(s.shown, full), Place: at, Title: full, Kind: tests.KindCall, Targets: slices.Clone(s.targets)})
}

func hashOf(file, title string) string {
	sum := sha1.Sum([]byte(file + lineEnd + title)) //nolint:gosec
	return hex.EncodeToString(sum[:])[:hashDigits]
}
