package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// The kinds of elements that are ordered. Those that depend on modifiers have them after their name.
const (
	orderConstruct = "construct"
	orderDestruct  = "destruct"
	orderMagic     = "magic"
	orderPhpUnit   = "phpunit"

	orderAnd       = "_"
	orderAbstract  = orderAnd + token.TextAbstract
	orderStatic    = orderAnd + token.TextStatic
	orderReadonly  = orderAnd + token.TextReadonly
	orderPublic    = orderAnd + token.TextPublic
	orderProtected = orderAnd + token.TextProtected
	orderPrivate   = orderAnd + token.TextPrivate

	orderMethodNamed = valueMethod + ":"
)

const (
	phpUnitSetUpBeforeClass     = "setUpBeforeClass"
	phpUnitDoSetUpBeforeClass   = "doSetUpBeforeClass"
	phpUnitTearDownAfterClass   = "tearDownAfterClass"
	phpUnitDoTearDownAfterClass = "doTearDownAfterClass"
	phpUnitDoSetUp              = "doSetUp"
	phpUnitPreConditions        = "assertPreConditions"
	phpUnitPostConditions       = "assertPostConditions"
	phpUnitDoTearDown           = "doTearDown"
)

// orderParents gives for a kind the wider ones that it is ordered as, when it is not in the
// configuration itself. The wider ones are before it.
var orderParents = []struct {
	kind    string
	parents []string
}{
	{kind: valueUseTrait},
	{kind: valuePublic},
	{kind: valueProtected},
	{kind: valuePrivate},
	{valueCase, []string{valuePublic}},
	{kind: valueConstant},
	{valueConstant + orderPublic, []string{valueConstant, valuePublic}},
	{valueConstant + orderProtected, []string{valueConstant, valueProtected}},
	{valueConstant + orderPrivate, []string{valueConstant, valuePrivate}},
	{kind: valueProperty},
	{valueProperty + orderStatic, []string{valueProperty}},
	{valueProperty + orderPublic, []string{valueProperty, valuePublic}},
	{valueProperty + orderProtected, []string{valueProperty, valueProtected}},
	{valueProperty + orderPrivate, []string{valueProperty, valuePrivate}},
	{valueProperty + orderPublic + orderAbstract, []string{valueProperty + orderAbstract, valueProperty + orderPublic}},
	{valueProperty + orderPublic + orderReadonly, []string{valueProperty + orderReadonly, valueProperty + orderPublic}},
	{valueProperty + orderProtected + orderAbstract, []string{valueProperty + orderAbstract, valueProperty + orderProtected}},
	{valueProperty + orderProtected + orderReadonly, []string{valueProperty + orderReadonly, valueProperty + orderProtected}},
	{valueProperty + orderPrivate + orderReadonly, []string{valueProperty + orderReadonly, valueProperty + orderPrivate}},
	{valueProperty + orderPublic + orderStatic, []string{valueProperty + orderStatic, valueProperty + orderPublic}},
	{valueProperty + orderProtected + orderStatic, []string{valueProperty + orderStatic, valueProperty + orderProtected}},
	{valueProperty + orderPrivate + orderStatic, []string{valueProperty + orderStatic, valueProperty + orderPrivate}},
	{kind: valueMethod},
	{valueMethod + orderAbstract, []string{valueMethod}},
	{valueMethod + orderStatic, []string{valueMethod}},
	{valueMethod + orderPublic, []string{valueMethod, valuePublic}},
	{valueMethod + orderProtected, []string{valueMethod, valueProtected}},
	{valueMethod + orderPrivate, []string{valueMethod, valuePrivate}},
	{valueMethod + orderPublic + orderAbstract, []string{valueMethod + orderAbstract, valueMethod + orderPublic}},
	{valueMethod + orderProtected + orderAbstract, []string{valueMethod + orderAbstract, valueMethod + orderProtected}},
	{valueMethod + orderPrivate + orderAbstract, []string{valueMethod + orderAbstract, valueMethod + orderPrivate}},
	{
		valueMethod + orderPublic + orderAbstract + orderStatic,
		[]string{valueMethod + orderAbstract, valueMethod + orderStatic, valueMethod + orderPublic},
	},
	{
		valueMethod + orderProtected + orderAbstract + orderStatic,
		[]string{valueMethod + orderAbstract, valueMethod + orderStatic, valueMethod + orderProtected},
	},
	{
		valueMethod + orderPrivate + orderAbstract + orderStatic,
		[]string{valueMethod + orderAbstract, valueMethod + orderStatic, valueMethod + orderPrivate},
	},
	{valueMethod + orderPublic + orderStatic, []string{valueMethod + orderStatic, valueMethod + orderPublic}},
	{valueMethod + orderProtected + orderStatic, []string{valueMethod + orderStatic, valueMethod + orderProtected}},
	{valueMethod + orderPrivate + orderStatic, []string{valueMethod + orderStatic, valueMethod + orderPrivate}},
}

