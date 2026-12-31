package twig

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/declaring"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	classFilesystemLoader = `Twig\Loader\FilesystemLoader`
	classBundle           = `Symfony\Component\HttpKernel\Bundle\Bundle`
	classAbstractBundle   = `Symfony\Component\HttpKernel\Bundle\AbstractBundle`

	packageBridge  = "symfony/twig-bridge"
	packageMailer  = "symfony/mailer"
	packageForm    = "symfony/form"
	emailsDir      = "Email"
	formsDir       = "Form"
	namespaceEmail = "email"

	bundlesFile    = "config/bundles.php"
	bundlesDir     = "bundles"
	resourcesViews = "Resources/views"
	methodAddPath  = "addPath"
	paramPaths     = "paths"
	paramPath      = "path"
	paramNamespace = "namespace"
	namespaceMark  = "@"
	// bundleMark begins the namespaces with what a bundle has itself, whatever the application has in place of it.
	bundleMark  = "!"
	longestLine = 16
)

// root is a directory with templates, whose names begin with its namespace if it has one.
type root struct{ dir, namespace string }

func (r root) nameOf(path string) (string, bool) {
	rest, in := hostfs.Within(r.dir, path)
	if !in {
		return token.TextNone, false
	}
	rest = filepath.ToSlash(rest)
	if r.namespace == token.TextNone {
		return rest, true
	}
	return namespaceMark + r.namespace + token.TextPathSeparator + rest, true
}

// isOverridden tells of a namespace in which there are only templates that another has too.
func (r root) isOverridden() bool { return strings.HasPrefix(r.namespace, bundleMark) }

func (app *App) root(dir, namespace string) {
	app.taken = true
	one := root{strings.Clone(dir), strings.Clone(namespace)}
	if !slices.Contains(app.roots, one) {
		app.roots = append(app.roots, one)
	}
}

// loader reads the directories that a FilesystemLoader is made with.
func (r scanner) loader(args ast.ArgList) {
	x, given := args.Find(0, paramPaths, r.f.Src)
	if !given {
		return
	}
	if array, ok := ast.As[ast.Array](x); ok {
		for _, item := range array.Items().All() {
			r.path(item.Value(), token.TextNone)
		}
		return
	}
	r.path(x, token.TextNone)
}

func (r scanner) pathAdded(call ast.MethodCall) {
	if !r.f.Is(call.Name(), methodAddPath) || !strings.Contains(r.f.Src, wordLoader) {
		return
	}
	x, given := call.Args().Find(0, paramPath, r.f.Src)
	if !given {
		return
	}
	namespace := token.TextNone
	if n, given := call.Args().Find(1, paramNamespace, r.f.Src); given {
		known := false
		if namespace, known = r.f.Literal(n); !known {
			r.app.anywhere()
			return
		}
	}
	r.path(x, namespace)
}

func (r scanner) path(x ast.Expr, namespace string) {
	if dir, known := r.f.Literal(x); known && filepath.IsAbs(dir) {
		r.app.root(filepath.Clean(dir), namespace)
	} else {
		r.app.unread(namespace)
	}
}

// bundles are the classes of a project by their names, of which some may be bundles.
type bundles map[string]extending

type extending struct {
	parent, file string
	abstract     bool
}

// add tells whether another file declares the class too, which this one then goes before.
func (b bundles) add(f *phpfile.File, class string, decl symbols.ClassDecl) (again bool) {
	one, ok := extendingOf(f, decl)
	if !ok {
		return false
	}
	_, again = b[class]
	b[strings.Clone(class)] = one
	return again
}

func extendingOf(f *phpfile.File, decl symbols.ClassDecl) (extending, bool) {
	if decl.Kind != symbols.Class || decl.Parent.IsNil() {
		return extending{}, false
	}
	r, ok := f.Names.Lookup(decl.Parent.ID())
	if !ok {
		return extending{}, false
	}
	_, _, flags := symbols.Modifiers(decl.Modifiers)
	return extending{parent: strings.Clone(r.Name), file: f.Name, abstract: flags&symbols.Abstract != 0}, true
}

