package twig

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	classFilter            = `Twig\TwigFilter`
	classFunction          = `Twig\TwigFunction`
	classTest              = `Twig\TwigTest`
	classFilterAttribute   = `Twig\Attribute\AsTwigFilter`
	classFunctionAttribute = `Twig\Attribute\AsTwigFunction`
	classTestAttribute     = `Twig\Attribute\AsTwigTest`
	classEnvironment       = `Twig\Environment`
	classMarkup            = `Twig\Markup`
	classBlock             = `Twig\Node\Expression\BlockReferenceExpression`
	classOperator          = `Twig\ExpressionParser\Infix\BinaryOperatorExpressionParser`

	paramName          = "name"
	paramCallable      = "callable"
	paramOptions       = "options"
	paramNodeClass     = "nodeClass"
	paramPrecedence    = "precedence"
	paramAssociativity = "associativity"
	caseRight          = "Right"

	callableAt      = 1
	optionsAt       = 2
	operatorNameAt  = 1
	precedenceAt    = 2
	associativityAt = 3
	callablePair    = 2

	optionParser      = "parser_callable"
	optionCharset     = "needs_charset"
	optionEnvironment = "needs_environment"
	optionContext     = "needs_context"
	optionIsSandboxed = "needs_is_sandboxed"
	paramCharset      = "needsCharset"
	paramEnvironment  = "needsEnvironment"
	paramContext      = "needsContext"
	paramIsSandboxed  = "needsIsSandboxed"

	wildcard = "*"
	joint    = "_"
)

type kind struct {
	class, attribute string
	use              token.Kind
}

// kinds are the classes that a callable is registered by.
var kinds = [...]kind{
	{classFilter, classFilterAttribute, token.TemplateFilter},
	{classFunction, classFunctionAttribute, token.TemplateFunction},
	{classTest, classTestAttribute, token.TemplateTest},
}

// need is something of its own that Twig passes first, in this order.
type need uint8

const (
	needCharset need = iota
	needEnvironment
	needContext
	needIsSandboxed
	numNeeds
)

// needNames are the option of the constructor and the parameter of the attribute that ask for it.
var needNames = [numNeeds]struct{ option, param string }{
	needCharset:     {optionCharset, paramCharset},
	needEnvironment: {optionEnvironment, paramEnvironment},
	needContext:     {optionContext, paramContext},
	needIsSandboxed: {optionIsSandboxed, paramIsSandboxed},
}

// registered is a callable that an extension adds.
type registered struct {
	use token.Kind
	// name may have wildcards, whose text is passed after the needs.
	name    string
	callee  analyzer.Callee
	needs   [numNeeds]bool
	returns types.Type
}

// match gives the texts that the wildcards of the name stand for.
func (r registered) match(name string) ([]string, bool) {
	parts := strings.Split(r.name, wildcard)
	rest, ok := strings.CutPrefix(name, parts[0])
	if !ok {
		return nil, false
	}
	var texts []string
	for i, part := range parts[1:] {
		at := strings.Index(rest, part)
		if i == len(parts)-2 {
			at = len(rest) - len(part)
			ok = strings.HasSuffix(rest, part)
		}
		if at <= 0 || !ok {
			return nil, false
		}
		texts, rest = append(texts, rest[:at]), rest[at+len(part):]
	}
	return texts, rest == token.TextNone
}

// scanner reads what one file registers.
type scanner struct {
	f     *phpfile.File
	found *findings
}

func (app *App) scan(f *phpfile.File) phpfile.Sum {
	app.reading.Reset()
	found := &findings{arena: app.reading}
	scanner{f, found}.walk(f.Tree.Program().Node(), token.TextNone)
	app.take(found)
	return found.sum
}

func (r scanner) walk(root ast.Node, class string) {
	ast.Walk(root, func(n ast.Node) bool {
		if decl, ok := symbols.ClassDeclOf(n); ok && n.ID() != root.ID() {
			inner, _ := r.f.Declared(decl)
			r.declared(inner, decl)
			r.loads(decl)
			r.globals(decl, n)
			r.walk(n, inner)
			return false
		}
		if created, ok := ast.As[ast.New](n); ok {
			r.created(created, class, root)
		}
		if call, ok := ast.As[ast.MethodCall](n); ok {
			r.pathAdded(call)
			r.configures(call)
			r.globalAdded(call, root)
		}
		return true
	})
}

