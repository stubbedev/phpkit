package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// shortNames has whole names by the short ones in lower case, in the order in which these were given.
type shortNames struct {
	keys []string
	full map[string]string
}

func (n *shortNames) has(short string) bool {
	_, ok := n.full[token.ToLowerASCII(short)]
	return ok
}

func (n *shortNames) put(short, full string) {
	key := token.ToLowerASCII(short)
	if _, ok := n.full[key]; !ok {
		n.keys = append(n.keys, key)
	}
	n.full[key] = full
}

func (n *shortNames) remove(short string) {
	key := token.ToLowerASCII(short)
	delete(n.full, key)
	n.keys = slices.DeleteFunc(n.keys, func(k string) bool { return k == key })
}

// importDiscovered adds imports for the names that were discovered and gives the whole names of them.
func (s *nameShortener) importDiscovered() []string {
	names := &shortNames{full: map[string]string{}}
	if s.namespace == token.TextNone {
		for _, name := range s.discovered {
			if first, _ := firstPart(name); first != token.TextNone {
				names.put(first, s.resolve(first))
			}
		}
	}
	for _, use := range s.uses.all {
		names.put(use.short, use.full)
	}
	slices.SortStableFunc(s.discovered, func(a, b string) int {
		if first := isFullyQualified(a); first != isFullyQualified(b) {
			if first {
				return 1
			}
			return -1
		}
		return cmp.Compare(strings.Count(a, token.TextNamespaceSeparator), strings.Count(b, token.TextNamespaceSeparator))
	})
	for _, name := range s.discovered {
		s.giveShortName(names, name)
	}
	for _, use := range s.uses.all {
		if token.EqualFoldASCII(names.full[token.ToLowerASCII(use.short)], use.full) {
			names.remove(use.short)
		}
	}
	return s.addImports(names)
}

// giveShortName lets the last part of a name stand for it, or, for one that is written from the
// namespace on, that of the closest name it is in, unless something else has it.
func (s *nameShortener) giveShortName(names *shortNames, name string) {
	for {
		if last := lastPart(name); !names.has(last) && s.mayImport(name) {
			names.put(last, s.resolve(name))
			return
		}
		if isFullyQualified(name) || s.namespace == token.TextNone || !isQualified(name) {
			return
		}
		name = name[:strings.LastIndexByte(name, token.CharBackslash)]
	}
}

func (s *nameShortener) mayImport(name string) bool {
	if isFullyQualified(name) || !isQualified(name) {
		return true
	}
	_, imported := s.importedAs(name)
	return s.namespace == token.TextNone && !imported
}

func (s *nameShortener) addImports(names *shortNames) []string {
	without := classNames{namespace: s.namespace, leadingSlash: s.classNames.leadingSlash}
	added := map[string]string{}
	var order []string
	for _, key := range names.keys {
		full := names.full[key]
		short := lastPart(full)
		if !isQualified(strings.TrimLeft(without.shorten(full), token.TextNamespaceSeparator)) || s.isReserved(short) {
			continue
		}
		s.uses.put(full, short)
		if _, ok := added[short]; !ok {
			order = append(order, short)
		}
		added[short] = full
	}
	s.uses.index()
	imports := make([]string, len(order))
	for i, short := range order {
		imports[i] = added[short]
	}
	return imports
}
