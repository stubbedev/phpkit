package symfony

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	configureMethod        = "configure"
	configureOptionsMethod = "configureOptions"
	defaultDefinition      = "getDefaultInputDefinition"
	addArgumentMethod      = "addArgument"
	addOptionMethod        = "addOption"
	setDefinitionMethod    = "setDefinition"
	addArgumentsMethod     = "addArguments"
	addOptionsMethod       = "addOptions"
	setArgumentsMethod     = "setArguments"
	setOptionsMethod       = "setOptions"
	dataClassKey           = "data_class"
	paramName              = "name"
	paramMode              = "mode"
	paramDefault           = "default"
	paramHandles           = "handles"
	paramMethod            = "method"
	optionPrefix           = "--"
	argumentModeAt         = 1
	argumentDefaultAt      = 3
	optionModeAt           = 2
	optionDefaultAt        = 4
	handlerHandlesAt       = 2
	handlerMethodAt        = 3
	attributeNameAt        = 1
	argumentWord           = "Argument"
	optionWord             = "Option"
	handlerWord            = "MessageHandler"
	wordSeparator          = '-'
	snakeSeparator         = '_'
)

var needles = [...]string{argumentWord, optionWord, dataClassKey, handlerWord, containerBuilder}

var definitionSetters = [...]string{setDefinitionMethod, addArgumentsMethod, addOptionsMethod, setArgumentsMethod, setOptionsMethod}

type inputShape struct {
	class     string
	modeAt    int
	defaultAt int
}

var inputShapes = [...]inputShape{
	InputArgument: {classInputArgument, argumentModeAt, argumentDefaultAt},
	InputOption:   {classInputOption, optionModeAt, optionDefaultAt},
}

type input struct {
	kind  InputKind
	name  string
	mode  mode
	value types.Type
}

type mode struct {
	given bool
	bits  int64
	flags []string
}

type definition struct {
	inputs   []input
	complete bool
}

type command struct {
	class      string
	definition definition
	attributed bool
}

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool {
	for _, needle := range needles {
		if bytes.Contains(src, []byte(needle)) {
			return true
		}
	}
	return false
}

func (app *App) readApplication(fsys fs.FS, autoload *composer.Autoload) error {
	f, err := phpfile.OpenClass(fsys, autoload, classApplication)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		m, ok := ast.As[ast.Method](n)
		if !ok {
			return true
		}
		if strings.EqualFold(m.Name().Span().Text(f.Src), defaultDefinition) {
			app.defaults = readInputs(f, app.arena, m.Body().Node())
		}
		return false
	})
	return f.Close()
}

// scan takes what one file tells.
// find gives what a file tells of an application whose container is not compiled.
func find(f *phpfile.File, arena *types.Arena) *findings {
	found := &findings{arena: arena}
	if buildsContainer(f) {
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			if call, ok := ast.As[ast.MethodCall](n); ok {
				found.builds(f, call)
			}
			return true
		})
	}
	found.classes(f)
	return found
}

// findCompiled gives what a file tells next to the compiled container, which has the services.
func findCompiled(f *phpfile.File, arena *types.Arena) *findings {
	found := &findings{arena: arena}
	found.classes(f)
	return found
}

func (found *findings) classes(f *phpfile.File) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok {
			found.classDecl(f, class, n, decl)
		}
		return true
	})
}

// buildsContainer tells whether code works with the builder of the container, whose definitions have arguments as those of
// commands do.
func buildsContainer(f *phpfile.File) bool { return strings.Contains(f.Src, containerBuilder) }

func (found *findings) classDecl(f *phpfile.File, class string, n ast.Node, decl symbols.ClassDecl) {
	if c, ok := ast.As[ast.ClassDecl](n); ok {
		found.handlerAttrs(f, class, c.Attrs(), token.TextNone)
	}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok {
			continue
		}
		name := m.Name().Span().Text(f.Src)
		found.handlerAttrs(f, class, m.Attrs(), name)
		if m.Body().IsNil() {
			continue
		}
		switch {
		case strings.EqualFold(name, token.TextInvoke):
			if d := attributedInputs(f, found.arena, m.Params()); len(d.inputs) > 0 {
				found.commands = append(found.commands, command{class: class, definition: d, attributed: true})
			}
		case strings.EqualFold(name, configureOptionsMethod):
			if data, ok := dataClass(f, m.Body().Node()); ok {
				found.forms = append(found.forms, Form{Class: class, Data: strings.Clone(data)})
			}
		default:
			configures := strings.EqualFold(name, configureMethod)
			if !configures && buildsContainer(f) {
				continue
			}
			if d := readInputs(f, found.arena, m.Body().Node()); configures || len(d.inputs) > 0 || !d.complete {
				found.commands = append(found.commands, command{class: class, definition: d})
			}
		}
	}
}

