package session

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// variablePlace is where code names a variable, or where it uses any by a name that it
// computes, which has no name here.
type variablePlace struct {
	name  string
	at    ast.Span
	node  ast.NodeID
	scope ast.Span
	// owner is the innermost code around that is no arrow function, and code any of which it
	// is a parameter or a variable that a closure takes.
	owner, code ast.NodeID
	// by is the node that sets it by writing to it.
	by ast.NodeID
	// sets is of a place that gives the variable its value, and global of one that means the
	// variable of the program whose code runs outside of functions.
	sets, global bool
	// given is of a place that sets it, or that takes it into a closure.
	given bool
	// key is of one that is named to compact().
	key bool
}

func (v variablePlace) named() bool { return v.name != token.TextNone }

func (v variablePlace) symbol(path string) Symbol {
	return Symbol{Kind: SymbolVariable, Name: v.name, Scope: Location{Path: path, Span: v.scope}}
}

// variableSearch finds the variables of a file. Around holds the code that a node is in, from
// the file on, and scopes all code that has variables of its own.
type variableSearch struct {
	seen   Inspection
	around []ast.Node
	scopes []ast.Node
	roles  map[ast.NodeID]variableRole
	by     map[ast.NodeID]ast.NodeID
	found  []variablePlace
}

type variableRole uint8

const (
	variableSet variableRole = 1 << iota
	variableGlobal
	// variableTaken is of what code is given as it is called or made.
	variableTaken
	// namesProperty is of a node that is written as a variable but is the name of a property.
	namesProperty
)

func variablesOf(seen Inspection) []variablePlace { return searchVariables(seen).found }

func searchVariables(seen Inspection) *variableSearch {
	v := &variableSearch{seen: seen, around: []ast.Node{seen.Tree.Program().Node()}, roles: map[ast.NodeID]variableRole{}, by: map[ast.NodeID]ast.NodeID{}}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		v.enter(n)
		v.node(n)
		return true
	})
	v.docblocks()
	return v
}

func (v *variableSearch) enter(n ast.Node) {
	for len(v.around) > 1 && n.Span().Start >= v.around[len(v.around)-1].Span().End {
		v.around = v.around[:len(v.around)-1]
	}
	switch n.Kind() {
	case ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindClosure, ast.KindArrowFunction:
		v.around, v.scopes = append(v.around, n), append(v.scopes, n)
	}
}

// scopeOf gives the code that has the variable of a name: a closure takes those it names from
// the code around it, and an arrow function all but its parameters.
func (v *variableSearch) scopeOf(name string, around []ast.Node) ast.Span {
	for _, n := range slices.Backward(around) {
		if n.Kind() != ast.KindProgram && ownsVariable(n, name, v.seen.Src) {
			return n.Span()
		}
	}
	return v.file()
}

func (v *variableSearch) file() ast.Span { return ast.Span{End: uint32(len(v.seen.Src))} }

func ownsVariable(n ast.Node, name, src string) bool {
	switch n.Kind() {
	case ast.KindClosure:
		for _, use := range ast.Narrow[ast.Closure](n).Uses().All() {
			if ast.VariableName(src, use.Var()) == name {
				return false
			}
		}
	case ast.KindArrowFunction:
		for _, param := range ast.Narrow[ast.ArrowFunction](n).Params().All() {
			if ast.VariableName(src, param.Var()) == name {
				return true
			}
		}
		return false
	}
	return true
}

func (v *variableSearch) add(p variablePlace, around []ast.Node) {
	if p.name == token.TextThis || token.IsSuperglobal(p.name) {
		return
	}
	p.scope = v.scopeOf(p.name, around)
	p.global = p.global || p.scope == v.file()
	v.found = append(v.found, p)
}

