package phpunit

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classDataProvider         = `PHPUnit\Framework\Attributes\DataProvider`
	classDataProviderExternal = `PHPUnit\Framework\Attributes\DataProviderExternal`
	tagDataProvider           = "dataProvider"
	providerArgs              = 1
	externalProviderArgs      = 2
	externalClassArg          = 0
	externalMethodArg         = 1

	codeProviderClass  = "phpunit-data-provider-class"
	codeProviderMethod = "phpunit-data-provider-method"
	codeProviderPublic = "phpunit-data-provider-public"
	codeProviderStatic = "phpunit-data-provider-static"
	codeProviderReturn = "phpunit-data-provider-return"
	idProviderClass    = "phpunit.dataProviderClass"
	idProviderMethod   = "phpunit.dataProviderMethod"
	idProviderPublic   = "phpunit.dataProviderPublic"
	idProviderStatic   = "phpunit.dataProviderStatic"
	msgProviderClass   = "@dataProvider %s related class not found"
	msgProviderMethod  = "@dataProvider %s related method not found"
	msgProviderPublic  = "@dataProvider %s related method must be public"
	msgProviderStatic  = "@dataProvider %s related method must be static in PHPUnit 10 and newer"
	msgProviderReturn  = "@dataProvider %s related method returns %s, which is not iterable"
)

var (
	ProviderClass  = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeProviderClass, Format: msgProviderClass, PHPStan: idProviderClass})
	ProviderMethod = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeProviderMethod, Format: msgProviderMethod, PHPStan: idProviderMethod})
	ProviderPublic = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeProviderPublic, Format: msgProviderPublic, PHPStan: idProviderPublic})
	ProviderStatic = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeProviderStatic, Format: msgProviderStatic, PHPStan: idProviderStatic})
	ProviderReturn = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeProviderReturn, Format: msgProviderReturn})
)

type provider struct {
	written string
	class   string
	method  string
	at      ast.Span
}

func (p provider) value() string {
	if p.written != token.TextNone {
		return p.written
	}
	return p.class + token.TextDoubleColon + p.method
}

type providers struct {
	cb      *codex.Codebase
	modern  bool
	doc     phpdoc.Doc
	arena   *types.Arena
	pending []provider
}

func newProviders(cb *codex.Codebase) *providers {
	_, modern := cb.Class(classDataProvider)
	return &providers{cb: cb, modern: modern, arena: types.NewArena()}
}

func (p *providers) CheckDeclaration(d analyzer.Declaration) {
	if d.Kind != analyzer.MethodDeclaration || !d.Class.Extends(ClassTestCase) {
		return
	}
	m := ast.Narrow[ast.Method](d.Node)
	in := d.File()
	src := codex.Source{Text: in.Src, Names: in.Names}
	p.pending = p.annotated(p.pending[:0], d.Class.Name(), m, in.Src)
	if p.modern {
		p.pending = attributed(p.pending, d.Class.Name(), m, src)
	}
	for _, found := range p.pending {
		p.check(d, found)
	}
}

func (p *providers) annotated(dst []provider, self string, m ast.Method, src string) []provider {
	if !strings.Contains(m.Doc().Text(src), tagDataProvider) {
		return dst
	}
	p.doc.Parse(src, m.Doc())
	for i := range p.doc.Tags {
		t := &p.doc.Tags[i]
		if t.Kind != phpdoc.TagOther || t.Name.Text(src) != tagDataProvider {
			continue
		}
		value, _, _ := strings.Cut(strings.TrimLeft(t.Description.Text(src), token.TextBlanks), token.TextBlanks)
		if value == token.TextNone {
			continue
		}
		found := provider{written: value, class: self, method: value, at: m.Span()}
		if class, method, external := strings.Cut(value, token.TextDoubleColon); external {
			found.class, found.method = class, method
		}
		dst = append(dst, found)
	}
	return dst
}

func attributed(dst []provider, self string, m ast.Method, src codex.Source) []provider {
	for _, g := range m.Attrs().All() {
		for _, attr := range g.Attrs().All() {
			r, ok := codex.ClassNamed(attr.Name(), src)
			if !ok {
				continue
			}
			args := attr.Args().Args()
			switch name := lexer.TrimLeadingSeparator(r.Name); {
			case strings.EqualFold(name, classDataProvider) && args.Len() == providerArgs:
				if method, ok := literal(args.At(0).Value(), src.Text); ok {
					dst = append(dst, provider{written: method, class: self, method: method, at: attr.Span()})
				}
			case strings.EqualFold(name, classDataProviderExternal) && args.Len() == externalProviderArgs:
				method, ok := literal(args.At(externalMethodArg).Value(), src.Text)
				class, named := attributeClass(args.At(externalClassArg).Value(), src)
				if ok && named {
					dst = append(dst, provider{class: class, method: method, at: attr.Span()})
				}
			}
		}
	}
	return dst
}

func literal(e ast.Expr, src string) (string, bool) {
	if e.Kind() != ast.KindLiteral {
		return token.TextNone, false
	}
	return lexer.Unquote(e.Span().Text(src))
}

func attributeClass(e ast.Expr, src codex.Source) (string, bool) {
	if fetch, ok := ast.As[ast.ClassConstFetch](e); ok && strings.EqualFold(fetch.Name().Span().Text(src.Text), token.TextClass) {
		ref, ok := codex.ClassOf(fetch.Class(), src)
		return ref.Name, ok
	}
	return literal(e, src.Text)
}

func (p *providers) check(d analyzer.Declaration, found provider) {
	k, ok := p.cb.Class(found.class)
	if !ok {
		d.Report(ProviderClass, found.at, found.value())
		return
	}
	look, ok := k.Method(found.method)
	if !ok {
		d.Report(ProviderMethod, found.at, found.value())
		return
	}
	if look.Visibility() != symbols.Public {
		d.Report(ProviderPublic, found.at, found.value())
	}
	if p.modern && look.Member().Flags()&symbols.Static == 0 {
		d.Report(ProviderStatic, found.at, found.value())
	}
	p.arena.Reset()
	if returns := look.Type(p.arena); !p.iterable(returns) {
		d.Report(ProviderReturn, found.at, found.value(), returns)
	}
}

func (p *providers) iterable(t types.Type) bool {
	if t.IsNil() {
		return true
	}
	for i := range t.NumAtoms() {
		switch atom := t.Atom(i); atom.Kind() {
		case types.KindArray, types.KindList, types.KindShape, types.KindIterable, types.KindMixed, types.KindObject, types.KindTemplate, types.KindIntersection:
			return true
		case types.KindNamed:
			if p.cb.Extends(atom.Class(), token.TextTraversable) {
				return true
			}
		}
	}
	return false
}
