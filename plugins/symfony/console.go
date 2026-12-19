package symfony

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getArgumentMethod = "getArgument"
	getOptionMethod   = "getOption"
	interactMethod    = "interact"
	initializeMethod  = "initialize"
	flagRequired      = "REQUIRED"
	flagOptional      = "OPTIONAL"
	flagIsArray       = "IS_ARRAY"
	flagValueNone     = "VALUE_NONE"
	flagValueRequired = "VALUE_REQUIRED"
	flagValueOptional = "VALUE_OPTIONAL"
	flagValueIsArray  = "VALUE_IS_ARRAY"
	flagNegatable     = "VALUE_NEGATABLE"

	codeUndefinedArgument = "symfony-undefined-argument"
	codeUndefinedOption   = "symfony-undefined-option"
	idArgumentNotFound    = "symfonyConsole.argumentNotFound"
	idOptionNotFound      = "symfonyConsole.optionNotFound"
	msgUndefinedArgument  = `command %s does not define argument "%s"`
	msgUndefinedOption    = `command %s does not define option "%s"`
)

var undefinedInputs = [...]analyzer.Code{
	argumentInput: analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUndefinedArgument, Format: msgUndefinedArgument, PHPStan: idArgumentNotFound}),
	optionInput:   analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUndefinedOption, Format: msgUndefinedOption, PHPStan: idOptionNotFound}),
}

var implicitModes = [...]string{argumentInput: flagOptional, optionInput: flagValueNone}

type consoleInput struct {
	typ   types.Type
	early bool
}

type console struct {
	inputs   [len(inputShapes)]map[string]consoleInput
	complete bool
}

var inputGetters = [...][]analyzer.Callee{
	argumentInput: {{Class: classInput, Name: getArgumentMethod}},
	optionInput:   {{Class: classInput, Name: getOptionMethod}},
}

func (r *resolver) consoleReturns() []extension.Return {
	out := make([]extension.Return, len(inputGetters))
	for kind, on := range inputGetters {
		out[kind] = extension.Return{On: on, Of: r.consoleInput(inputKind(kind))}
	}
	return out
}

func (r *resolver) consoleChecks() []extension.Check {
	out := make([]extension.Check, len(inputGetters))
	for kind, on := range inputGetters {
		out[kind] = extension.Check{On: on, Run: r.checkInput(inputKind(kind))}
	}
	return out
}

func (r *resolver) inputOf(c analyzer.Call) (*console, int, bool) {
	cmd, ok := r.consoleOf(c.Caller.Class)
	if !ok {
		return nil, 0, false
	}
	i, ok := extension.Argument(c, 0, paramName)
	if !ok || c.Args[i].Kind() != types.KindStringLit {
		return nil, 0, false
	}
	return cmd, i, true
}

func (r *resolver) checkInput(kind inputKind) func(analyzer.Call) {
	return func(c analyzer.Call) {
		cmd, i, ok := r.inputOf(c)
		if !ok || !cmd.complete {
			return
		}
		if name := c.Args[i].Literal(); !cmd.defines(kind, name) {
			c.Report(undefinedInputs[kind], i, c.Caller.Class, name)
		}
	}
}

func (cmd *console) defines(kind inputKind, name string) bool {
	_, ok := cmd.inputs[kind][name]
	return ok
}

func (r *resolver) consoleInput(kind inputKind) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		cmd, i, ok := r.inputOf(c)
		if !ok {
			return types.Type{}, false
		}
		in := cmd.inputs[kind][c.Args[i].Literal()]
		if in.typ.IsNil() {
			return types.Type{}, false
		}
		t := c.Arena.Import(in.typ)
		if in.early && (strings.EqualFold(c.Caller.Name, interactMethod) || strings.EqualFold(c.Caller.Name, initializeMethod)) {
			return c.Arena.Union(t, c.Arena.Null()), true
		}
		return t, true
	}
}

func commandIndex(commands []command) map[string][]int {
	index := make(map[string][]int, len(commands))
	for i, cmd := range commands {
		key := token.ToLowerASCII(cmd.class)
		index[key] = append(index[key], i)
	}
	return index
}

