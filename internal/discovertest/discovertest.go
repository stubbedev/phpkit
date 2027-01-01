// Package discovertest tests what plugins find out about a project.
package discovertest

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
)

const errNothingKept = "nothing was found that is kept"

// Again gives a plugin that discovers a project once to learn in which files it finds nothing, and what it finds in others,
// and then anew with that. It has to know as much as the plugin does.
func Again(p plugins.Plugin) plugins.Plugin {
	discover := p.Discover
	p.Discover = func(of plugins.Project) (plugins.Facts, error) {
		type finding struct{ path, by string }
		var lock sync.Mutex
		taken, found := map[string]bool{}, map[finding][]byte{}
		note := func(path string, by hostfs.Access) {
			lock.Lock()
			defer lock.Unlock()
			switch by {
			case hostfs.Read:
				taken[strings.Clone(path)] = true
			case hostfs.Skim:
				taken[strings.Clone(path)] = taken[path]
			}
		}
		fsys := of.Host.FS
		of.Host.FS = hostfs.TraceSkims(fsys, note, hostfs.Skims{Made: func(path string, _ uint64) { note(path, hostfs.Read) }, Found: func(path, by string, data []byte) {
			lock.Lock()
			defer lock.Unlock()
			found[finding{strings.Clone(path), by}] = data
		}})
		if facts, err := discover(of); err != nil {
			return facts, err
		}
		of.Host.FS = hostfs.TraceSkims(fsys, func(string, hostfs.Access) {}, hostfs.Skims{Passed: func(path string) bool {
			took, looked := taken[path]
			return looked && !took
		}, Known: func(path, by string) ([]byte, bool) {
			data, known := found[finding{path, by}]
			return data, known
		}})
		return discover(of)
	}
	return p
}

// Anew gives what discover finds in a project once what it found in the files is kept, which has to be something.
func Anew[App any](tb testing.TB, discover func(plugins.Project) (App, error), of plugins.Project) App {
	tb.Helper()
	var app App
	var kept atomic.Bool
	of.Host.FS = hostfs.TraceSkims(of.Host.FS, func(string, hostfs.Access) {}, hostfs.Skims{Found: func(_, _ string, data []byte) {
		if len(data) > 0 {
			kept.Store(true)
		}
	}})
	again := Again(plugins.Plugin{Discover: func(of plugins.Project) (facts plugins.Facts, err error) {
		app, err = discover(of)
		return facts, err
	}})
	if _, err := again.Discover(of); err != nil {
		tb.Fatal(err)
	}
	if !kept.Load() {
		tb.Fatal(errNothingKept)
	}
	return app
}
