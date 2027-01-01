package drupal

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	hookDeclaration     = "function hook_"
	hookAttributeName   = "Hook"
	hookAttribute       = "Drupal\\Core\\Hook\\Attribute\\" + hookAttributeName
	hookDir             = "Hook"
	hookMethodArg       = "method"
	hookMethodPosition  = 1
	memberKeyBuffer     = 128
	templateImplementer = "template"
	hookSeparator       = token.CharUnderscore
	wildcard            = token.TextNone
)

type hookSet struct {
	implementers map[string]bool
	exact        map[string]bool
	patterns     [][]string
	methods      map[string]HookMethod
}

func readHooks(files reader, apis []string, exts []Extension) (hookSet, error) {
	h := hookSet{implementers: make(map[string]bool, len(exts)+1), exact: map[string]bool{}}
	h.implementers[templateImplementer] = true
	for _, e := range exts {
		h.implementers[e.Name] = true
	}
	for _, path := range apis {
		src, err := files.read(path)
		if err != nil {
			return hookSet{}, err
		}
		for rest := src; ; {
			at := strings.Index(rest, hookDeclaration)
			if at < 0 {
				break
			}
			rest = rest[at+len(hookDeclaration):]
			end := 0
			for end < len(rest) && isIdentByte(rest[end]) {
				end++
			}
			h.add(rest[:end])
		}
	}
	return h, nil
}

func (h *hookSet) add(name string) {
	if name == token.TextNone {
		return
	}
	var pattern []string
	wild := false
	for seg := range strings.SplitSeq(name, string(rune(hookSeparator))) {
		if placeholder(seg) {
			if len(pattern) == 0 || pattern[len(pattern)-1] != wildcard {
				pattern = append(pattern, wildcard)
			}
			wild = true
			continue
		}
		pattern = append(pattern, strings.Clone(seg))
	}
	if !wild {
		h.exact[strings.Clone(name)] = true
		return
	}
	h.patterns = append(h.patterns, pattern)
}

func placeholder(seg string) bool {
	upper := false
	for i := range len(seg) {
		switch c := seg[i]; {
		case token.IsLowerASCII(c):
			return false
		case token.IsUpperASCII(c):
			upper = true
		}
	}
	return upper
}

func (h *hookSet) implements(function string) bool {
	for i := range len(function) {
		if function[i] != hookSeparator || !h.implementers[function[:i]] {
			continue
		}
		if h.isHook(function[i+1:]) {
			return true
		}
	}
	return false
}

func (h *hookSet) isHook(name string) bool {
	if h.exact[name] {
		return true
	}
	for _, p := range h.patterns {
		if matchHook(p, name) {
			return true
		}
	}
	return false
}

func matchHook(pattern []string, name string) bool {
	if len(pattern) == 0 {
		return name == token.TextNone
	}
	seg, rest := pattern[0], pattern[1:]
	if seg != wildcard {
		if len(rest) == 0 {
			return name == seg
		}
		return len(name) > len(seg) && strings.HasPrefix(name, seg) && name[len(seg)] == hookSeparator && matchHook(rest, name[len(seg)+1:])
	}
	if len(rest) == 0 {
		return name != token.TextNone
	}
	for i := 1; i < len(name); i++ {
		if name[i] == hookSeparator && matchHook(rest, name[i+1:]) {
			return true
		}
	}
	return false
}

func (h *hookSet) Contracted(fn analyzer.Callee) bool {
	if fn.Class == token.TextNone {
		return h.implements(fn.Name)
	}
	var buf [memberKeyBuffer]byte
	_, hooked := h.methods[string(appendMemberKey(buf[:0], fn.Class, fn.Name))]
	return hooked
}

func appendMemberKey(dst []byte, class, method string) []byte {
	dst = append(token.AppendLowerASCII(dst, class), token.TextDoubleColon...)
	return token.AppendLowerASCII(dst, method)
}

func hookClassFiles(fsys fs.FS, exts []Extension) ([]string, error) {
	var out []string
	for _, e := range exts {
		dir := filepath.Join(e.Dir, srcDir, hookDir)
		err := hostfs.Walk(fsys, dir, func(p string, isDir bool) bool {
			if !isDir && hostfs.HasSuffix(p, token.TextSourceExtension) {
				out = append(out, strings.Clone(p))
			}
			return true
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf(errWalking, dir, err)
		}
	}
	return out, nil
}

// readClasses adds the methods of the files that have the attribute of a hook.
func (h *hookSet) readClasses(files reader, paths []string) error {
	h.methods = map[string]HookMethod{}
	reading := coding.Reading[hookMethods]{By: nameHooks, Find: findHookMethods, Code: (*hookMethods).code, Reads: mayHook}
	reading.Take = func(_ string, found *hookMethods) phpfile.Sum {
		for _, m := range *found {
			h.methods[string(appendMemberKey(nil, m.Class, m.Method))] = m
		}
		return found.sum
	}
	return reading.Over(files.r, paths)
}

func mayHook(src []byte) bool { return bytes.Contains(src, []byte(hookAttributeName)) }

func findHookMethods(f *phpfile.File, _ *types.Arena) *hookMethods {
	found := &hookMethods{}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := ast.As[ast.ClassDecl](n)
		if !ok {
			return true
		}
		if r, ok := f.Names.Lookup(decl.Name().ID()); ok {
			for method := range hookedMethods(f, decl) {
				*found = append(*found, HookMethod{Class: r.Name, Method: method})
			}
		}
		return false
	})
	return found
}

// hookedMethods gives the methods of a class that implement a hook.
func hookedMethods(f *phpfile.File, decl ast.ClassDecl) iter.Seq[string] {
	return func(yield func(string) bool) {
		for attr := range hookAttributes(f, decl.Attrs()) {
			if !yield(invokedMethod(f, attr)) {
				return
			}
		}
		for _, m := range decl.Members().All() {
			method, ok := ast.As[ast.Method](m)
			if !ok {
				continue
			}
			for range hookAttributes(f, method.Attrs()) {
				if !yield(method.Name().Span().Text(f.Src)) {
					return
				}
			}
		}
	}
}

func invokedMethod(f *phpfile.File, attr ast.Attribute) string {
	arg, ok := attr.Args().Find(hookMethodPosition, hookMethodArg, f.Src)
	if !ok {
		return token.TextInvoke
	}
	if name, ok := f.Text(arg); ok {
		return name
	}
	return token.TextInvoke
}

func hookAttributes(f *phpfile.File, groups ast.Nodes[ast.AttributeGroup]) func(func(ast.Attribute) bool) {
	return func(yield func(ast.Attribute) bool) {
		for _, group := range groups.All() {
			for _, attr := range group.Attrs().All() {
				r, ok := f.Names.Lookup(attr.Name().ID())
				if ok && r.Name == hookAttribute && !yield(attr) {
					return
				}
			}
		}
	}
}
