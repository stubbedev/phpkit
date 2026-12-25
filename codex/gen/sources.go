package main

import (
	"errors"
	"fmt"
	"iter"
	"path"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	stormUnversioned     = "uri/"
	stubExtension        = ".stub"
	phpstanStubsDir      = "stubs/"
	stormMapFile         = "PhpStormStubsMap.php"
	stormClasses         = "CLASSES"
	stormFunctions       = "FUNCTIONS"
	listSeparator        = ","
	groupSpace           = "-"
	otherGroup           = "other"
	reservedMethodPrefix = "PS_UNRESERVE_PREFIX_"
	phpstanStubs         = "Memcached,Redis,ReflectionAttribute,ReflectionClassConstant,ReflectionFunctionAbstract," +
		"ReflectionMethod,ReflectionParameter,ReflectionProperty,ReflectionType,iterable,ArrayObject,WeakReference," +
		"SensitiveParameterValue,ImagickPixel,PDOStatement,date,ibm_db2,mysqli,zip,dom,spl,SplObjectStorage,Exception," +
		"arrayFunctions,core,typeCheckingFunctions,Countable,file,stream_socket_client,stream_socket_server,ctype," +
		"ReflectionClassWithLazyObjects,ReflectionObjectWithLazyObjects,ReflectionEnumWithLazyObjects," +
		"socket_select_php8,json_validate,bcmath,uri,uri_php86,ext-ds"
	platformConstantDir = "Core"
	extensionDirs       = "amqp,apache,apcu,brotli,bz2,com_dotnet,couchbase,dba,decimal,ds,enchant,Ev,event,excimer,FFI,fpm,frankenphp,gd,gnupg,grpc,igbinary,imagick," +
		"ibm_db2,imap,inotify,ldap,lzf,mailparse,maxminddb,memcache,memcached,mongodb,msgpack,newrelic,oci8,odbc," +
		"opentelemetry,parallel,pcntl,pcov,PDO,pgsql,pspell,rdkafka,redis,relay,simdjson,snmp,sockets,sodium,sqlsrv,ssh2,standard,swoole,tidy," +
		"uploadprogress,uuid,wincache,xdebug,xhprof,xsl,yaml,zmq,zstd"
	errStormMap   = "%s %s: %s has no %s map"
	errStormEntry = "%s: entry %s => %s is not a symbol and a path"
)

func keepPHPStan(rel string) bool {
	return rel == genfile.LicenseFile || rel == phpstanLock || rel == functionMetadata || rel == sideEffectsFile || strings.HasPrefix(rel, functionMapPrefix) || strings.HasPrefix(rel, phpstanStubsDir)
}

func keepStorm(rel string) bool {
	return rel == genfile.LicenseFile || path.Ext(rel) == token.TextSourceExtension
}

func groupName(dir string) string { return strings.ToLower(strings.ReplaceAll(dir, space, groupSpace)) }

type stormMap struct {
	classes, functions map[string]string
}

func (m stormMap) class(key string) string    { return lookupGroup(m.classes, key) }
func (m stormMap) function(key string) string { return lookupGroup(m.functions, key) }

func lookupGroup(files map[string]string, key string) string {
	if file, ok := files[key]; ok {
		dir, _, _ := strings.Cut(file, token.TextPathSeparator)
		return groupName(dir)
	}
	return otherGroup
}

func readStormMap(files genfile.Files) (stormMap, error) {
	src := string(files[stormMapFile])
	maps := map[string]map[string]string{stormClasses: {}, stormFunctions: {}}
	var bad error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		eval := consteval.New(src, names.Resolve(tree, src), consteval.Symbolic(consteval.IndexRuleUnknown))
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			c, ok := ast.As[ast.ClassConst](n)
			if !ok {
				return true
			}
			for _, item := range c.Items().All() {
				into, wanted := maps[item.Name().Span().Text(src)]
				value := eval.Eval(item.Value())
				if !wanted || !value.Known() {
					continue
				}
				for _, entry := range value.Items().All() {
					key, okKey := entry.Key.Text()
					file, okFile := entry.Value.Text()
					if !okKey || !okFile {
						bad = fmt.Errorf(errStormEntry, stormMapFile, entry.Key.Kind(), entry.Value.Kind())
						continue
					}
					into[strings.ToLower(key)] = file
				}
			}
			return false
		})
	})
	if err := errors.Join(err, bad); err != nil {
		return stormMap{}, err
	}
	for name, m := range maps {
		if len(m) == 0 {
			return stormMap{}, fmt.Errorf(errStormMap, storm.Repo, storm.Version, stormMapFile, name)
		}
	}
	return stormMap{classes: maps[stormClasses], functions: maps[stormFunctions]}, nil
}

