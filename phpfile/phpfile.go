package phpfile

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	envFunction       = "env"
	envDefaultAt      = 1
	scanGrain         = 64
	fnArrayMerge      = "array_merge"
	fnArrayMergeDeep  = "array_merge_recursive"
	fnArrayReplace    = "array_replace"
	fnArrayReplaceAll = "array_replace_recursive"

	msgNotStatic = "not a value that can be read without running it"
	errAt        = "%s: %s: %w"
	errNoClass   = "finding %s: %w"
	errNoMethod  = "%s: %s has no method %s"
)

var ErrNotStatic = errors.New(msgNotStatic)

// File is a source file parsed and with its names resolved.
type File struct {
	Name  string
	Src   string
	Tree  *ast.File
	Names *names.Table
	eval  consteval.Evaluator
	// held gives the string that a constant or the case of an enum holds, if anybody can tell.
	held func(class, name string) (string, bool)
	// others gives the file that declares a class, if anybody has it.
	others func(class string) (*File, bool)
}

// MissingClass is the error of a class that no file has, which is an fs.ErrNotExist.
func MissingClass(class string) error { return fmt.Errorf(errNoClass, class, fs.ErrNotExist) }

func MissingMethod(name, class, method string) error {
	return fmt.Errorf(errNoMethod, name, class, method)
}

// OpenClass opens the first file that Composer looks for a class in, without checking that
// it declares it. The class is what self names in values.
func OpenClass(fsys fs.FS, autoload *composer.Autoload, class string) (*File, error) {
	for candidate := range autoload.Candidates(class) {
		f, err := open(fsys, candidate, class)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return f, err
	}
	return nil, MissingClass(class)
}

// SiftClass lends the file that OpenClass gives to a use that tells what it made of it, as that of Sift does.
func SiftClass(files *hostfs.Reader, autoload *composer.Autoload, class string, use func(*File) Sum) error {
	for candidate := range autoload.Candidates(class) {
		src, err := files.Peek(candidate)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return hostfs.ReadError(candidate, err)
		}
		f, err := parse(candidate, string(src), class)
		if err != nil {
			return err
		}
		if sum := use(f); sum != nil {
			files.Made(f.Name, sum)
		}
		return f.Close()
	}
	return MissingClass(class)
}

// Open reads a file as the latest version of PHP. Close frees its tree.
func Open(fsys fs.FS, name string) (*File, error) { return open(fsys, name, token.TextNone) }

func open(fsys fs.FS, name, class string) (*File, error) {
	src, err := hostfs.ReadString(fsys, name)
	if err != nil {
		return nil, hostfs.ReadError(name, err)
	}
	return parse(name, src, class)
}

// Parse reads the text of a file.
func Parse(name, src string) (*File, error) { return parse(name, src, token.TextNone) }

func parse(name, src, class string) (*File, error) {
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		return nil, parser.FileError(name, err)
	}
	return newFile(name, src, class, tree, names.Resolve(tree, src)), nil
}

// Inspect lends the file of a source to use, after which its tree is gone.
func Inspect(name, src string, use func(*File)) error {
	if err := parser.Inspect(src, token.Latest, func(tree *ast.File) { use(New(name, src, tree, names.Resolve(tree, src))) }); err != nil {
		return parser.FileError(name, err)
	}
	return nil
}

// Scan reads files in parallel and calls use, one at a time and in the order of paths, for those whose source
// is interesting. The file is gone once use returns.
func Scan(files *hostfs.Reader, paths []string, interesting func(src []byte) bool, use func(*File)) error {
	return Sift(files, paths, interesting, func(f *File) Sum {
		use(f)
		return f.Sum
	})
}

// Sum gives a number that is another once something else would be made of a file, and 0 if nothing was.
type Sum func() uint64

// Sum is that of a file of which something may be made that is another with each change.
func (f *File) Sum() uint64 { return SumOf(f.Src) }

// SumOf gives the sum of what the text stands for.
func SumOf(text string) uint64 { return max(lexer.StampOf(text).Hash, 1) }

// Sift is Scan for a use that tells what it made of the file, by a sum that is asked for before the file is gone, or nil for
// nothing. Who keeps the project goes on with what was made of the files until that changes, so it has to follow from the file
// alone.
func Sift(files *hostfs.Reader, paths []string, interesting func(src []byte) bool, use func(*File) Sum) error {
	sources, errs := make([]string, len(paths)), make([]error, len(paths))
	parallel.For(len(paths), scanGrain, func(w int) func(int) {
		r := files
		if w > 0 {
			r = files.Clone()
		}
		return func(i int) {
			data, err := r.Pick(paths[i], interesting)
			if err != nil {
				errs[i] = hostfs.ReadError(paths[i], err)
				return
			}
			sources[i] = string(data)
		}
	})
	if err := cmp.Or(errs...); err != nil {
		return err
	}
	var picked []int
	for i, src := range sources {
		if src != token.TextNone {
			picked = append(picked, i)
		}
	}
	type parsed struct {
		file *File
		err  error
	}
	var failed error
	parallel.Ordered(len(picked), func(i int) parsed {
		f, err := parse(paths[picked[i]], sources[picked[i]], token.TextNone)
		return parsed{f, err}
	}, func(_ int, made parsed) {
		if made.err != nil {
			failed = cmp.Or(failed, made.err)
			return
		}
		if failed == nil {
			if sum := use(made.file); sum != nil {
				files.Made(made.file.Name, sum)
			}
		}
		failed = cmp.Or(failed, made.file.Close())
	})
	return failed
}