func (v *variableSearch) node(n ast.Node) {
	if v.roles[n.ID()]&namesProperty != 0 {
		return
	}
	codex.WriteTargets(n, func(target ast.Expr) {
		if n.Kind() != ast.KindUnset && !target.IsNil() {
			target = codex.OffsetsRemoved(target)
			v.roles[target.ID()] |= variableSet
			v.by[target.ID()] = n.ID()
		}
	})
	switch n.Kind() {
	case ast.KindPropertyItem:
		v.roles[ast.Narrow[ast.PropertyItem](n).Var().ID()] |= namesProperty
	case ast.KindStaticPropertyFetch:
		v.roles[ast.Narrow[ast.StaticPropertyFetch](n).Name().ID()] |= namesProperty
	case ast.KindParam:
		v.roles[ast.Narrow[ast.Param](n).Var().ID()] |= variableSet | variableTaken
	case ast.KindClosureUse:
		v.roles[ast.Narrow[ast.ClosureUse](n).Var().ID()] |= variableTaken
	case ast.KindCatch:
		v.roles[ast.Narrow[ast.Catch](n).Var().ID()] |= variableSet
	case ast.KindStaticVar:
		v.roles[ast.Narrow[ast.StaticVar](n).Var().ID()] |= variableSet
	case ast.KindGlobal:
		for _, shared := range ast.Narrow[ast.Global](n).Vars().All() {
			v.roles[shared.ID()] |= variableSet | variableGlobal
		}
	case ast.KindVariable:
		v.variable(ast.Narrow[ast.Variable](n))
	case ast.KindArrayDimFetch:
		v.globalsItem(ast.Narrow[ast.ArrayDimFetch](n))
	case ast.KindVariableVariable, ast.KindEval, ast.KindInclude:
		v.add(variablePlace{at: n.Span(), node: n.ID()}, v.around)
	case ast.KindCall:
		v.call(ast.Narrow[ast.Call](n))
	}
}

func (v *variableSearch) variable(n ast.Variable) {
	role := v.roles[n.ID()]
	var code ast.NodeID
	if role&variableTaken != 0 {
		code = v.around[len(v.around)-1].ID()
	}
	v.add(variablePlace{
		name: ast.VariableName(v.seen.Src, n), at: withoutDollar(n.Span(), v.seen.Src), node: n.ID(), code: code, by: v.by[n.ID()],
		owner: owning(v.around).ID(),
		sets:  role&variableSet != 0, global: role&variableGlobal != 0, given: role&(variableSet|variableTaken) != 0,
	}, v.around)
}

func (v *variableSearch) globalsItem(item ast.ArrayDimFetch) {
	array, ok := ast.As[ast.Variable](item.Array())
	if !ok || ast.VariableName(v.seen.Src, array) != token.TextGlobals || item.Dim().IsNil() {
		return
	}
	at, name := writtenName(item.Dim().Node(), v.seen.Src)
	v.found = append(v.found, variablePlace{name: name, at: at, node: item.Dim().ID(), scope: v.file(), global: true})
}

// call takes the functions of PHP that find variables of the code that calls them by name.
func (v *variableSearch) call(c ast.Call) {
	for _, use := range v.seen.Uses(c.ID()) {
		if use.Class != token.TextNone {
			continue
		}
		switch use.Name {
		case token.TextCompact:
			for _, arg := range c.Args().Args().All() {
				v.compacted(arg.Value())
			}
		case token.TextExtract, token.TextGetDefinedVars, token.TextParseStr:
			v.add(variablePlace{at: c.Span(), node: c.ID()}, v.around)
		}
	}
}

func (v *variableSearch) compacted(names ast.Expr) {
	switch names.Kind() {
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](names).Items().All() {
			v.compacted(item.Value())
		}
	case ast.KindLiteral:
		text, _ := lexer.Unquote(names.Span().Text(v.seen.Src))
		at := ast.Span{Start: names.Span().Start + 1, End: names.Span().End - 1}
		if at.Text(v.seen.Src) != text {
			at = names.Span()
		}
		v.add(variablePlace{name: text, at: at, node: names.ID(), key: true}, v.around)
	default:
		v.add(variablePlace{at: names.Span(), node: names.ID()}, v.around)
	}
}

// docblocks adds the variables that comments name: of the code that a comment is written
// before, or else of the code around it.
func (v *variableSearch) docblocks() {
	var doc phpdoc.Doc
	for comment := range v.seen.Tree.Docs() {
		doc.Parse(v.seen.Src, comment.Doc)
		var around []ast.Node
		for name := range doc.Variables() {
			if around == nil {
				around = v.aroundOffset(comment.Next)
			}
			v.add(variablePlace{name: strings.TrimPrefix(name.Text(v.seen.Src), token.TextVariablePrefix), at: withoutDollar(name, v.seen.Src)}, around)
		}
	}
}

func (v *variableSearch) aroundOffset(at uint32) []ast.Node {
	around := []ast.Node{v.seen.Tree.Program().Node()}
	for _, n := range v.scopes {
		if n.Span().Start <= at && at < n.Span().End {
			around = append(around, n)
		}
	}
	return around
}

