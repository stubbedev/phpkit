package cakephp

import (
	"bytes"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	tableNeedle     = `\Model\Table`
	columnNeedle    = addColumnMethod + token.TextLeftParen
	addBehavior     = "addBehavior"
	setEntityClass  = "setEntityClass"
	setTable        = "setTable"
	setClassName    = "setClassName"
	setProperty     = "setProperty"
	classNameOption = "className"
	propertyOption  = "propertyName"
	migrationTable  = "table"
	addColumnMethod = "addColumn"
	changeColumn    = "changeColumn"
	nullOption      = "null"
	idOption        = "id"
	firstArg        = 0
	secondArg       = 1
	columnArgs      = 2
)

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool {
	return bytes.Contains(src, []byte(tableNeedle)) || bytes.Contains(src, []byte(columnNeedle))
}

// find reads one file for Discover.
func find(f *phpfile.File, _ *types.Arena) *findings {
	found := &findings{}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok {
			found.classDecl(f, class, decl)
		}
		return false
	})
	return found
}

func (found *findings) classDecl(f *phpfile.File, class string, decl symbols.ClassDecl) {
	if isTableClass(class) {
		found.table(class)
	}
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		b := body{found: found, f: f, class: class}
		ast.Walk(method.Body().Node(), b.visit)
	}
}

func isTableClass(class string) bool {
	return strings.Contains(class, tableNeedle+token.TextNamespaceSeparator) && strings.HasSuffix(class, suffixTable)
}

type body struct {
	found  *findings
	f      *phpfile.File
	class  string
	tables map[string]string
}

func (b *body) visit(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindAssign:
		assign := ast.Narrow[ast.Assign](n)
		v, isVar := ast.As[ast.Variable](assign.Target())
		call, isCall := ast.As[ast.MethodCall](assign.Value())
		if !isVar || !isCall {
			return true
		}
		if name, ok := b.migration(call); ok {
			if b.tables == nil {
				b.tables = map[string]string{}
			}
			b.tables[v.Span().Text(b.f.Src)] = name
			return false
		}
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		if _, ok := b.migration(call); ok {
			return false
		}
		return !b.tableCall(call)
	}
	return true
}

func (b *body) arg(call ast.MethodCall, i int) (ast.Expr, bool) {
	args := call.Args().Args()
	if args.Len() <= i {
		return ast.Expr{}, false
	}
	return args.At(i).Value(), true
}

func (b *body) text(call ast.MethodCall, i int) (string, bool) {
	x, ok := b.arg(call, i)
	if !ok {
		return token.TextNone, false
	}
	return b.f.Text(x)
}

func (b *body) options(call ast.MethodCall, i int) (ast.Array, bool) {
	x, ok := b.arg(call, i)
	if !ok {
		return ast.Array{}, false
	}
	return ast.As[ast.Array](x)
}

func (b *body) textOption(call ast.MethodCall, i int, key string) string {
	options, ok := b.options(call, i)
	if !ok {
		return token.TextNone
	}
	text, _ := b.f.TextItem(options, key)
	return text
}

func (b *body) boolOption(call ast.MethodCall, i int, key string) (bool, bool) {
	options, ok := b.options(call, i)
	if !ok {
		return false, false
	}
	return b.f.BoolItem(options, key)
}

func (b *body) tableCall(call ast.MethodCall) bool {
	var className, property string
	for {
		name := b.f.Identifier(call.Name())
		inner, chained := ast.As[ast.MethodCall](call.Object())
		switch {
		case chained && strings.EqualFold(name, setClassName):
			className, _ = b.text(call, firstArg)
		case chained && strings.EqualFold(name, setProperty):
			property, _ = b.text(call, firstArg)
		case chained:
		default:
			return b.own(call, name, className, property)
		}
		call = inner
	}
}

func (b *body) own(call ast.MethodCall, name, className, property string) bool {
	if !b.f.IsThis(call.Object()) {
		return false
	}
	arg, ok := b.text(call, firstArg)
	if !ok {
		return false
	}
	if kind, ok := associationKindOf(name); ok {
		if className == token.TextNone {
			className = b.textOption(call, secondArg, classNameOption)
		}
		if property == token.TextNone {
			property = b.textOption(call, secondArg, propertyOption)
		}
		t := b.found.table(b.class)
		t.associations = append(t.associations, newAssociation(kind, arg, className, property))
		return true
	}
	switch {
	case strings.EqualFold(name, addBehavior):
		t := b.found.table(b.class)
		t.behaviors = append(t.behaviors, arg)
	case strings.EqualFold(name, setEntityClass):
		b.found.table(b.class).entity = arg
	case strings.EqualFold(name, setTable):
		b.found.table(b.class).name = arg
	default:
		return false
	}
	return true
}

func (b *body) migration(call ast.MethodCall) (string, bool) {
	var columns []ast.MethodCall
	for {
		name := b.f.Identifier(call.Name())
		if strings.EqualFold(name, addColumnMethod) || strings.EqualFold(name, changeColumn) {
			columns = append(columns, call)
		}
		if strings.EqualFold(name, migrationTable) && b.f.IsThis(call.Object()) {
			return b.migrated(call, columns)
		}
		switch object := call.Object(); object.Kind() {
		case ast.KindMethodCall:
			call = ast.Narrow[ast.MethodCall](object)
		case ast.KindVariable:
			table, ok := b.tables[object.Span().Text(b.f.Src)]
			if ok {
				b.columns(table, columns)
			}
			return table, ok
		default:
			return token.TextNone, false
		}
	}
}

func (b *body) migrated(call ast.MethodCall, columns []ast.MethodCall) (string, bool) {
	name, ok := b.text(call, firstArg)
	if !ok {
		return token.TextNone, false
	}
	if id, set := b.boolOption(call, secondArg, idOption); !set || id {
		b.found.columns = append(b.found.columns, foundColumn{table: name, name: idOption, column: column{typ: columnInt}})
	}
	b.columns(name, columns)
	return name, true
}

func (b *body) columns(table string, calls []ast.MethodCall) {
	for _, call := range calls {
		name, named := b.text(call, firstArg)
		kind, typed := b.text(call, secondArg)
		if !named || !typed {
			continue
		}
		typ, ok := columnTypes[strings.ToLower(kind)]
		if !ok {
			continue
		}
		nullable, _ := b.boolOption(call, columnArgs, nullOption)
		b.found.columns = append(b.found.columns, foundColumn{table: table, name: name, column: column{typ: typ, nullable: nullable}})
	}
}
