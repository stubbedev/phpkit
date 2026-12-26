package analyzer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	everyItem      = token.TextNone
	someItem       = string(rune(token.CharAsterisk))
	sharedValueKey = "\\shared\\"
	takenItemsKey  = "\\taken\\"
	itemSuffix     = dimOpen + everyItem + dimClose

	shiftedItemLimit = 32
)

func splitItem(key string) (array, item string, ok bool) {
	if !strings.HasSuffix(key, dimClose) {
		return token.TextNone, token.TextNone, false
	}
	depth := 0
	for i := len(key) - 1; i > 0; i-- {
		switch key[i] {
		case token.CharRightBracket:
			depth++
		case token.CharLeftBracket:
			if depth--; depth == 0 {
				return key[:i], key[i+1 : len(key)-1], true
			}
		}
	}
	return token.TextNone, token.TextNone, false
}

func literalItem(item string) bool {
	return item != everyItem && (strings.IndexByte(quotes, item[0]) >= 0 || token.IsDigit(item[0]))
}

func isSomeItem(item string) bool { return strings.HasPrefix(item, someItem) }

func computedItem(item string) bool {
	return item != everyItem && !isSomeItem(item) && !literalItem(item)
}

func someItemOf(item string) string {
	var found strings.Builder
	for _, rest, more := strings.Cut(item, token.TextVariablePrefix); more; _, rest, more = strings.Cut(rest, token.TextVariablePrefix) {
		end := 0
		for end < len(rest) && lexer.IsLabelChar(rest[end]) {
			end++
		}
		found.WriteString(someItem)
		found.WriteString(rest[:end])
	}
	if found.Len() == 0 {
		return someItem
	}
	return found.String()
}

func readsVariable(some string, names []string) bool {
	return slices.ContainsFunc(strings.Split(some, someItem), func(name string) bool { return name != token.TextNone && slices.Contains(names, name) })
}

func mayBeOneItem(x, y string) bool {
	switch {
	case x == y, x == everyItem, y == everyItem:
		return true
	case isSomeItem(x), isSomeItem(y):
		return !computedItem(x) && !computedItem(y)
	case literalItem(x) && literalItem(y):
		return strings.Trim(x, quotes) == strings.Trim(y, quotes)
	}
	return true
}

func mayHoldOne(x, y string) bool {
	if x == y {
		return true
	}
	array, item, ok := splitItem(x)
	if !ok {
		return false
	}
	other, held, ok := splitItem(y)
	return ok && mayBeOneItem(item, held) && mayHoldOne(array, other)
}

func (s *scope) eachGeneral(key string, visit func(string)) {
	rest := token.TextNone
	for array, item, ok := splitItem(key); ok; array, item, ok = splitItem(array) {
		computed := computedItem(item)
		if computed {
			item = someItemOf(item)
		}
		rest = s.arena.Text(dimOpen, item, dimClose, rest)
		if computed {
			visit(s.arena.Text(array, rest))
		}
	}
}

func holdsItemOf(keys []string, key string) bool {
	array, _, ok := splitItem(key)
	return ok && slices.ContainsFunc(keys, func(known string) bool {
		of, _, held := splitItem(known)
		return held && of == array
	})
}

func (s *scope) throughout(key string, replaced func(item string) (string, bool)) string {
	array, held, ok := splitItem(key)
	if !ok {
		return key
	}
	outer := s.throughout(array, replaced)
	if item, ok := replaced(held); ok {
		return s.arena.Text(outer, dimOpen, item, dimClose)
	}
	if outer == array {
		return key
	}
	return s.arena.Text(outer, dimOpen, held, dimClose)
}

func (s *scope) appendSharing(keys []string, key string) []string {
	mark := len(keys)
	keys = s.appendLinked(keys, key)
	for _, known := range keys[mark:] {
		s.eachLinked(takenItemsKey, known, func(other string) {
			var linkedBuf [aliasBuffer]string
			for _, linked := range s.appendLinked(linkedBuf[:0], other) {
				if !slices.Contains(keys[mark:], linked) {
					keys = append(keys, linked)
				}
			}
		})
	}
	return keys
}

