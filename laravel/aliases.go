package laravel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	Path = "laravel://aliases.php"

	frameworkPackage = "laravel/framework"
	rootPackage      = "the root package"
	configDir        = "config"
	appConfig        = "app.php"
	aliasesKey       = "aliases"
	ignoreAll        = "*"
	ClassFacade      = `Illuminate\Support\Facades\Facade`
	ClassCollection  = `Illuminate\Support\Collection`
	collectFunction  = "collect"
	defaultAliases   = "defaultAliases"
	mergeMethod      = "merge"
	exceptMethod     = "except"
	toArrayMethod    = "toArray"
	allMethod        = "all"
	sourceHeader     = "<?php\n"
	sourceAlias      = "class_alias('%s', '%s');\n"
	escapedBackslash = token.TextNamespaceSeparator + token.TextNamespaceSeparator
	quote            = string(rune(token.CharSingleQuote))
	escapedQuote     = token.TextNamespaceSeparator + quote
	emptyArrayJSON   = "[]"
)

var (
	ErrNotLaravel = errors.New(msgNotLaravel)
	errNoAliases  = errors.New(msgNoAliases)

	emptyArray = []byte(emptyArrayJSON)
	quoter     = strings.NewReplacer(token.TextNamespaceSeparator, escapedBackslash, quote, escapedQuote)
)

type Aliases map[string]string

type discovery struct {
	Laravel laravelExtra `json:"laravel"`
}

func (d *discovery) UnmarshalJSON(data []byte) error {
	type plain discovery
	return unmarshalObject(data, (*plain)(d))
}

type laravelExtra struct {
	Providers    castList    `json:"providers"`
	Aliases      castAliases `json:"aliases"`
	DontDiscover []string    `json:"dont-discover"`
}

type castList []string

func (l *castList) UnmarshalJSON(data []byte) error {
	if !startsWith(data, token.CharDoubleQuote) {
		return json.Unmarshal(data, (*[]string)(l))
	}
	var one string
	err := json.Unmarshal(data, &one)
	*l = castList{one}
	return err
}

type castAliases map[string]string

func (a *castAliases) UnmarshalJSON(data []byte) error {
	if !startsWith(data, token.CharLeftBrace) {
		*a = nil
		return nil
	}
	return json.Unmarshal(data, (*map[string]string)(a))
}

func startsWith(data []byte, c byte) bool {
	data = bytes.TrimSpace(data)
	return len(data) > 0 && data[0] == c
}

func (l *laravelExtra) UnmarshalJSON(data []byte) error {
	type plain laravelExtra
	return unmarshalObject(data, (*plain)(l))
}

func unmarshalObject(data []byte, into any) error {
	if bytes.Equal(bytes.TrimSpace(data), emptyArray) {
		return nil
	}
	return json.Unmarshal(data, into)
}

func Discover(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool)) (Aliases, error) {
	packages, err := composer.Installed(fsys, autoload.VendorDir())
	if err != nil {
		return nil, err
	}
	return DiscoverWith(fsys, autoload, env, packages)
}

func DiscoverWith(fsys fs.FS, autoload *composer.Autoload, env func(name string) (string, bool), packages []composer.Package) (Aliases, error) {
	dir, err := FrameworkDir(packages)
	if err != nil {
		return nil, err
	}
	aliases, err := reader{fsys: fsys, autoload: autoload}.configured(dir)
	if err != nil {
		return nil, err
	}
	manifest, err := packageManifest(fsys, autoload, env, knownPackages(packages))
	if err != nil {
		return nil, err
	}
	for _, p := range manifest {
		maps.Copy(aliases, p.Aliases)
	}
	return aliases, nil
}

func ConfiguredAliases(fsys fs.FS, autoload *composer.Autoload) (Aliases, error) {
	dir, err := Framework(fsys, autoload)
	if err != nil {
		return nil, err
	}
	return reader{fsys: fsys, autoload: autoload}.configured(dir)
}

func Framework(fsys fs.FS, autoload *composer.Autoload) (string, error) {
	packages, err := composer.Installed(fsys, autoload.VendorDir())
	if err != nil {
		return token.TextNone, err
	}
	return FrameworkDir(packages)
}

func FrameworkDir(packages []composer.Package) (string, error) {
	i := slices.IndexFunc(packages, func(p composer.Package) bool { return p.Name == frameworkPackage })
	if i < 0 {
		return token.TextNone, ErrNotLaravel
	}
	return packages[i].Dir, nil
}

func discoveredPackages(rootExtra json.RawMessage, packages []composer.Package) ([]laravelExtra, error) {
	var root discovery
	if err := unmarshalExtra(rootExtra, &root); err != nil {
		return nil, fmt.Errorf(errExtra, rootPackage, err)
	}
	ignored := root.Laravel.DontDiscover
	extras := make([]discovery, len(packages))
	for i, p := range packages {
		if err := unmarshalExtra(p.Extra, &extras[i]); err != nil {
			return nil, fmt.Errorf(errExtra, p.Name, err)
		}
		ignored = append(ignored, extras[i].Laravel.DontDiscover...)
	}
	if slices.Contains(root.Laravel.DontDiscover, ignoreAll) {
		return nil, nil
	}
	discovered := make([]laravelExtra, 0, len(packages))
	for i, p := range packages {
		if !slices.Contains(ignored, p.Name) {
			discovered = append(discovered, extras[i].Laravel)
		}
	}
	return discovered, nil
}