func (r *resolver) consoleOf(class string) (*console, bool) {
	if class == token.TextNone {
		return nil, false
	}
	if cmd, ok := r.consoles[string(r.lowered(class))]; ok {
		return cmd, cmd != nil
	}
	var cmd *console
	if k, ok := r.cb.Class(class); ok {
		cmd = r.console(k)
	}
	r.consoles[token.ToLowerASCII(class)] = cmd
	return cmd, cmd != nil
}

func (r *resolver) console(k codex.Class) *console {
	command := k.Extends(classCommand)
	cmd := &console{complete: r.app.defaults.complete && len(r.app.defaults.inputs) > 0}
	for kind := range cmd.inputs {
		cmd.inputs[kind] = map[string]consoleInput{}
	}
	found := command
	for decl := range extension.Declarations(k) {
		if strings.EqualFold(decl.Name(), classCommand) {
			continue
		}
		configured := false
		for _, at := range r.commands[string(r.lowered(decl.Name()))] {
			def := r.app.commands[at]
			if !def.attributed && !command {
				continue
			}
			found, configured = true, configured || !def.attributed
			cmd.complete = cmd.complete && def.definition.complete
			r.define(cmd, def.definition.inputs)
		}
		if !configured && command && declaresConfigure(decl) {
			cmd.complete = false
		}
	}
	if !found {
		return nil
	}
	r.define(cmd, r.app.defaults.inputs)
	return cmd
}

func declaresConfigure(decl codex.ClassLike) bool {
	for m := range decl.Members() {
		if m.Kind() == symbols.Method && strings.EqualFold(m.Name(), configureMethod) {
			return true
		}
	}
	return false
}

func (r *resolver) define(cmd *console, inputs []input) {
	for _, in := range inputs {
		if _, seen := cmd.inputs[in.kind][in.name]; seen {
			continue
		}
		f, ok := r.modeOf(in)
		early := ok && in.kind == argumentInput && f.has(flagRequired) && !f.has(flagIsArray)
		cmd.inputs[in.kind][in.name] = consoleInput{typ: r.inputType(in), early: early}
	}
}

type flags struct {
	r     *resolver
	class string
	bits  int64
}

func (r *resolver) modeOf(in input) (flags, bool) {
	f := flags{r: r, class: inputShapes[in.kind].class, bits: in.mode.bits}
	names := in.mode.flags
	if !in.mode.given {
		names = implicitModes[in.kind : in.kind+1]
	}
	for _, name := range names {
		v, ok := r.intConstant(f.class, name)
		if !ok {
			return f, false
		}
		f.bits |= v
	}
	return f, true
}

func (f flags) has(name string) bool {
	v, ok := f.r.intConstant(f.class, name)
	return ok && f.bits&v != 0
}

func (r *resolver) inputType(in input) types.Type {
	f, ok := r.modeOf(in)
	if !ok || in.value.IsNil() {
		return types.Type{}
	}
	value := r.arena.Import(in.value)
	if in.kind == argumentInput {
		return r.argumentType(f, value)
	}
	return r.optionType(f, value)
}

func (r *resolver) argumentType(f flags, value types.Type) types.Type {
	dst := r.arena
	required := f.has(flagRequired)
	if f.has(flagIsArray) {
		t := dst.List(dst.String(0), types.MaybeEmpty)
		if required || value.Kind() == types.KindNull || emptyArray(value) {
			return t
		}
		return dst.Union(t, value)
	}
	if required {
		return dst.String(0)
	}
	return dst.Union(dst.String(0), value)
}

func (r *resolver) optionType(f flags, value types.Type) types.Type {
	dst := r.arena
	if !f.has(flagValueRequired) && !f.has(flagValueOptional) {
		if f.has(flagNegatable) {
			return dst.Union(dst.Bool(), dst.Null())
		}
		return dst.Bool()
	}
	array := f.has(flagValueIsArray)
	t := dst.Union(dst.String(0), dst.Null())
	if f.has(flagValueRequired) && (array || value.Kind() != types.KindNull) {
		t = dst.String(0)
	}
	if !array {
		return dst.Union(t, value)
	}
	if f.has(flagValueOptional) {
		return dst.List(t, types.MaybeEmpty)
	}
	return dst.List(dst.String(0), types.MaybeEmpty)
}

func emptyArray(t types.Type) bool { return t.Kind() == types.KindShape && t.Len() == 0 }
