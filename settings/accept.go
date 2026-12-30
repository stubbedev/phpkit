package settings

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/neon"
	"github.com/stubbedev/phpkit/token"
)

const (
	baselineWord = "baseline"
	neonTab      = "\t"
	neonIndents  = " \t"
	neonColon    = ":"
	neonEntry    = "%[1]s-\n%[1]s%[2]sidentifier: %[3]s\n%[1]s%[2]scount: 1\n%[1]s%[2]spath: %[4]s\n"

	psalmFileOpen  = "<file src=\"%s\">\n"
	psalmFilesEnd  = "</files>"
	psalmFileEnd   = "</file>"
	psalmIssue     = "    <%s occurrences=\"1\"/>\n"
	psalmFileBlock = "  <file src=\"%s\">\n%s  </file>\n"
	psalmTag       = "<%s"
	psalmTagEnds   = " />\t\r\n"
)

// named gives the names that a tool has for a rule, sorted.
func named(rules map[string][]analyzer.Code, code analyzer.Code) (names []string) {
	for name, codes := range rules {
		if slices.Contains(codes, code) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func insertion(at int, text string) ast.TextEdit {
	return ast.TextEdit{Span: ast.Span{Start: uint32(at), End: uint32(at)}, Text: text}
}

// neonSection finds the line of a key that has its entries on lines of their own, between two places.
func neonSection(src, key string, from, until int) (indent string, end int, ok bool) {
	for at := from; at < until; {
		line, _, _ := strings.Cut(src[at:until], token.TextNewline)
		next := min(at+len(line)+1, len(src))
		if written := strings.TrimLeft(line, neonIndents); strings.TrimRight(written, neonIndents) == key+neonColon {
			return line[:len(line)-len(written)], next, true
		}
		at = next
	}
	return token.TextNone, 0, false
}

func acceptedByPHPStan(src, name string, code analyzer.Code) (known []Known) {
	at, before, indent, step, ok := neonPlace(src)
	if !ok {
		return nil
	}
	for _, identifier := range named(codesOfPHPStan(), code) {
		text := before + fmt.Sprintf(neonEntry, indent, step, identifier, name)
		known = append(known, Known{Name: identifier, Edit: insertion(at, text)})
	}
	return known
}

// neonPlace finds where an entry for an ignored error goes, what has to be written before it, and
// how it is indented.
func neonPlace(src string) (at int, before, indent, step string, ok bool) {
	entries := neon.Parse(src)
	has := func(parent int, key string) (int, bool) {
		for _, i := range neon.Children(entries, parent) {
			if entries[i].Key == key {
				return i, true
			}
		}
		return neon.NoParent, false
	}
	step = neonTab
	for line := range strings.Lines(src) {
		if blank := line[:len(line)-len(strings.TrimLeft(line, neonIndents))]; blank != token.TextNone && strings.TrimSpace(line) != token.TextNone {
			step = blank
			break
		}
	}
	list := step + keyIgnoreErrors + neonColon + token.TextNewline
	parameters, ok := has(neon.NoParent, keyParameters)
	if !ok {
		if src != token.TextNone && !strings.HasSuffix(src, token.TextNewline) {
			before = token.TextNewline
		}
		return len(src), before + keyParameters + neonColon + token.TextNewline + list, step + step, step, true
	}
	_, below, ok := neonSection(src, keyParameters, 0, len(src))
	if !ok {
		return 0, token.TextNone, token.TextNone, token.TextNone, false
	}
	if _, listed := has(parameters, keyIgnoreErrors); !listed {
		return below, list, step + step, step, true
	}
	indent, at, ok = neonSection(src, keyIgnoreErrors, below, len(src))
	return at, token.TextNone, indent + step, step, ok
}

func acceptedByPsalm(src, name string, code analyzer.Code) (known []Known) {
	end := strings.LastIndex(src, psalmFilesEnd)
	if end < 0 {
		return nil
	}
	name = html.EscapeString(name)
	open := fmt.Sprintf(psalmFileOpen, name)
	at, of := end, token.TextNone
	begun := strings.Index(src, open)
	if begun >= 0 {
		at = begun + len(open)
		of, _, _ = strings.Cut(src[at:], psalmFileEnd)
	}
	for _, issue := range named(codesOfPsalm(), code) {
		tag := fmt.Sprintf(psalmTag, issue)
		if found := strings.Index(of, tag); found >= 0 && strings.IndexByte(psalmTagEnds, of[found+len(tag)]) >= 0 {
			// Psalm counts the issues of a type in one place.
			continue
		}
		text := fmt.Sprintf(psalmIssue, issue)
		if begun < 0 {
			text = fmt.Sprintf(psalmFileBlock, name, text)
		}
		known = append(known, Known{Name: issue, Edit: insertion(at, text)})
	}
	return known
}
