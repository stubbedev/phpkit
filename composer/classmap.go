package composer

import (
	"iter"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	quote             = string(rune(token.CharSingleQuote))
	escapedBackslash  = token.TextNamespaceSeparator + token.TextNamespaceSeparator
	space             = string(rune(token.CharSpace))
	entryIndent       = "    "
	vendorDirVariable = token.TextVariablePrefix + "vendorDir"
	baseDirVariable   = token.TextVariablePrefix + "baseDir"
	concatenation     = space + string(rune(token.CharDot)) + space
	returnArray       = token.TextReturn + space + token.TextArray + token.TextLeftParen
	arrayEnd          = string(rune(token.CharRightParen)) + string(rune(token.CharSemicolon))
	classMapStart     = token.TextNewline + returnArray + token.TextNewline
	dirsReturn        = returnArray + vendorDirVariable + string(rune(token.CharComma)) + space + baseDirVariable + arrayEnd
	entryStart        = entryIndent + quote
	entrySeparator    = space + string(rune(token.CharEquals)) + string(rune(token.CharGreaterThan)) + space
	entryEnd          = string(rune(token.CharComma)) + token.TextNewline
	pharScheme        = "phar://"
	pharPrefix        = quote + pharScheme + quote + concatenation
	vendorPathPrefix  = vendorDirVariable + concatenation + quote + token.TextPathSeparator
	basePathPrefix    = baseDirVariable + concatenation + quote + token.TextPathSeparator
)

type pathBase uint8

const (
	vendorBase pathBase = iota
	appBase
	absoluteBase
	numPathBases
)

var pathBasePrefixes = [numPathBases]string{vendorBase: vendorPathPrefix, appBase: basePathPrefix, absoluteBase: quote}

type span struct{ start, end uint32 }

type classEntry struct {
	class    span
	file     span
	base     pathBase
	phar     bool
	replaced bool
}

type classTable struct {
	src     string
	dirs    [numPathBases]string
	entries []classEntry
}

func scanClassTable(src string, at int, dirs [numPathBases]string) (classTable, bool) {
	if len(src) > math.MaxUint32 {
		return classTable{}, false
	}
	s := classScanner{src, at}
	t := classTable{src: src, dirs: dirs, entries: make([]classEntry, 0, strings.Count(src[at:], token.TextNewline))}
	for !s.skip(arrayEnd) {
		e, ok := s.entry()
		if !ok {
			return classTable{}, false
		}
		if last := len(t.entries) - 1; last >= 0 && t.text(t.entries[last].class) >= t.text(e.class) {
			return classTable{}, false
		}
		t.entries = append(t.entries, e)
	}
	rest := src[s.at:]
	return t, rest == token.TextNone || rest == token.TextNewline
}

type classScanner struct {
	src string
	at  int
}

func (s *classScanner) skip(prefix string) bool {
	if !strings.HasPrefix(s.src[s.at:], prefix) {
		return false
	}
	s.at += len(prefix)
	return true
}

func (s *classScanner) quoted() (span, bool) {
	end := strings.IndexByte(s.src[s.at:], token.CharSingleQuote)
	if end < 0 {
		return span{}, false
	}
	end += s.at
	escapes := end
	for escapes > s.at && s.src[escapes-1] == token.CharBackslash {
		escapes--
	}
	if (end-escapes)%len(escapedBackslash) != 0 {
		return span{}, false
	}
	lit := span{uint32(s.at), uint32(end)}
	s.at = end + len(quote)
	return lit, true
}

func canonical(lit string) bool {
	for {
		b := strings.IndexByte(lit, token.CharBackslash)
		if b < 0 {
			return true
		}
		if !strings.HasPrefix(lit[b:], escapedBackslash) {
			return false
		}
		lit = lit[b+len(escapedBackslash):]
	}
}

func (s *classScanner) base() (pathBase, bool) {
	for b, prefix := range pathBasePrefixes {
		if s.skip(prefix) {
			return pathBase(b), true
		}
	}
	return numPathBases, false
}

func (s *classScanner) entry() (classEntry, bool) {
	var e classEntry
	var ok bool
	if !s.skip(entryStart) {
		return e, false
	}
	if e.class, ok = s.quoted(); !ok || !canonical(s.text(e.class)) || !s.skip(entrySeparator) {
		return e, false
	}
	e.phar = s.skip(pharPrefix)
	if e.base, ok = s.base(); !ok {
		return e, false
	}
	if e.file, ok = s.quoted(); !ok || e.base == absoluteBase && !isAbsolute(unquote(s.text(e.file))) {
		return e, false
	}
	return e, s.skip(entryEnd)
}

func unquote(lit string) string {
	return strings.ReplaceAll(lit, escapedBackslash, token.TextNamespaceSeparator)
}

func compareQuoted(lit, plain string) int {
	for {
		b := strings.IndexByte(lit, token.CharBackslash)
		if b < 0 {
			return strings.Compare(lit, plain)
		}
		if c := strings.Compare(lit[:b+1], plain[:min(b+1, len(plain))]); c != 0 {
			return c
		}
		lit, plain = lit[b+len(escapedBackslash):], plain[b+1:]
	}
}

func (s span) in(src string) string { return src[s.start:s.end] }

func (s *classScanner) text(lit span) string { return lit.in(s.src) }

func (t *classTable) text(lit span) string { return lit.in(t.src) }

func (t *classTable) find(class string) (int, bool) {
	return slices.BinarySearchFunc(t.entries, class, func(e classEntry, class string) int {
		return compareQuoted(t.text(e.class), class)
	})
}

func (t *classTable) class(e classEntry) string { return unquote(t.text(e.class)) }

func (t *classTable) file(e classEntry) string {
	file := unquote(t.text(e.file))
	if e.base == absoluteBase {
		file = resolve(t.dirs[e.base], file)
	} else {
		file = filepath.Join(t.dirs[e.base], file)
	}
	if e.phar {
		return pharScheme + file
	}
	return file
}

func (t *classTable) lookup(class string) (string, bool) {
	i, ok := t.find(class)
	if !ok {
		return token.TextNone, false
	}
	return t.file(t.entries[i]), true
}

func (t *classTable) replace(class string) {
	if i, ok := t.find(class); ok {
		t.entries[i].replaced = true
	}
}

func (t *classTable) live() iter.Seq[classEntry] {
	return func(yield func(classEntry) bool) {
		for _, e := range t.entries {
			if !e.replaced && !yield(e) {
				return
			}
		}
	}
}