// New reads a file the caller has already parsed and resolved. The caller keeps
// the tree and the table alive for as long as the file is used.
func New(name, src string, tree *ast.File, table *names.Table) *File {
	return newFile(name, src, token.TextNone, tree, table)
}

// Holding has the file ask for the strings that the constants of classes hold, and the cases of enums,
// which stand for their values. A class may be self, static or parent.
func (f *File) Holding(held func(class, name string) (string, bool)) *File {
	opts := consteval.Symbolic(consteval.IndexRuleUnknown)
	opts.Member = func(m consteval.Member) (consteval.Value, bool) {
		if m.Kind != consteval.MemberConstant {
			return consteval.Value{}, false
		}
		text, ok := held(m.Class, m.Name)
		return consteval.StringValue(text), ok
	}
	return &File{Name: f.Name, Src: f.Src, Tree: f.Tree, Names: f.Names, eval: consteval.New(f.Src, f.Names, opts), held: held, others: f.others}
}

// Beside has the file know those that declare other classes.
func (f *File) Beside(others func(class string) (*File, bool)) *File {
	with := *f
	with.others = others
	return &with
}

// Declaring gives the file that declares a class, and the declaration: this one or one that it is Beside.
func (f *File) Declaring(class string) (*File, symbols.ClassDecl, bool) {
	if decl, ok := f.declaration(class); ok {
		return f, decl, true
	}
	if f.others == nil {
		return nil, symbols.ClassDecl{}, false
	}
	other, ok := f.others(class)
	if !ok {
		return nil, symbols.ClassDecl{}, false
	}
	decl, ok := other.declaration(class)
	return other, decl, ok
}

func (f *File) declaration(class string) (found symbols.ClassDecl, ok bool) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, is := symbols.ClassDeclOf(n); is && !ok {
			if name, named := f.Declared(decl); named && strings.EqualFold(name, class) {
				found, ok = decl, true
			}
		}
		return !ok
	})
	return found, ok
}

// Modified tells whether a member has a modifier.
func (f *File) Modified(by ast.Nodes[ast.Modifier], modifier string) bool {
	for _, m := range by.All() {
		if strings.EqualFold(m.Span().Text(f.Src), modifier) {
			return true
		}
	}
	return false
}

func newFile(name, src, class string, tree *ast.File, table *names.Table) *File {
	opts := consteval.Symbolic(consteval.IndexRuleUnknown)
	opts.Self = class
	return &File{Name: name, Src: src, Tree: tree, Names: table, eval: consteval.New(src, table, opts)}
}

func (f *File) Close() error { return f.Tree.Close() }

// Eval gives the value of an expression, and whether it is known without running the file.
func (f *File) Eval(x ast.Expr) (consteval.Value, bool) {
	v := f.eval.Eval(x)
	return v, v.Known()
}

// Returned gives the array that a file such as a configuration returns, after following the
// assignments before it. Anything else is an ErrNotStatic.
func (f *File) Returned() (ast.Array, error) {
	for _, s := range f.Tree.Program().Stmts().All() {
		ret, ok := ast.As[ast.Return](s)
		if !ok {
			f.eval.Exec(s)
			continue
		}
		if array, ok := ast.As[ast.Array](ret.Value()); ok {
			return array, nil
		}
		return ast.Array{}, f.NotStatic(ret.Value().Node())
	}
	return ast.Array{}, f.NotStatic(f.Tree.Program().Node())
}

// Item finds the first item of an array with a key that Text gives.
func (f *File) Item(a ast.Array, key string) (ast.Expr, bool) {
	for _, item := range a.Items().All() {
		if text, ok := f.Text(item.Key()); ok && text == key {
			return item.Value(), true
		}
	}
	return ast.Expr{}, false
}

// ArrayItem is Item for one that is written as an array.
func (f *File) ArrayItem(a ast.Array, key string) (ast.Array, bool) {
	if a.IsNil() {
		return ast.Array{}, false
	}
	x, ok := f.Item(a, key)
	if !ok {
		return ast.Array{}, false
	}
	return ast.As[ast.Array](x)
}

// TextItem is the Text of an Item.
func (f *File) TextItem(a ast.Array, key string) (string, bool) {
	x, ok := f.Item(a, key)
	if !ok {
		return token.TextNone, false
	}
	return f.Text(x)
}

