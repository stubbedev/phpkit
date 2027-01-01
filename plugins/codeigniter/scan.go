package codeigniter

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
	appNamespaceConst = "APP_NAMESPACE"
	returnTypeNeedle  = token.TextVariablePrefix + returnTypeProp
	createTableNeedle = createTable + token.TextLeftParen
	addField          = "addField"
	createTable       = "createTable"
	typeOption        = "type"
	nullOption        = "null"
	autoIncrement     = "auto_increment"
	idField           = "id"
	defineArgs        = 2
)

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool {
	return bytes.Contains(src, []byte(appNamespaceConst)) || bytes.Contains(src, []byte(returnTypeNeedle)) || bytes.Contains(src, []byte(createTableNeedle))
}

// find reads one file for Discover.
func find(f *phpfile.File, _ *types.Arena) *findings {
	s := scanner{f: f, models: strings.Contains(f.Src, returnTypeNeedle)}
	ast.Walk(f.Tree.Program().Node(), s.visit)
	return &s.found
}

type scanner struct {
	f       *phpfile.File
	found   findings
	models  bool
	pending []field
}

func (s *scanner) visit(n ast.Node) bool {
	if decl, ok := symbols.ClassDeclOf(n); ok && s.models {
		if class, ok := s.f.Declared(decl); ok {
			s.found.models = append(s.found.models, class)
		}
	}
	switch n.Kind() {
	case ast.KindCall:
		s.define(ast.Narrow[ast.Call](n))
	case ast.KindMethodCall:
		s.forge(ast.Narrow[ast.MethodCall](n))
	}
	return true
}

func (s *scanner) define(call ast.Call) {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	args := call.Args().Args()
	if !ok || args.Len() != defineArgs || s.f.Function(fetch) != token.TextDefine {
		return
	}
	name, named := s.f.Text(args.At(0).Value())
	value, valued := s.f.Text(args.At(1).Value())
	if named && valued && name == appNamespaceConst {
		s.found.namespace = value
	}
}

func (s *scanner) forge(call ast.MethodCall) {
	args := call.Args().Args()
	if args.Len() == 0 {
		return
	}
	arg := args.At(0).Value()
	switch name := s.f.Identifier(call.Name()); {
	case strings.EqualFold(name, addField):
		s.addFields(arg)
	case strings.EqualFold(name, createTable):
		if table, ok := s.f.Text(arg); ok {
			s.found.tables = append(s.found.tables, foundTable{name: table, fields: s.pending})
		}
		s.pending = nil
	}
}

func (s *scanner) addFields(arg ast.Expr) {
	if name, ok := s.f.Text(arg); ok && name == idField {
		s.pending = append(s.pending, field{name: idField, typ: columnInt})
		return
	}
	fields, ok := ast.As[ast.Array](arg)
	if !ok {
		return
	}
	for _, item := range fields.Items().All() {
		name, named := s.f.Text(item.Key())
		options, isArray := ast.As[ast.Array](item.Value())
		if !named || !isArray {
			continue
		}
		sqlType, _ := s.f.TextItem(options, typeOption)
		null, _ := s.f.BoolItem(options, nullOption)
		increments, _ := s.f.BoolItem(options, autoIncrement)
		c := column{typ: affinity(sqlType), nullable: null && !increments}
		s.pending = append(s.pending, field{name: name, column: c})
	}
}
