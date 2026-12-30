package pest

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	callTest         = "test"
	callIt           = "it"
	callTodo         = "todo"
	callArch         = "arch"
	callDescribe     = "describe"
	callDataset      = "dataset"
	callUses         = "uses"
	callPest         = "pest"
	callCovers       = "covers"
	callBeforeAll    = "beforeall"
	callBeforeEach   = "beforeeach"
	callAfterEach    = "aftereach"
	callAfterAll     = "afterall"
	chainWith        = "with"
	chainDepends     = "depends"
	chainGroup       = "group"
	chainCoversClass = "coversclass"
	chainCoversTrait = "coverstrait"
	chainCoversCall  = "coversfunction"
	chainCoversNone  = "coversnothing"
	chainRepeat      = "repeat"
	chainExtend      = "extend"
	chainExtends     = "extends"
	chainUse         = "use"
	chainIn          = "in"
	itPrefix         = "it "
	argDescription   = "description"
	argName          = "name"
	argTests         = "tests"
	argClosure       = "closure"
	argHook          = "hook"
	groupArch        = "arch"
	allArguments     = -1
	secondArgument   = 1
)

// block is a call of describe() around tests. Its id tells it from another with the same text.
type block struct {
	description string
	body        ast.Span
	id          int
	unread      bool
}

type effectKind uint8

const (
	effectData effectKind = iota
	effectNeed
	effectGroup
	effectNothing
)

// effect is what a call in the chain of a test adds to it.
type effect struct {
	data tests.Data
	text string
	kind effectKind
}

// preset are effects for all tests that follow within the same blocks.
type preset struct {
	within  []block
	effects []effect
}

// use is a call of uses() or pest(), which gives the files at its targets a class, groups and hooks.
type use struct {
	targets []tests.Pattern
	classes []string
	groups  []string
	hooks   []tests.Hook
}

type dataset struct {
	tests.Place
	name  string
	scope string
}

// script is what a file declares when Pest runs it.
type script struct {
	cb    *codex.Codebase
	file  tests.File
	arena *types.Arena

	blocks  []block
	made    int
	presets []preset

	tests    []tests.Test
	targets  []tests.Target
	hooks    []tests.Hook
	uses     []use
	datasets []dataset
	unread   []tests.Unread
}

func (s *script) run(version token.Version) {
	eval := consteval.New(s.file.Src, s.file.Names, consteval.Options{File: consteval.StringValue(s.file.Path), IndexRule: consteval.IndexRuleFor(version), Member: s.member})
	s.within(s.file.Tree.Program().Node(), &eval)
}

func (s *script) member(m consteval.Member) (consteval.Value, bool) {
	k, ok := s.cb.Class(m.Class)
	if !ok || m.Kind != consteval.MemberConstant {
		return consteval.Value{}, false
	}
	look, ok := k.Constant(m.Name)
	if !ok {
		return consteval.Value{}, false
	}
	return look.ValueType(s.arena).ScalarValue()
}

// within runs the statements in a node, and leaves alone what a function or class in it holds.
func (s *script) within(n ast.Node, eval *consteval.Evaluator) {
	ast.Children(n, func(child ast.Node) {
		switch child.Kind() {
		case ast.KindExprStmt:
			statement := ast.Narrow[ast.ExprStmt](child)
			if !s.expression(statement.Expr(), eval) {
				eval.Exec(statement.Stmt())
			}
		case ast.KindForeach:
			loop := ast.Narrow[ast.Foreach](child)
			turns, known := eval.Iterations(loop)
			if !known {
				once := eval.Fork()
				once.Forget(child)
				s.within(child, &once)
			}
			for i := range turns {
				s.within(child, &turns[i])
			}
			eval.Forget(child)
		case ast.KindBlock, ast.KindNamespace, ast.KindProgram:
			s.within(child, eval)
		case ast.KindIf, ast.KindElseIf, ast.KindSwitch, ast.KindCase, ast.KindTry, ast.KindCatch, ast.KindFor, ast.KindWhile, ast.KindDoWhile:
			branch := eval.Fork()
			branch.Forget(child)
			s.within(child, &branch)
			eval.Forget(child)
		}
	})
}

// link is a call in a chain, or the function that it starts with, by its name in lower case.
type link struct {
	name string
	args ast.ArgList
	at   ast.Span
}

func (s *script) chain(e ast.Expr) ([]link, bool) {
	var links []link
	for {
		switch e.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](e)
			links = append(links, link{name: token.ToLowerASCII(ast.MethodName(s.file.Src, e)), args: call.Args(), at: call.Name().Span()})
			e = call.Object()
		case ast.KindPropertyFetch:
			e = ast.Narrow[ast.PropertyFetch](e).Object()
		case ast.KindCall:
			call := ast.Narrow[ast.Call](e)
			called, ok := s.function(call)
			if !ok {
				return nil, false
			}
			links = append(links, link{name: token.ToLowerASCII(called), args: call.Args(), at: call.Callee().Span()})
			slices.Reverse(links)
			return links, true
		default:
			return nil, false
		}
	}
}

