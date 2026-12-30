package signature_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/signature"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir     = "testdata/project"
	writtenGolden  = "testdata/signatures.txt"
	takingCases    = "taking.txt"
	cursorMarker   = "|"
	lineSignature  = "%s: %s\n"
	lineValue      = "  value %s\n"
	lineParam      = "  takes %s\n"
	lineDeprecated = "  deprecated\n"
	errTaking      = "%s: %d, want %d"
	errUnknown     = "nothing of %v"
	errOfVariable  = "a variable has a signature"
)

func opened(t *testing.T) *session.Session {
	t.Helper()
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.MaxLevel))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOf(t *testing.T) {
	var out strings.Builder
	opened(t).Read(func(in session.Declarations) {
		write := func(of session.Symbol) {
			is, ok := signature.Of(in, of)
			if !ok {
				t.Errorf(errUnknown, of)
			}
			fmt.Fprintf(&out, lineSignature, is.Kind, is.Text)
			if is.Value != token.TextNone {
				fmt.Fprintf(&out, lineValue, is.Value)
			}
			for _, at := range is.Params {
				fmt.Fprintf(&out, lineParam, at.Text(is.Text))
			}
			if is.Deprecated {
				out.WriteString(lineDeprecated)
			}
		}
		for _, file := range slices.SortedFunc(in.Files(), func(a, b *codex.File) int {
			return strings.Compare(filepath.ToSlash(a.Path()), filepath.ToSlash(b.Path()))
		}) {
			if (session.Location{Path: file.Path()}).Builtin() {
				continue
			}
			for k := range file.Classes() {
				write(session.Symbol{Kind: session.SymbolClass, Name: k.Name()})
				for m := range k.Members(codex.Unnoted{}) {
					write(session.SymbolOf(k, m))
				}
			}
			for f := range file.Functions() {
				write(session.SymbolOf(codex.ClassLike{}, f))
			}
			for c := range file.Constants() {
				write(session.Symbol{Kind: session.SymbolConstant, Name: c.Name()})
			}
		}
		if _, ok := signature.Of(in, session.Symbol{Kind: session.SymbolVariable}); ok {
			t.Error(errOfVariable)
		}
	})
	golden.Check(t, writtenGolden, out.String())
}

func TestTaking(t *testing.T) {
	s := opened(t)
	for _, c := range casefile.Fixed(t, takingCases, 2) {
		before, after, _ := strings.Cut(c[0], cursorMarker)
		src := token.TextOpenTag + token.TextNewline + before + after
		tree, err := parser.Parse(src, token.Latest)
		treetest.Keep(t, tree, err)
		off := uint32(len(src) - len(after))
		call, args := cursor.CallAt(tree, off)
		s.Read(func(in session.Declarations) {
			name, _, _ := strings.Cut(call.Span().Text(src), token.TextLeftParen)
			m, ok := in.Function(name)
			if !ok {
				t.Fatalf(errUnknown, name)
			}
			if got, want := signature.Taking(m, src, args, off), casefile.Int(t, c[1]); got != want {
				t.Errorf(errTaking, c[0], got, want)
			}
		})
	}
}
