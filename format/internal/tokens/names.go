package tokens

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// Namespace is a namespace of a file, or the global one of a file that declares none.
type Namespace struct {
	Name string
	// Start is the place of the keyword, and End that of the ; or { after the name.
	Start, End int
	// ScopeEnd is the place of the last token that is in the namespace. The first is at Start.
	ScopeEnd int
}

func (n Namespace) IsGlobal() bool {
	return n.Name == token.TextNone
}

func (n Namespace) Contains(i int) bool {
	return n.Start <= i && i <= n.ScopeEnd
}

var namespaceEnds = SetOf(token.Semicolon, token.LeftBrace)

// Namespaces gives the namespaces of the file, in order.
func (l *List) Namespaces() []Namespace {
	if l.namespaces != nil {
		return l.namespaces
	}
	for i := l.NextOf(0, SetOf(token.Namespace)); i != None; i = l.NextOf(i, SetOf(token.Namespace)) {
		end := l.NextOf(i, namespaceEnds)
		n := Namespace{Name: strings.Trim(l.Text(i+1, end-1), Blanks), Start: i, End: end}
		if l.At(end).Is(token.LeftBrace) {
			n.ScopeEnd = l.BlockEnd(end)
		} else if next := l.NextOf(end, SetOf(token.Namespace)); next != None {
			n.ScopeEnd = next - 1
		} else {
			n.ScopeEnd = len(l.tokens) - 1
		}
		l.namespaces = append(l.namespaces, n)
		i = n.ScopeEnd
	}
	if len(l.namespaces) == 0 && l.Found(token.OpenTag) {
		start := 0
		if l.tokens[0].Is(token.InlineHTML) {
			start = 1
		}
		l.namespaces = append(l.namespaces, Namespace{Start: start, End: start, ScopeEnd: len(l.tokens) - 1})
	}
	return l.namespaces
}

// NamespaceAt gives the namespace that a place is in.
func (l *List) NamespaceAt(i int) (Namespace, bool) {
	for _, n := range l.Namespaces() {
		if n.Contains(i) {
			return n, true
		}
	}
	return Namespace{}, false
}

type ImportKind uint8

const (
	ImportClass ImportKind = iota
	ImportFunction
	ImportConst
)

// Import is one name that a use statement brings in.
type Import struct {
	Kind ImportKind
	// Name is the whole name as written, and Short the one that stands for it.
	Name, Short string
	Aliased     bool
	// Multi tells that the statement has several names. ChunkStart and ChunkEnd are then the places of
	// this one.
	Multi                bool
	Start, End           int
	ChunkStart, ChunkEnd int
}

// UseStatements gives the places of the use statements that import names.
func (l *List) UseStatements() []int {
	var uses []int
	for i, t := range l.tokens {
		if t.Is(token.Use) {
			uses = append(uses, i)
		}
	}
	return uses
}

// Imports gives the names that the use statements of the file bring in, also those of statements with
// several names.
func (l *List) Imports() []Import {
	var all []Import
	for _, i := range l.UseStatements() {
		all = l.appendImports(all, i)
	}
	return all
}

// SingleImports gives the names of the use statements that have only one.
func (l *List) SingleImports() []Import {
	return slices.DeleteFunc(l.Imports(), func(i Import) bool { return i.Multi })
}

// ImportsIn gives the names of the use statements in a namespace that have only one.
func (l *List) ImportsIn(n Namespace) []Import {
	return slices.DeleteFunc(l.SingleImports(), func(i Import) bool { return !n.Contains(i.Start) })
}

var (
	useEnds    = SetOf(token.Semicolon, token.CloseTag)
	useSeveral = SetOf(token.Comma, GroupImportOpen)
	nameStarts = SetOf(token.Identifier, token.NamespaceSeparator)
	importStop = SetOf(token.Comma, token.Semicolon, GroupImportOpen, GroupImportClose, token.CloseTag)
)

