package soundness

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	frameworksDir           = "testdata/frameworks"
	frameworkApp            = "app"
	allApps                 = "apps"
	unsoundFrameworksGolden = "testdata/unsoundframeworks.txt"
	looseFrameworksGolden   = "testdata/looseframeworks.txt"
	unrunFrameworksGolden   = "testdata/unrunframeworks.txt"
	unrunLine               = "%s/%s:%d %s\n"
	logStopped              = "%s: a call ended with %s"
	looseLine               = "%s/%s:%d %s => %s\n"
	errAppReported          = "%s/%s:%d: %s: %s, so what that function does is not checked"
	missedFrameworksGolden  = "testdata/missedframeworks.txt"
	frameworksVendor        = "../../testdata/frameworks/vendor"
)

// framework is a project that boots a framework before its files run.
type framework struct{ root, vendor string }

func (f framework) directories() []string {
	if f == (framework{}) {
		return nil
	}
	return []string{f.root, f.vendor}
}

// TestFrameworkTypesHoldAtRunTime compares what the plugins say of a framework
// with what the framework gives when it runs.
func TestFrameworkTypesHoldAtRunTime(t *testing.T) {
	php := phpref.ImagePHP(t)
	apps, err := os.ReadDir(frameworksDir)
	if err != nil {
		t.Fatal(err)
	}
	unsound, missed, loose, unrun := make([]string, len(apps)), make([]string, len(apps)), make([]string, len(apps)), make([]string, len(apps))
	t.Run(allApps, func(t *testing.T) {
		for i, app := range apps {
			t.Run(app.Name(), func(t *testing.T) {
				t.Parallel()
				runFramework(t, php, app.Name(), func(p *program) {
					unsound[i], missed[i], loose[i], unrun[i] = p.unsound(), p.missed(), p.loose(), p.unrun()
					p.unreportedApp()
				})
			})
		}
	})
	golden.Check(t, unsoundFrameworksGolden, strings.Join(unsound, token.TextNone))
	golden.Check(t, missedFrameworksGolden, strings.Join(missed, token.TextNone))
	golden.Check(t, looseFrameworksGolden, strings.Join(loose, token.TextNone))
	golden.Check(t, unrunFrameworksGolden, strings.Join(unrun, token.TextNone))
}

// unrun gives the assignments of a framework app that never happened, so that
// their types were compared with nothing.
func (p *program) unrun() string {
	var out strings.Builder
	for _, f := range p.files {
		name := codextest.Base(f)
		text := p.read(name + seenSuffix)
		seen, lines, before := p.seen(name, text), ast.NewLines(f.Src), out.Len()
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			if as, ok := ast.As[ast.Assign](n); ok && recordable(as.Value().Kind()) && len(seen[as.Value().ID()])+len(seen[n.ID()]) == 0 {
				line, _ := lines.Position(n.Span().Start)
				fmt.Fprintf(&out, unrunLine, p.project, name, line+1, n.Span().Text(f.Src))
			}
			return true
		})
		if out.Len() == before {
			continue
		}
		for _, reason := range stops(p.t, text) {
			p.t.Logf(logStopped, name, reason)
		}
	}
	return out.String()
}

// stops are the distinct errors that ended calls, in order.
func stops(t *testing.T, seen string) []string {
	t.Helper()
	var out []string
	for line := range strings.Lines(seen) {
		encoded, ok := strings.CutPrefix(line, stopMark+fieldEnd)
		if !ok {
			continue
		}
		reason, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(encoded, token.TextNewline))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(reason))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// loose gives the values a framework app assigns whose types say little.
func (p *program) loose() string {
	var out strings.Builder
	for i, f := range p.files {
		lines := ast.NewLines(f.Src)
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			as, ok := ast.As[ast.Assign](n)
			if !ok {
				return true
			}
			typ := p.results[i].TypeOf(as.Value().ID())
			if holdsMixed(typ) {
				line, _ := lines.Position(n.Span().Start)
				fmt.Fprintf(&out, looseLine, p.project, codextest.Base(f), line+1, n.Span().Text(f.Src), typ)
			}
			return true
		})
	}
	return out.String()
}

func holdsMixed(t types.Type) bool {
	found := false
	t.Walk(func(atom types.Type) bool {
		found = found || atom.Kind() == types.KindMixed
		return !found
	})
	return found
}

// unreportedApp fails for the reports in an app: a reported function may do
// anything, so its values prove nothing.
func (p *program) unreportedApp() {
	for i, f := range p.files {
		lines := ast.NewLines(f.Src)
		for _, issue := range p.results[i].Issues() {
			if !ignored(issue.Code) {
				line, _ := lines.Position(issue.Span.Start)
				p.t.Errorf(errAppReported, p.project, codextest.Base(f), line+1, issue.Code, issue.Message())
			}
		}
	}
}

// runFramework analyses the app of a framework the way a session does, with
// only the plugin of that framework: all of them share one vendor directory.
func runFramework(t *testing.T, php phpref.PHP, name string, use func(*program)) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join(frameworksDir, name))
	if err != nil {
		t.Fatal(err)
	}
	vendor, err := filepath.Abs(frameworksVendor)
	if err != nil {
		t.Fatal(err)
	}
	app := project.Root{Host: composertest.Host(t, filesOf(t, root, vendor)), Dir: root, Version: php.Version}
	own := slices.DeleteFunc(all.Plugins(), func(p plugins.Plugin) bool { return p.Name != name })
	usual, proving := configurations()
	opened := openFramework(t, app, usual, own)
	p := &program{t: t, project: name, php: php, disabled: disabled, booted: framework{root: root, vendor: vendor}}
	paths := codextest.Sources(t, filepath.Join(root, frameworkApp))
	for _, path := range paths {
		in := inspect(t, opened, path)
		table := symbols.Build(in.Tree, in.Src, in.Names)
		p.files = append(p.files, codextest.File{Path: path, Src: in.Src, Tree: in.Tree, Names: in.Names, Scan: codex.Scan(path, in.Tree, in.Src, in.Names, table)})
		p.results = append(p.results, in.Result)
	}
	prover := openFramework(t, app, proving, own)
	for _, path := range paths {
		p.proven = append(p.proven, inspect(t, prover, path).Result)
	}
	opened.Read(func(cb session.Declarations) { use(p.declaredBy(cb)) })
}

func openFramework(t *testing.T, root project.Root, cfg analyzer.Config, use plugins.Set) *session.Session {
	t.Helper()
	s, err := session.Open(root, cfg, use...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func inspect(t *testing.T, s *session.Session, path string) session.Inspection {
	t.Helper()
	in, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	return in
}
