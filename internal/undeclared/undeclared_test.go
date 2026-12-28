// Package undeclared takes the declared types out of PHP code, has the analyzer infer
// them again, and compares what it finds with what was declared.
package undeclared

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	corpusPHP      = token.PHP84
	corpusPaths    = "../difftest/testdata/paths.txt"
	corpusAllowed  = "corpus.txt"
	fixtureDir     = "testdata/declared"
	fixtureAllowed = "declared.txt"
	allowedFields  = 6
	errFault       = "%s:%d %s (%d in this file): %s is declared %s but inferred %s"
	shownFaults    = 50
	errMoreFaults  = "and %d more"
	errUnused      = "%s lists a difference that is not there: %q"
	errNothing     = "no expression has both a declared and an inferred type"
	logKnown       = "%s: %d of %d expressions known (%.1f%%), %d of them arrays or objects of unknown contents"
	logCompared    = "%d expressions compared, %d given values looked for"
	logDeclared    = "declared"
	logInferred    = "inferred"
	percent        = 100
)

// source is code as it is written and without its types, at the same offsets.
type source struct {
	root                string
	written, undeclared program
}

type program struct {
	cb    *codex.Codebase
	files []codextest.File
}

func (p program) config(infer analyzer.Feature) analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features = cfg.Features&^analyzer.FeatureInferUndeclared | infer
	cfg.Load = codextest.SessionLoader(p.files)
	return cfg
}

func TestInferredTypesFitDeclaredOnes(t *testing.T) {
	read := func(edit func(string) string) program {
		b := codextest.NewBuilder(t, nil, corpusPHP)
		b.Edit = edit
		files := b.Read(codextest.Sources(t, fixtureDir), func(string) bool { return true })
		return program{b.Codebase, files}
	}
	source{fixtureDir, read(nil), read(withoutTypes(t))}.check(t, fixtureAllowed)
}

func TestInferredTypesFitDeclaredOnesOfCorpus(t *testing.T) {
	phpref.Corpus(t)
	paths, err := os.ReadFile(corpusPaths)
	if err != nil {
		t.Fatal(err)
	}
	project := codextest.Composer(t, phpref.CorpusDir())
	read := func(edit func(string) string) program {
		cb, files := project.LoadEdited(t, corpusPHP, edit, strings.Fields(string(paths)))
		return program{cb, files}
	}
	source{project.Root, read(nil), read(withoutTypes(t))}.check(t, corpusAllowed)
}

func (s source) check(t *testing.T, allowedName string) {
	t.Helper()
	found, total := s.compare(t)
	total.log(t)
	allowed := map[fault]bool{}
	for _, c := range casefile.Fixed(t, allowedName, allowedFields) {
		allowed[fault{c[0], difference(c[1]), c[2], c[3], c[4]}] = false
	}
	faulty := 0
	for _, f := range slices.SortedFunc(maps.Keys(found), compareFaults) {
		if _, ok := allowed[f]; ok {
			allowed[f] = true
			continue
		}
		if faulty++; faulty > shownFaults {
			continue
		}
		at := found[f]
		t.Errorf(errFault, f.path, at.line, f.difference, at.times, f.subject, f.declared, f.inferred)
	}
	if faulty > shownFaults {
		t.Errorf(errMoreFaults, faulty-shownFaults)
	}
	for _, f := range slices.SortedFunc(maps.Keys(allowed), compareFaults) {
		if !allowed[f] {
			t.Errorf(errUnused, allowedName, f)
		}
	}
}