func (l *List) appendImports(all []Import, start int) []Import {
	end := l.NextOf(start, useEnds)
	kind := ImportClass
	switch l.At(l.Next(start)).Kind {
	case FunctionImport:
		kind = ImportFunction
	case ConstImport:
		kind = ImportConst
	}
	several := l.NextOf(start, useSeveral)
	multi := several != None && several < end
	for i := l.NextOf(start, nameStarts); i != None && i <= end; i = l.Next(i) {
		name, after := l.importedName(i)
		name.Kind, name.Start, name.End = kind, start, end
		if l.At(after).Is(GroupImportOpen) {
			group := after
			for groupEnd := l.BlockEnd(after); group < groupEnd; {
				chunk := l.Next(group)
				if l.At(chunk).Is(GroupImportClose) {
					break
				}
				part, stop := l.importedName(chunk)
				part.Kind, part.Start, part.End = kind, start, end
				part.Name = name.Name + part.Name
				part.Multi, part.ChunkStart, part.ChunkEnd = true, chunk, l.Prev(stop)
				all = append(all, part)
				group = stop
			}
			i = group
			continue
		}
		if last := l.Prev(after); !l.At(after).Is(GroupImportClose) && !l.At(last).Is(GroupImportClose) {
			name.Multi = multi
			name.ChunkStart, name.ChunkEnd = i, last
			all = append(all, name)
		}
		i = after
	}
	return all
}

func (l *List) importedName(i int) (Import, int) {
	var name Import
	for ; i != None; i = l.Next(i) {
		t := l.tokens[i]
		switch {
		case t.Is(token.Identifier):
			name.Short = t.Text
			if !name.Aliased {
				name.Name += t.Text
			}
		case t.Is(token.NamespaceSeparator):
			name.Name += t.Text
		case t.Is(token.As):
			name.Aliased = true
		case t.In(importStop):
			return name, i
		}
	}
	return name, i
}

// Resolve gives the whole name, without a \ before it, of one that is written at a place.
func (l *List) Resolve(name string, at int, kind ImportKind) string {
	if name[0] == token.CharBackslash {
		return strings.TrimLeft(name, token.TextNamespaceSeparator)
	}
	n, _ := l.NamespaceAt(at)
	for _, use := range l.ImportsIn(n) {
		if use.Kind != kind || len(name) < len(use.Short) || !token.EqualFoldASCII(name[:len(use.Short)], use.Short) {
			continue
		}
		if rest := name[len(use.Short):]; rest == token.TextNone || rest[0] == token.CharBackslash {
			return strings.TrimLeft(use.Name+rest, token.TextNamespaceSeparator)
		}
	}
	return strings.TrimLeft(n.Name+token.TextNamespaceSeparator+name, token.TextNamespaceSeparator)
}

type functions struct {
	known    bool
	declared []int
	imports  []Import
}

var classBodies = SetOf(token.LeftParen, token.LeftBrace)

func (l *List) analyzeFunctions() *functions {
	f := &l.functions
	if f.known {
		return f
	}
	*f = functions{known: true}
	if l.Found(token.Function) {
		for i := 0; i < len(l.tokens); i++ {
			if l.tokens[i].IsClassy() {
				i = l.NextOf(i, classBodies)
				if l.At(i).Is(token.LeftParen) {
					i = l.NextOf(l.BlockEnd(i), SetOf(token.LeftBrace))
				}
				i = l.BlockEnd(i)
				continue
			}
			if !l.tokens[i].Is(token.Function) {
				continue
			}
			i = l.Next(i)
			if l.At(i).Is(ReturnRef) {
				i = l.Next(i)
			}
			if l.At(i).Is(token.Identifier) {
				f.declared = append(f.declared, i)
			}
		}
	}
	if l.Found(FunctionImport) {
		f.imports = slices.DeleteFunc(l.SingleImports(), func(i Import) bool { return i.Kind != ImportFunction })
	}
	return f
}