var (
	orderSpecials = []string{orderConstruct, orderDestruct, orderMagic, orderPhpUnit}
	orderDefault  = []string{
		valueUseTrait, valueCase,
		valueConstant + orderPublic, valueConstant + orderProtected, valueConstant + orderPrivate,
		valueProperty + orderPublic, valueProperty + orderProtected, valueProperty + orderPrivate,
		orderConstruct, orderDestruct, orderMagic, orderPhpUnit,
		valueMethod + orderPublic, valueMethod + orderProtected, valueMethod + orderPrivate,
	}
	// orderPhpUnitMethods has the methods of PHPUnit in the order that they get.
	orderPhpUnitMethods = [...]string{
		phpUnitSetUpBeforeClass, phpUnitDoSetUpBeforeClass, phpUnitTearDownAfterClass, phpUnitDoTearDownAfterClass,
		phpUnitSetUp, phpUnitDoSetUp, phpUnitPreConditions, phpUnitPostConditions, phpUnitTearDown, phpUnitDoTearDown,
	}
)

// orderStep is how far apart the positions of kinds are, so that those of PHPUnit fit in between.
const orderStep = 10

type orderedClassElements struct {
	onAny
	positions map[string]int
	compare   func(a, b string) int
}

func newOrderedClassElements(o *options) fixer {
	r := orderedClassElements{onAny: onAny(tokens.Classy), compare: textOrder(o)}
	if o.choice(optionSortAlgorithm, valueNone, valueNone, valueAlpha) == valueNone {
		r.compare = func(string, string) int { return 0 }
	}
	order := o.texts(optionOrder, orderDefault, nil)
	if !slices.ContainsFunc(order, isOrderKind) {
		o.refuse(optionIs, optionOrder, order)
	}
	r.positions = orderPositions(order)
	return r
}

func isOrderKind(name string) bool {
	if strings.HasPrefix(name, orderMethodNamed) || slices.Contains(orderSpecials, name) {
		return true
	}
	for _, k := range orderParents {
		if k.kind == name {
			return true
		}
	}
	return false
}

func orderPositions(order []string) map[string]int {
	positions := make(map[string]int, len(order)+len(orderParents))
	for i, name := range order {
		positions[name] = i * orderStep
	}
	last := len(order) * orderStep
	var unordered []string
	for _, k := range orderParents {
		if _, given := positions[k.kind]; given {
			continue
		}
		at := slices.IndexFunc(k.parents, func(parent string) bool {
			_, has := positions[parent]
			return has
		})
		if at < 0 {
			unordered = append(unordered, k.kind)
			continue
		}
		positions[k.kind] = positions[k.parents[at]]
	}
	for _, kind := range unordered {
		positions[kind] = last
	}
	return positions
}

func (r orderedClassElements) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if !f.At(i).IsClassy() {
			continue
		}
		i = f.NextOf(i, leftBrace)
		elements := f.orderedElements(i)
		if len(elements) == 0 {
			continue
		}
		end := elements[len(elements)-1].end
		if r.sort(elements) {
			f.arrangeElements(i, end, elements)
		}
		i = end
	}
}

// arrangeElements writes the elements that are after a place up to and with another in the order given.
func (f *file) arrangeElements(open, end int, elements []orderedElement) {
	arranged := make([]tokens.Token, 0, end-open)
	for _, e := range elements {
		arranged = append(arranged, f.Copy(e.start, e.end)...)
	}
	f.Override(open+1, end, arranged)
}

