package doctrine

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	codeFindByArgument    = "doctrine-find-by-argument"
	codeFindOneByArgument = "doctrine-find-one-by-argument"
	codeCountArgument     = "doctrine-count-argument"
	codeMagicFinder       = "doctrine-magic-finder"
	codeDQL               = "doctrine-dql"

	idFindByArgument    = "doctrine.findByArgument"
	idFindOneByArgument = "doctrine.findOneByArgument"
	idCountArgument     = "doctrine.countArgument"
	idMethodNotFound    = "method.notFound"
	idDQL               = "doctrine.dql"

	msgFieldNotFound = "call to method %s::%s(): entity %s does not have a field named $%s"
	msgMagicFinder   = "method %s::%s() does not exist: entity %s does not have a field named $%s"
	msgDQLClass      = "DQL: class %s is not defined"

	methodCount       = "count"
	methodCreateQuery = "createQuery"
	paramCriteria     = "criteria"
	paramFrom         = "from"
	paramDQL          = "dql"
	dqlFrom           = "FROM"
	dqlJoin           = "JOIN"
	criteriaArg       = 0
	orderByArg        = 1
	fromArg           = 0
	dqlArg            = 0
)

var (
	findByArgument    = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeFindByArgument, Format: msgFieldNotFound, PHPStan: idFindByArgument})
	findOneByArgument = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeFindOneByArgument, Format: msgFieldNotFound, PHPStan: idFindOneByArgument})
	countArgument     = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeCountArgument, Format: msgFieldNotFound, PHPStan: idCountArgument})
	magicFinder       = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeMagicFinder, Format: msgMagicFinder, PHPStan: idMethodNotFound})
	dqlClass          = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeDQL, Format: msgDQLClass, PHPStan: idDQL})
)

func (r *resolver) checks() []extension.Check {
	return []extension.Check{
		{On: extension.Callees(classObjectRepository, methodFindBy), Run: r.criteria(findByArgument, true)},
		{On: extension.Callees(classObjectRepository, methodFindOneBy), Run: r.criteria(findOneByArgument, true)},
		{On: extension.Callees(classEntityRepository, methodCount), Run: r.criteria(countArgument, false)},
		{On: []analyzer.Callee{{Class: classObjectRepository}}, Run: r.magicField},
		{On: extension.Callees(classQueryBuilder, methodFrom), Run: r.fromClass},
		{On: extension.Callees(classEntityManager, methodCreateQuery), Run: r.dqlClasses},
	}
}

func (r *resolver) criteria(code analyzer.Code, ordered bool) func(analyzer.Call) {
	return func(c analyzer.Call) {
		o, ok := r.owner(c.Receiver)
		if !ok {
			return
		}
		r.reportFields(c, code, o.model, criteriaArg, paramCriteria)
		if ordered {
			r.reportFields(c, code, o.model, orderByArg, paramOrderBy)
		}
	}
}

func (r *resolver) reportFields(c analyzer.Call, code analyzer.Code, m *model, position int, name string) {
	i, ok := extension.Argument(c, position, name)
	if !ok || c.Args[i].Kind() != types.KindShape {
		return
	}
	for item := range c.Args[i].Elems() {
		key := item.Key()
		if key.Kind() != types.KindStringLit {
			continue
		}
		if _, mapped := m.column(key.Literal()); !mapped && r.unmapped(m, key.Literal()) {
			c.Report(code, i, c.Callee.Class, c.Callee.Name, m.class, key.Literal())
		}
	}
}

func (r *resolver) magicField(c analyzer.Call) {
	at := magicPrefix(c.Callee.Name)
	if at < 0 {
		return
	}
	o, ok := r.owner(c.Receiver)
	if !ok || o.model.manager == odm && !magicMethods[at].odm {
		return
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return
	}
	if _, declared := k.Method(c.Callee.Name); declared {
		return
	}
	rest := c.Callee.Name[len(magicMethods[at].prefix):]
	if o.model.hasField(rest) {
		return
	}
	name := string(token.LowerASCII(rest[0])) + rest[1:]
	if col, mapped := o.model.column(name); mapped && col.link == toMany || r.unmapped(o.model, name) {
		c.Report(magicFinder, analyzer.WholeCall, c.Callee.Class, c.Callee.Name, o.model.class, name)
	}
}

func (r *resolver) unmapped(m *model, name string) bool {
	if strings.Contains(name, pathSeparator) {
		return false
	}
	k, ok := r.cb.Class(m.class)
	if !ok {
		return false
	}
	look, ok := k.Property(name)
	if !ok {
		return true
	}
	decl := look.Declaring()
	_, parsed := r.lookup(r.index, decl.Name())
	return parsed && decl.Kind() == symbols.Class
}

func (r *resolver) fromClass(c analyzer.Call) {
	i, ok := extension.Argument(c, fromArg, paramFrom)
	if !ok {
		return
	}
	if class, ok := extension.Text(c.Args[i]); ok {
		r.reportClass(c, i, class)
	}
}

func (r *resolver) dqlClasses(c analyzer.Call) {
	i, ok := extension.Argument(c, dqlArg, paramDQL)
	if !ok || c.Args[i].Kind() != types.KindStringLit {
		return
	}
	introduced := false
	for word := range strings.FieldsSeq(c.Args[i].Literal()) {
		if introduced && strings.Contains(word, token.TextNamespaceSeparator) && nameEnd(word, 0) == len(word) {
			r.reportClass(c, i, word)
		}
		introduced = strings.EqualFold(word, dqlFrom) || strings.EqualFold(word, dqlJoin)
	}
}

func (r *resolver) reportClass(c analyzer.Call, arg int, class string) {
	if _, ok := r.cb.Class(class); !ok {
		c.Report(dqlClass, arg, strings.TrimPrefix(class, token.TextNamespaceSeparator))
	}
}
