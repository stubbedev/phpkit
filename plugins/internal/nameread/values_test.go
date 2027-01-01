package nameread_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
)

const (
	deepCases   = "deep.cases"
	deepReads   = "deepreads.cases"
	methodName  = "name"
	errUnopened = "%s: %v"
	errReads    = "the property of %s is %v, want %q, computed %t"
)

// TestPropertiesFarAbove reads a property that the last of many classes inherits, and one of a class that is above itself.
func TestPropertiesFarAbove(t *testing.T) {
	p := codextest.Composer(t, casefile.Written(t, deepCases))
	open := func(class string) (*phpfile.File, bool) {
		f, err := phpfile.OpenClass(p.Host.FS, p.Autoload, class)
		if err != nil {
			t.Fatalf(errUnopened, class, err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f, true
	}
	var beside func(class string) (*phpfile.File, bool)
	beside = func(class string) (*phpfile.File, bool) {
		f, ok := open(class)
		return f.Beside(beside), ok
	}
	for _, c := range casefile.Fixed(t, deepReads, 3) {
		f, _ := beside(c[0])
		method, _ := f.Method(methodName)
		for returned := range ast.Returns(method.Body()) {
			all := nameread.All(f, returned.Value())
			if computed := casefile.Bool(t, c[2]); len(all) != 1 || all[0].Begins != c[1] || all[0].Computed != computed {
				t.Errorf(errReads, c[0], all, c[1], computed)
			}
		}
	}
}
