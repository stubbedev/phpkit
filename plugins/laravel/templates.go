package laravel

import (
	"io/fs"
	"iter"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/declaring"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/types"
)

const (
	classViewErrors    = `Illuminate\Support\ViewErrorBag`
	classSlot          = `Illuminate\View\ComponentSlot`
	classAttributes    = `Illuminate\View\ComponentAttributeBag`
	componentsDir      = "components"
	variableErrors     = "errors"
	variableView       = "__env"
	variableApp        = "app"
	variableLoop       = "loop"
	variableSlot       = "slot"
	variableAttributes = "attributes"

	loopIteration = "iteration"
	loopIndex     = "index"
	loopRemaining = "remaining"
	loopCount     = "count"
	loopFirst     = "first"
	loopLast      = "last"
	loopOdd       = "odd"
	loopEven      = "even"
	loopDepth     = "depth"
	loopParent    = "parent"
)

// Variables gives those that Laravel sets for each template, for its loops and for components, and
// the services that a template asks for.
func (r *resolver) Variables(dst *types.Arena, path, src string) iter.Seq2[string, types.Type] {
	return func(yield func(string, types.Type) bool) {
		given := func(name, class string) bool {
			k, ok := r.cb.Class(class)
			return !ok || yield(name, dst.Named(k.Name(), types.Exact))
		}
		inComponents := strings.Contains(filepath.ToSlash(path), slash+viewsDir+slash+componentsDir+slash)
		_ = given(variableErrors, classViewErrors) && given(variableView, classViewFactory) && given(variableApp, classApplication) &&
			yield(variableLoop, loopOf(dst)) &&
			(!inComponents || given(variableSlot, classSlot) && given(variableAttributes, classAttributes)) &&
			r.injected(dst, src, yield)
	}
}

// Yields is false, as a template sets what it asks for whatever is passed.
func (r *resolver) Yields(string) bool { return false }

// injected gives the services that @inject takes from the container.
func (r *resolver) injected(dst *types.Arena, src string, yield func(string, types.Type) bool) bool {
	for _, one := range blade.Injections(src) {
		k, ok := r.make(one.Service)
		exact := types.Exact
		if !ok {
			k, ok = r.cb.Class(one.Service)
			exact = 0
		}
		if ok && !yield(one.Variable, dst.Named(k.Name(), exact)) {
			return false
		}
	}
	return true
}

// loopOf gives what tells of the round of a loop. What it cannot tell for some iterators, and
// the loop around it, may be null, which is not said of them as no template asks for that.
func loopOf(ar *types.Arena) types.Type {
	item := func(name string, of types.Type) types.Type { return ar.ShapeItem(ar.StringLit(name), of, false) }
	from := func(least int64) types.Type { return ar.IntRange(types.Range{Min: least, HasMin: true}) }
	return ar.ObjectShape([]types.Type{
		item(loopIteration, from(1)), item(loopIndex, from(0)), item(loopRemaining, from(0)), item(loopCount, from(1)),
		item(loopFirst, ar.Bool()), item(loopLast, ar.Bool()), item(loopOdd, ar.Bool()), item(loopEven, ar.Bool()),
		item(loopDepth, from(1)), item(loopParent, ar.Mixed(types.MixedAny)),
	}, false)
}

// templates tells which files are those of Blade, of which those of the project are analysed.
func (app *App) templates(fsys fs.FS) ([]plugins.Template, error) {
	names := app.templating
	var files []string
	for _, root := range slices.Concat(names.views, names.components) {
		if app.installed.Autoload.Vendored(root.dir) {
			continue
		}
		found, err := naming.Listing(fsys, root.dir, blade.Extension)()
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	slices.Sort(files)
	return []plugins.Template{
		{Is: func(path string) bool { return hostfs.HasSuffix(path, blade.Extension) }, Lex: blade.Lexer(app.directives), Files: slices.Compact(files), Comment: plugins.Marks{Open: blade.CommentOpen, Close: blade.CommentClose}},
		{Is: func(path string) bool { return path == blade.Path }, Lex: declaring.Lexer},
	}, nil
}