func (s *Session) variableDeclared(of Symbol) (Location, bool) {
	seen, err := s.InspectUses(of.Scope.Path)
	if err != nil {
		return Location{}, false
	}
	at, ok := declaringPlace(variablesOf(seen), of)
	return Location{Path: of.Scope.Path, Span: at.at}, ok
}

// declaringPlace gives the first place that sets a variable.
func declaringPlace(places []variablePlace, of Symbol) (first variablePlace, ok bool) {
	for _, p := range places {
		if !p.sets || p.name != of.Name || p.scope != of.Scope.Span {
			continue
		}
		if !ok || p.at.Start < first.at.Start {
			first, ok = p, true
		}
	}
	return first, ok
}

func codeAtMember(m codex.Member) Location { return Location{Path: m.File().Path(), Span: m.Span()} }

// widenVariable takes in what has to keep the name of a parameter: the arguments that name it,
// and the property that it is where it is promoted.
func (s *Session) widenVariable(r *referenceSearch, of Symbol) {
	seen, err := s.InspectUses(of.Scope.Path)
	if err != nil {
		return
	}
	r.globals[of] = slices.ContainsFunc(variablesOf(seen), func(p variablePlace) bool {
		return p.global && p.name == of.Name && p.scope == of.Scope.Span
	})
	s.Read(func(in Declarations) {
		class, m, ok := memberOf(seen.Scan, of.Scope.Span)
		if !ok {
			return
		}
		p, ok := parameterNamed(m, of.Name)
		if !ok {
			return
		}
		at := memberAt(m)
		r.parameters[at] = append(r.parameters[at], of.Name)
		if class == (codex.ClassLike{}) {
			return
		}
		if p.Flags()&symbols.Promoted != 0 {
			r.include(Symbol{Kind: SymbolProperty, Class: class.Name(), Name: of.Name})
		}
		if token.EqualFoldASCII(m.Name(), token.TextConstructor) {
			return
		}
		family := referenceSearch{members: map[Location]bool{}, families: map[string]struct{}{}}
		family.widen(SymbolOf(class, m), in)
		for other := range family.members {
			if other != at {
				r.related[other] = append(r.related[other], of.Name)
			}
		}
	})
}

func memberOf(f *codex.File, code ast.Span) (codex.ClassLike, codex.Member, bool) {
	for fn := range f.Functions() {
		if fn.Span() == code {
			return codex.ClassLike{}, fn, true
		}
	}
	for class := range f.Classes() {
		for m := range class.Members(codex.Unnoted{}) {
			if m.Kind() == symbols.Method && m.Origin() == codex.Declared && m.Span() == code {
				return class, m, true
			}
		}
	}
	return codex.ClassLike{}, codex.Member{}, false
}

func parameterNamed(m codex.Member, name string) (codex.Param, bool) {
	for p := range m.Params() {
		if p.Name() == name {
			return p, true
		}
	}
	return codex.Param{}, false
}

// parametersNamed gives the parameters that a named argument of a node is for.
func parametersNamed(seen Inspection, n ast.Node, name string, in Declarations, add func(Symbol)) {
	for _, use := range seen.Uses(n.ID()) {
		of, ok := declared(use, in)
		if !ok || use.Kind != analyzer.UseCall {
			continue
		}
		if _, ok := parameterNamed(of.Member, name); ok {
			add(Symbol{Kind: SymbolVariable, Name: name, Scope: codeAtMember(of.Member)})
		}
	}
}

// variables adds the places of variables. One of the program is known in its own file only.
func (f *fileReferences) variables() {
	if len(f.variablesAsked) == 0 {
		return
	}
	places := variablesOf(f.seen)
	for _, asked := range f.variablesAsked {
		of, searches := asked.of, []int{asked.search}
		own := of.Scope.Path == f.path
		var first variablePlace
		if own {
			first, _ = declaringPlace(places, of)
		}
		for _, p := range places {
			place := Reference{Span: p.at, Node: p.node}
			within := own && p.scope == of.Scope.Span
			switch {
			case within && p == first:
				place.Kind = ReferenceDeclares
			case within && p.name == of.Name:
				place.Kind, place.Key = ReferenceNames, p.key
			case within && !p.named(), p.global && p.name == of.Name && asked.global:
				place.Kind = ReferenceMayName
			default:
				continue
			}
			f.add(searches, place)
		}
	}
}
