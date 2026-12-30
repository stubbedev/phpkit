package behat

import (
	"fmt"
	"iter"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	classConfig  = `behat\config\config`
	classProfile = `behat\config\profile`
	classSuite   = `behat\config\suite`

	callImport        = "import"
	callWithProfile   = "withprofile"
	callWithPreferred = "withpreferredprofile"
	callWithSuite     = "withsuite"
	callWithPaths     = "withpaths"

	errRunning = "only running it tells what line %d says"
)

// object is one of Behat's own, which its methods change and give back.
type object struct {
	class   string
	config  config
	profile profile
	suite   suite
}

// builder follows the code of a behat.php from one statement to the next.
type builder struct {
	src   string
	names *names.Table
	eval  consteval.Evaluator
	held  map[string]*object
	// unread is the first place that only running the code tells what it says.
	unread ast.Span
}

func (r Runner) parsePHP(path, src string) (config, error) {
	tree, err := parser.Parse(src, r.project.Version)
	if err != nil {
		return config{}, err
	}
	resolved := names.Resolve(tree, src)
	options := consteval.Options{File: consteval.StringValue(path), IndexRule: consteval.IndexRuleFor(r.project.Version)}
	b := builder{src: src, names: resolved, eval: consteval.New(src, resolved, options), held: map[string]*object{}}
	for statement := range tree.Program().TopLevel() {
		switch statement.Kind() {
		case ast.KindExprStmt:
			if _, ok := b.object(ast.Narrow[ast.ExprStmt](statement).Expr()); !ok {
				b.eval.Exec(statement)
			}
		case ast.KindReturn:
			made, ok := b.object(ast.Narrow[ast.Return](statement).Value())
			if ok && made.class == classConfig && b.unread == (ast.Span{}) {
				return made.config, nil
			}
			b.miss(statement.Span())
		case ast.KindUse, ast.KindDeclare, ast.KindNop, ast.KindNamespace:
		default:
			b.miss(statement.Span())
		}
	}
	b.miss(tree.Program().Span())
	line, _ := ast.NewLines(src).Position(b.unread.Start)
	return config{}, fmt.Errorf(errRunning, line+1)
}

func (b *builder) miss(at ast.Span) {
	if b.unread == (ast.Span{}) {
		b.unread = at
	}
}

// object gives what an expression makes of Behat's classes, and false when it is about others.
func (b *builder) object(e ast.Expr) (*object, bool) {
	switch e.Kind() {
	case ast.KindVariable:
		held, ok := b.held[e.Span().Text(b.src)]
		return held, ok
	case ast.KindAssign:
		assign := ast.Narrow[ast.Assign](e)
		made, ok := b.object(assign.Value())
		if ok {
			b.held[assign.Target().Span().Text(b.src)] = made
		}
		return made, ok
	case ast.KindNew:
		return b.made(ast.Narrow[ast.New](e))
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](e)
		on, ok := b.object(call.Object())
		if ok {
			b.call(on, token.ToLowerASCII(ast.MethodName(b.src, e)), call.Args().Args())
		}
		return on, ok
	}
	return nil, false
}

func (b *builder) made(e ast.New) (*object, bool) {
	class, ok := codex.ClassOf(e.Class(), codex.Source{Text: b.src, Names: b.names})
	if !ok {
		return nil, false
	}
	out := &object{class: token.ToLowerASCII(class.Name)}
	args := e.Args().Args()
	switch out.class {
	case classConfig:
		if args.Len() > 0 {
			b.config(&out.config, args.At(0))
		}
	case classProfile, classSuite:
		if args.Len() == 0 {
			b.miss(e.Span())
			return out, true
		}
		named := b.text(args.At(0))
		out.profile.name, out.suite.name = named, named
		if args.Len() == 1 {
			break
		}
		settings, known := b.value(args.At(1))
		if known && out.class == classSuite {
			out.suite.paths = b.paths(settings, args.At(1))
		} else if known {
			out.profile.suites = b.suites(settings, args.At(1))
		}
	default:
		return nil, false
	}
	return out, true
}

func (b *builder) call(on *object, method string, args ast.Nodes[ast.Arg]) {
	for _, arg := range args.All() {
		switch method {
		case callImport:
			if from, ok := b.value(arg); ok {
				on.config.imports = append(on.config.imports, b.texts(from, arg)...)
			}
		case callWithPreferred:
			on.config.preferred = b.text(arg)
		case callWithPaths:
			on.suite.paths = append(on.suite.paths, b.text(arg))
		case callWithProfile:
			if given, ok := b.object(arg.Value()); ok {
				on.config.profiles = append(on.config.profiles, given.profile)
			} else {
				b.miss(arg.Span())
			}
		case callWithSuite:
			if given, ok := b.object(arg.Value()); ok {
				on.profile.suites = append(on.profile.suites, given.suite)
			} else {
				b.miss(arg.Span())
			}
		}
	}
}

func (b *builder) value(arg ast.Arg) (consteval.Value, bool) {
	value := b.eval.Eval(arg.Value())
	if arg.Unpack() || !value.Known() {
		b.miss(arg.Span())
		return value, false
	}
	return value, true
}

func (b *builder) text(arg ast.Arg) string {
	value, _ := b.value(arg)
	text, ok := value.Text()
	if !ok {
		b.miss(arg.Span())
	}
	return text
}

func (b *builder) texts(from consteval.Value, at ast.Arg) []string {
	if text, ok := from.Text(); ok {
		return []string{text}
	}
	var out []string
	for _, item := range from.Items().All() {
		text, ok := item.Value.Text()
		if !ok {
			b.miss(at.Span())
		}
		out = append(out, text)
	}
	return out
}

func (b *builder) config(into *config, arg ast.Arg) {
	settings, _ := b.value(arg)
	for key, value := range entries(settings) {
		switch key {
		case keyImports:
			into.imports = b.texts(value, arg)
		case keyPreferred:
			into.preferred, _ = value.Text()
		default:
			into.profiles = append(into.profiles, profile{name: key, suites: b.suites(value, arg)})
		}
	}
}

func (b *builder) suites(settings consteval.Value, at ast.Arg) []suite {
	var out []suite
	given, _ := settings.Lookup(keySuites)
	for name, value := range entries(given) {
		out = append(out, suite{name: name, paths: b.paths(value, at)})
	}
	return out
}

func (b *builder) paths(settings consteval.Value, at ast.Arg) []string {
	given, _ := settings.Lookup(keyPaths)
	return b.texts(given, at)
}

func entries(v consteval.Value) iter.Seq2[string, consteval.Value] {
	return func(yield func(string, consteval.Value) bool) {
		for _, item := range v.Items().All() {
			key, _ := item.Key.StringCast()
			if !yield(key, item.Value) {
				return
			}
		}
	}
}
