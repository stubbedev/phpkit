// Package countingtest counts how often the files of a project are analysed.
package countingtest

import (
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
)

const (
	pluginName = "counting"
	errMore    = "%s was analysed %d times, want at most %d"
	errNone    = "nothing was analysed"
)

// Analyses counts those of files that declare something.
type Analyses struct {
	lock    sync.Mutex
	checked map[session.Location]int
}

// Plugin has the analyses of a project counted.
func (a *Analyses) Plugin() plugins.Plugin {
	return plugins.Library(pluginName, func(*codex.Codebase) analyzer.Extender {
		return func(*codex.Codebase) analyzer.Extensions {
			return analyzer.Extensions{Declarations: []analyzer.DeclarationExtension{a}}
		}
	})
}

// CheckDeclaration is asked about each declaration once in each analysis of its file.
func (a *Analyses) CheckDeclaration(d analyzer.Declaration) {
	a.lock.Lock()
	defer a.lock.Unlock()
	if a.checked == nil {
		a.checked = map[session.Location]int{}
	}
	a.checked[session.Location{Path: d.File().Scan.Path(), Span: d.Node.Span()}]++
}

// Taken gives how often each file was analysed since the last call.
func (a *Analyses) Taken() map[string]int {
	a.lock.Lock()
	defer a.lock.Unlock()
	files := map[string]int{}
	for at, times := range a.checked {
		files[at.Path] = max(files[at.Path], times)
	}
	clear(a.checked)
	return files
}

// AtMost fails a test if nothing was analysed since the last call, or a file more often than some times.
func (a *Analyses) AtMost(t *testing.T, times int) {
	t.Helper()
	files := a.Taken()
	if len(files) == 0 {
		t.Error(errNone)
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		if files[path] > times {
			t.Errorf(errMore, path, files[path], times)
		}
	}
}