// function gives the global function that a call may be of.
func (s *script) function(call ast.Call) (string, bool) {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok {
		return token.TextNone, false
	}
	found, ok := s.file.Names.Lookup(fetch.Name().ID())
	if !ok || found.Symbol != names.Function {
		return token.TextNone, false
	}
	if found.Fallback {
		if _, own := s.cb.Function(found.Name); own {
			return token.TextNone, false
		}
		return found.Global(), true
	}
	return lexer.TrimLeadingSeparator(found.Name), true
}

// expression runs a chain that Pest reads, and reports whether it was one.
func (s *script) expression(e ast.Expr, eval *consteval.Evaluator) bool {
	links, ok := s.chain(e)
	if !ok {
		return false
	}
	first, rest := links[0], links[1:]
	at := tests.Place{File: s.file.Path, Span: e.Span()}
	switch first.name {
	case callTest, callTodo, callArch:
		s.test(at, token.TextNone, first, rest, eval)
	case callIt:
		s.test(at, itPrefix, first, rest, eval)
	case callDescribe:
		s.describe(first, rest, eval)
	case callBeforeAll:
		s.hook(at, tests.BeforeAll, first)
	case callAfterAll:
		s.hook(at, tests.AfterAll, first)
	case callAfterEach:
		s.hook(at, tests.AfterEach, first)
	case callBeforeEach:
		s.hook(at, tests.BeforeEach, first)
		s.preset(s.blocks, rest, eval)
	case callCovers:
		s.preset(s.blocks, links, eval)
	case callDataset:
		s.dataset(at, first, eval)
	case callUses, callPest:
		s.use(at, first, rest, eval)
	default:
		return false
	}
	return true
}

func (s *script) test(at tests.Place, prefix string, first link, rest []link, eval *consteval.Evaluator) {
	description, known := s.text(first.args, 0, argDescription, eval)
	known = known && !slices.ContainsFunc(s.blocks, func(in block) bool { return in.unread })
	effects := s.effects(rest, eval)
	if first.name == callArch {
		effects = append([]effect{{kind: effectGroup, text: groupArch}}, effects...)
	}
	if !known {
		s.unread = append(s.unread, tests.Unread{Place: at, Part: tests.PartName})
		return
	}
	title := described(s.blocks, prefix+description)
	test := tests.Test{Name: MethodName(title), Place: at, Title: title, Kind: tests.KindCall}
	if slices.ContainsFunc(s.tests, func(had tests.Test) bool { return had.Name == test.Name }) {
		return
	}
	for _, before := range s.presets {
		if len(before.within) <= len(s.blocks) && slices.Equal(before.within, s.blocks[:len(before.within)]) {
			s.apply(&test, before.effects)
		}
	}
	s.apply(&test, effects)
	s.tests = append(s.tests, test)
}

func (s *script) apply(test *tests.Test, effects []effect) {
	for _, e := range effects {
		switch e.kind {
		case effectData:
			test.Data = append(test.Data, e.data)
		case effectNeed:
			test.Needs = append(test.Needs, tests.Need{Name: MethodName(described(s.blocks, e.text))})
		case effectGroup:
			if !slices.Contains(test.Groups, e.text) {
				test.Groups = append(test.Groups, e.text)
			}
		case effectNothing:
			test.CoversNothing = true
		}
	}
}

func (s *script) describe(first link, rest []link, eval *consteval.Evaluator) {
	description, known := s.text(first.args, 0, argDescription, eval)
	closure, ok := first.args.Find(secondArgument, argTests, s.file.Src)
	if !ok {
		return
	}
	s.made++
	s.blocks = append(s.blocks, block{description: description, body: closure.Span(), id: s.made, unread: !known})
	s.preset(s.blocks, rest, eval)
	inner := eval.Fork()
	switch closure.Kind() {
	case ast.KindClosure:
		s.within(ast.Narrow[ast.Closure](closure).Body().Node(), &inner)
	case ast.KindArrowFunction:
		s.expression(ast.Narrow[ast.ArrowFunction](closure).Body(), &inner)
	}
	s.blocks = s.blocks[:len(s.blocks)-1]
}

func (s *script) preset(within []block, links []link, eval *consteval.Evaluator) {
	if effects := s.effects(links, eval); len(effects) > 0 {
		s.presets = append(s.presets, preset{within: slices.Clone(within), effects: effects})
	}
}

func (s *script) hook(at tests.Place, kind tests.HookKind, first link) {
	if _, ok := first.args.Find(0, argClosure, s.file.Src); !ok {
		return
	}
	hook := tests.Hook{Place: at, Kind: kind}
	if len(s.blocks) > 0 {
		hook.Within = s.blocks[len(s.blocks)-1].body
	}
	s.hooks = append(s.hooks, hook)
}

func (s *script) dataset(at tests.Place, first link, eval *consteval.Evaluator) {
	called, ok := s.text(first.args, 0, argName, eval)
	if !ok {
		s.unread = append(s.unread, tests.Unread{Place: at, Part: tests.PartData})
		return
	}
	s.datasets = append(s.datasets, dataset{Place: at, name: called})
}

