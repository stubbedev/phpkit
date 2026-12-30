// Package callingtest checks what the plugins of frameworks run in a project.
package callingtest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	vendorDir   = "vendor"
	fileName    = "file %s"
	memberName  = "%s::%s"
	lineCode    = "%s\n"
	lineUse     = "\t%s %s%s %s\n"
	filePlace   = "%s:%d"
	lineMissing = "missing %s at %s %s %s\n"
	lineEntry   = "entry %s\n"
	subject     = " %s"
)

// Check compares what frameworks run of the code of a project, by the place that has it run, with
// a golden file. The entries follow, which run without the code of the project.
func Check(t *testing.T, app, goldenFile string, plugin plugins.Plugin) {
	t.Helper()
	dir, s := namingtest.Open(t, app, plugin)
	slashed := func(path string) string {
		return filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator)))
	}
	name := func(code session.Code) string {
		switch of := code.Symbol; {
		case of == session.Symbol{}:
			return fmt.Sprintf(fileName, slashed(code.Path))
		case of.Class != token.TextNone:
			return fmt.Sprintf(memberName, of.Class, of.Name)
		default:
			return of.Name
		}
	}
	g := s.Graph()
	var out strings.Builder
	for _, path := range slices.SortedFunc(slices.Values(s.Files()), func(a, b string) int { return strings.Compare(slashed(a), slashed(b)) }) {
		if strings.HasPrefix(slashed(path), vendorDir) {
			continue
		}
		for _, code := range g.In(path) {
			if code.Symbol.Kind == session.SymbolClass && code.Symbol != (session.Symbol{}) {
				continue
			}
			uses := usesOf(t, g, code, slashed)
			if uses != token.TextNone {
				fmt.Fprintf(&out, lineCode, name(code))
				out.WriteString(uses)
			}
		}
	}
	entries, err := g.Entries(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, code := range entries {
		if (code.Symbol.Kind != session.SymbolClass || code.Symbol == session.Symbol{}) && !strings.HasPrefix(slashed(code.Path), vendorDir) {
			lines = append(lines, fmt.Sprintf(lineEntry, name(code)))
		}
	}
	calls, err := g.Calls(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		if call.Runs.Path == token.TextNone && !strings.HasPrefix(slashed(call.Path), vendorDir) {
			lines = append(lines, fmt.Sprintf(lineMissing, name(call.Runs), place(t, call.Location, slashed), call.Kind, call.On))
		}
	}
	slices.Sort(lines)
	out.WriteString(strings.Join(lines, token.TextNone))
	golden.Check(t, goldenFile, strings.ReplaceAll(out.String(), dir+string(filepath.Separator), token.TextNone))
}

// place gives a file with the line in it.
func place(t *testing.T, at session.Location, slashed func(string) string) string {
	t.Helper()
	src, err := hostfs.ReadString(hostfs.OS(), at.Path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(filePlace, slashed(at.Path), 1+strings.Count(src[:at.Span.Start], token.TextNewline))
}

func usesOf(t *testing.T, g *session.Graph, code session.Code, slashed func(string) string) string {
	t.Helper()
	var lines []string
	callers, err := g.To(t.Context(), session.Limit{Depth: 1}, code)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range callers.Arrivals {
		if a.By != session.Framework || strings.HasPrefix(slashed(a.Path), vendorDir) {
			continue
		}
		on := token.TextNone
		if a.On != (calling.Subject{}) {
			on = fmt.Sprintf(subject, a.On)
		}
		lines = append(lines, fmt.Sprintf(lineUse, place(t, a.Location, slashed), a.Kind, on, a.Certainty))
	}
	slices.Sort(lines)
	return strings.Join(lines, token.TextNone)
}