type throwTags map[string][]tag

type stormMethod struct {
	documented bool
	throws     []tag
	returns    []tag
}

func (c *callable) returnDoc(templates []string) []tag {
	return slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool {
		return t.role != roleReturn || t.text == token.TextMixed || slices.ContainsFunc(templates, func(name string) bool { return strings.Contains(t.text, name) })
	})
}

type stormMethods map[string]stormMethod

func readStormThrows(files genfile.Files, m stormMap, present presence) ([target + 1]throwTags, error) {
	var out [target + 1]throwTags
	for v := token.PHP74; v <= target; v++ {
		out[v] = throwTags{}
		err := eachStormDecl(files, m.functions, present.functions, v, func(d *decl) {
			if d.fn == nil || out[v][d.key] != nil {
				return
			}
			if throws := throwsTags(d.fn.tags); len(throws) > 0 {
				out[v][d.key] = throws
			}
		})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func readStormMethods(files genfile.Files, m stormMap, classes map[string]codex.ClassLike) ([target + 1]stormMethods, error) {
	var out [target + 1]stormMethods
	for v := token.PHP74; v <= target; v++ {
		out[v] = stormMethods{}
		err := eachStormDecl(files, m.classes, classes, v, func(d *decl) {
			if d.class == nil {
				return
			}
			templates := d.class.templates()
			for i := range d.class.methods {
				c := &d.class.methods[i]
				key := methodKey(d.key, c.name)
				if _, seen := out[v][key]; seen {
					continue
				}
				out[v][key] = stormMethod{documented: c.documented, throws: throwsTags(c.tags), returns: c.returnDoc(templates)}
			}
		})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func readStormProperties(files genfile.Files, m stormMap, classes map[string]codex.ClassLike) ([]*decl, error) {
	var out []*decl
	err := eachStormDecl(files, m.classes, classes, target, func(d *decl) {
		if d.class == nil {
			return
		}
		generic := slices.DeleteFunc(slices.Clone(d.class.members), func(m member) bool { return !m.typedGenerically() })
		if len(generic) > 0 {
			out = append(out, &decl{namespace: d.namespace, uses: d.uses, key: d.key, class: &class{members: generic}})
		}
	})
	return out, err
}

func (m member) typedGenerically() bool {
	return m.kind == symbols.Property && !m.private && slices.ContainsFunc(m.tags, func(t tag) bool {
		return t.kind == phpdoc.TagVar && strings.ContainsRune(t.text, token.CharLessThan)
	})
}

func readStormMembers(files genfile.Files, m stormMap, stubs []*decl) ([target + 1][]*decl, [target + 1]base, error) {
	var out [target + 1][]*decl
	var at [target + 1]base
	for v := token.PHP74; v <= target; v++ {
		index := project.New(nil, v)
		reflection, err := scanInto(index, codex.New(index, v), builtins.Path, builtins.Reflection(v))
		if err != nil {
			return out, at, err
		}
		at[v] = newBase(reflection)
		if out[v], err = missingMembers(files, m, at[v], stubs, v); err != nil {
			return out, at, err
		}
	}
	return out, at, nil
}

type adoption struct {
	class, parent string
	from, until   token.Version
}

var adoptions = [...]adoption{
	{class: token.TextSplFixedArray, parent: token.TextIterator, until: token.PHP80},
	{class: token.TextSplFixedArray, parent: token.TextIteratorAggregate, from: token.PHP80},
	{class: token.TextSplFixedArray, parent: token.TextJsonSerializable, from: token.PHP81},
	{class: token.TextSimpleXMLElement, parent: token.TextRecursiveIterator, from: token.PHP80},
	{class: token.TextDatePeriod, parent: token.TextIteratorAggregate, from: token.PHP80},
	{class: token.TextPDOStatement, parent: token.TextIteratorAggregate, from: token.PHP80},
	{class: token.TextSplObjectStorage, parent: token.TextSeekableIterator, from: token.PHP84},
}

func adopts(class, parent string, v token.Version) bool {
	for _, a := range adoptions {
		if strings.EqualFold(a.class, class) && strings.EqualFold(a.parent, parent) {
			return v >= a.from && (a.until == 0 || v < a.until)
		}
	}
	return true
}

type missing struct {
	base    base
	storm   map[string]*decl
	stubs   sources
	version token.Version
}

func missingMembers(files genfile.Files, m stormMap, b base, stubs []*decl, v token.Version) ([]*decl, error) {
	storm := map[string]*decl{}
	var order []*decl
	err := eachStormDecl(files, m.classes, b.classes, v, func(d *decl) {
		if d.class != nil {
			storm[d.key] = d
			order = append(order, d)
		}
	})
	if err != nil {
		return nil, err
	}
	r := missing{base: b, storm: storm, stubs: sources{stubs: stubs}, version: v}
	var out []*decl
	for _, d := range order {
		if c := r.class(d); len(c.members)+len(c.methods) > 0 {
			out = append(out, &decl{namespace: d.namespace, uses: d.uses, key: d.key, class: c})
		}
	}
	return out, nil
}

func (r missing) class(d *decl) *class {
	cl := r.base.classes[d.key]
	out := &class{header: bareHeader(cl)}
	if enumLike(cl) {
		return out
	}
	for _, m := range d.class.members {
		if m.private || m.kind == symbols.Case || r.base.has(cl, m.kind, m.name) {
			continue
		}
		m.added = true
		out.members = append(out.members, m)
	}
	r.methods(cl, d.class, out, false)
	r.inherited(cl, d, out)
	return out
}

func (r missing) methods(cl codex.ClassLike, from, out *class, inherited bool) {
	for _, c := range from.methods {
		if c.private || !c.introduced || strings.HasPrefix(c.name, reservedMethodPrefix) || r.base.has(cl, symbols.Method, c.name) || out.declares(c.name) {
			continue
		}
		c.tags, c.inherited = slices.Clone(c.tags), inherited
		r.inheritDoc(cl, &c, out, len(from.templates()) > 0)
		out.methods = append(out.methods, r.method(cl, c))
	}
}

func (r missing) inherited(cl codex.ClassLike, from *decl, out *class) {
	for _, name := range from.class.parents {
		if parent, ok := r.storm[name]; ok && adopts(from.key, name, r.version) {
			r.methods(cl, parent.class, out, true)
			r.inherited(cl, parent, out)
		}
	}
}

func (c *class) declares(method string) bool {
	return slices.ContainsFunc(c.methods, func(have callable) bool { return strings.EqualFold(have.name, method) })
}

func (r missing) method(cl codex.ClassLike, c callable) callable {
	c.tail = token.TextNone
	switch {
	case c.native == token.TextNone:
	case c.tentative && r.version < token.PHP81:
		if !c.has(roleReturn, 0) {
			c.tags = append(slices.Clone(c.tags), tag{kind: phpdoc.TagReturn, role: roleReturn, name: phpdoc.TagReturn.String(), text: qualifyGlobal(c.native)})
		}
	default:
		c.tail = typeSep + c.native
	}
	if cl.Kind() == symbols.Interface {
		c.tail += statementEnd
	} else {
		c.tail += emptyBody
	}
	c.tags = slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool { return t.kind == phpdoc.TagDeprecated })
	if c.deprecated {
		c.tags = append(c.tags, tag{kind: phpdoc.TagDeprecated, role: roleTail, name: phpdoc.TagDeprecated.String()})
	}
	return c
}

func (r missing) inheritDoc(cl codex.ClassLike, c *callable, out *class, generic bool) {
	class := strings.ToLower(cl.Name())
	if !c.inherited && r.stubs.stubMethod(class, c.name) != nil {
		return
	}
	if bound := r.stubs.implemented(class, c.name); bound != nil {
		c.dropTypes()
		c.tags = append(c.tags, bound.tags...)
		out.tags = r.stubs.stubClass(class).tagsOf(phpdoc.TagTemplate)
		return
	}
	if generic {
		c.dropTypes()
	}
}

func (s sources) implemented(class, method string) *callable {
	for _, t := range s.stubClass(class).tagsOf(phpdoc.TagImplements) {
		name, args := genericArgs(t.text)
		parent := strings.ToLower(strings.TrimPrefix(name, token.TextNamespaceSeparator))
		if from := s.stubMethod(parent, method); from != nil {
			bound := *from
			bound.tags = from.boundTypes(s.stubClass(parent).templates(), args)
			for i := range bound.tags {
				bound.tags[i].decisive = bound.tags[i].role == roleReturn
			}
			return &bound
		}
	}
	return nil
}

func (c *callable) dropTypes() {
	c.tags = slices.DeleteFunc(c.tags, tag.typesSignature)
}

func (t tag) typesSignature() bool { return t.role == roleParam || t.role == roleReturn }

func (c *callable) boundTypes(templates, args []string) []tag {
	var out []tag
	for _, t := range c.tags {
		if !t.typesSignature() {
			continue
		}
		t.text = resolveNames(t.text, func(name string, _ uint32) string {
			if i := slices.Index(templates, name); i >= 0 && i < len(args) {
				return args[i]
			}
			return name
		})
		out = append(out, t)
	}
	return out
}

func (c *class) tagsOf(kind phpdoc.TagKind) []tag {
	if c == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(c.tags), func(t tag) bool { return t.kind != kind })
}

func (c *class) templates() []string {
	var out []string
	for _, t := range c.tagsOf(phpdoc.TagTemplate) {
		name, _, _ := strings.Cut(t.text, space)
		out = append(out, name)
	}
	return out
}

func enumLike(cl codex.ClassLike) bool {
	return cl.Kind() == symbols.Enum || strings.EqualFold(cl.Name(), token.TextUnitEnum) || strings.EqualFold(cl.Name(), token.TextBackedEnum)
}

func methodKey(class, method string) string {
	return class + token.TextDoubleColon + strings.ToLower(method)
}

func eachStormDecl[V any](files genfile.Files, declaredIn map[string]string, wanted map[string]V, v token.Version, use func(d *decl)) error {
	var stubFiles []string
	for key, file := range declaredIn {
		if _, ok := wanted[key]; ok {
			stubFiles = append(stubFiles, file)
		}
	}
	slices.Sort(stubFiles)
	stubFiles = slices.Compact(stubFiles)
	for _, file := range stubFiles {
		src, ok := files[file]
		if !ok {
			return storm.Missing(file)
		}
		decls, err := readStubs(file, string(src), v)
		if err != nil {
			return err
		}
		for _, d := range decls {
			if _, ok := wanted[d.key]; ok && declaredIn[d.key] == file {
				use(d)
			}
		}
	}
	return nil
}

func (d *decl) platformConstant() bool {
	_, keyword := codex.KeywordConstant(types.NewArena(), d.key)
	return d.other != nil && !keyword
}

func throwsTags(tags []tag) []tag {
	return slices.DeleteFunc(slices.Clone(tags), func(t tag) bool { return t.kind != phpdoc.TagThrows })
}

type presence struct {
	classes, functions, constants map[string]bool
}

func newPresence() presence {
	return presence{classes: map[string]bool{}, functions: map[string]bool{}, constants: map[string]bool{}}
}

func (p presence) of(d *decl) map[string]bool {
	switch {
	case d.class != nil:
		return p.classes
	case d.fn != nil:
		return p.functions
	}
	return p.constants
}

func builtinPresence() (presence, error) {
	p := newPresence()
	for v := token.PHP74; v <= target; v++ {
		t, err := symbols.Parse(builtins.Reflection(v), target)
		if err != nil {
			return presence{}, err
		}
		for c := range t.Classes() {
			p.classes[strings.ToLower(c.Name())] = true
		}
		for f := range t.Functions() {
			p.functions[strings.ToLower(f.Name())] = true
		}
		for c := range t.Constants() {
			p.constants[strings.ToLower(c.Name())] = true
		}
	}
	return p, nil
}

func readPHPStanStubs(files genfile.Files) ([]*decl, error) {
	var out []*decl
	for name := range strings.SplitSeq(phpstanStubs, listSeparator) {
		file := phpstanStubsDir + name + stubExtension
		src, ok := files[file]
		if !ok {
			return nil, phpstan.Missing(file)
		}
		decls, err := readStubs(file, string(src), target)
		if err != nil {
			return nil, err
		}
		out = append(out, decls...)
	}
	return out, nil
}

type memberKey struct {
	class string
	kind  symbols.MemberKind
	name  string
}

type extensions struct {
	at     [target + 1][]*decl
	counts map[memberKey]int
}

func readExtensions(files genfile.Files, present presence, seen reflected) (extensions, error) {
	e := extensions{counts: map[memberKey]int{}}
	latest, err := readExtensionsAt(files, present, target)
	if err != nil {
		return e, err
	}
	seen.dated = datedMembers(latest)
	for v := token.PHP74; v <= target; v++ {
		decls, err := readExtensionsAt(files, present, v)
		if err != nil {
			return e, err
		}
		decls = seen.correct(decls, present)
		e.at[v] = decls
		for _, d := range decls {
			if d.class == nil {
				continue
			}
			d.class.methods = slices.DeleteFunc(d.class.methods, func(c callable) bool { return !c.introduced })
			e.counts[memberKey{class: d.key}]++
			for key := range d.memberKeys() {
				e.counts[key]++
			}
		}
	}
	return e, nil
}

func (d *decl) memberKeys() iter.Seq[memberKey] {
	return func(yield func(memberKey) bool) {
		for i := range d.class.members {
			if key := d.memberKey(&d.class.members[i]); key.name != token.TextNone && !yield(key) {
				return
			}
		}
		for i := range d.class.methods {
			if !yield(d.methodKey(&d.class.methods[i])) {
				return
			}
		}
	}
}

func (d *decl) memberKey(m *member) memberKey {
	return memberKey{class: d.key, kind: m.kind, name: m.name}
}

func (d *decl) methodKey(c *callable) memberKey {
	return memberKey{class: d.key, kind: symbols.Method, name: strings.ToLower(c.name)}
}

func (e extensions) partial(key memberKey) bool {
	return key.name != token.TextNone && e.counts[key] < e.counts[memberKey{class: key.class}]
}

func (e extensions) lasting() []*decl {
	out := make([]*decl, len(e.at[target]))
	for i, d := range e.at[target] {
		out[i] = d
		if d.class == nil {
			continue
		}
		class, kept := *d.class, *d
		class.members = slices.DeleteFunc(slices.Clone(class.members), func(m member) bool { return e.partial(d.memberKey(&m)) })
		class.methods = slices.DeleteFunc(slices.Clone(class.methods), func(c callable) bool { return e.partial(d.methodKey(&c)) })
		for i := range class.methods {
			m := &class.methods[i]
			m.tags = slices.DeleteFunc(slices.Clone(m.tags), func(t tag) bool { return t.kind == phpdoc.TagThrows })
		}
		kept.class = &class
		out[i] = &kept
	}
	return out
}

func (e extensions) added(b base, v token.Version) []*decl {
	r := missing{base: b, version: v}
	var out []*decl
	for _, d := range e.at[v] {
		cl, ok := b.classes[d.key]
		if d.class == nil || !ok {
			continue
		}
		c := &class{header: bareHeader(cl)}
		for _, m := range d.class.members {
			if e.partial(d.memberKey(&m)) {
				m.added = true
				c.members = append(c.members, m)
			}
		}
		for _, m := range d.class.methods {
			if e.partial(d.methodKey(&m)) {
				c.methods = append(c.methods, r.method(cl, m))
			}
		}
		if len(c.members)+len(c.methods) > 0 {
			out = append(out, &decl{namespace: d.namespace, uses: d.uses, key: d.key, class: c})
		}
	}
	return out
}

func readExtensionsAt(files genfile.Files, present presence, v token.Version) ([]*decl, error) {
	seen := newPresence()
	paths := slices.Sorted(func(yield func(string) bool) {
		for p := range files {
			if path.Ext(p) == token.TextSourceExtension && !yield(p) {
				return
			}
		}
	})
	var out []*decl
	for dir := range strings.SplitSeq(extensionDirs+listSeparator+platformConstantDir, listSeparator) {
		prefix := dir + token.TextPathSeparator
		for _, p := range paths {
			if !strings.HasPrefix(p, prefix) {
				continue
			}
			decls, err := readStubs(p, string(files[p]), v)
			if err != nil {
				return nil, err
			}
			for _, d := range decls {
				if dir == platformConstantDir && !d.platformConstant() || present.of(d)[d.key] || seen.of(d)[d.key] {
					continue
				}
				seen.of(d)[d.key] = true
				d.group = groupName(dir)
				out = append(out, d)
			}
		}
	}
	return out, nil
}