// BoolItem gives the value of an Item, and whether that is known and a bool.
func (f *File) BoolItem(a ast.Array, key string) (bool, bool) {
	x, ok := f.Item(a, key)
	if !ok {
		return false, false
	}
	v, ok := f.Eval(x)
	if !ok {
		return false, false
	}
	return v.Bool()
}

// Literal gives the string that an expression is known to be.
func (f *File) Literal(x ast.Expr) (string, bool) {
	v, ok := f.Eval(x)
	if !ok {
		return token.TextNone, false
	}
	return v.Text()
}

// Text is Literal, and for a call env(name, default) the default. A file that is Holding constants
// knows the value of a case too, as in Name::Home->value.
func (f *File) Text(x ast.Expr) (string, bool) {
	if fetch, ok := ast.As[ast.PropertyFetch](x); ok && f.held != nil && f.Is(fetch.Name(), token.TextEnumValue) && fetch.Object().Kind() == ast.KindClassConstFetch {
		return f.Text(fetch.Object())
	}
	if v, ok := f.Eval(x); ok {
		return v.Text()
	}
	call, ok := ast.As[ast.Call](x)
	if !ok {
		return token.TextNone, false
	}
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	args := call.Args().Args()
	if !ok || f.Function(fetch) != envFunction || args.Len() <= envDefaultAt {
		return token.TextNone, false
	}
	return f.Text(args.At(envDefaultAt).Value())
}

// Method finds the first method with a name in any class of the file.
func (f *File) Method(name string) (ast.Method, bool) {
	var found ast.Method
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		m, ok := ast.As[ast.Method](n)
		if ok && strings.EqualFold(m.Name().Span().Text(f.Src), name) {
			found = m
		}
		return found.IsNil()
	})
	return found, !found.IsNil()
}

// ClassName gives the full name of a class that an expression names, and none for any other
// expression.
func (f *File) ClassName(x ast.Expr) string {
	fetch, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone
	}
	r, ok := f.Names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return r.Name
}

// Declared gives the full name of a class. An anonymous one has none.
func (f *File) Declared(decl symbols.ClassDecl) (string, bool) {
	if decl.Name.IsNil() {
		return token.TextNone, false
	}
	r, ok := f.Names.Lookup(decl.Name.ID())
	return r.Name, ok
}

// Classes gives the names of the classes, traits, interfaces and enums f
// declares.
func (f *File) Classes() []string {
	var out []string
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, ok := symbols.ClassDeclOf(n); ok {
			if class, ok := f.Declared(decl); ok {
				out = append(out, class)
			}
		}
		return true
	})
	return out
}

// Inherited gives the parents and the traits of the classes f declares.
func (f *File) Inherited() []string {
	var out []string
	add := func(n ast.Name) {
		if r, ok := f.Names.Lookup(n.ID()); ok {
			out = append(out, r.Name)
		}
	}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if class, ok := ast.As[ast.ClassDecl](n); ok && !class.Extends().IsNil() {
			add(class.Extends())
		}
		if use, ok := ast.As[ast.TraitUse](n); ok {
			for _, name := range use.Traits().All() {
				add(name)
			}
		}
		return true
	})
	return out
}

// TypeName gives the full name of the class that a type names.
func (f *File) TypeName(t ast.Type) (string, bool) {
	named, ok := ast.As[ast.NamedType](t)
	if !ok {
		return token.TextNone, false
	}
	r, ok := f.Names.Lookup(named.Name().ID())
	return r.Name, ok
}

// Function gives the name of a called function in lower case. One without a namespace is
// taken as the global one.
func (f *File) Function(fetch ast.ConstFetch) string {
	r, ok := f.Names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return strings.ToLower(r.Effective())
}

// Merges tells whether a call is one of array_merge(), array_replace() or their recursive
// forms.
func (f *File) Merges(call ast.Call) bool {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok {
		return false
	}
	switch f.Function(fetch) {
	case fnArrayMerge, fnArrayMergeDeep, fnArrayReplace, fnArrayReplaceAll:
		return true
	}
	return false
}

// Identifier gives the name of a member, and none when that is computed.
func (f *File) Identifier(x ast.Expr) string {
	id, ok := ast.As[ast.IdentifierExpr](x)
	if !ok {
		return token.TextNone
	}
	return id.Span().Text(f.Src)
}

// Is tells whether an expression is the identifier name, without regard to case.
func (f *File) Is(x ast.Expr, name string) bool {
	id, ok := ast.As[ast.IdentifierExpr](x)
	return ok && strings.EqualFold(id.Span().Text(f.Src), name)
}

func (f *File) Variable(v ast.Variable) string {
	return ast.VariableName(f.Src, v)
}

func (f *File) IsThis(x ast.Expr) bool {
	v, ok := ast.As[ast.Variable](x)
	return ok && f.Variable(v) == token.TextThis
}

// NotStatic makes the ErrNotStatic of a node, with its source.
func (f *File) NotStatic(n ast.Node) error {
	return fmt.Errorf(errAt, f.Name, n.Span().Text(f.Src), ErrNotStatic)
}
