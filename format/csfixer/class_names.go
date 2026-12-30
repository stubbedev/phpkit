package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// importedName is a whole name, without a \ before it, and the one that stands for it.
type importedName struct {
	full, short string
}

// importedNames has the classes that a namespace imports, to find them by either name.
type importedNames struct {
	all []importedName
	// byShort has the whole names by the short ones in lower case.
	byShort map[string]string
	byFull  map[string]string
	// byFolded has the short names by the whole ones with the last part in lower case.
	byFolded map[string]string
}

// put adds a name, or gives one that is there another short name. After the last one, index is due.
func (n *importedNames) put(full, short string) {
	if at := slices.IndexFunc(n.all, func(use importedName) bool { return use.full == full }); at >= 0 {
		n.all[at].short = short
		return
	}
	n.all = append(n.all, importedName{full: full, short: short})
}

func (n *importedNames) index() {
	n.byShort = make(map[string]string, len(n.all))
	n.byFull = make(map[string]string, len(n.all))
	n.byFolded = make(map[string]string, len(n.all))
	for _, use := range n.all {
		n.byShort[token.ToLowerASCII(use.short)] = use.full
		n.byFull[use.full] = use.short
		n.byFolded[foldLastPart(use.full)] = use.short
	}
}

func foldLastPart(name string) string {
	last := strings.LastIndexByte(name, token.CharBackslash) + 1
	return name[:last] + token.ToLowerASCII(name[last:])
}

func firstPart(name string) (first, rest string) {
	if at := strings.IndexByte(name, token.CharBackslash); at >= 0 {
		return name[:at], name[at:]
	}
	return name, token.TextNone
}

func lastPart(name string) string {
	return name[strings.LastIndexByte(name, token.CharBackslash)+1:]
}

func isQualified(name string) bool {
	return strings.IndexByte(name, token.CharBackslash) >= 0
}

func isFullyQualified(name string) bool {
	return strings.HasPrefix(name, token.TextNamespaceSeparator)
}

// localName is a name that a docblock declares, as that of a template, for as long as a block is open.
type localName struct {
	depth int
	name  string
}

// classNames tells what the names of classes in a namespace are of and how to write them.
type classNames struct {
	namespace string
	// leadingSlash tells to write names in the global namespace with a \ before them.
	leadingSlash bool
	uses         importedNames
	local        []localName
}

func (c *classNames) isReserved(name string) bool {
	return !isQualified(name) && (tokens.IsReservedType(name) ||
		slices.ContainsFunc(c.local, func(l localName) bool { return l.name == name }))
}

func (c *classNames) reserve(depth int, name string) {
	c.local = append(c.local, localName{depth: depth, name: name})
}

func (c *classNames) leave(depth int) {
	c.local = slices.DeleteFunc(c.local, func(l localName) bool { return l.depth == depth })
}

// importedAs gives the whole name of what the first part of a name stands for when that is imported.
func (c *classNames) importedAs(name string) (string, bool) {
	first, _ := firstPart(name)
	full, ok := c.uses.byShort[token.ToLowerASCII(first)]
	return full, ok
}

// resolve gives the whole name of one as it is written.
func (c *classNames) resolve(name string) string {
	if isFullyQualified(name) {
		return name[1:]
	}
	if c.isReserved(name) {
		return name
	}
	if full, ok := c.importedAs(name); ok {
		_, rest := firstPart(name)
		return full + rest
	}
	if c.namespace == token.TextNone {
		return name
	}
	return c.namespace + token.TextNamespaceSeparator + name
}

// shorten gives the shortest way to write a whole name.
func (c *classNames) shorten(full string) string {
	if c.isReserved(full) {
		return full
	}
	if short, ok := c.shortByImport(full); ok {
		return short
	}
	if rest, ok := c.inNamespace(full); ok {
		return rest
	}
	if short, ok := c.uses.byFolded[foldLastPart(full)]; ok && !c.isReserved(short) {
		return short
	}
	if _, imported := c.importedAs(full); imported || c.leadingSlash || c.namespace != token.TextNone {
		return token.TextNamespaceSeparator + full
	}
	return full
}

// inNamespace gives what follows the namespace in a whole name that is in it.
func (c *classNames) inNamespace(full string) (string, bool) {
	rest, ok := strings.CutPrefix(full, c.namespace+token.TextNamespaceSeparator)
	if !ok || c.isReserved(rest) {
		return token.TextNone, false
	}
	_, imported := c.importedAs(rest)
	return rest, !imported
}

// shortByImport writes a whole name with the import of the longest part of it. One of a namespace that
// the name could be written in without an import does not count.
func (c *classNames) shortByImport(full string) (string, bool) {
	least := 0
	if _, ok := c.inNamespace(full); ok {
		least = len(c.namespace) + 1
	}
	for end := len(full); end > least; end = strings.LastIndexByte(full[:end], token.CharBackslash) {
		if short, ok := c.uses.byFull[full[:end]]; ok {
			if name := short + full[end:]; !c.isReserved(name) {
				return name, true
			}
		}
	}
	return token.TextNone, false
}