// sort orders the elements and tells whether that changed anything.
func (r orderedClassElements) sort(elements []orderedElement) bool {
	for i := range elements {
		elements[i].position = r.position(elements[i])
	}
	compare := func(a, b orderedElement) int {
		return cmp.Or(cmp.Compare(a.position, b.position), r.compare(a.name, b.name))
	}
	if slices.IsSortedFunc(elements, compare) {
		return false
	}
	slices.SortStableFunc(elements, compare)
	return true
}

func (r orderedClassElements) position(e orderedElement) int {
	switch e.kind {
	case valueMethod, orderMagic, orderPhpUnit:
		if position, given := r.positions[orderMethodNamed+e.name]; given {
			return position
		}
	}
	kind := e.kind
	if slices.Contains(orderSpecials, kind) {
		if position, given := r.positions[kind]; given {
			return position + e.phpUnit
		}
		kind = valueMethod
	}
	switch kind {
	case valueConstant, valueProperty, valueMethod:
		kind += orderAnd + e.visibility
		if e.abstract {
			kind += orderAbstract
		}
		if e.static {
			kind += orderStatic
		}
		if e.readonly {
			kind += orderReadonly
		}
	}
	return r.positions[kind]
}

// orderedElement is an element with what is before it from the end of the one above.
type orderedElement struct {
	start, end                 int
	kind, name, visibility     string
	abstract, static, readonly bool
	// phpUnit is the number of a method that PHPUnit calls, from 1.
	phpUnit  int
	position int
}

func (f *file) orderedElements(open int) []orderedElement {
	var elements []orderedElement
	for start := open + 1; ; {
		e, found := f.orderedElement(start)
		if !found {
			return elements
		}
		elements = append(elements, e)
		start = e.end + 1
	}
}

func (f *file) orderedElement(start int) (orderedElement, bool) {
	e := orderedElement{start: start, visibility: token.TextPublic}
	for i := start; ; i++ {
		t := f.At(i)
		switch t.Kind {
		case token.Attribute:
			i = f.BlockEnd(i)
		case token.RightBrace:
			return e, false
		case token.Abstract:
			e.abstract = true
		case token.Static:
			e.static = true
		case token.Readonly:
			e.readonly = true
		case token.Protected, token.Private:
			e.visibility = token.ToLowerASCII(t.Text)
		case tokens.UseTrait:
			return f.named(e, valueUseTrait, f.Next(i), i), true
		case token.Case:
			return f.named(e, valueCase, f.Next(i), i), true
		case token.Const:
			return f.named(e, valueConstant, f.Prev(f.NextOf(i, tokens.SetOf(token.Equals))), i), true
		case token.Variable:
			return f.named(e, valueProperty, i, i), true
		case token.Function:
			name := f.Next(i)
			e = f.named(e, valueMethod, name, i)
			if f.At(name).Is(token.Identifier) {
				e.specialize()
			}
			return e, true
		}
	}
}

func (f *file) named(e orderedElement, kind string, name, keyword int) orderedElement {
	e.kind, e.name, e.end = kind, f.At(name).Text, f.orderedEnd(keyword)
	return e
}

// specialize makes a method one of the special kinds that its name tells it is.
func (e *orderedElement) specialize() {
	at := slices.IndexFunc(orderPhpUnitMethods[:], func(name string) bool { return token.EqualFoldASCII(name, e.name) })
	switch {
	case token.EqualFoldASCII(e.name, token.TextConstructor):
		e.kind = orderConstruct
	case token.EqualFoldASCII(e.name, token.TextDestructor):
		e.kind = orderDestruct
	case at >= 0:
		e.kind, e.name, e.phpUnit = orderPhpUnit, token.ToLowerASCII(e.name), at+1
	case strings.HasPrefix(e.name, token.TextMagicPrefix):
		e.kind = orderMagic
	}
}

var elementBodies = tokens.SetOf(token.LeftParen, token.LeftBrace, token.Semicolon, tokens.HookOpen)

func (f *file) orderedEnd(i int) int {
	i = f.NextOf(i, elementBodies)
	if f.At(i).Is(token.LeftParen) {
		i = f.NextOf(f.BlockEnd(i), bodyOrEnd)
	}
	if t := f.At(i); t.Is(token.LeftBrace) || t.Is(tokens.HookOpen) {
		i = f.BlockEnd(i)
	}
	for f.At(i+1).IsWhitespaceOf(token.TextBlanks) || f.At(i+1).IsComment() {
		i++
	}
	if f.At(i).IsWhitespace() {
		i--
	}
	return i
}
