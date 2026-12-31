package analyzer

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// ReadingKind is a kind of member that a name after an object may stand for in a template.
type ReadingKind uint8

const (
	// ReadItem is an item of an array or of an ArrayAccess, and is no call.
	ReadItem ReadingKind = iota
	// ReadProperty is a public property, and is no call.
	ReadProperty
	// ReadConstant is a class constant or a case, and is no call.
	ReadConstant
	// ReadMethod is a public method.
	ReadMethod
)

// Reading is a member that a name may stand for: one whose name is Prefix and the name.
type Reading struct {
	Kind   ReadingKind
	Prefix string
}

// Of tells whether members of a kind are read so.
func (k ReadingKind) Of(member symbols.MemberKind) bool {
	switch k {
	case ReadProperty:
		return member == symbols.Property
	case ReadConstant:
		return member == symbols.Constant || member == symbols.Case
	case ReadMethod:
		return member == symbols.Method
	case ReadItem:
	}
	return false
}

// Short gives what a template writes for a member of a name, as title for getTitle, if this reading
// finds the member by it.
func (r Reading) Short(name string) (short string, ok bool) {
	if r.Prefix == token.TextNone {
		return name, true
	}
	if len(name) <= len(r.Prefix) || !token.HasPrefixFold(name, r.Prefix) || !token.IsUpperASCII(name[len(r.Prefix)]) {
		return token.TextNone, false
	}
	rest := name[len(r.Prefix):]
	return string(rune(token.LowerASCII(rest[0]))) + rest[1:], true
}

// Full gives the name of the member that a template means by one, if it has no prefix yet.
func (r Reading) Full(short string) string {
	if _, whole := r.Short(short); whole || short == token.TextNone {
		return short
	}
	return r.Prefix + string(rune(token.UpperASCII(short[0]))) + short[1:]
}

// TemplateCallable is what a filter, a test, an operator, a function or a tag of a template runs.
type TemplateCallable struct {
	// Callee takes the Given arguments, the object of the use, those of Then and the written ones. It
	// is empty if it is not known, or no function.
	Callee Callee
	Given  []types.Type
	// Returns is what the use gives, or nothing if the Callee tells.
	Returns types.Type
	// Then are those between the object and the written ones.
	Then []types.Type
	// MayLack tells that the object need not be there. A test for which this holds tells whether it is.
	MayLack bool
	// Absent tells that what the use names may not be there, as a block, so that ?? is not only for null.
	Absent bool
}

// TemplateExtension tells what an ast.TemplateUse means in its language.
type TemplateExtension interface {
	// Speaks tells whether a file is in the language.
	Speaks(path string) bool
	// Readings gives what the name of a member may stand for, in the order in which they are tried.
	Readings() []Reading
	// Callable gives what a use of any other kind runs.
	Callable(dst *types.Arena, use token.Kind, name string) (TemplateCallable, bool)
	// Names gives the names for which Callable knows a use, except those that only have a pattern.
	Names(use token.Kind) iter.Seq[string]
	// OpensTag tells whether the name of a tag follows a mark that begins code.
	OpensTag(mark string) bool
	// Declared gives the variables of a template whose types it declares itself, whatever is passed.
	Declared(dst *types.Arena, src string) iter.Seq2[string, types.Type]
	// WithinFunctions gives the variables that a function written in a template finds set beside its
	// parameters. It sees none of the template.
	WithinFunctions(dst *types.Arena) iter.Seq2[string, types.Type]
	// SkipsLoops tells whether a loop over what cannot be iterated runs zero times.
	SkipsLoops() bool
}

// TemplateLanguageOf gives the extension for the language that a file is in, or nil for a file of PHP.
func TemplateLanguageOf(extensions []TemplateExtension, path string) TemplateExtension {
	for _, e := range extensions {
		if e.Speaks(path) {
			return e
		}
	}
	return nil
}

// isTemplateMember tells of a member that is read by its name alone.
func isTemplateMember(e ast.Expr) bool {
	u, ok := ast.As[ast.TemplateUse](e)
	return ok && namesMember(u.Use()) && u.Args().IsNil() && u.Name().Kind() == ast.KindIdentifierExpr
}

func namesMember(use token.Kind) bool {
	return use == token.TemplateMember || use == token.TemplateSafeMember
}

