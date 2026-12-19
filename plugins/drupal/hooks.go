package drupal

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	hookDeclaration     = "function hook_"
	hookAttributeName   = "Hook"
	hookAttribute       = "Drupal\\Core\\Hook\\Attribute\\" + hookAttributeName
	hookDir             = "Hook"
	hookMethodArg       = "method"
	memberKeyBuffer     = 128
	templateImplementer = "template"
	hookSeparator       = token.CharUnderscore
	wildcard            = token.TextNone
)

type hookSet struct {
	implementers map[string]bool
	exact        map[string]bool
	patterns     [][]string
	methods      map[string]bool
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
		case c >= token.CharLowerA && c <= token.CharLowerZ:
			return false
		case c >= token.CharUpperA && c <= token.CharUpperZ:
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
	return h.methods[string(appendMemberKey(buf[:0], fn.Class, fn.Name))]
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

func (h *hookSet) readClasses(files reader, paths []string) error {
	h.methods = map[string]bool{}
	return phpfile.Scan(files.r, paths, func(src []byte) bool { return bytes.Contains(src, []byte(hookAttributeName)) }, func(f *phpfile.File) {
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			decl, ok := ast.As[ast.ClassDecl](n)
			if !ok {
				return true
			}
			if r, ok := f.Names.Lookup(decl.Name().ID()); ok {
				h.addMethods(f, r.Name, decl)
			}
			return false
		})
	})
}

func (h *hookSet) addMethods(f *phpfile.File, class string, decl ast.ClassDecl) {
	for attr := range hookAttributes(f, decl.Attrs()) {
		h.methods[string(appendMemberKey(nil, class, invokedMethod(f, attr)))] = true
	}
	for _, m := range decl.Members().All() {
		method, ok := ast.As[ast.Method](m)
		if !ok {
			continue
		}
		for range hookAttributes(f, method.Attrs()) {
			h.methods[string(appendMemberKey(nil, class, method.Name().Span().Text(f.Src)))] = true
		}
	}
}

func invokedMethod(f *phpfile.File, attr ast.Attribute) string {
	for _, arg := range attr.Args().Args().All() {
		if arg.Name().IsNil() || arg.Name().Span().Text(f.Src) != hookMethodArg {
			continue
		}
		if name, ok := f.Text(arg.Value()); ok {
			return name
		}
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