func (s *scope) appendLinked(keys []string, key string) []string {
	mark := len(keys)
	add := func(key string) {
		if !slices.Contains(keys[mark:], key) {
			keys = append(keys, key)
		}
	}
	add(key)
	one := true
	for next := mark; next < len(keys) && next-mark < objectAliasClassLimit; next++ {
		key := keys[next]
		s.eachGeneral(key, add)
		if array, item, ok := splitItem(key); ok && item != everyItem && s.reached(repeatedKey, key) {
			add(array + itemSuffix)
		}
		class := s.pushAliasesOf(key)
		one = one && namesOne(key) && !slices.ContainsFunc(class, func(alias aliasedObject) bool { return !namesOne(alias.key) })
		across := func(key string) {
			if one || !holdsItemOf(keys[mark:], key) {
				add(key)
			}
		}
		for _, alias := range class {
			across(alias.key)
		}
		s.popAliasClass(class)
		s.eachLinked(sharedValueKey, key, add)
		if _, _, ok := splitItem(key); !ok {
			continue
		}
		edges := s.pushAliases()
		for _, e := range edges {
			if mayHoldOne(key, e.side) {
				across(e.other)
			}
			if mayHoldOne(key, e.other) {
				across(e.side)
			}
		}
		s.popAliases(edges)
	}
	return keys
}

func (s *scope) share(from, to string, certain bool) {
	s.tie(from, to, certain)
	for _, state := range valueStates {
		if s.reached(state.key, from) {
			s.enterState(state.key, to)
		}
	}
}

func (s *scope) tie(from, to string, certain bool) {
	s.repeatHeld(from, to)
	s.linkObjects(from, to, certain && namesOne(from) && namesOne(to))
	if readsMember(from) || readsMember(to) || readsStatic(from) || readsStatic(to) {
		s.putLink(sharedValueKey, from, to)
	}
}

func (s *scope) tieTaken(from, to string) {
	s.repeatHeld(from, to)
	s.putLink(takenItemsKey, from, to)
}

func (s *scope) repeatHeld(from, to string) {
	var sharingBuf [aliasBuffer]string
	if strings.HasSuffix(to, itemSuffix) && slices.Contains(s.appendSharing(sharingBuf[:0], from), to) {
		s.enterState(repeatedKey, to)
	}
}

func (s *scope) putLink(label, from, to string) {
	s.put(variable{name: s.arena.Text(label, token.TextVariablePrefix, from, objectAliasSeparator, token.TextVariablePrefix, to), path: true})
}

func (s *scope) valuesFollowed() []variable {
	var followed []variable
	for _, v := range s.vars {
		if isValueStateKey(v.name) && (readsMember(v.name) || readsStatic(v.name)) {
			followed = append(followed, v)
		}
	}
	return followed
}

func (s *scope) followAgain(values []variable) {
	for _, v := range values {
		if s.find(v.name) < 0 {
			s.vars = append(s.vars, v)
		}
	}
}

func (s *scope) eachLinked(label, key string, visit func(string)) {
	for _, v := range s.vars {
		rest, ok := labelled(v.name, label)
		if !ok {
			continue
		}
		from, to, _ := strings.Cut(rest, objectAliasSeparator+token.TextVariablePrefix)
		if mayHoldOne(key, from) {
			visit(to)
		}
		if mayHoldOne(key, to) {
			visit(from)
		}
	}
}

func namesOne(key string) bool {
	_, item, ok := splitItem(key)
	return !ok || literalItem(item)
}

func (s *scope) itemKey(array string, item ast.ArrayItem, position int, src string) string {
	text := everyItem
	switch {
	case !item.Key().IsNil():
		text = item.Key().Span().Text(src)
	case position >= 0:
		text = strconv.Itoa(position)
	}
	return s.arena.Text(array, dimOpen, text, dimClose)
}