func (a *Analyzer) templateUse(u ast.TemplateUse, s *scope) types.Type {
	defer a.leaveCall(a.enterCall(u.Object(), s))
	if namesMember(u.Use()) {
		return a.templateMember(u, s)
	}
	runs, known := a.templateCallable(u)
	object := a.templateObject(u, runs.MayLack, s)
	d := a.templateCallee(runs, u.Span())
	lead := a.givenArguments(runs, u, object)
	args := a.argumentsAfter(lead, u.Args(), s, d)
	for i := range args {
		args[i].name = TemplateParameter(d.member, args[i].name)
	}
	defer a.dropArguments(args)
	switch {
	case !known:
		a.noteUnknown(UseCall, doubt{why: UnknownFunction, method: u.Name().Span().Text(a.src.Text)})
		return types.Type{}
	case !d.ok:
		return runs.Returns
	}
	defer a.leaveCallee(a.enterCalleeAfter(u.ID(), len(lead)))
	returned := a.templateCalled(d, args, u.Span())
	if !runs.Returns.IsNil() {
		return runs.Returns
	}
	return returned
}

func (a *Analyzer) templateCallable(u ast.TemplateUse) (TemplateCallable, bool) {
	if a.language == nil {
		return TemplateCallable{}, false
	}
	return a.language.Callable(a.arena, u.Use(), u.Name().Span().Text(a.src.Text))
}

// usesAbsent tells of a use of what may not be there.
func (a *Analyzer) usesAbsent(u ast.TemplateUse) bool {
	if namesMember(u.Use()) {
		return false
	}
	runs, _ := a.templateCallable(u)
	return runs.Absent
}

func (a *Analyzer) templateObject(u ast.TemplateUse, mayLack bool, s *scope) types.Type {
	if u.Object().IsNil() {
		return types.Type{}
	}
	if mayLack {
		defer a.leaveUndefinedRead(a.enterExistenceTest())
	}
	return a.expr(u.Object(), s)
}

func (a *Analyzer) templateCallee(runs TemplateCallable, at ast.Span) declared {
	if runs.Callee.Name == token.TextNone {
		return declared{}
	}
	if runs.Callee.Class == token.TextNone {
		fn, ok := a.cb.Function(runs.Callee.Name)
		return declared{member: fn, name: fn.Name(), at: at, kind: FunctionCall, ok: ok}
	}
	k, ok := a.classNamed(runs.Callee.Class)
	if !ok {
		return declared{}
	}
	look, ok := k.Method(runs.Callee.Name)
	if !ok {
		return declared{}
	}
	kind := MethodCall
	if look.Member().Flags()&symbols.Static != 0 {
		kind = StaticCall
	}
	return methodCalled(kind, k, look, a.arena.Named(k.Name(), types.Exact), at)
}

// TemplateParameter gives the name of the parameter that a named argument in a template is for, which
// may be written in camel or in snake case.
func TemplateParameter(of codex.Member, name string) string {
	if name == token.TextNone || of == (codex.Member{}) {
		return name
	}
	bare := func(name string) string {
		return strings.ReplaceAll(name, string(rune(token.CharUnderscore)), token.TextNone)
	}
	for p := range of.Params() {
		if strings.EqualFold(bare(p.Name()), bare(name)) {
			return p.Name()
		}
	}
	return name
}

func (a *Analyzer) templateCalled(d declared, args []argument, at ast.Span) types.Type {
	if d.kind == FunctionCall {
		return a.invokeFunction(d.member, a.retypedParams(d, a.memberParams(d.member), args), args, at)
	}
	return a.callLookup(d, args)
}

// givenArguments are those before the ones that a template writes.
func (a *Analyzer) givenArguments(runs TemplateCallable, u ast.TemplateUse, object types.Type) []argument {
	at := u.Name().Span()
	lead := make([]argument, 0, len(runs.Given)+1+len(runs.Then))
	implied := func(given []types.Type) {
		for _, t := range given {
			lead = append(lead, argument{valued: documented(t), span: at, implied: true})
		}
	}
	implied(runs.Given)
	if e := u.Object(); !e.IsNil() {
		lead = append(lead, argument{valued: a.after(e, object), span: e.Span(), value: e, implied: true})
	}
	implied(runs.Then)
	return lead
}

func (a *Analyzer) narrowTemplateUse(u ast.TemplateUse, s *scope, truthy bool) {
	if isTemplateMember(u.Expr()) {
		a.narrowTruthiness(u.Expr(), s, truthy)
		return
	}
	if u.Use() != token.TemplateTest || !truthy {
		return
	}
	if runs, ok := a.templateCallable(u); ok && runs.MayLack {
		a.isDefined(u.Object(), s)
	}
}