func (r scanner) created(n ast.New, class string, in ast.Node) {
	of, args := r.f.ClassName(n.Class()), n.Args()
	switch {
	case strings.EqualFold(of, classOperator):
		r.operator(args)
		return
	case strings.EqualFold(of, classFilesystemLoader):
		r.loader(args)
		return
	case strings.EqualFold(of, classArrayLoader):
		r.found.elsewhere = true
		return
	}
	for _, kind := range kinds {
		if !strings.EqualFold(of, kind.class) {
			continue
		}
		x, given := args.Find(0, paramName, r.f.Src)
		if !given {
			return
		}
		name, known := r.f.Literal(x)
		if !known {
			return
		}
		one := registered{use: kind.use, name: strings.Clone(name)}
		if x, given := args.Find(callableAt, paramCallable, r.f.Src); given {
			r.callable(&one, x, class)
		}
		if x, given := args.Find(optionsAt, paramOptions, r.f.Src); given {
			if options, ok := ast.As[ast.Array](x); ok {
				for i, names := range needNames {
					one.needs[i], _ = r.f.BoolItem(options, names.option)
				}
				if parser, given := r.f.Item(options, optionParser); given && kind.use == token.TemplateFunction && r.parsesBlock(parser, class, in) {
					one.callee = analyzer.Callee{Name: namespaceFunction + functionBlock}
					r.found.blocks = append(r.found.blocks, one.name)
				}
			}
		}
		r.found.callables = append(r.found.callables, one)
	}
}

// parsesBlock tells whether the method that reads the calls of a function makes the node of Twig that
// gives a block.
func (r scanner) parsesBlock(parser ast.Expr, class string, in ast.Node) (does bool) {
	var by registered
	r.callable(&by, parser, class)
	if by.callee.Name == token.TextNone || by.callee.Class != class {
		return false
	}
	ast.Walk(in, func(n ast.Node) bool {
		if m, ok := ast.As[ast.Method](n); ok {
			return strings.EqualFold(m.Name().Span().Text(r.f.Src), by.callee.Name)
		}
		if made, ok := ast.As[ast.New](n); ok && strings.EqualFold(r.f.ClassName(made.Class()), classBlock) {
			does = true
		}
		return !does
	})
	return does
}

// callable reads which function or method a callable is of.
func (r scanner) callable(to *registered, x ast.Expr, class string) {
	switch x.Kind() {
	case ast.KindArray:
		items := ast.Narrow[ast.Array](x).Items()
		if items.Len() != callablePair {
			return
		}
		method, known := r.f.Literal(items.At(1).Value())
		if of := r.classOf(items.At(0).Value(), class); known && of != token.TextNone {
			to.callee = analyzer.Callee{Class: of, Name: strings.Clone(method)}
		}
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](x)
		if name := r.f.Identifier(call.Name()); firstClass(call.Args()) && r.f.IsThis(call.Object()) && class != token.TextNone && name != token.TextNone {
			to.callee = analyzer.Callee{Class: class, Name: strings.Clone(name)}
		}
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](x)
		name, of := r.f.Identifier(call.Name()), r.within(call.Class(), class)
		if firstClass(call.Args()) && of != token.TextNone && name != token.TextNone {
			to.callee = analyzer.Callee{Class: of, Name: strings.Clone(name)}
		}
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		if fetch, ok := ast.As[ast.ConstFetch](call.Callee()); ok && firstClass(call.Args()) {
			to.callee = analyzer.Callee{Name: strings.Clone(r.f.Function(fetch))}
		}
	case ast.KindClosure:
		to.returns = r.native(ast.Narrow[ast.Closure](x).ReturnType())
	case ast.KindArrowFunction:
		to.returns = r.native(ast.Narrow[ast.ArrowFunction](x).ReturnType())
	default:
		if text, known := r.f.Literal(x); known {
			if of, method, ok := strings.Cut(text, token.TextDoubleColon); ok {
				to.callee = analyzer.Callee{Class: strings.Clone(of), Name: strings.Clone(method)}
			} else {
				to.callee = analyzer.Callee{Name: strings.Clone(text)}
			}
		}
	}
}

