package project

import (
	"bytes"
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// requiring follows the files that the files loaded with every request include by themselves, as packages
// do that have other code for each version of PHP.
type requiring struct {
	fsys    fs.FS
	read    *hostfs.Reader
	version token.Version
	seen    map[string]bool
	found   []string
}

// required gives the files that others include at once with the version of PHP of the project. A file that
// cannot be read or parsed includes none: who reads it as a source tells of that.
func (w Workspace) required(files []string) ([]string, error) {
	r := requiring{fsys: w.FS, read: hostfs.NewReader(w.FS), version: w.Version, seen: map[string]bool{}}
	for _, file := range files {
		if err := r.follow(file); err != nil {
			return nil, err
		}
	}
	return r.found, nil
}

func mayInclude(src []byte) bool {
	return bytes.Contains(src, []byte(token.TextRequire)) || bytes.Contains(src, []byte(token.TextInclude))
}

func (r *requiring) follow(file string) error {
	key := hostfs.Key(file)
	if r.seen[key] {
		return nil
	}
	r.seen[key] = true
	data, err := r.read.Read(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return hostfs.ReadError(file, err)
	}
	if !mayInclude(data) {
		return nil
	}
	src := string(data)
	var included []string
	parsed := parser.Inspect(src, r.version, func(tree *ast.File) {
		in := inclusions{eval: consteval.New(src, names.Resolve(tree, src), r.options(file))}
		in.run(tree.Program().Stmts())
		included = in.files
	})
	if parsed != nil {
		return nil //nolint:nilerr // Who reads the source tells of this.
	}
	for _, to := range included {
		to = filepath.Clean(to)
		if !filepath.IsAbs(to) {
			continue
		}
		there, err := hostfs.Exists(r.fsys, to)
		if err != nil {
			return hostfs.ReadError(to, err)
		}
		if !there {
			continue
		}
		r.found = append(r.found, to)
		if err := r.follow(to); err != nil {
			return err
		}
	}
	return nil
}

func (r *requiring) options(file string) consteval.Options {
	return consteval.Options{File: consteval.StringValue(file), Functions: consteval.Builtins(consteval.OSHost(), r.version), Constant: r.constant, IndexRule: consteval.IndexRuleFor(r.version)}
}

func (r *requiring) constant(name names.Resolved) (consteval.Value, bool) {
	switch name.Effective() {
	case token.TextVersionConstant:
		return consteval.StringValue(r.version.FirstRelease()), true
	case token.TextVersionIDConstant:
		return consteval.IntValue(r.version.ID()), true
	}
	return consteval.Value{}, false
}

// inclusions are the files that code includes as it runs from its start to its end.
type inclusions struct {
	eval  consteval.Evaluator
	files []string
}

// run tells whether the code may go on after the statements.
func (in *inclusions) run(stmts ast.Nodes[ast.Stmt]) bool {
	for _, stmt := range stmts.All() {
		if !in.stmt(stmt) {
			return false
		}
	}
	return true
}

// stmt tells whether the code may go on after the statement. Of a condition that is not known both
// branches run.
func (in *inclusions) stmt(stmt ast.Stmt) bool {
	switch stmt.Kind() {
	case ast.KindBlock:
		return in.run(ast.Narrow[ast.Block](stmt).Stmts())
	case ast.KindNamespace:
		return in.run(ast.Narrow[ast.Namespace](stmt).Stmts())
	case ast.KindIf:
		return in.branches(ast.Narrow[ast.If](stmt))
	case ast.KindReturn:
		in.within(stmt.Node())
		return false
	}
	in.within(stmt.Node())
	return true
}

func (in *inclusions) branches(i ast.If) bool {
	goesOn := false
	branch := func(cond ast.Expr, body ast.Stmt) (decided bool) {
		in.within(cond.Node())
		holds, known := in.eval.Eval(cond).BoolCast()
		if known && !holds {
			return false
		}
		goesOn = in.stmt(body) || goesOn
		return known
	}
	if branch(i.Cond(), i.Then()) {
		return goesOn
	}
	for _, other := range i.ElseIfs().All() {
		if branch(other.Cond(), other.Body()) {
			return goesOn
		}
	}
	if i.Else().IsNil() {
		return true
	}
	return in.stmt(i.Else()) || goesOn
}

// within notes what the code of a node includes, without that of the functions and classes in it.
func (in *inclusions) within(root ast.Node) {
	ast.Walk(root, func(n ast.Node) bool {
		if _, declares := symbols.ClassDeclOf(n); declares {
			return false
		}
		switch n.Kind() {
		case ast.KindFunctionDecl, ast.KindClosure, ast.KindArrowFunction:
			return false
		case ast.KindInclude:
			if path, ok := in.eval.Eval(ast.Narrow[ast.Include](n).Operand()).Text(); ok {
				in.files = append(in.files, path)
			}
		}
		return true
	})
}
