package csfixer

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	classStart     = codeStart + token.TextClass + oneSpace
	emptyBody      = " {}"
	namespaceStart = codeStart + token.TextNamespace + oneSpace
	nameAt         = 3

	stubDirectory     = "stub"
	stubsDirectory    = "stubs"
	fixtureDirectory  = "fixture"
	fixturesDirectory = "fixtures"
)

// notAutoloaded are the directories of which the files declare what they want.
var notAutoloaded = []string{stubDirectory, stubsDirectory, fixtureDirectory, fixturesDirectory}

type psrAutoloading struct {
	onAny
	// dir is where the namespaces start, or empty when that is not known.
	dir string
}

func newPsrAutoloading(o *options) fixer {
	r := psrAutoloading{onAny: onAny(tokens.Classy)}
	if v, _ := o.value(optionDir); v == nil {
		return r
	}
	dir := o.text(optionDir, token.TextNone)
	real, err := realPath(dir)
	if err != nil {
		o.refuse(optionIs, optionDir, dir)
	}
	r.dir = real
	return r
}

func realPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return token.TextNone, err
	}
	return filepath.EvalSymlinks(absolute)
}

func (r psrAutoloading) fix(f *file) {
	name, ok := f.autoloadedName()
	if !ok {
		return
	}
	path, err := realPath(f.path)
	if err != nil || isNotAutoloaded(path) || !strings.HasPrefix(path, r.dir) {
		return
	}
	d, ok := f.soleClass()
	if !ok {
		return
	}
	directory := filepath.Dir(path)
	f.SetText(d.class, r.className(d, name, directory))
	if r.dir != token.TextNone && d.hasNamespace {
		r.fixNamespace(f, d, directory)
	}
}

// autoloadedName gives the name of the file without its extension, if a class can have it.
func (f *file) autoloadedName() (string, bool) {
	name, ok := strings.CutSuffix(filepath.Base(f.path), token.TextSourceExtension)
	if !ok || name == token.TextNone || token.IsDigit(name[0]) || strings.ContainsFunc(name, notInClassName) {
		return token.TextNone, false
	}
	class := tokens.Lex(classStart+name+emptyBody, f.Version).At(nameAt)
	return name, !class.In(tokens.Keywords) && !class.In(tokens.MagicConstants)
}

func notInClassName(r rune) bool {
	return r < utf8.RuneSelf && r != token.CharUnderscore && !token.IsLetterASCII(byte(r)) && !token.IsDigit(byte(r))
}

func isNotAutoloaded(path string) bool {
	return slices.ContainsFunc(strings.Split(filepath.ToSlash(filepath.Dir(path)), token.TextPathSeparator), func(part string) bool {
		return slices.Contains(notAutoloaded, token.ToLowerASCII(part))
	})
}

// declaredClass is the only class that a file declares, and its namespace as it is written.
type declaredClass struct {
	class        int
	name         string
	hasNamespace bool
	namespace    string
	span         tokens.Span
}

func (f *file) soleClass() (declaredClass, bool) {
	d := declaredClass{class: tokens.None}
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.Is(token.Namespace):
			if d.hasNamespace {
				return d, false
			}
			start := f.Next(i)
			d.hasNamespace, d.span = true, tokens.Span{Start: start, End: f.NextOf(start, semicolon)}
			d.namespace = strings.Trim(f.Text(start, d.span.End-1), tokens.Blanks)
		case t.IsClassy() && !f.IsAnonymousClass(i):
			if d.class != tokens.None {
				return d, false
			}
			d.class = f.Next(i)
			d.name = f.At(d.class).Text
		}
	}
	return d, d.class != tokens.None
}

func (r psrAutoloading) className(d declaredClass, name, directory string) string {
	parts := r.missingNamespace(d, directory)
	if r.dir != token.TextNone {
		return strings.Join(append(parts, name), digitSeparator)
	}
	for _, part := range slices.Backward(parts) {
		longer := part + digitSeparator + name
		if start := len(d.name) - len(longer); start < 0 || !token.EqualFoldASCII(d.name[start:], longer) {
			break
		}
		name = longer
	}
	return name
}

// missingNamespace gives the directories of a file that its namespace does not have at its end.
func (r psrAutoloading) missingNamespace(d declaredClass, directory string) []string {
	within := strings.Trim(filepath.ToSlash(directory[min(len(r.dir), len(directory)):]), token.TextPathSeparator)
	if within == token.TextNone {
		return nil
	}
	parts := strings.Split(within, token.TextPathSeparator)
	if !d.hasNamespace {
		return parts
	}
	for _, name := range slices.Backward(strings.Split(d.namespace, token.TextNamespaceSeparator)) {
		last := len(parts) - 1
		if last < 0 || !token.EqualFoldASCII(parts[last], name) {
			break
		}
		parts = parts[:last]
	}
	return parts
}

// fixNamespace gives the end of the namespace the case of the directories.
func (r psrAutoloading) fixNamespace(f *file, d declaredClass, directory string) {
	if info, err := os.Stat(r.dir); err != nil || !info.IsDir() || len(r.dir) >= len(directory) {
		return
	}
	wanted := strings.ReplaceAll(filepath.ToSlash(directory[len(r.dir)+1:]), token.TextPathSeparator, token.TextNamespaceSeparator)
	kept := len(d.namespace) - len(wanted)
	if kept < 0 || d.namespace[kept:] == wanted || !token.EqualFoldASCII(d.namespace[kept:], wanted) {
		return
	}
	name := tokens.Lex(namespaceStart+d.namespace[:kept]+wanted+statementEnd, f.Version)
	f.ClearRange(d.span.Start, d.span.End)
	f.Insert(d.span.Start, name.Copy(nameAt, name.Len()-1)...)
}
