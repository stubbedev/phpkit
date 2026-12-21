package composer

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	packageSourceDir  = "."
	goSourceExt       = ".go"
	goTestFileSuffix  = "_test.go"
	regexpImportPath  = "regexp"
	packageInitFunc   = "init"
	errInitCompiles   = "%s: package initialization calls %s.%s; compile on first use with lazyRegexp"
	errReadPackageDir = "read package sources: %v"
	errParseSource    = "parse %s: %v"
)

func TestPackageInitCompilesNoRegexp(t *testing.T) {
	fset := gotoken.NewFileSet()
	entries, err := os.ReadDir(packageSourceDir)
	if err != nil {
		t.Fatalf(errReadPackageDir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if filepath.Ext(name) != goSourceExt || strings.HasSuffix(name, goTestFileSuffix) {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf(errParseSource, name, err)
		}
		regexpName := regexpImportName(file)
		if regexpName == token.TextNone {
			continue
		}
		for _, init := range packageInitExprs(file) {
			ast.Inspect(init, func(n ast.Node) bool {
				if _, ok := n.(*ast.FuncLit); ok {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if pkgIdent, ok := sel.X.(*ast.Ident); ok && pkgIdent.Name == regexpName {
					t.Errorf(errInitCompiles, fset.Position(call.Pos()), regexpName, sel.Sel.Name)
				}
				return true
			})
		}
	}
}

func regexpImportName(file *ast.File) string {
	for _, imp := range file.Imports {
		if path, _ := strconv.Unquote(imp.Path.Value); path != regexpImportPath {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return regexpImportPath
	}
	return token.TextNone
}

func packageInitExprs(file *ast.File) []ast.Node {
	var nodes []ast.Node
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != gotoken.VAR {
				continue
			}
			for _, spec := range d.Specs {
				for _, value := range spec.(*ast.ValueSpec).Values {
					nodes = append(nodes, value)
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == packageInitFunc {
				nodes = append(nodes, d.Body)
			}
		}
	}
	return nodes
}
