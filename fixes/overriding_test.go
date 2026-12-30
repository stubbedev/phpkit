package fixes_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	baseFile       = "src/Base.php"
	derivedClass   = `App\Derived`
	ownMethod      = "public function own"
	methodBegun    = "public function "
	overridingFile = "testdata/overriding.txt"
	lineOverriding = "%s: %v\n%s\n"
	errOverriding  = "%s: %v\n%s"
)

// TestOverriding overrides each method that a class has, and looks at what the analyzer finds.
func TestOverriding(t *testing.T) {
	root, s := opened(t)
	path := filepath.Join(root, baseFile)
	seen, before := issuesOf(t, s, path)
	at := strings.Index(seen.Src, ownMethod)
	var methods []string
	s.Read(func(in session.Declarations) {
		k, _ := in.Class(derivedClass)
		for look := range k.Members() {
			if _, is := k.Method(look.Name()); is {
				methods = append(methods, look.Name())
			}
		}
	})
	var out strings.Builder
	for _, name := range methods {
		text, ok := fixes.Overriding(s, seen, uint32(at), name)
		fmt.Fprintf(&out, lineOverriding, name, ok, text)
		if !ok {
			continue
		}
		begun := methodBegun + name
		if _, err := s.Set(path, seen.Src[:at]+begun); err != nil {
			t.Fatal(err)
		}
		open, _ := issuesOf(t, s, path)
		if cut, ok := fixes.Overriding(s, open, uint32(at+len(begun)), name); ok && cut != text {
			t.Errorf(errOverriding, name, begun, cut)
		}
		if _, err := s.Set(path, seen.Src[:at]+begun+token.TextNewline+seen.Src[at:]); err != nil {
			t.Fatal(err)
		}
		half, _ := issuesOf(t, s, path)
		if same, ok := fixes.Overriding(s, half, uint32(at+len(begun)), name); !ok || same != text {
			t.Errorf(errOverriding, name, begun, same)
		}
		if _, err := s.Set(path, seen.Src[:at]+text+seen.Src[at:]); err != nil {
			t.Fatal(err)
		}
		again, after := issuesOf(t, s, path)
		if err := again.Tree.Err(path, again.Src); err != nil {
			t.Errorf(errOverriding, name, err, text)
		}
		for issue, n := range after {
			if n > before[issue] && !strings.HasPrefix(issue, analyzer.MissingOverrideAttribute.String()) {
				t.Errorf(errOverriding, name, issue, text)
			}
		}
	}
	golden.Check(t, overridingFile, out.String())
}
