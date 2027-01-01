package session

import (
	"context"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/symbols"
)

// Check analyses every file on all cores. Take runs there, on several files at once, and is lent the source and issues of
// one, as with Issues. What it gives use gets, one file at a time in the order of Files. Both may call any method of the
// session. A file removed meanwhile is left out. The largest files are analysed first. The error is that of
// ctx, after which no more files are analysed.
func Check[T any](ctx context.Context, s *Session, take func(path, src string, issues []analyzer.Issue) T, use func(path string, taken T)) error {
	return CheckFiles(ctx, s, s.Files(), take, use)
}

// CheckFiles is Check for some of the files, in the order of the paths.
func CheckFiles[T any](ctx context.Context, s *Session, paths []string, take func(path, src string, issues []analyzer.Issue) T, use func(path string, taken T)) error {
	return onAllCores(ctx, s, paths, func(i int) (taken T, ok bool) {
		err := s.Issues(paths[i], func(src string, issues []analyzer.Issue) { taken = take(paths[i], src, issues) })
		return taken, err == nil
	}, use)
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
