package analyzer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	everyItem      = token.TextNone
	someItem       = string(rune(token.CharAsterisk))
	sharedValueKey = "\\shared\\"
	itemSuffix     = dimOpen + everyItem + dimClose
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

func computedItem(item string) bool {
	return item != everyItem && item != someItem && !literalItem(item)
}

func mayBeOneItem(x, y string) bool {
	switch {
	case x == y, x == everyItem, y == everyItem:
		return true
	case x == someItem, y == someItem:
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

func (s *scope) throughout(key, item string, replaced func(string) bool) string {
	array, held, ok := splitItem(key)
	if !ok {
		return key
	}
	outer := s.throughout(array, item, replaced)
	if replaced(held) {
		return s.arena.Text(outer, dimOpen, item, dimClose)
	}
	if len(outer) == len(array) {
		return key
	}
	return s.arena.Text(outer, dimOpen, held, dimClose)
}

func (s *scope) appendSharing(keys []string, key string) []string {
	mark := len(keys)
	add := func(key string) {
		if !slices.Contains(keys[mark:], key) {
			keys = append(keys, key)
		}
	}
	add(key)
	for next := mark; next < len(keys) && next-mark < objectAliasClassLimit; next++ {
		key := keys[next]
		add(s.throughout(key, someItem, computedItem))
		if array, item, ok := splitItem(key); ok && item != everyItem && s.reached(repeatedKey, key) {
			add(array + itemSuffix)
		}
		class := s.pushAliasesOf(key)
		for _, alias := range class {
			add(alias.key)
		}
		s.popAliasClass(class)
		s.sharedWith(key, add)
		if _, _, ok := splitItem(key); !ok {
			continue
		}
		edges := s.pushAliases()
		for _, e := range edges {
			if mayHoldOne(key, e.side) {
				add(e.other)
			}
			if mayHoldOne(key, e.other) {
				add(e.side)
			}
		}
		s.popAliases(edges)
	}
	return keys
}

func (s *scope) share(from, to string, certain bool) {
	var sharingBuf [aliasBuffer]string
	if strings.HasSuffix(to, itemSuffix) && slices.Contains(s.appendSharing(sharingBuf[:0], from), to) {
		s.enterState(repeatedKey, to)
	}
	for _, state := range valueStates {
		if s.reached(state.key, from) {
			s.enterState(state.key, to)
		}
	}
	s.linkObjects(from, to, certain && namesOne(from) && namesOne(to))
	if readsMember(from) || readsMember(to) || readsStatic(from) || readsStatic(to) {
		s.put(variable{name: s.arena.Text(sharedValueKey, token.TextVariablePrefix, from, objectAliasSeparator, token.TextVariablePrefix, to), path: true})
	}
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

func (s *scope) sharedWith(key string, visit func(string)) {
	for _, v := range s.vars {
		rest, ok := labelled(v.name, sharedValueKey)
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
		text := everyItem
		switch key := item.Key(); key.Kind() {
		case types.KindIntLit:
			text = strconv.FormatInt(key.IntValue(), 10)
		case types.KindStringLit:
			text = string(rune(token.CharSingleQuote)) + key.Literal() + string(rune(token.CharSingleQuote))
		}
		if can, deeper := a.handleable(item.Value()); can&^unsure != 0 {
			s.share(itemsAt(s.arena.Text(from, dimOpen, text, dimClose), deeper), itemsAt(s.arena.Text(to, dimOpen, text, dimClose), deeper), true)
		}
	}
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
