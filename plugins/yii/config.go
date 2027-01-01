package yii

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	classKey       = "class"
	legacyClassKey = "__class"
	mergeMethod    = "merge"
	referenceTo    = "to"
	instanceOf     = "of"
	classNameCall  = "className"
)

var referenceMethods = map[string]string{classReference: referenceTo, classInstance: instanceOf}

type source struct {
	f    *phpfile.File
	vars map[string][]ast.Expr
	dims map[string][]dim
}

type dim struct {
	path  []string
	value ast.Expr
}

type value struct {
	src  *source
	x    ast.Expr
	path []string
}

type entry struct {
	key   string
	keyed bool
	value value
}

// opener gives the source of a file that another one includes, or nil.
type opener func(path string) *source

type reader struct {
	opener
	fsys  fs.FS
	files map[string]*source
	err   error
}

func newReader(fsys fs.FS) *reader {
	r := &reader{fsys: fsys, files: map[string]*source{}}
	r.opener = r.open
	return r
}

func (r *reader) open(path string) *source {
	key := hostfs.Key(path)
	if src, seen := r.files[key]; seen {
		return src
	}
	f, err := phpfile.Open(r.fsys, path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			r.fail(err)
		}
		r.files[key] = nil
		return nil
	}
	src := assignments(f)
	r.files[key] = src
	return src
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) close() error {
	errs := []error{r.err}
	for _, src := range r.files {
		if src != nil {
			errs = append(errs, src.f.Close())
		}
	}
	return errors.Join(errs...)
}

func (r *reader) glob(pattern string) []string {
	names, err := fs.Glob(r.fsys, hostfs.Name(pattern))
	if err != nil {
		r.fail(fmt.Errorf(errGlob, pattern, err))
		return nil
	}
	for i, name := range names {
		names[i] = hostfs.Abs(name)
	}
	return names
}

func assignments(f *phpfile.File) *source {
	src := &source{f: f, vars: map[string][]ast.Expr{}, dims: map[string][]dim{}}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFunctionDecl, ast.KindClosure, ast.KindArrowFunction:
			return false
		case ast.KindAssign:
			src.assign(ast.Narrow[ast.Assign](n))
		}
		if _, ok := ast.As[ast.ClassDecl](n); ok {
			return false
		}
		return true
	})
	return src
}

func (src *source) assign(a ast.Assign) {
	if a.Op() != token.Equals || a.ByRef() {
		return
	}
	var path []string
	for target := a.Target(); ; {
		switch target.Kind() {
		case ast.KindVariable:
			name := src.f.Variable(ast.Narrow[ast.Variable](target))
			if path == nil {
				src.vars[name] = append(src.vars[name], a.Value())
				return
			}
			src.dims[name] = append(src.dims[name], dim{path: path, value: a.Value()})
			return
		case ast.KindArrayDimFetch:
			fetch := ast.Narrow[ast.ArrayDimFetch](target)
			key, ok := src.f.Text(fetch.Dim())
			if !ok {
				return
			}
			path = append([]string{key}, path...)
			target = fetch.Array()
		default:
			return
		}
	}
}

func returned(src *source) value {
	if src == nil {
		return value{}
	}
	for s := range src.f.Tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return value{src: src, x: ret.Value()}
		}
	}
	return value{}
}

