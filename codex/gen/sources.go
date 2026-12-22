package main

import (
	"errors"
	"fmt"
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
)

const (
	stubExtension   = ".stub"
	phpstanStubsDir = "stubs/"
	stormMapFile    = "PhpStormStubsMap.php"
	stormClasses    = "CLASSES"
	stormFunctions  = "FUNCTIONS"
	listSeparator   = ","
	groupSpace      = "-"
	otherGroup      = "other"
	phpstanStubs    = "Memcached,Redis,ReflectionAttribute,ReflectionClassConstant,ReflectionFunctionAbstract," +
		"ReflectionMethod,ReflectionParameter,ReflectionProperty,ReflectionType,iterable,ArrayObject,WeakReference," +
		"SensitiveParameterValue,ImagickPixel,PDOStatement,date,ibm_db2,mysqli,zip,dom,spl,SplObjectStorage,Exception," +
		"arrayFunctions,core,typeCheckingFunctions,Countable,file,stream_socket_client,stream_socket_server,ctype," +
		"ReflectionClassWithLazyObjects,ReflectionObjectWithLazyObjects,ReflectionEnumWithLazyObjects," +
		"socket_select_php8,json_validate,bcmath,uri,uri_php86,ext-ds"
	extensionDirs = "amqp,apache,apcu,brotli,bz2,dba,decimal,ds,enchant,Ev,event,excimer,FFI,fpm,frankenphp,gnupg,grpc,igbinary,imagick," +
		"imap,inotify,ldap,lzf,mailparse,maxminddb,memcache,memcached,mongodb,msgpack,newrelic,oci8,odbc," +
		"opentelemetry,parallel,pcov,PDO,pgsql,pspell,rdkafka,redis,relay,simdjson,snmp,sqlsrv,ssh2,standard,swoole,tidy," +
		"uploadprogress,uuid,xdebug,xhprof,xsl,yaml,zmq,zstd"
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
			for _, c := range d.class.methods {
				key := methodKey(d.key, c.name)
				if _, seen := out[v][key]; !seen {
					out[v][key] = stormMethod{documented: c.documented, throws: throwsTags(c.tags)}
				}
			}
		})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func readStormMembers(files genfile.Files, m stormMap) ([target + 1][]*decl, error) {
	var out [target + 1][]*decl
	for v := token.PHP74; v <= target; v++ {
		index := project.New(nil, v)
		reflection, err := scanInto(index, codex.New(index, v), builtins.Path, builtins.Reflection(v))
		if err != nil {
			return out, err
		}
		b := newBase(reflection)
		if out[v], err = missingMembers(files, m, b, v); err != nil {
			return out, err
		}
	}
	return out, nil
}

func missingMembers(files genfile.Files, m stormMap, b base, v token.Version) ([]*decl, error) {
	var out []*decl
	err := eachStormDecl(files, m.classes, b.classes, v, func(d *decl) {
		cl := b.classes[d.key]
		if d.class == nil || enumLike(cl) {
			return
		}
		missing := class{header: bareHeader(cl)}
		for _, m := range d.class.members {
			if m.private || m.kind == symbols.Case || b.has(cl, m.kind, m.name) {
				continue
			}
			m.added = true
			missing.members = append(missing.members, m)
		}
		if len(missing.members) > 0 {
			out = append(out, &decl{namespace: d.namespace, uses: d.uses, key: d.key, class: &missing})
		}
	})
	return out, err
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

func readExtensions(files genfile.Files, present presence) ([]*decl, error) {
	seen := newPresence()
	paths := slices.Sorted(func(yield func(string) bool) {
		for p := range files {
			if path.Ext(p) == token.TextSourceExtension && !yield(p) {
				return
			}
		}
	})
	var out []*decl
	for dir := range strings.SplitSeq(extensionDirs, listSeparator) {
		prefix := dir + token.TextPathSeparator
		for _, p := range paths {
			if !strings.HasPrefix(p, prefix) {
				continue
			}
			decls, err := readStubs(p, string(files[p]), target)
			if err != nil {
				return nil, err
			}
			for _, d := range decls {
				if present.of(d)[d.key] || seen.of(d)[d.key] {
					continue
				}
				seen.of(d)[d.key] = true
				d.group = groupName(dir)
				if d.class != nil {
					for i := range d.class.methods {
						m := &d.class.methods[i]
						m.tags = slices.DeleteFunc(m.tags, func(t tag) bool { return t.kind == phpdoc.TagThrows })
					}
				}
				out = append(out, d)
			}
		}
	}
	return out, nil
}