// isDefined takes it that an expression can be read, which may give null. What it is read of is not.
func (a *Analyzer) isDefined(e ast.Expr, s *scope) {
	defer a.leaveUndefinedRead(a.enterExistenceTest())
	null := refinement{removed: a.arena.Null()}
	whole := true
	for ; steady(e); e = inner(e) {
		held := a.quietlyApart(e, s).each(a.orMixed)
		if !whole {
			held = a.refined(held, null)
		}
		s.narrowPresent(a.pathKey(e), held)
		whole = false
	}
	a.define(e, s)
	if !whole && e.Kind() == ast.KindVariable {
		a.refine(e, s, null)
	}
}

func (a *Analyzer) templateMember(u ast.TemplateUse, s *scope) types.Type {
	object := a.templateObject(u, false, s)
	name, named := codex.MemberName(u.Name(), a.src.Text)
	if !named {
		key := a.expr(u.Name(), s)
		a.args(u.Args(), s)
		a.noteComputed(UseCall, object)
		if u.Args().IsNil() && a.allOf(object, isArray) {
			return a.offsetValue(usedAt(u), object, key)
		}
		return types.Type{}
	}
	held, tracked := a.pathType(u.Expr(), s)
	if tracked {
		a.quiet++
		defer func() { a.quiet-- }()
	}
	read := a.memberUsedBy(u, object, name, s)
	if tracked {
		return held
	}
	return read
}

func usedAt(u ast.TemplateUse) offsetSite {
	return offsetSite{node: u.ID(), span: u.Span(), key: u.Name().Span()}
}

// memberUsedBy gives what a name stands for on each type that an object may be of.
func (a *Analyzer) memberUsedBy(u ast.TemplateUse, object types.Type, name string, s *scope) types.Type {
	called := !u.Args().IsNil()
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(object, a.typeBuf)
	end := len(a.typeBuf)
	args := a.arguments(u.Args(), s, a.methodRead(a.typeBuf[mark:end], name, u.Span()))
	defer a.dropArguments(args)
	defer a.leaveCallee(a.enterCallee(u.ID()))
	a.noteUnnamed(UseCall, object, name)
	if object.IsNil() {
		return types.Type{}
	}
	nulls, lacks, unknown := 0, 0, false
	var lacking types.Type
	for i := mark; i < end; i++ {
		atom := a.typeBuf[i]
		var read types.Type
		found := false
		switch {
		case isNull(atom):
			nulls++
			continue
		case isArray(atom):
			if !called {
				read, found = a.arrayElement(atom, a.arena.StringLit(name))
			}
		default:
			k, receiver, ok := a.objectRead(atom)
			if !ok {
				if notObject(atom.Kind()) {
					break
				}
				unknown = true
				continue
			}
			read, found = a.readOn(u, k, receiver, name, args)
			if found && read.IsNil() {
				unknown = true
				continue
			}
		}
		if !found {
			lacks++
			if lacking.IsNil() || lacking.Kind() != types.KindNamed {
				lacking = atom
			}
			if a.undefinedRead != definedRead {
				unknown = true
				continue
			}
			read = a.arena.Null()
		}
		a.typeBuf = append(a.typeBuf, read)
	}
	if unknown {
		return types.Type{}
	}
	if nulls+lacks < end-mark {
		lacking = types.Type{}
	}
	a.reportMemberLacking(u, object, lacking, name, nulls == end-mark, called)
	if nulls > 0 {
		a.typeBuf = append(a.typeBuf, a.arena.Null())
	}
	return a.arena.Union(a.typeBuf[end:]...)
}

func (a *Analyzer) reportMemberLacking(u ast.TemplateUse, object, lacking types.Type, name string, null, called bool) {
	codes := accessCodesOf[propertyAccess]
	if called {
		codes = accessCodesOf[methodAccess]
	}
	switch {
	case a.undefinedRead != definedRead:
	case null && u.Use() == token.TemplateMember:
		a.report(typed(codes.null, u.Span(), name, object))
	case lacking.IsNil():
	case isArray(lacking):
		a.report(typed(UndefinedArrayIndex, u.Span(), a.arena.StringLit(name).String(), object))
	case lacking.Kind() == types.KindNamed:
		a.report(member(codes.missing, u.Span(), lacking.Class(), name))
	default:
		a.report(typed(codes.invalid, u.Span(), name, object))
	}
}