func eachItem(items ast.Nodes[ast.ArrayItem], visit func(item ast.ArrayItem, position int)) {
	position := 0
	for _, item := range items.All() {
		if !item.IsNil() {
			if !item.Key().IsNil() || item.Unpack() {
				position = -1
			}
			visit(item, position)
		}
		if position >= 0 {
			position++
		}
	}
}

func (a *Analyzer) itemsShared(from, to string, held types.Type, depth int, s *scope) {
	if held.Kind() != types.KindShape || held.Unsealed() {
		s.share(itemsAt(from, depth), itemsAt(to, depth), true)
		return
	}
	for item := range held.Elems() {
		text := itemText(item.Key())
		if can, deeper := a.handleable(item.Value()); can&^unsure != 0 {
			s.share(itemsAt(s.arena.Text(from, dimOpen, text, dimClose), deeper), itemsAt(s.arena.Text(to, dimOpen, text, dimClose), deeper), true)
		}
	}
}

func itemText(key types.Type) string {
	switch key.Kind() {
	case types.KindIntLit:
		return strconv.FormatInt(key.IntValue(), 10)
	case types.KindStringLit:
		return string(rune(token.CharSingleQuote)) + key.Literal() + string(rune(token.CharSingleQuote))
	}
	return everyItem
}

func (s *scope) appendLinkedItems(keys []string, array string) []string {
	edges := s.pushAliases()
	for _, e := range edges {
		for _, side := range [...]string{e.side, e.other} {
			if of, _, ok := splitItem(side); ok && of == array && !slices.Contains(keys, side) {
				keys = append(keys, side)
			}
		}
	}
	s.popAliases(edges)
	return keys
}

func (s *scope) heldTwice(keys []string) bool {
	var buf [aliasBuffer]string
	for i, key := range keys {
		sharing := s.appendSharing(buf[:0], key)
		if slices.ContainsFunc(keys[i+1:], func(other string) bool {
			return other == key || !mayHoldOne(key, other) && slices.Contains(sharing, other)
		}) {
			return true
		}
	}
	return false
}

func (s *scope) shiftItems(array string, by int, known bool) {
	opened := token.TextVariablePrefix + array + dimOpen
	var shifted []variable
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool {
		if !isValueStateKey(v.name) && !isObjectAliasKey(v.name) || !strings.Contains(v.name, opened) {
			return false
		}
		if name, ok := shiftedKey(v.name, opened, by, known); ok {
			v.name = name
			shifted = append(shifted, v)
		}
		return true
	})
	for _, v := range shifted {
		s.put(v)
	}
}

func shiftedKey(key, opened string, by int, known bool) (string, bool) {
	before, rest, found := strings.Cut(key, opened)
	if !found {
		return key, true
	}
	end := strings.IndexByte(rest, token.CharRightBracket)
	if end < 0 {
		return token.TextNone, false
	}
	item := rest[:end]
	if computedItem(item) {
		return token.TextNone, false
	}
	if at, err := strconv.Atoi(item); err == nil {
		switch {
		case !known:
			item = everyItem
		case at+by > shiftedItemLimit:
			return token.TextNone, false
		default:
			item = strconv.Itoa(at + by)
		}
	}
	after, ok := shiftedKey(rest[end:], opened, by, known)
	return before + opened + item + after, ok
}

func (a *Analyzer) itemsTaken(target, value ast.Expr, s *scope) {
	array, known := a.valueHolder(value)
	given, literal := ast.As[ast.Array](value)
	if !known && !literal {
		return
	}
	eachItem(codex.Destructured(target), func(item ast.ArrayItem, position int) {
		to, ok := a.valueHolder(item.Value())
		if !ok {
			return
		}
		if known {
			s.share(s.itemKey(array, item, position, a.src.Text), to, true)
			return
		}
		eachItem(given.Items(), func(from ast.ArrayItem, at int) {
			key, ok := a.valueHolder(from.Value())
			if ok && mayHoldOne(s.itemKey(token.TextVariablePrefix, item, position, a.src.Text), s.itemKey(token.TextVariablePrefix, from, at, a.src.Text)) {
				s.share(key, to, true)
			}
		})
	})
}
