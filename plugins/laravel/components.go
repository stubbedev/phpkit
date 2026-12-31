package laravel

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	componentClasses = `View\Components\`
	componentIndex   = "index"
	directiveProps   = "@props"
	directiveAware   = "@aware"
	directiveInject  = "@inject"
	wordMarks        = "-_ "
	viewVendorDir    = "vendor"
	mailNamespace    = "mail"
	mailTemplates    = "html"
	frameworkMail    = "Mail/resources/views/html"
	anyClass         = "X"
)

// templateRoot is a directory whose templates have names that begin with one of some texts.
type templateRoot struct {
	dir      string
	prefixes []string
}

// classRoot is a namespace whose classes are components with names that begin with a text.
type classRoot struct{ namespace, prefix string }

// componentAlias is the name of one component, of a class or of a template.
type componentAlias struct{ name, of string }

// templateNames are the ways in which an application names its templates and components.
type templateNames struct {
	views, components []templateRoot
	classes           []classRoot
	aliases           []componentAlias
	// unsure are the prefixes of which there may be more views than those.
	unsure map[string]bool
}

// templateNames gives what the application and its packages register, and what Laravel does.
func (app *App) templateNames(fsys fs.FS) (templateNames, error) {
	root := filepath.Join(app.installed.Autoload.Dir(), resourcesDir, viewsDir)
	namespace := app.namespace()
	n := templateNames{classes: []classRoot{{namespace: namespace + componentClasses}, {namespace + livewireClasses, livewireBefore}, {namespace + livewireOldClasses, livewireBefore}}, unsure: map[string]bool{}}
	dirs, whole, err := app.viewPaths(fsys)
	if err != nil {
		return templateNames{}, err
	}
	n.unsure[token.TextNone] = !whole
	for _, dir := range dirs {
		n.templates(dir, token.TextNone)
	}
	mail := []string{filepath.Join(root, viewVendorDir, mailNamespace, mailTemplates), filepath.Join(app.installed.Dir, filepath.FromSlash(frameworkMail))}
	for _, dir := range mail {
		names := templateRoot{dir, []string{mailNamespace + namespaceSeparator}}
		n.views, n.components = append(n.views, names), append(n.components, names)
	}
	for _, r := range app.registrations {
		prefix := r.name + namespaceSeparator
		switch r.kind {
		case registersComponent:
			n.aliases = slices.DeleteFunc(n.aliases, func(a componentAlias) bool { return a.name == r.name })
			n.aliases = append(n.aliases, componentAlias{r.name, r.of})
		case registersClasses:
			n.classes = append(n.classes, classRoot{strings.Trim(r.of, token.TextNamespaceSeparator) + token.TextNamespaceSeparator, prefix})
		case registersDirectory:
			dir := filepath.Join(root, strings.ReplaceAll(strings.Trim(r.of, dottedEnds), keySeparator, slash))
			n.components = append(n.components, templateRoot{dir, []string{prefix}})
		case registersPath:
			prefixes := []string{token.TextNone}
			if r.name != token.TextNone {
				prefixes = append(prefixes, prefix)
			}
			n.components = append(n.components, templateRoot{app.loading.env.Absolute(r.of), prefixes})
		case registersLocation:
			if r.of == token.TextNone {
				n.unsure[token.TextNone] = true
				continue
			}
			n.templates(app.loading.env.Absolute(r.of), token.TextNone)
		case registersTemplates:
			if r.of == token.TextNone {
				n.unsure[prefix] = true
				continue
			}
			n.templates(filepath.Join(root, viewVendorDir, r.name), prefix)
			n.templates(app.loading.env.Absolute(r.of), prefix)
		}
	}
	return n, nil
}

// templates adds a directory of templates, of which some may be components.
func (n *templateNames) templates(dir, prefix string) {
	n.views = append(n.views, templateRoot{dir, []string{prefix}})
	n.components = append(n.components, templateRoot{filepath.Join(dir, componentsDir), []string{prefix}})
}

// named gives the name of a template from the directory, written with dots.
func (r templateRoot) named(path string) (string, bool) {
	rest, in := hostfs.Within(r.dir, path)
	if !in {
		return token.TextNone, false
	}
	for _, extension := range viewExtensions {
		if name, ok := strings.CutSuffix(rest, extension); ok {
			return dotted(name), true
		}
	}
	return token.TextNone, false
}

func (r templateRoot) add(name string, add naming.Add) {
	for _, prefix := range r.prefixes {
		add(prefix+name, ast.Span{})
	}
}

// files gives the templates by the names of views and of components.
func (n templateNames) files(fsys fs.FS) (all []naming.Files) {
	for _, root := range n.views {
		all = append(all, naming.Files{Kind: naming.View, Templates: true, List: root.list(fsys), Read: func(path string, _ naming.Text, add naming.Add) error {
			if name, ok := root.named(path); ok {
				root.add(name, add)
			}
			return nil
		}})
	}
	for _, root := range n.components {
		all = append(all, naming.Files{Kind: naming.Component, Templates: true, List: root.list(fsys), Read: func(path string, _ naming.Text, add naming.Add) error {
			if name, ok := root.named(path); ok {
				root.add(name, add)
				if above, last := lastOf(name); above != token.TextNone && last == componentIndex || doubled(above, last) {
					root.add(above, add)
				}
			}
			return nil
		}})
	}
	return append(all, naming.Files{Kind: naming.Component, Templates: true, List: n.aliased(fsys), Read: func(path string, _ naming.Text, add naming.Add) error {
		for _, alias := range n.aliasesOf(path) {
			add(alias, ast.Span{})
		}
		return nil
	}})
}

// aliased gives the templates that are components by a name of their own.
func (n templateNames) aliased(fsys fs.FS) func() ([]string, error) {
	return func() ([]string, error) {
		var found []string
		for _, alias := range n.aliases {
			for _, root := range n.views {
				for _, prefix := range root.prefixes {
					rest, ok := strings.CutPrefix(alias.of, prefix)
					if !ok || strings.Contains(rest, token.TextNamespaceSeparator) {
						continue
					}
					for _, extension := range viewExtensions {
						found = append(found, filepath.Join(root.dir, strings.ReplaceAll(rest, keySeparator, slash)+extension))
					}
				}
			}
		}
		return slices.DeleteFunc(found, func(path string) bool {
			_, err := fs.Stat(fsys, hostfs.Name(path))
			return err != nil
		}), nil
	}
}

func (n templateNames) aliasesOf(path string) (names []string) {
	for _, root := range n.views {
		name, ok := root.named(path)
		for _, alias := range n.aliases {
			if ok && slices.ContainsFunc(root.prefixes, func(prefix string) bool { return prefix+name == alias.of }) {
				names = append(names, alias.name)
			}
		}
	}
	return names
}

func (r templateRoot) list(fsys fs.FS) func() ([]string, error) {
	return naming.Listing(fsys, r.dir, viewExtensions[:]...)
}

// lastOf splits a name before its last part.
func lastOf(name string) (above, last string) {
	above, last, ok := strings.CutLast(name, keySeparator)
	if !ok {
		return token.TextNone, token.TextNone
	}
	return above, last
}

// doubled tells whether a component has the name of what it is in, by which it is known too: card
// for card.card.
func doubled(above, last string) bool {
	return above != token.TextNone && last == above[strings.LastIndex(above, keySeparator)+1:]
}

// inClasses gives the components of the classes that a file declares.
func (n templateNames) inClasses(f *phpfile.File, add naming.Add) {
	ast.Walk(f.Tree.Program().Node(), func(node ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(node)
		if !ok {
			return true
		}
		if class, named := f.Declared(decl); named && decl.Kind == symbols.Class && !modified(f, decl.Modifiers, token.TextAbstract) {
			n.ofClass(class, func(name string) { add(name, decl.Name.Span()) })
		}
		return false
	})
}

func modified(f *phpfile.File, modifiers ast.Nodes[ast.Modifier], word string) bool {
	for _, m := range modifiers.All() {
		if strings.EqualFold(m.Span().Text(f.Src), word) {
			return true
		}
	}
	return false
}

func (n templateNames) ofClass(class string, add func(name string)) {
	for _, root := range n.classes {
		if !token.HasPrefixFold(class, root.namespace) {
			continue
		}
		name := componentName(class[len(root.namespace):], keySeparator)
		add(root.prefix + name)
		if above, last := lastOf(name); doubled(above, last) {
			add(root.prefix + above)
		}
	}
	for _, alias := range n.aliases {
		if strings.EqualFold(strings.TrimPrefix(alias.of, token.TextNamespaceSeparator), class) {
			add(alias.name)
		}
	}
}

// mayDeclare tells whether a source may have the class of a component.
func (n templateNames) mayDeclare(src string) bool {
	for _, root := range n.classes {
		if strings.Contains(src, strings.TrimSuffix(root.namespace, token.TextNamespaceSeparator)) {
			return true
		}
	}
	return slices.ContainsFunc(n.aliases, func(a componentAlias) bool {
		return strings.Contains(src, a.of[strings.LastIndex(a.of, token.TextNamespaceSeparator)+1:])
	})
}

// packaged gives the files of packages that have the classes of components.
func (n templateNames) packaged(fsys fs.FS, autoload *composer.Autoload) ([]string, error) {
	var found []string
	for _, root := range n.classes {
		for file := range autoload.Candidates(root.namespace + anyClass) {
			dir := filepath.Dir(file)
			if !autoload.Vendored(file) {
				continue
			}
			files, err := naming.Listing(fsys, dir, token.TextSourceExtension)()
			if err != nil {
				return nil, err
			}
			found = append(found, files...)
		}
	}
	for _, alias := range n.aliases {
		for file := range autoload.Candidates(strings.TrimPrefix(alias.of, token.TextNamespaceSeparator)) {
			if autoload.Vendored(file) {
				found = append(found, file)
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found), nil
}

// classesOf gives the classes of which the first that is declared is the component of a name.
func (n templateNames) classesOf(name string) (classes []string) {
	for _, alias := range n.aliases {
		if alias.name == name {
			return []string{strings.TrimPrefix(alias.of, token.TextNamespaceSeparator)}
		}
	}
	prefix, below, ok := strings.Cut(name, namespaceSeparator)
	if ok {
		prefix += namespaceSeparator
	} else {
		prefix, below = token.TextNone, name
	}
	pieces := strings.Split(below, keySeparator)
	for i, piece := range pieces {
		pieces[i] = recased(camel(piece), token.UpperASCII)
	}
	below = strings.Join(pieces, token.TextNamespaceSeparator)
	for _, root := range n.classes {
		if root.prefix == prefix {
			classes = append(classes, root.namespace+below, root.namespace+below+token.TextNamespaceSeparator+pieces[len(pieces)-1])
		}
	}
	return classes
}

// tags gives the components of a template.
func (n templateNames) tags(fsys fs.FS, directives blade.Custom) func(src string) []naming.Tag {
	return func(src string) (found []naming.Tag) {
		for _, c := range directives.Components(src) {
			if c.Name != token.TextNone {
				tag := n.tagOf(c)
				if n.respelt(c.Name) && !n.hasTemplate(fsys, c.Name) {
					tag.Name = lowered(c.Name)
				}
				found = append(found, tag)
			}
		}
		for _, at := range wiredTags.FindAllStringSubmatchIndex(src, -1) {
			if name, ok := wiredName(at); ok {
				found = append(found, naming.Tag{At: name, Name: livewireBefore + name.Text(src)})
			}
		}
		return found
	}
}

// lowered gives the name of a class of a component in the way in which its other tags have it:
// user-card for userCard, of which Laravel makes the same class.
func lowered(name string) string {
	prefix, below, ok := strings.Cut(name, namespaceSeparator)
	if ok {
		prefix += namespaceSeparator
	} else {
		prefix, below = token.TextNone, name
	}
	pieces := strings.Split(below, keySeparator)
	for i, piece := range pieces {
		pieces[i] = componentName(recased(camel(piece), token.UpperASCII), keySeparator)
	}
	return prefix + strings.Join(pieces, keySeparator)
}

func (n templateNames) respelt(name string) bool {
	return lowered(name) != name && !slices.ContainsFunc(n.aliases, func(a componentAlias) bool { return a.name == name })
}

// hasTemplate tells whether there is a component without a class by exactly this name.
func (n templateNames) hasTemplate(fsys fs.FS, name string) bool {
	for _, root := range n.components {
		for _, prefix := range root.prefixes {
			rest, ok := strings.CutPrefix(name, prefix)
			for _, extension := range viewExtensions {
				if _, err := fs.Stat(fsys, hostfs.Name(filepath.Join(root.dir, strings.ReplaceAll(rest, keySeparator, slash)+extension))); ok && err == nil {
					return true
				}
			}
		}
	}
	return false
}

func (n templateNames) tagOf(c blade.Component) naming.Tag {
	tag := naming.Tag{At: c.At, Classes: n.classesOf(c.Name), Base: classComponent, Methods: list(componentHooks), Open: c.Open}
	for _, a := range c.Attributes {
		v := naming.TagVariable{Name: camel(a.Name), At: a.At}
		switch a.Kind {
		case blade.Text:
			v.Type = func(dst *types.Arena) types.Type { return dst.String(0) }
		case blade.Flag:
			v.Type = func(dst *types.Arena) types.Type { return dst.True() }
		}
		tag.Passed = append(tag.Passed, v)
	}
	for _, name := range c.Slots {
		tag.Passed = append(tag.Passed, naming.TagVariable{Name: camel(name), Type: func(dst *types.Arena) types.Type { return dst.Named(classSlot, types.Exact) }})
	}
	return tag
}

// camel is Str::camel(): font-size becomes fontSize.
func camel(name string) string {
	var out strings.Builder
	for word := range strings.FieldsFuncSeq(name, func(r rune) bool { return strings.ContainsRune(wordMarks, r) }) {
		if out.Len() == 0 {
			out.WriteString(recased(word, token.LowerASCII))
		} else {
			out.WriteString(recased(word, token.UpperASCII))
		}
	}
	return out.String()
}

func recased(word string, first func(byte) byte) string {
	if word == token.TextNone {
		return word
	}
	return string(first(word[0])) + word[1:]
}
