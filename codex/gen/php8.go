package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	php8MapFile     = "Php8StubsMap.php"
	php8StubsDir    = "stubs/"
	php8StubsNotice = php8StubsDir + genfile.LicenseFile
	php8Classes     = "classes"
	php8Functions   = "functions"
	versionIDText   = "%d.%d"
	versionIDMajor  = 10000
	versionIDMinor  = 100
	errPHP8Map      = "%s: %s"
	errPHP8Entry    = "%s: entry %s => %s is not a name and a path"
	errPHP8Stub     = "%s %s: %s declares no %s for PHP %s"
	msgPHP8Cond     = "a condition is not $phpVersionId >= <version id>"
	msgPHP8Assign   = "an assignment is not of a map array"
	msgPHP8Empty    = "no classes or no functions"
)

var (
	errPHP8Cond   = errors.New(msgPHP8Cond)
	errPHP8Assign = errors.New(msgPHP8Assign)
	errPHP8Empty  = errors.New(msgPHP8Empty)
)

func keepPHP8(rel string) bool {
	return rel == genfile.LicenseFile || rel == php8MapFile || strings.HasPrefix(rel, php8StubsDir)
}

type php8Map struct {
	classes, functions map[string]string
}

type php8Block struct {
	since   token.Version
	into    string
	entries consteval.Items
}

func readPHP8Map(files genfile.Files) ([target + 1]php8Map, error) {
	var out [target + 1]php8Map
	src, ok := files[php8MapFile]
	if !ok {
		return out, php8.Missing(php8MapFile)
	}
	blocks, err := readPHP8Blocks(string(src))
	if err != nil {
		return out, fmt.Errorf(errPHP8Map, php8MapFile, err)
	}
	for v := token.PHP80; v <= target; v++ {
		m := php8Map{classes: map[string]string{}, functions: map[string]string{}}
		into := map[string]map[string]string{php8Classes: m.classes, php8Functions: m.functions}
		for _, b := range blocks {
			if b.since > v {
				continue
			}
			for _, e := range b.entries.All() {
				name, okName := e.Key.Text()
				file, okFile := e.Value.Text()
				if !okName || !okFile {
					return out, fmt.Errorf(errPHP8Entry, php8MapFile, e.Key.Kind(), e.Value.Kind())
				}
				into[b.into][strings.ToLower(name)] = file
			}
		}
		if len(m.classes) == 0 || len(m.functions) == 0 {
			return out, fmt.Errorf(errPHP8Map, php8MapFile, errPHP8Empty)
		}
		out[v] = m
	}
	return out, nil
}

func readPHP8Blocks(src string) ([]php8Block, error) {
	var blocks []php8Block
	var bad error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		eval := consteval.New(src, names.Resolve(tree, src), consteval.Symbolic(consteval.IndexRuleUnknown))
		var visit func(root ast.Node, since token.Version)
		visit = func(root ast.Node, since token.Version) {
			ast.Walk(root, func(n ast.Node) bool {
				if cond, ok := ast.As[ast.If](n); ok {
					v, err := versionCondition(&eval, cond)
					if err != nil {
						bad = errors.Join(bad, err)
						return false
					}
					visit(cond.Then().Node(), v)
					return false
				}
				assign, ok := ast.As[ast.Assign](n)
				if !ok {
					return true
				}
				variable, ok := ast.As[ast.Variable](assign.Target())
				if !ok {
					return false
				}
				into := ast.VariableName(src, variable)
				entries, ok := mapEntries(&eval, assign.Value())
				if !ok || into != php8Classes && into != php8Functions {
					bad = errors.Join(bad, errPHP8Assign)
					return false
				}
				blocks = append(blocks, php8Block{since: since, into: into, entries: entries})
				return false
			})
		}
		visit(tree.Program().Node(), token.PHP80)
	})
	return blocks, errors.Join(err, bad)
}

func versionCondition(eval *consteval.Evaluator, cond ast.If) (token.Version, error) {
	b, ok := ast.As[ast.Binary](cond.Cond())
	if !ok || b.Op() != token.IsGreaterOrEqual || cond.ElseIfs().Len() > 0 || !cond.Else().IsNil() {
		return 0, errPHP8Cond
	}
	n, isInt := eval.Eval(b.Right()).Int()
	if !isInt {
		return 0, errPHP8Cond
	}
	return token.ParseVersion(fmt.Sprintf(versionIDText, n/versionIDMajor, n/versionIDMinor%versionIDMinor))
}

func mapEntries(eval *consteval.Evaluator, value ast.Expr) (consteval.Items, bool) {
	if call, ok := ast.As[ast.Call](value); ok {
		args := call.Args().Args()
		if args.Len() == 0 {
			return consteval.Items{}, false
		}
		value = args.At(args.Len() - 1).Value()
	}
	if _, ok := ast.As[ast.Array](value); !ok {
		return consteval.Items{}, false
	}
	v := eval.Eval(value)
	return v.Items(), v.Known()
}

type php8Docs map[string]*callable

func readPHP8Docs(files genfile.Files) ([target + 1]php8Docs, error) {
	var out [target + 1]php8Docs
	maps, err := readPHP8Map(files)
	if err != nil {
		return out, err
	}
	for v := token.PHP80; v <= target; v++ {
		docs := php8Docs{}
		for name, file := range maps[v].functions {
			if _, reserved := token.Keyword(name); reserved {
				continue
			}
			d, err := php8Decl(files, file, name, v)
			if err != nil {
				return out, err
			}
			docs.add(name, d)
		}
		for name, file := range maps[v].classes {
			d, err := php8Decl(files, file, name, v)
			if err != nil {
				return out, err
			}
			docs.add(name, d)
		}
		out[v] = docs
	}
	return out, nil
}

func (docs php8Docs) add(name string, d *decl) {
	if d.fn != nil {
		docs[name] = d.fn
		return
	}
	for i := range d.class.methods {
		m := &d.class.methods[i]
		docs[methodKey(name, m.name)] = m
	}
}

func php8Decl(files genfile.Files, file, name string, v token.Version) (*decl, error) {
	src, ok := files[file]
	if !ok {
		return nil, php8.Missing(file)
	}
	decls, err := readStubs(file, string(src), v)
	if err != nil {
		return nil, err
	}
	for _, d := range decls {
		if d.key == name && (d.fn != nil || d.class != nil) {
			return d, nil
		}
	}
	return nil, fmt.Errorf(errPHP8Stub, php8.Repo, php8.Version, file, name, v)
}
