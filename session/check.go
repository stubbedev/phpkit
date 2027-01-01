package session

import (
	"context"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

// Check analyses every file on all cores and lends use the source and issues of
// each, one file at a time in the order of Files. As with Issues, they are
// valid until use returns, and use may call any method of the session. A file
// removed meanwhile is left out. The largest files are analysed first. The error is that of
// ctx, after which no more files are analysed.
func (s *Session) Check(ctx context.Context, use func(path, src string, issues []analyzer.Issue)) error {
	return s.CheckFiles(ctx, s.Files(), use)
}

// CheckFiles is Check for some of the files, in the order of the paths.
func (s *Session) CheckFiles(ctx context.Context, paths []string, use func(path, src string, issues []analyzer.Issue)) error {
	reports := sync.Pool{New: func() any { return &report{arena: types.NewArena()} }}
	parallel.OrderedByCost(s.costs(paths), func(i int) *report {
		if ctx.Err() != nil {
			return nil
		}
		found, err := s.analyse(paths[i])
		if err != nil {
			return nil
		}
		r := reports.Get().(*report)
		r.keep(found)
		found.release()
		return r
	}, func(i int, r *report) {
		if r == nil || ctx.Err() != nil {
			return
		}
		use(paths[i], r.src, r.issues)
		reports.Put(r)
	})
	return ctx.Err()
}

// costs tells what analysing each of the files at paths costs beside the others, by how long
// its source is and how many classes a trait in it is analysed for.
func (s *Session) costs(paths []string) []int {
	s.gate.read()
	defer s.gate.leave()
	costs := make([]int, len(paths))
	for i, path := range paths {
		f, err := s.file(path)
		if err != nil {
			continue
		}
		users := 1
		for k := range f.scan.Classes() {
			if k.Kind() == symbols.Trait {
				users = max(users, len(s.codebase.TraitUsersWithin(k.Name(), s.analysed)))
			}
		}
		costs[i] = users * int(f.body.packed.length)
	}
	return costs
}

type report struct {
	arena  *types.Arena
	src    string
	issues []analyzer.Issue
}

func (r *report) keep(found analysis) {
	r.arena.Reset()
	r.src, r.issues = found.src, found.result.AppendIssues(r.issues[:0], r.arena)
}