func readInputs(f *phpfile.File, dst *types.Arena, body ast.Node) definition {
	d := definition{complete: true}
	add := func(kind InputKind, list ast.ArgList) {
		in, ok := readInput(f, dst, kind, list)
		if !ok {
			d.complete = false
			return
		}
		d.inputs = append(d.inputs, in)
	}
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			switch {
			case f.Is(call.Name(), addArgumentMethod):
				add(InputArgument, call.Args())
			case f.Is(call.Name(), addOptionMethod):
				add(InputOption, call.Args())
			case setsDefinition(f, call):
				d.complete = d.complete && literalDefinition(call.Args())
			}
		case ast.KindNew:
			created := ast.Narrow[ast.New](n)
			class := f.ClassName(created.Class())
			for kind, shape := range inputShapes {
				if strings.EqualFold(class, shape.class) {
					add(InputKind(kind), created.Args())
				}
			}
		}
		return true
	})
	return d
}

func setsDefinition(f *phpfile.File, call ast.MethodCall) bool {
	for _, name := range definitionSetters {
		if f.Is(call.Name(), name) {
			return true
		}
	}
	return false
}

func literalDefinition(list ast.ArgList) bool {
	for _, a := range list.Args().All() {
		switch a.Value().Kind() {
		case ast.KindNew, ast.KindArray:
			return !a.Unpack()
		}
		return false
	}
	return false
}

func readInput(f *phpfile.File, dst *types.Arena, kind InputKind, list ast.ArgList) (input, bool) {
	shape := inputShapes[kind]
	nameArg, ok := list.Find(0, paramName, f.Src)
	if !ok {
		return input{}, false
	}
	name, ok := f.Literal(nameArg)
	if !ok {
		return input{}, false
	}
	in := input{kind: kind, name: strings.Clone(strings.TrimPrefix(name, optionPrefix))}
	if x, ok := list.Find(shape.modeAt, paramMode, f.Src); ok {
		in.mode = parseMode(f, x, shape.class)
	}
	in.value = dst.Null()
	if x, ok := list.Find(shape.defaultAt, paramDefault, f.Src); ok {
		v, known := f.Eval(x)
		if !known {
			in.value = types.Type{}
			return in, true
		}
		in.value = constant(dst, v)
	}
	return in, true
}

func parseMode(f *phpfile.File, x ast.Expr, class string) mode {
	m := mode{given: true}
	if v, ok := f.Eval(x); ok && v.Kind() == consteval.Null {
		return mode{}
	}
	if !collectMode(f, x, class, &m) {
		return mode{}
	}
	return m
}

func collectMode(f *phpfile.File, x ast.Expr, class string, m *mode) bool {
	switch x.Kind() {
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](x)
		return b.Op() == token.BitwiseOr && collectMode(f, b.Left(), class, m) && collectMode(f, b.Right(), class, m)
	case ast.KindClassConstFetch:
		fetch := ast.Narrow[ast.ClassConstFetch](x)
		id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
		owner := f.ClassName(fetch.Class())
		if !ok || !strings.EqualFold(owner, class) && !strings.EqualFold(owner, token.TextSelf) && !strings.EqualFold(owner, token.TextStatic) {
			return false
		}
		m.flags = append(m.flags, strings.Clone(id.Span().Text(f.Src)))
		return true
	}
	v, ok := f.Eval(x)
	n, isInt := v.Int()
	if !ok || !isInt {
		return false
	}
	m.bits |= n
	return true
}

func dataClass(f *phpfile.File, body ast.Node) (string, bool) {
	found, ok := token.TextNone, false
	ast.Walk(body, func(n ast.Node) bool {
		item, isItem := ast.As[ast.ArrayItem](n)
		if !isItem || ok {
			return !ok
		}
		if key, keyed := f.Literal(item.Key()); keyed && key == dataClassKey {
			found, ok = f.Literal(item.Value())
		}
		return !ok
	})
	return found, ok
}

