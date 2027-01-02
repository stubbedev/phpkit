package refactor

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
)

// Rule is what a Refactoring does. Its name stays the same, and none is also that of an
// analyzer.Code.
type Rule uint8

const (
	ExtractVariable Rule = iota
	ExtractConstant
	ExtractMethod
	ExtractInterface
	InlineVariable
	InlineCall
	PullUp
	PromoteProperties
	ArrowFunction
	SwitchToMatch
	NativeType
	rules
)

const (
	ruleExtractVariable   = "extract-variable"
	ruleExtractConstant   = "extract-constant"
	ruleExtractMethod     = "extract-method"
	ruleExtractInterface  = "extract-interface"
	ruleInlineVariable    = "inline-variable"
	ruleInlineCall        = "inline-call"
	rulePullUp            = "pull-up"
	rulePromoteProperties = "promote-properties"
	ruleArrowFunction     = "arrow-function"
	ruleSwitchToMatch     = "switch-to-match"
	ruleNativeType        = "native-type"
)

// ruleInfo is how a rule is found. It starts from a node of the kinds, or for At also from those
// that are near, when the cursor is on the handle of the innermost of them. A rule that selects
// starts from the text that somebody selected.
type ruleInfo struct {
	name    string
	kind    Kind
	simpler bool
	selects bool
	kinds   []ast.Kind
	near    []ast.Kind
	handle  func(ast.Node) ast.Span
	find    func(*work, ast.Node)
}

var ruleTable = [rules]ruleInfo{
	ExtractVariable:  {name: ruleExtractVariable, kind: Extract, selects: true, find: (*work).extractVariable},
	ExtractConstant:  {name: ruleExtractConstant, kind: Extract, selects: true, find: (*work).extractConstant},
	ExtractMethod:    {name: ruleExtractMethod, kind: Extract, selects: true, find: (*work).extractMethod},
	ExtractInterface: {name: ruleExtractInterface, kind: Extract, kinds: []ast.Kind{ast.KindClassDecl, ast.KindEnumDecl}, handle: nameOf, find: (*work).extractInterface},
	InlineVariable:   {name: ruleInlineVariable, kind: Inline, kinds: []ast.Kind{ast.KindAssign}, near: []ast.Kind{ast.KindVariable}, handle: nameOf, find: (*work).inlineVariable},
	InlineCall:       {name: ruleInlineCall, kind: Inline, kinds: []ast.Kind{ast.KindCall, ast.KindMethodCall, ast.KindStaticCall}, handle: nameOf, find: (*work).inlineCall},
	PullUp:           {name: rulePullUp, kind: MoveCode, kinds: []ast.Kind{ast.KindMethod, ast.KindClassConst}, handle: nameOf, find: (*work).pullUp},
	PromoteProperties: {
		name: rulePromoteProperties, kind: Rewrite, kinds: []ast.Kind{ast.KindMethod}, near: []ast.Kind{ast.KindProperty}, handle: ast.Node.Span, find: (*work).promote,
	},
	ArrowFunction: {name: ruleArrowFunction, kind: Rewrite, simpler: true, kinds: []ast.Kind{ast.KindClosure}, handle: ast.Node.Span, find: (*work).toArrow},
	SwitchToMatch: {name: ruleSwitchToMatch, kind: Rewrite, simpler: true, kinds: []ast.Kind{ast.KindSwitch}, handle: beforeCases, find: (*work).toMatch},
	NativeType: {
		name: ruleNativeType, kind: Rewrite, kinds: []ast.Kind{ast.KindParam, ast.KindMethod, ast.KindFunctionDecl, ast.KindProperty}, handle: nameOf, find: (*work).toNative,
	},
}

func (r Rule) String() string { return ruleTable[r].name }

// Rules gives all of them.
func Rules() []Rule {
	all := make([]Rule, rules)
	for r := range all {
		all[r] = Rule(r)
	}
	return all
}

// RuleOf gives the rule of a name.
func RuleOf(name string) (Rule, bool) {
	at := slices.IndexFunc(ruleTable[:], func(is ruleInfo) bool { return is.name == name })
	return Rule(max(at, 0)), at >= 0
}

// start looks for a rule at the place of a question.
func (is *ruleInfo) start(w *work) {
	if is.selects {
		is.find(w, w.chain[len(w.chain)-1])
		return
	}
	for i, n := range slices.Backward(w.chain) {
		if slices.Contains(is.kinds, n.Kind()) || slices.Contains(is.near, n.Kind()) {
			if is.handle(n).Covers(w.at) {
				w.chain = w.chain[:i+1]
				is.find(w, n)
			}
			return
		}
	}
}

// RuleSet is some of the rules.
type RuleSet uint64

func (s RuleSet) Has(r Rule) bool { return s&(1<<r) != 0 }

func (s RuleSet) With(r Rule) RuleSet { return s | 1<<r }

// Preset is a set of rules with a name.
type Preset uint8

const (
	// Simplify has the rules that always make code simpler: with fewer branches, or with as many
	// and less nesting, or with less of both to read. What is a matter of choice is not in it, as
	// extracting, moving and promoting are.
	Simplify Preset = iota
	presets
)

const presetSimplify = "simplify"

var presetNames = [presets]string{Simplify: presetSimplify}

func (p Preset) String() string { return presetNames[p] }

// Rules gives the rules of a preset.
func (p Preset) Rules() (set RuleSet) {
	for r := range rules {
		if ruleTable[r].simpler {
			set = set.With(r)
		}
	}
	return set
}

// Presets gives all of them.
func Presets() []Preset { return []Preset{Simplify} }

// PresetOf gives the preset of a name.
func PresetOf(name string) (Preset, bool) {
	at := slices.Index(presetNames[:], name)
	return Preset(max(at, 0)), at >= 0
}

// nameOf gives where a node has the name that it declares or uses.
func nameOf(n ast.Node) ast.Span {
	switch n.Kind() {
	case ast.KindAssign:
		return ast.Narrow[ast.Assign](n).Target().Span()
	case ast.KindCall:
		return ast.Narrow[ast.Call](n).Callee().Span()
	case ast.KindMethodCall:
		return ast.Narrow[ast.MethodCall](n).Name().Span()
	case ast.KindStaticCall:
		return ast.Narrow[ast.StaticCall](n).Name().Span()
	case ast.KindMethod:
		return ast.Narrow[ast.Method](n).Name().Span()
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](n).Name().Span()
	case ast.KindClassConst:
		return ast.Narrow[ast.ClassConst](n).Items().At(0).Name().Span()
	case ast.KindProperty:
		return ast.Narrow[ast.Property](n).Items().At(0).Var().Span()
	case ast.KindParam:
		return ast.Narrow[ast.Param](n).Var().Span()
	case ast.KindClassDecl:
		if name := ast.Narrow[ast.ClassDecl](n).Name(); !name.IsNil() {
			return name.Span()
		}
	case ast.KindEnumDecl:
		return ast.Narrow[ast.EnumDecl](n).Name().Span()
	}
	return n.Span()
}

func beforeCases(n ast.Node) ast.Span {
	at := n.Span()
	if cases := ast.Narrow[ast.Switch](n).Cases(); cases.Len() > 0 {
		at.End = cases.At(0).Span().Start
	}
	return at
}