// readBundles adds the templates of the bundles that the application says it has, and of those that it
// declares. What it has itself for one is found first.
func (app *App) readBundles(fsys fs.FS, files *hostfs.Reader, base string) error {
	named, err := app.namedBundles(fsys)
	if err != nil {
		return err
	}
	for class, one := range app.bundles {
		if !one.abstract {
			named = append(named, class)
		}
	}
	slices.Sort(named)
	for _, class := range slices.Compact(named) {
		dir, ok, err := app.bundleDir(fsys, files, class)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		name := lexer.LastSegment(class)
		namespace := name
		if short := strings.TrimSuffix(name, wordBundle); short != token.TextNone {
			namespace = short
		}
		app.root(filepath.Join(base, bundlesDir, name), namespace)
		for _, own := range [...]string{filepath.Join(dir, filepath.FromSlash(resourcesViews)), filepath.Join(dir, templatesDir)} {
			app.root(own, namespace)
			app.root(own, bundleMark+namespace)
		}
	}
	return nil
}

// readBridge adds the templates that the bundle takes from the bridge, as ExtensionPass does.
func (app *App) readBridge(p plugins.Project) {
	at := slices.IndexFunc(p.Packages, func(one composer.Package) bool { return one.Name == packageBridge })
	if at < 0 {
		return
	}
	views := filepath.Join(p.Packages[at].Dir, filepath.FromSlash(resourcesViews))
	if p.Installs(packageMailer) {
		app.root(filepath.Join(views, emailsDir), namespaceEmail)
		app.root(filepath.Join(views, emailsDir), bundleMark+namespaceEmail)
	}
	if p.Installs(packageForm) {
		app.root(filepath.Join(views, formsDir), token.TextNone)
	}
}

func (app *App) namedBundles(fsys fs.FS) (named []string, err error) {
	f, err := phpfile.Open(fsys, filepath.Join(app.autoload.Dir(), filepath.FromSlash(bundlesFile)))
	if isAbsent(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if array, err := f.Returned(); err == nil {
		for _, item := range array.Items().All() {
			if class, known := f.Literal(item.Key()); known {
				named = append(named, strings.Clone(class))
			}
		}
	}
	return named, f.Close()
}

// bundleDir gives what getPath() of a bundle does, if the class is one. That is made of the files of all that it extends.
func (app *App) bundleDir(fsys fs.FS, files *hostfs.Reader, class string) (string, bool, error) {
	var line []string
	for range longestLine {
		one, ok, err := app.extends(fsys, class)
		if !ok || err != nil {
			return token.TextNone, false, err
		}
		line = append(line, one.file)
		if abstract := strings.EqualFold(one.parent, classAbstractBundle); abstract || strings.EqualFold(one.parent, classBundle) {
			for _, path := range line {
				files.Took(path)
			}
			dir := filepath.Dir(line[0])
			if abstract {
				dir = filepath.Dir(dir)
			}
			return dir, true, nil
		}
		class = one.parent
	}
	return token.TextNone, false, nil
}

func (app *App) extends(fsys fs.FS, class string) (extending, bool, error) {
	one, known := app.bundles[class]
	if !known {
		one, known = app.above[class]
	}
	if !known {
		var err error
		if one, err = app.read(fsys, class); err != nil {
			return extending{}, false, err
		}
		app.above[class] = one
	}
	return one, one != extending{}, nil
}

// read finds the class in the file that it is to be in.
func (app *App) read(fsys fs.FS, class string) (one extending, err error) {
	f, err := phpfile.OpenClass(fsys, app.autoload, class)
	if isAbsent(err) {
		return extending{}, nil
	}
	if err != nil {
		return extending{}, err
	}
	found := false
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, is := symbols.ClassDeclOf(n); is {
			if declared, named := f.Declared(decl); named && strings.EqualFold(declared, class) {
				one, found = extendingOf(f, decl)
			}
		}
		return !found
	})
	return one, f.Close()
}

func isAbsent(err error) bool { return errors.Is(err, fs.ErrNotExist) }

// templates tells which files are those of Twig, of which those of the project are analysed. A file
// that no loader finds is none, as those of other languages may end the same way.
func (app *App) templates(fsys fs.FS) (plugins.Templates, error) {
	var files []string
	for _, root := range app.roots {
		if app.autoload.Vendored(root.dir) {
			continue
		}
		found, err := naming.Listing(fsys, root.dir, syntax.Extension)()
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	slices.Sort(files)
	return plugins.Templates{
		{Is: app.isTemplate, Lex: syntax.Lexer(app.additions), Files: slices.Compact(files), Comment: plugins.Marks{Open: syntax.CommentOpen, Close: syntax.CommentClose}},
		{Is: isLanguage, Lex: declaring.Lexer},
	}, nil
}

func (app *App) isTemplate(path string) bool {
	return hostfs.HasSuffix(path, syntax.Extension) && slices.ContainsFunc(app.roots, func(r root) bool { return within(r.dir, path) })
}