var notGlobalBefore = ObjectOperators.With(token.DoubleColon, token.Function, NamespaceOperator, token.New, ReturnRef,
	token.Identifier, token.Attribute)

var setterBefore = SetOf(HookOpen, token.Semicolon, token.RightBrace)

// IsGlobalCall tells whether the name at a place calls a function that is in no namespace.
func (l *List) IsGlobalCall(i int) bool {
	return l.IsGlobalFunction(i) && !l.At(l.Next(l.Next(i))).Is(FirstClassCallable)
}

// IsGlobalFunction is IsGlobalCall, and also true for name(...), which gives the function itself.
func (l *List) IsGlobalFunction(i int) bool {
	name := l.At(i)
	open := l.Next(i)
	if !name.Is(token.Identifier) || !l.At(open).Is(token.LeftParen) {
		return false
	}
	prev := l.Prev(i)
	qualified := l.At(prev).Is(token.NamespaceSeparator)
	if qualified {
		prev = l.Prev(prev)
	}
	if l.At(prev).In(notGlobalBefore) {
		return false
	}
	if qualified {
		return true
	}
	if token.EqualFoldASCII(name.Text, token.TextHookSet) {
		if !l.At(prev).In(setterBefore) {
			return true
		}
		if l.At(l.Next(l.BlockEnd(open))).In(hookBodies) {
			return false
		}
	}
	scope := Namespace{Name: name.Text, ScopeEnd: len(l.tokens) - 1}
	if n, ok := l.NamespaceAt(i); ok {
		scope = n
	}
	f := l.analyzeFunctions()
	if !scope.IsGlobal() && slices.ContainsFunc(f.declared, func(d int) bool {
		return scope.Contains(d) && token.EqualFoldASCII(l.tokens[d].Text, name.Text)
	}) {
		return false
	}
	for _, use := range f.imports {
		if scope.Contains(use.Start) && scope.Contains(use.End) && token.EqualFoldASCII(use.Short, name.Text) {
			return use.Short == strings.TrimLeft(use.Name, token.TextNamespaceSeparator)
		}
	}
	return !l.InAttribute(i)
}

// IsOwnCall tells whether the name at a place is that of a method called on $this, self or static.
func (l *List) IsOwnCall(i int) bool {
	operator := l.Prev(i)
	if t := l.At(operator); !t.IsObjectOperator() && !t.Is(token.DoubleColon) {
		return false
	}
	switch of := l.At(l.Prev(operator)); {
	case of.IsWord(token.Variable, token.TextVariablePrefix+token.TextThis),
		of.IsWord(token.Identifier, token.TextSelf),
		of.IsWord(token.Static, token.TextStatic):
		return l.At(l.Next(i)).Is(token.LeftParen)
	default:
		return false
	}
}

// Span is tokens from one place up to and with another.
type Span struct {
	Start, End int
}

// Arguments gives the arguments between two parentheses, with the white space around each.
func (l *List) Arguments(open, end int) []Span {
	if l.At(l.Next(open)).Is(token.RightParen) {
		return nil
	}
	var all []Span
	start := open + 1
	for i := start; i < end; i++ {
		t := l.tokens[i]
		if t.OpensBlock() {
			i = l.BlockEnd(i)
			continue
		}
		if t.Is(token.Comma) {
			if l.Next(i) == end {
				return append(all, Span{Start: start, End: i - 1})
			}
			all = append(all, Span{Start: start, End: i - 1})
			start = i + 1
		}
	}
	return append(all, Span{Start: start, End: end - 1})
}

// Type is a type as it is written, without white space and comments.
type Type struct {
	Span
	Name     string
	Nullable bool
}

func newType(name string, span Span) *Type {
	if rest, ok := strings.CutPrefix(name, nullablePrefix); ok {
		return &Type{Span: span, Name: rest, Nullable: true}
	}
	t := &Type{Span: span, Name: name}
	for part := range strings.SplitSeq(name, unionSeparator) {
		if token.EqualFoldASCII(strings.Trim(part, Blanks), token.TextNull) {
			t.Nullable = true
		}
	}
	return t
}

