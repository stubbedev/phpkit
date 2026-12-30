package laravel_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/token"
)

const (
	errHeldDiffers  = "%s: with held findings:\n%s\nwant:\n%s"
	errHeldFacts    = "%s: held findings give other bindings or facades"
	errAgainDiffers = "%s: decoded findings encode differently"
	errDecoded      = "%s: decoding %s gave %v, want %v"
	errUnheld       = "%s: %d findings held"
	damageFlipped   = "changed bytes"
	damageCut       = "cut bytes"
	damageStale     = "another text"
	damageMoved     = "another path"
)

type encodedFindings struct {
	path  string
	stamp lexer.Stamp
	data  []byte
}

func encodedOf(tb testing.TB, p plugins.Project) []encodedFindings {
	tb.Helper()
	var out []encodedFindings
	err := phpfile.Scan(hostfs.NewReader(p.Host.FS), p.Sources, laravel.Reads, func(f *phpfile.File) {
		e := encodedFindings{path: f.Name, stamp: lexer.StampOf(f.Src)}
		e.data = e.encode(tb, laravel.Find(f, p.Version))
		out = append(out, e)
	})
	if err != nil {
		tb.Fatal(err)
	}
	return out
}

func (e encodedFindings) encode(tb testing.TB, found *laravel.Findings) []byte {
	tb.Helper()
	var b bytes.Buffer
	if err := found.Encode(&b, e.path, e.stamp); err != nil {
		tb.Fatal(err)
	}
	return b.Bytes()
}

func heldOf(tb testing.TB, p plugins.Project) map[string]*laravel.Findings {
	tb.Helper()
	held := map[string]*laravel.Findings{}
	for _, e := range encodedOf(tb, p) {
		found, err := laravel.DecodeFindings(e.data, e.path, e.stamp, p.Version)
		if err != nil {
			tb.Fatal(err)
		}
		if !bytes.Equal(e.encode(tb, found), e.data) {
			tb.Errorf(errAgainDiffers, e.path)
		}
		held[e.path] = found
	}
	return held
}

func TestDiscoverHeldGivesWhatDiscoverGives(t *testing.T) {
	phpref.Corpus(t)
	for dir, analysed := range map[string]string{fixture: appDir, partial: analysedDir, framework: appDir, unread: appDir, namedApp: appDir} {
		p := codextest.Composer(t, dir)
		cb, files := p.Load(t, token.Latest, []string{analysed})
		want, err := laravel.Discover(p.Project)
		if err != nil {
			t.Fatal(err)
		}
		held := heldOf(t, p.Project)
		if len(held) == 0 {
			t.Errorf(errUnheld, dir, len(held))
		}
		got, err := laravel.DiscoverHeld(p.Project, func(path string) (*laravel.Findings, bool) {
			found, ok := held[path]
			return found, ok
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Bindings(), want.Bindings()) || !slices.Equal(got.ContextualBindings(), want.ContextualBindings()) || !slices.Equal(got.Facades(), want.Facades()) {
			t.Errorf(errHeldFacts, dir)
		}
		report := func(app *laravel.App) string {
			return codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base)
		}
		if got, want := report(got), report(want); got != want {
			t.Errorf(errHeldDiffers, dir, got, want)
		}
	}
}

func TestDecodeFindingsRefusesWhatIsNotTheirs(t *testing.T) {
	p := codextest.Composer(t, fixture).Project
	for _, e := range encodedOf(t, p) {
		flipped := bytes.Clone(e.data)
		flipped[len(flipped)-1] ^= 1
		for damage, c := range map[string]struct {
			data  []byte
			path  string
			stamp lexer.Stamp
			want  error
		}{
			damageFlipped: {flipped, e.path, e.stamp, cache.ErrCorrupt},
			damageCut:     {e.data[:len(e.data)-1], e.path, e.stamp, cache.ErrCorrupt},
			damageStale:   {e.data, e.path, lexer.StampOf(e.path), cache.ErrStale},
			damageMoved:   {e.data, fixture, e.stamp, cache.ErrStale},
		} {
			if _, err := laravel.DecodeFindings(c.data, c.path, c.stamp, p.Version); !errors.Is(err, c.want) {
				t.Errorf(errDecoded, e.path, damage, err, c.want)
			}
		}
	}
}

func BenchmarkDiscoverHeld(b *testing.B) {
	p := codextest.Composer(b, fixture)
	held := heldOf(b, p.Project)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := laravel.DiscoverHeld(p.Project, func(path string) (*laravel.Findings, bool) {
			found, ok := held[path]
			return found, ok
		}); err != nil {
			b.Fatal(err)
		}
	}
}