func (o opener) entries(v value, yield func(entry)) {
	if v.src == nil {
		return
	}
	if len(v.path) > 0 {
		yield(entry{key: v.path[0], keyed: true, value: value{src: v.src, x: v.x, path: v.path[1:]}})
		return
	}
	f := v.src.f
	switch v.x.Kind() {
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](v.x).Items().All() {
			if item.IsNil() {
				continue
			}
			val := value{src: v.src, x: item.Value()}
			if item.Unpack() {
				o.entries(val, yield)
				continue
			}
			e := entry{value: val}
			if !item.Key().IsNil() {
				e.key, e.keyed = f.Text(item.Key())
			}
			yield(e)
		}
	case ast.KindVariable:
		name := f.Variable(ast.Narrow[ast.Variable](v.x))
		for _, x := range v.src.vars[name] {
			o.entries(value{src: v.src, x: x}, yield)
		}
		for _, d := range v.src.dims[name] {
			yield(entry{key: d.path[0], keyed: true, value: value{src: v.src, x: d.value, path: d.path[1:]}})
		}
	case ast.KindInclude:
		o.entries(returned(o.included(v.src, ast.Narrow[ast.Include](v.x))), yield)
	case ast.KindCall:
		call := ast.Narrow[ast.Call](v.x)
		if f.Merges(call) {
			o.arguments(v.src, call.Args(), yield)
		}
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](v.x)
		if f.Is(call.Name(), mergeMethod) {
			o.arguments(v.src, call.Args(), yield)
		}
	}
}

func (o opener) arguments(src *source, args ast.ArgList, yield func(entry)) {
	for _, arg := range args.Args().All() {
		o.entries(value{src: src, x: arg.Value()}, yield)
	}
}

func (o opener) included(src *source, inc ast.Include) *source {
	v, ok := src.f.Eval(inc.Operand())
	if !ok {
		return nil
	}
	p, ok := v.Path()
	if !ok {
		return nil
	}
	return o(filepath.Join(filepath.Dir(src.f.Name), filepath.FromSlash(p)))
}

func (o opener) lookup(v value, key string, yield func(value)) {
	o.entries(v, func(e entry) {
		if e.keyed && e.key == key {
			yield(e.value)
		}
	})
}

func (o opener) text(v value) (string, bool) {
	if v.src == nil || len(v.path) > 0 {
		return token.TextNone, false
	}
	f := v.src.f
	if s, ok := f.Text(v.x); ok {
		return strings.TrimPrefix(s, token.TextNamespaceSeparator), true
	}
	call, ok := ast.As[ast.StaticCall](v.x)
	if !ok || !f.Is(call.Name(), classNameCall) {
		return token.TextNone, false
	}
	class := f.ClassName(call.Class())
	return class, class != token.TextNone
}

func (o opener) classOf(v value) (string, bool) {
	if class, ok := o.text(v); ok {
		return class, true
	}
	if v.src != nil && len(v.path) == 0 {
		if class, ok := o.built(v); ok {
			return class, true
		}
	}
	class, found := token.TextNone, false
	for _, key := range [...]string{classKey, legacyClassKey} {
		o.lookup(v, key, func(c value) {
			if text, ok := o.text(c); ok {
				class, found = text, true
			}
		})
	}
	return class, found
}

func (o opener) built(v value) (string, bool) {
	f := v.src.f
	switch v.x.Kind() {
	case ast.KindNew:
		class := f.ClassName(ast.Narrow[ast.New](v.x).Class())
		return class, class != token.TextNone
	case ast.KindArrowFunction:
		fn := ast.Narrow[ast.ArrowFunction](v.x)
		if class, ok := f.TypeName(fn.ReturnType()); ok {
			return class, true
		}
		return o.classOf(value{src: v.src, x: fn.Body()})
	case ast.KindClosure:
		fn := ast.Narrow[ast.Closure](v.x)
		if class, ok := f.TypeName(fn.ReturnType()); ok {
			return class, true
		}
		return o.returnedNew(v.src, fn.Body())
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](v.x)
		args := call.Args().Args()
		method, ok := referenceMethods[f.ClassName(call.Class())]
		if ok && f.Is(call.Name(), method) && args.Len() == 1 {
			return o.text(value{src: v.src, x: args.At(0).Value()})
		}
	}
	return token.TextNone, false
}

func (o opener) returnedNew(src *source, body ast.Block) (string, bool) {
	for returned := range ast.Returns(body) {
		if class, ok := o.built(value{src: src, x: returned.Value()}); ok {
			return class, true
		}
	}
	return token.TextNone, false
}
