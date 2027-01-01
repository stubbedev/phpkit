// Package discovertest tests what plugins find out about a project.
package discovertest

import (
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
)

// Again gives a plugin that discovers a project once to learn in which files it finds nothing, and then anew without looking
// into those. It has to know as much as the plugin does.
func Again(p plugins.Plugin) plugins.Plugin {
	discover := p.Discover
	p.Discover = func(of plugins.Project) (plugins.Facts, error) {
		var lock sync.Mutex
		taken := map[string]bool{}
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
		of.Host.FS = hostfs.Trace(fsys, note)
		if facts, err := discover(of); err != nil {
			return facts, err
		}
		of.Host.FS = hostfs.TraceSkims(fsys, func(string, hostfs.Access) {}, hostfs.Skims{Passed: func(path string) bool {
			took, looked := taken[path]
			return looked && !took
		}})
		return discover(of)
	}
	return p
}