func unmarshalExtra(extra json.RawMessage, into *discovery) error {
	if len(extra) == 0 {
		return nil
	}
	return into.UnmarshalJSON(extra)
}

func (a Aliases) Source() string {
	var b strings.Builder
	b.WriteString(sourceHeader)
	for _, alias := range slices.Sorted(maps.Keys(a)) {
		fmt.Fprintf(&b, sourceAlias, quoter.Replace(a[alias]), quoter.Replace(alias))
	}
	return b.String()
}

type reader struct {
	fsys     fs.FS
	autoload *composer.Autoload
}

func (r reader) configured(frameworkDir string) (Aliases, error) {
	for _, path := range ConfigPaths(r.autoload, frameworkDir, appConfig) {
		f, err := phpfile.Open(r.fsys, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		aliases, err := r.configAliases(f)
		if err = errors.Join(err, f.Close()); !errors.Is(err, errNoAliases) {
			return aliases, err
		}
	}
	return Aliases{}, nil
}

func (r reader) configAliases(f *phpfile.File) (Aliases, error) {
	config, err := f.Returned()
	if err != nil {
		return nil, err
	}
	if value, ok := f.Item(config, aliasesKey); ok {
		return r.aliases(f, value)
	}
	return nil, fmt.Errorf(errIn, f.Name, errNoAliases)
}

func (r reader) aliases(f *phpfile.File, x ast.Expr) (Aliases, error) {
	switch x.Kind() {
	case ast.KindArray:
		return literal(f, x)
	case ast.KindMethodCall:
		return r.method(f, ast.Narrow[ast.MethodCall](x))
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](x)
		if f.ClassName(call.Class()) == ClassFacade && f.Is(call.Name(), defaultAliases) {
			return r.defaults()
		}
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		if fetch, ok := ast.As[ast.ConstFetch](call.Callee()); ok && f.Function(fetch) == collectFunction {
			return r.argument(f, call.Args(), x)
		}
	case ast.KindNew:
		n := ast.Narrow[ast.New](x)
		if f.ClassName(n.Class()) == ClassCollection {
			return r.argument(f, n.Args(), x)
		}
	}
	return nil, f.NotStatic(x.Node())
}

func (r reader) method(f *phpfile.File, call ast.MethodCall) (Aliases, error) {
	on, err := r.aliases(f, call.Object())
	if err != nil {
		return nil, err
	}
	switch {
	case f.Is(call.Name(), toArrayMethod), f.Is(call.Name(), allMethod):
		if call.Args().Args().Len() == 0 {
			return on, nil
		}
	case f.Is(call.Name(), mergeMethod):
		added, err := r.argument(f, call.Args(), call.Expr())
		if err != nil {
			return nil, err
		}
		maps.Copy(on, added)
		return on, nil
	case f.Is(call.Name(), exceptMethod):
		return except(f, on, call)
	}
	return nil, f.NotStatic(call.Node())
}

func (r reader) argument(f *phpfile.File, args ast.ArgList, x ast.Expr) (Aliases, error) {
	list := args.Args()
	if list.Len() != 1 || list.At(0).Unpack() || !list.At(0).Name().IsNil() {
		return nil, f.NotStatic(x.Node())
	}
	return r.aliases(f, list.At(0).Value())
}

func except(f *phpfile.File, on Aliases, call ast.MethodCall) (Aliases, error) {
	list := call.Args().Args()
	if list.Len() != 1 {
		return nil, f.NotStatic(call.Node())
	}
	v, ok := f.Eval(list.At(0).Value())
	if !ok || v.Kind() != consteval.Array {
		return nil, f.NotStatic(call.Node())
	}
	for _, item := range v.Items().All() {
		key, ok := item.Value.Text()
		if !ok {
			return nil, f.NotStatic(call.Node())
		}
		delete(on, key)
	}
	return on, nil
}

func literal(f *phpfile.File, x ast.Expr) (Aliases, error) {
	v, ok := f.Eval(x)
	if !ok || v.Kind() != consteval.Array {
		return nil, f.NotStatic(x.Node())
	}
	aliases := make(Aliases, v.Items().Len())
	for _, item := range v.Items().All() {
		alias, isText := item.Key.Text()
		class, isClass := item.Value.Text()
		if !isText || !isClass {
			return nil, f.NotStatic(x.Node())
		}
		aliases[alias] = lexer.TrimLeadingSeparator(class)
	}
	return aliases, nil
}

func (r reader) defaults() (Aliases, error) {
	f, err := phpfile.OpenClass(r.fsys, r.autoload, ClassFacade)
	if err != nil {
		return nil, err
	}
	aliases, err := r.defaultsIn(f)
	return aliases, errors.Join(err, f.Close())
}

func (r reader) defaultsIn(f *phpfile.File) (Aliases, error) {
	m, ok := f.Method(defaultAliases)
	if !ok || m.Body().IsNil() {
		return nil, phpfile.MissingMethod(f.Name, ClassFacade, defaultAliases)
	}
	body := m.Body()
	for _, s := range body.Stmts().All() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return r.aliases(f, ret.Value())
		}
	}
	return nil, f.NotStatic(body.Node())
}