// effects reads the chain of a test. What it covers is said of the whole file, as Pest puts that
// on the class that it makes.
func (s *script) effects(links []link, eval *consteval.Evaluator) []effect {
	var out []effect
	for _, l := range links {
		at := tests.Place{File: s.file.Path, Span: l.at}
		switch l.name {
		case chainWith:
			for _, arg := range l.args.Args().All() {
				data := tests.Data{File: s.file.Path, Span: arg.Value().Span(), Kind: tests.DataList}
				value := eval.Eval(arg.Value())
				if called, ok := value.Text(); ok {
					data = tests.Data{Name: called, Kind: tests.DataShared}
				} else if value.Kind() == consteval.Unknown && !listed(arg.Value()) {
					s.unread = append(s.unread, tests.Unread{Place: at, Part: tests.PartData})
					continue
				}
				out = append(out, effect{kind: effectData, data: data})
			}
		case chainRepeat:
			out = append(out, effect{kind: effectData, data: tests.Data{Place: at, Kind: tests.DataList}})
		case chainDepends:
			for text := range s.texts(l, tests.PartNeed, eval) {
				out = append(out, effect{kind: effectNeed, text: text})
			}
		case chainGroup:
			for text := range s.texts(l, tests.PartGroup, eval) {
				out = append(out, effect{kind: effectGroup, text: text})
			}
		case chainCoversNone:
			out = append(out, effect{kind: effectNothing})
		case callCovers, chainCoversClass, chainCoversTrait, chainCoversCall:
			for text := range s.texts(l, tests.PartTarget, eval) {
				s.cover(l.name, lexer.TrimLeadingSeparator(text))
			}
		}
	}
	return out
}

// listed tells whether an expression gives sets of data by itself, whatever they are.
func listed(e ast.Expr) bool {
	return e.Kind() != ast.KindVariable && e.Kind() != ast.KindInterpolatedString && e.Kind() != ast.KindBinary
}

func (s *script) cover(call, name string) {
	target := tests.Named(s.cb, name, tests.Covers)
	switch call {
	case chainCoversClass:
		target.Kind = tests.TargetClass
	case chainCoversTrait:
		target.Kind = tests.TargetTrait
	case chainCoversCall:
		target.Kind = tests.TargetFunction
	}
	if !slices.Contains(s.targets, target) {
		s.targets = append(s.targets, target)
	}
}

func (s *script) text(args ast.ArgList, position int, name string, eval *consteval.Evaluator) (string, bool) {
	value, ok := args.Find(position, name, s.file.Src)
	if !ok {
		return token.TextNone, false
	}
	return eval.Eval(value).Text()
}

// texts gives the strings among the arguments of a call and in the arrays among them, and notes
// those that are not known.
func (s *script) texts(l link, part tests.Part, eval *consteval.Evaluator) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for _, arg := range l.args.Args().All() {
			value := eval.Eval(arg.Value())
			if text, ok := value.Text(); ok {
				if !yield(text) {
					return
				}
				continue
			}
			known := value.Kind() == consteval.Array && value.Complete()
			for _, item := range value.Items().All() {
				text, ok := item.Value.Text()
				if known = known && ok; ok && !yield(text) {
					return
				}
			}
			if !known {
				s.unread = append(s.unread, tests.Unread{File: s.file.Path, Span: arg.Span(), Part: part})
			}
		}
	}
}

var useHooks = map[string]tests.HookKind{
	callBeforeAll: tests.BeforeAll, callBeforeEach: tests.BeforeEach, callAfterEach: tests.AfterEach, callAfterAll: tests.AfterAll,
}

func (s *script) use(at tests.Place, first link, rest []link, eval *consteval.Evaluator) {
	dir, base := filepath.Split(s.file.Path)
	dir = filepath.Clean(dir)
	found := use{targets: []tests.Pattern{{Path: s.file.Path}}}
	if first.name == callPest && base == fileConfig {
		found.targets[0].Path = dir
	}
	for _, l := range append([]link{first}, rest...) {
		switch l.name {
		case callUses, chainUse, chainExtend, chainExtends:
			for class := range s.texts(l, tests.PartBase, eval) {
				found.classes = append(found.classes, lexer.TrimLeadingSeparator(class))
			}
		case chainGroup:
			found.groups = slices.Collect(s.texts(l, tests.PartGroup, eval))
		case chainIn:
			found.targets = nil
			for path := range s.texts(l, tests.PartBase, eval) {
				if !filepath.IsAbs(path) {
					path = filepath.Join(dir, path)
				}
				found.targets = append(found.targets, tests.Pattern{Path: filepath.Clean(path)})
			}
		default:
			kind, ok := useHooks[l.name]
			if _, given := l.args.Find(0, argHook, s.file.Src); ok && given {
				found.hooks = append(found.hooks, tests.Hook{Place: at, Kind: kind})
			}
		}
	}
	s.uses = append(s.uses, found)
}

func (d dataset) serves(file string) bool { return strings.HasPrefix(file, d.scope) }
