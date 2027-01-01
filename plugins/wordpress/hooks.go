package wordpress

import (
	"bytes"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	applyFilters    = "apply_filters"
	applyFiltersRef = "apply_filters_ref_array"
	applyFiltersOld = "apply_filters_deprecated"
	doAction        = "do_action"
	hookNameArgs    = 1

	codeHookParamCount = "wordpress-hook-param-count"
	fmtHookParamCount  = "expected %d @param tags, found %d"
	idParamTagCount    = "paramTag.count"
	paramTagLine       = string(rune(token.CharAsterisk)) + string(rune(token.CharSpace)) + phpdoc.TextParamTag + string(rune(token.CharSpace))
)

var HookParamCount = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeHookParamCount, Format: fmtHookParamCount, PHPStan: idParamTagCount})

func hookDocChecks() []extension.Check {
	return []extension.Check{{On: extension.Callees(token.TextNone, applyFilters, doAction), Run: checkHookDoc}}
}

func checkHookDoc(c analyzer.Call) {
	in := c.File()
	doc, ok := hookDoc(in, c.Span().Start)
	if !ok {
		return
	}
	tags := strings.Count(doc.Text(in.Src), paramTagLine)
	if params := len(c.Args) - hookNameArgs; tags != 0 && params != tags {
		c.Report(HookParamCount, analyzer.WholeCall, params, tags)
	}
}

func hookDoc(in analyzer.Input, at uint32) (ast.Span, bool) {
	d, ok := in.Tree.LastDoc(at)
	if !ok || strings.IndexByte(in.Src[d.Next:at], token.CharNewline) >= 0 {
		return ast.Span{}, false
	}
	return d.Doc, true
}

type documented struct {
	hook string
	doc  ast.Span
}

type hookScanner struct {
	app *App
	// reading has the types of the file that is scanned.
	reading *types.Arena
	tokens  []lexer.Token
	found   []documented
	doc     phpdoc.Doc
}

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool { return bytes.Contains(src, []byte(applyFilters)) }

func filterFunction(name string) bool {
	name = strings.TrimPrefix(name, token.TextNamespaceSeparator)
	return strings.EqualFold(name, applyFilters) || strings.EqualFold(name, applyFiltersRef) || strings.EqualFold(name, applyFiltersOld)
}

func (h *hookScanner) scan(f *phpfile.File) phpfile.Sum {
	h.tokens = lexer.AppendSyntax(h.tokens[:0], f.Src, token.Latest)
	h.found = h.found[:0]
	for i, t := range h.tokens {
		if (t.Kind == token.Identifier || t.Kind == token.NameFullyQualified) && filterFunction(t.Text(f.Src)) {
			h.call(f.Src, i)
		}
	}
	found := h.filters(f)
	h.app.take(found)
	return found.sum
}

func (h *hookScanner) significant(i, step int) (lexer.Token, int) {
	for i += step; i >= 0 && i < len(h.tokens); i += step {
		if k := h.tokens[i].Kind; k != token.Comment && k != token.DocComment {
			return h.tokens[i], i
		}
	}
	return lexer.Token{}, -1
}

func (h *hookScanner) call(src string, at int) {
	switch prev, _ := h.significant(at, -1); prev.Kind {
	case token.ObjectOperator, token.NullsafeObjectOperator, token.DoubleColon, token.Function:
		return
	}
	open, i := h.significant(at, 1)
	if open.Kind != token.LeftParen {
		return
	}
	lit, _ := h.significant(i, 1)
	if lit.Kind != token.ConstantString {
		return
	}
	hook, ok := lexer.Unquote(lit.Text(src))
	if !ok {
		return
	}
	for j := at - 1; j >= 0; j-- {
		switch h.tokens[j].Kind {
		case token.DocComment:
			h.found = append(h.found, documented{hook: hook, doc: ast.Span{Start: h.tokens[j].Start, End: h.tokens[j].End}})
			return
		case token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag, token.CloseTag:
			return
		}
	}
}

func (h *hookScanner) filters(f *phpfile.File) *findings {
	h.reading.Reset()
	found, scope := &findings{}, fileScope{names: f.Names}
	for _, one := range h.found {
		if slices.ContainsFunc(found.hooks, func(has Hook) bool { return has.Name == one.hook }) {
			continue
		}
		h.doc.Parse(f.Src, one.doc)
		tag, ok := firstParam(&h.doc, f.Src)
		if !ok {
			continue
		}
		t, err := h.reading.FromDoc(tag.Type, scope)
		if err != nil {
			continue
		}
		found.arena = h.reading
		found.hooks = append(found.hooks, Hook{strings.Clone(one.hook), t})
	}
	return found
}

func firstParam(d *phpdoc.Doc, src string) (*phpdoc.Tag, bool) {
	var best *phpdoc.Tag
	for t := range d.TagsOf(phpdoc.TagParam) {
		switch {
		case best == nil:
			best = t
		case t.Variable.Text(src) == best.Variable.Text(src) && prefixRank(t.Prefix) > prefixRank(best.Prefix):
			best = t
		}
	}
	return best, best != nil
}

func prefixRank(p phpdoc.Prefix) int {
	switch p {
	case phpdoc.PHPStan:
		return 2
	case phpdoc.Psalm:
		return 1
	}
	return 0
}

type fileScope struct {
	types.GlobalScope
	names *names.Table
}

func (f fileScope) Class(name string, at uint32) string { return f.names.Class(name, at) }

func (f fileScope) Imported(name string, at uint32) (string, bool) {
	return f.names.Imported(names.Class, name, at)
}