const (
	nullablePrefix = string(rune(token.CharQuestion))
	unionSeparator = string(rune(token.CharVerticalBar))
)

// Parameter is a parameter that a function declares. Name is empty and Index None when what is there
// is none, as an argument of a call.
type Parameter struct {
	Name    string
	Index   int
	Type    *Type
	Default string
}

var parameterSkips = Promotions.Or(SetScopes).Or(trivia).Or(Ampersands).With(token.Ellipsis, token.Final, token.Readonly)

// Parameter reads what is between two places, both included.
func (l *List) Parameter(span Span) Parameter {
	p := Parameter{Index: None}
	var name, value strings.Builder
	of := Span{Start: None}
	for i := span.Start; i <= span.End; i++ {
		t := l.tokens[i]
		switch {
		case t.Is(token.Attribute), t.Is(HookOpen):
			i = l.BlockEnd(i)
		case t.In(parameterSkips), t.Is(token.Equals):
		case t.Is(token.Variable):
			if p.Index == None {
				p.Index, p.Name = i, t.Text
			}
		case p.Index != None:
			value.WriteString(t.Text)
		default:
			if of.Start == None {
				of.Start = i
			}
			of.End = i
			name.WriteString(t.Text)
		}
	}
	p.Default = value.String()
	if p.Index != None && of.Start != None {
		p.Type = newType(name.String(), of)
	}
	return p
}

// Parameters gives those of the function at a place.
func (l *List) Parameters(function int) []Parameter {
	open := l.NextOf(function, SetOf(token.LeftParen))
	spans := l.Arguments(open, l.BlockEnd(open))
	all := make([]Parameter, len(spans))
	for i, s := range spans {
		all[i] = l.Parameter(s)
	}
	return all
}

var bodyStarts = SetOf(token.LeftBrace, token.Semicolon, token.DoubleArrow)

// ReturnType gives the type that the function at a place declares to return, or nil.
func (l *List) ReturnType(function int) *Type {
	colon := l.Next(l.BlockEnd(l.NextOf(function, SetOf(token.LeftParen))))
	if l.At(colon).Is(UseLambda) {
		colon = l.Next(l.BlockEnd(l.NextOf(colon, SetOf(token.LeftParen))))
	}
	if !l.At(colon).Is(TypeColon) {
		return nil
	}
	return l.TypeBetween(colon, l.NextOf(colon, bodyStarts))
}

// TypeBetween gives the type that is all there is between two places, or nil when there is nothing.
func (l *List) TypeBetween(before, after int) *Type {
	start := l.Next(before)
	span := Span{Start: start, End: start}
	var name strings.Builder
	for i := start; i < after; i++ {
		if !l.tokens[i].In(trivia) {
			name.WriteString(l.tokens[i].Text)
			span.End = i
		}
	}
	if name.Len() == 0 {
		return nil
	}
	return newType(name.String(), span)
}

// Attribute is one name with its arguments in an attribute group.
type Attribute struct {
	Span
	Name string
}

// AttributeGroup is a #[...] with all that belongs to it. Start and End are the places of the first
// and last token of it with comments, and Open and Close those of its brackets.
type AttributeGroup struct {
	Span
	Open, Close int
	Attributes  []Attribute
}

// AttributeGroups gives the groups that are written together with the one at a place, in order.
func (l *List) AttributeGroups(i int) []AttributeGroup {
	for prev := l.Prev(i); l.At(prev).Is(AttributeClose); prev = l.Prev(i) {
		i = l.BlockStart(prev)
	}
	var all []AttributeGroup
	for l.At(i).Is(token.Attribute) {
		g := l.AttributeGroup(i)
		all = append(all, g)
		i = l.Next(g.End)
	}
	return all
}

