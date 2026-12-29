package codex_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	misfitsDir    = "testdata/misfits"
	misfitsGolden = "testdata/misfits.txt"
	misfitsBefore = `Before\`
	misfitsAfter  = `After\`
	misfitLine    = "%s %v: %v\n"
	misfitMember  = "%s::%s"
	errNoMember   = "%s is in one version only"
)

func TestMisfits(t *testing.T) {
	var out strings.Builder
	for _, version := range [...]token.Version{token.PHP74, token.PHP85} {
		cb, files := codextest.LoadAt(t, misfitsDir, version)
		fitting := codex.NewFitting(types.NewChecker(cb), version)
		compared := func(name string, was, is codex.Signature) {
			for m := range fitting.Misfits(is, was) {
				fmt.Fprintf(&out, misfitLine, name, version, m)
			}
			for m := range fitting.Renames(is, was) {
				fmt.Fprintf(&out, misfitLine, name, version, m)
			}
		}
		for _, f := range files {
			for was := range f.Scan.Functions() {
				name, before := strings.CutPrefix(was.Name(), misfitsBefore)
				if !before {
					continue
				}
				is, ok := cb.Function(misfitsAfter + name)
				if !ok {
					t.Fatalf(errNoMember, name)
				}
				compared(name, was.Signature(), is.Signature())
			}
			for c := range f.Scan.Classes() {
				name, before := strings.CutPrefix(c.Name(), misfitsBefore)
				if !before {
					continue
				}
				old, _ := cb.Class(c.Name())
				now, _ := cb.Class(misfitsAfter + name)
				for was := range old.Members() {
					is, ok := now.Member(symbols.Method, was.Name())
					if !ok {
						t.Fatalf(errNoMember, was.Name())
					}
					compared(fmt.Sprintf(misfitMember, name, was.Name()), was.Signature(), is.Signature())
				}
			}
		}
	}
	golden.Check(t, misfitsGolden, out.String())
}