func (found *findings) handlerAttrs(f *phpfile.File, class string, groups ast.Nodes[ast.AttributeGroup], method string) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			r, ok := f.Names.Lookup(a.Name().ID())
			if !ok || !strings.EqualFold(r.Name, classAsMessageHandler) {
				continue
			}
			h := Handler{Class: class, Method: strings.Clone(method)}
			if x, ok := a.Args().Find(handlerHandlesAt, paramHandles, f.Src); ok {
				handles, _ := f.Literal(x)
				h.Message = strings.Clone(handles)
			}
			if x, ok := a.Args().Find(handlerMethodAt, paramMethod, f.Src); ok && method == token.TextNone {
				name, _ := f.Literal(x)
				h.Method = strings.Clone(name)
			}
			found.handlers = append(found.handlers, h)
		}
	}
}

func attributedInputs(f *phpfile.File, dst *types.Arena, params ast.Nodes[ast.Param]) definition {
	d := definition{complete: true}
	for _, p := range params.All() {
		for _, g := range p.Attrs().All() {
			for _, a := range g.Attrs().All() {
				r, ok := f.Names.Lookup(a.Name().ID())
				if !ok {
					continue
				}
				var kind InputKind
				switch {
				case strings.EqualFold(r.Name, classArgument):
					kind = InputArgument
				case strings.EqualFold(r.Name, classOption):
					kind = InputOption
				default:
					continue
				}
				in, ok := attributedInput(f, dst, kind, p, a)
				d.inputs = append(d.inputs, in)
				d.complete = d.complete && ok
			}
		}
	}
	return d
}

func attributedInput(f *phpfile.File, dst *types.Arena, kind InputKind, p ast.Param, a ast.Attribute) (input, bool) {
	in := input{kind: kind, mode: mode{given: true}, value: dst.Null()}
	named := true
	if x, ok := a.Args().Find(attributeNameAt, paramName, f.Src); ok {
		name, literal := f.Literal(x)
		in.name, named = strings.Clone(name), literal
	}
	if in.name == token.TextNone {
		in.name = kebab(f.Variable(p.Var()))
	}
	if !p.Default().IsNil() {
		v, ok := f.Eval(p.Default())
		in.value = types.Type{}
		if ok {
			in.value = constant(dst, v)
		}
	}
	typeName, nullable := paramType(f, p.Type())
	array := p.Variadic() || strings.EqualFold(typeName, token.TextArray)
	if kind == InputArgument {
		in.mode.flags = append(in.mode.flags, flagRequired)
		if !p.Default().IsNil() || nullable || p.Variadic() {
			in.mode.flags[0] = flagOptional
		}
		if array {
			in.mode.flags = append(in.mode.flags, flagIsArray)
		}
		return in, named
	}
	switch {
	case strings.EqualFold(typeName, token.TextBool):
		in.mode.flags = append(in.mode.flags, flagValueNone)
		if !in.value.IsNil() && in.value.Kind() != types.KindFalse {
			in.mode.flags = append(in.mode.flags, flagNegatable)
		}
	case array:
		in.mode.flags = append(in.mode.flags, flagValueRequired, flagValueIsArray)
	default:
		in.mode.flags = append(in.mode.flags, flagValueRequired)
	}
	return in, named
}

func paramType(f *phpfile.File, t ast.Type) (string, bool) {
	nullable := false
	if n, ok := ast.As[ast.NullableType](t); ok {
		t, nullable = n.Inner(), true
	}
	named, ok := ast.As[ast.NamedType](t)
	if !ok {
		return token.TextNone, nullable
	}
	return named.Name().Span().Text(f.Src), nullable
}

func kebab(name string) string {
	b := make([]byte, 0, len(name)+len(name)/2)
	for i := range len(name) {
		c := name[i]
		switch {
		case c == snakeSeparator:
			c = wordSeparator
		case token.IsUpperASCII(c):
			if i > 0 && (token.IsLowerASCII(name[i-1]) || token.IsUpperASCII(name[i-1]) && i+1 < len(name) && token.IsLowerASCII(name[i+1])) {
				b = append(b, wordSeparator)
			}
			c = token.LowerASCII(c)
		}
		b = append(b, c)
	}
	return string(b)
}