// AttributeGroup gives the group that starts at a place.
func (l *List) AttributeGroup(i int) AttributeGroup {
	g := AttributeGroup{Start: i, Open: i, Close: l.BlockEnd(i)}
	if prev := l.Prev(i); l.At(prev).Is(AttributeClose) {
		g.Start = l.NextNonSpace(prev)
	}
	g.End = l.NextNonSpace(g.Close) - 1
	g.Attributes = l.attributes(i, g.Close)
	return g
}

var (
	attributeNameEnds = SetOf(token.LeftParen, token.Comma, AttributeClose)
	attributeEnds     = SetOf(token.Comma, AttributeClose)
)

func (l *List) attributes(i, end int) []Attribute {
	var all []Attribute
	for next := i; next < end; {
		a := Attribute{Start: i + 1}
		name := l.NextOf(i, nameStarts)
		i = l.NextOf(a.Start, attributeNameEnds)
		a.Name = l.Text(name, l.Prev(i))
		if l.At(i).Is(token.LeftParen) {
			i = l.NextOf(l.BlockEnd(i), attributeEnds)
		}
		a.End = i - 1
		all = append(all, a)
		next = i
		if next < end {
			next = l.Next(i)
		}
	}
	for i--; l.At(i).Is(token.Whitespace); i-- {
		if l.tokens[i].HasNewline() {
			all[len(all)-1].End = i - 1
			break
		}
	}
	return all
}

// ResolveAttribute gives the whole name of an attribute whose name is written from a place on.
func (l *List) ResolveAttribute(name string, i int) string {
	if name[0] == token.CharBackslash {
		return name
	}
	if !l.At(i).In(nameStarts) {
		i = l.NextOf(i, nameStarts)
	}
	n, _ := l.NamespaceAt(i)
	space, first := n.Name, l.At(i).Text
	for _, use := range l.ImportsIn(n) {
		if use.Kind != ImportClass || use.Short != first {
			continue
		}
		if name == first {
			return use.Name
		}
		_, rest, _ := strings.Cut(name, token.TextNamespaceSeparator)
		return use.Name + token.TextNamespaceSeparator + rest
	}
	return space + token.TextNamespaceSeparator + name
}

// ControlKind is a structure with cases or a default.
type ControlKind = token.Kind

// Case is a case or a default: the place of the keyword and that of what ends its head, as : or =>.
type Case struct {
	Index, Open int
}

// Control is a switch, a match or an enum. Default is nil without one.
type Control struct {
	Kind        ControlKind
	Index       int
	Open, End   int
	Cases       []Case
	Default     *Case
	alternative bool
	braces      int
}

var caseHolders = SetOf(token.Switch, token.Match, token.Enum)

// Controls gives the structures of the kinds, in the order of their ends.
func (l *List) Controls(kinds Set) []Control {
	if !l.FoundAny(kinds) {
		return nil
	}
	var all []Control
	var stack []Control
	pop := func(end int) {
		last := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if kinds.Has(last.Kind) {
			last.End = end
			slices.SortFunc(last.Cases, func(a, b Case) int { return cmp.Compare(a.Index, b.Index) })
			all = append(all, last)
		}
	}
	for i, t := range l.tokens {
		if t.In(caseHolders) {
			c := Control{Kind: t.Kind, Index: i}
			if t.Is(token.Enum) {
				c.Open = l.NextOf(i, SetOf(token.LeftBrace))
			} else {
				c.Open = l.Next(l.BlockEnd(l.Next(i)))
				c.alternative = l.At(c.Open).Is(token.Colon)
			}
			stack = append(stack, c)
			continue
		}
		if len(stack) == 0 {
			continue
		}
		c := &stack[len(stack)-1]
		switch t.Kind {
		case token.LeftBrace:
			c.braces++
		case token.RightBrace:
			c.braces--
			if c.braces == 0 && !c.alternative {
				pop(i)
			}
		case token.EndSwitch:
			pop(l.NextOf(i, useEnds))
		case token.Case:
			if kinds.Has(c.Kind) {
				c.Cases = append(c.Cases, Case{Index: i, Open: l.caseOpen(c.Kind, i)})
			}
		case token.Default:
			if kinds.Has(c.Kind) {
				c.Default = &Case{Index: i, Open: l.defaultOpen(c.Kind, i)}
			}
		}
	}
	return all
}