func (a *Analyzer) objectRead(atom types.Type) (codex.Class, types.Type, bool) {
	k, ok := a.classHeld(atom)
	return k, atom, ok
}

// methodRead gives the first method that a name may stand for, which takes the arguments.
func (a *Analyzer) methodRead(objects []types.Type, name string, at ast.Span) declared {
	for _, atom := range objects {
		k, ok := a.classHeld(atom)
		if !ok {
			continue
		}
		for reading := range a.readings {
			if reading.Kind != ReadMethod {
				continue
			}
			if look, ok := publicMethod(k, a.memberRead(reading, name)); ok {
				return methodCalled(MethodCall, k, look, atom, at)
			}
		}
	}
	return declared{}
}

func (a *Analyzer) readings(yield func(Reading) bool) {
	if a.language == nil {
		return
	}
	for _, reading := range a.language.Readings() {
		if !yield(reading) {
			return
		}
	}
}

// memberRead gives the name of the member that a reading looks for.
func (a *Analyzer) memberRead(reading Reading, name string) string {
	if reading.Prefix == token.TextNone {
		return name
	}
	a.keyBuf = append(append(a.keyBuf[:0], reading.Prefix...), name...)
	return a.arena.TextOf(a.keyBuf)
}

func publicMethod(k codex.Class, name string) (codex.Lookup, bool) {
	look, ok := k.Method(name)
	return look, ok && look.Visibility() == symbols.Public
}

// readOn gives the first member of an object that a name stands for. It is found without a type if
// the object may have more members than are known.
func (a *Analyzer) readOn(u ast.TemplateUse, k codex.Class, object types.Type, name string, args []argument) (types.Type, bool) {
	called := !u.Args().IsNil()
	var item types.Type
	for reading := range a.readings {
		if called && reading.Kind != ReadMethod {
			continue
		}
		of := a.memberRead(reading, name)
		var read types.Type
		found := false
		switch reading.Kind {
		case ReadItem:
			if _, accessible := a.arrayAccess(k); accessible {
				item, _ = a.offsetCall(object, methodOffsetGet, usedAt(u), a.arena.StringLit(of), types.Type{})
			}
		case ReadProperty:
			read, found = a.propertyReadBy(k, object, of, u.Span())
		case ReadConstant:
			read, found = a.constantReadBy(k, of, u.Span())
		case ReadMethod:
			if look, ok := publicMethod(k, of); ok {
				a.provenMethod(MethodCall, k, object, look.Name(), u.Span())
				a.impure(look.Member(), k, args, u.Span())
				read, found = a.callLookup(methodCalled(MethodCall, k, look, object, u.Span()), args), true
			} else if t, extended := a.extendedMethod(MethodCall, accessOf(k, object, of), args, u.Span()); extended {
				read, found = t, true
			}
		}
		if !found {
			continue
		}
		if item.IsNil() || read.IsNil() {
			return read, true
		}
		return a.arena.Union(item, read), true
	}
	if !item.IsNil() {
		return a.arena.Union(item, a.arena.Null()), true
	}
	_, magic := k.Method(token.TextCall)
	_, tests := k.Method(token.TextIssetMethod)
	return types.Type{}, magic || tests && !called || open(k)
}

func (a *Analyzer) propertyReadBy(k codex.Class, object types.Type, name string, at ast.Span) (types.Type, bool) {
	look, ok := k.Property(name)
	if ok && (look.Visibility() != symbols.Public || look.Member().Flags()&symbols.Static != 0) {
		return types.Type{}, false
	}
	if !ok {
		return a.extensionProperty(accessOf(k, object, name))
	}
	a.noteUse(UseRead, k.Name(), look.Name())
	return a.property(k, object, name, at)
}

func (a *Analyzer) constantReadBy(k codex.Class, name string, at ast.Span) (types.Type, bool) {
	if look, ok := k.Case(name); ok {
		a.noteUse(UseConstant, k.Name(), look.Name())
		a.memberUsed(k, look, at)
		return a.arena.EnumCase(k.Name(), name), true
	}
	look, ok := k.Constant(name)
	if !ok || look.Visibility() != symbols.Public {
		return types.Type{}, false
	}
	a.noteUse(UseConstant, k.Name(), look.Name())
	a.memberUsed(k, look, at)
	return a.constantResolved(k, look, a.memberType(look)), true
}