func firstClass(args ast.ArgList) bool { return args.RestPlaceholder() && args.Args().Len() == 0 }

func (r scanner) native(t ast.Type) types.Type {
	if t.IsNil() {
		return types.Type{}
	}
	of, ok := codex.NativeType(r.found.arena, t, codex.Source{Text: r.f.Src, Names: r.f.Names})
	if !ok {
		return types.Type{}
	}
	return of
}

// classOf gives the class that the first part of a callable is of.
func (r scanner) classOf(x ast.Expr, class string) string {
	if r.f.IsThis(x) {
		return class
	}
	if fetch, ok := ast.As[ast.ClassConstFetch](x); ok && r.f.Is(fetch.Name(), token.TextClass) {
		return r.within(fetch.Class(), class)
	}
	name, _ := r.f.Literal(x)
	return strings.Clone(name)
}

// within gives the class that a name stands for in the code of another.
func (r scanner) within(name ast.Expr, class string) string {
	if token.IsClassFetchWord(name.Span().Text(r.f.Src)) {
		return class
	}
	return strings.Clone(r.f.ClassName(name))
}

func (r scanner) operator(args ast.ArgList) {
	x, given := args.Find(operatorNameAt, paramName, r.f.Src)
	if !given {
		return
	}
	text, known := r.f.Literal(x)
	if x, given = args.Find(precedenceAt, paramPrecedence, r.f.Src); !given || !known {
		return
	}
	v, known := r.f.Eval(x)
	precedence, whole := v.Int()
	if !known || !whole {
		return
	}
	one := syntax.Operator{Text: strings.Clone(text), Precedence: int(precedence)}
	if x, given := args.Find(0, paramNodeClass, r.f.Src); given {
		one.Class = r.classOf(x, token.TextNone)
	}
	if x, given := args.Find(associativityAt, paramAssociativity, r.f.Src); given {
		fetch, ok := ast.As[ast.ClassConstFetch](x)
		one.Right = ok && r.f.Is(fetch.Name(), caseRight)
	}
	r.found.operators = append(r.found.operators, one)
}

// declared reads the attributes of the methods of a class, and whether it is a bundle.
func (r scanner) declared(class string, decl symbols.ClassDecl) {
	if class == token.TextNone {
		return
	}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok {
			continue
		}
		for _, group := range m.Attrs().All() {
			for _, a := range group.Attrs().All() {
				r.attribute(class, m, a)
			}
		}
	}
	r.tag(decl)
	r.component(class, decl)
	if one, ok := extendingOf(r.f, decl); ok || decl.Kind == symbols.Class && decl.Parent.IsNil() {
		r.found.extending = append(r.found.extending, extendingClass{strings.Clone(class), one})
	}
}

func (r scanner) attribute(class string, m ast.Method, a ast.Attribute) {
	of, ok := r.f.Names.Lookup(a.Name().ID())
	if !ok {
		return
	}
	at := slices.IndexFunc(kinds[:], func(k kind) bool { return strings.EqualFold(k.attribute, of.Name) })
	if at < 0 {
		return
	}
	x, given := a.Args().Find(0, paramName, r.f.Src)
	if !given {
		return
	}
	name, known := r.f.Literal(x)
	if !known {
		return
	}
	one := registered{use: kinds[at].use, name: strings.Clone(name), callee: analyzer.Callee{Class: strings.Clone(class), Name: strings.Clone(m.Name().Span().Text(r.f.Src))}}
	for i, names := range needNames {
		if x, given := a.Args().Find(i+1, names.param, r.f.Src); given {
			v, _ := r.f.Eval(x)
			one.needs[i], _ = v.Bool()
		} else if need(i) == needEnvironment && m.Params().Len() > 0 {
			first, _ := r.f.TypeName(m.Params().At(0).Type())
			one.needs[i] = strings.EqualFold(first, classEnvironment)
		}
	}
	r.found.callables = append(r.found.callables, one)
}