var caseEnds = SetOf(token.Colon, token.Semicolon)

func (l *List) caseOpen(kind token.Kind, i int) int {
	if kind == token.Enum {
		return l.NextOf(i, caseNameEnds)
	}
	ternaries := 0
	for ; i < len(l.tokens); i++ {
		switch l.tokens[i].Kind {
		case token.LeftParen, token.LeftBrace:
			i = l.BlockEnd(i)
		case token.Question:
			ternaries++
		case token.Colon, token.Semicolon:
			if ternaries == 0 {
				return i
			}
			ternaries--
		}
	}
	return None
}

func (l *List) defaultOpen(kind token.Kind, i int) int {
	if kind == token.Match {
		return l.NextOf(i, SetOf(token.DoubleArrow))
	}
	return l.NextOf(i, caseEnds)
}

// IsSwitchColon tells whether the colon at a place ends the head of a case or a default of a switch.
func (l *List) IsSwitchColon(i int) bool {
	return l.SwitchColons()[i]
}

// SwitchColons gives the places of all that ends the head of a case or a default of a switch.
func (l *List) SwitchColons() map[int]bool {
	if !l.Found(token.Switch) {
		return nil
	}
	colons := map[int]bool{}
	for _, c := range l.Controls(SetOf(token.Switch)) {
		if c.Default != nil {
			colons[c.Default.Open] = true
		}
		for _, k := range c.Cases {
			colons[k.Open] = true
		}
	}
	return colons
}

var (
	withAlternative = SetOf(token.Declare, token.ElseIf, token.For, token.Foreach, token.If, token.Switch, token.While)
	ifEnds          = SetOf(token.EndIf, token.Else, token.ElseIf)
)

// IsAlternativeColon tells whether the colon at a place starts a block in the alternative syntax.
func (l *List) IsAlternativeColon(i int) bool {
	if !l.At(i).Is(token.Colon) {
		return false
	}
	before := l.Prev(i)
	if l.At(before).Is(token.Else) {
		return true
	}
	return l.At(before).Is(token.RightParen) && l.At(l.Prev(l.BlockStart(before))).In(withAlternative)
}

func alternativeEnd(kind token.Kind) Set {
	switch kind {
	case token.If, token.ElseIf:
		return ifEnds
	case token.Else:
		return SetOf(token.EndIf)
	case token.For:
		return SetOf(token.EndFor)
	case token.Foreach:
		return SetOf(token.EndForeach)
	case token.While:
		return SetOf(token.EndWhile)
	case token.Switch:
		return SetOf(token.EndSwitch)
	default:
		return Set{}
	}
}

// IsAlternativeBlock tells whether the keyword at a place starts a block with : and not with {.
func (l *List) IsAlternativeBlock(i int) bool {
	if alternativeEnd(l.At(i).Kind) == (Set{}) {
		return false
	}
	i = l.Next(i)
	if l.At(i).Is(token.LeftParen) {
		i = l.Next(l.BlockEnd(i))
	}
	return l.At(i).Is(token.Colon)
}

// AlternativeEnd gives the place of the keyword that ends the block of the one at a place.
func (l *List) AlternativeEnd(i int) int {
	kind := l.At(i).Kind
	ends := alternativeEnd(kind)
	for {
		i = l.NextOf(i, ends.With(kind))
		if i == None || l.tokens[i].In(ends) {
			return i
		}
		if l.IsAlternativeBlock(i) {
			i = l.AlternativeEnd(i)
		}
	}
}
