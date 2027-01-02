package hostfs

import (
	"errors"
	"io/fs"
	"path/filepath"
)

// Matching gives what is in a directory with a name that fits a pattern, as filepath.Match takes it, sorted by name. That is
// nothing where there is no such directory. Who asks for this alone does not rest on the other names in the directory.
func Matching(fsys fs.FS, dir, pattern string) ([]fs.DirEntry, error) {
	if t, ok := fsys.(traced); ok {
		t.asked(filepath.Join(dir, pattern), Match)
		return Matching(t.FS, dir, pattern)
	}
	entries, err := fs.ReadDir(fsys, Name(dir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, ListError(dir, err)
	}
	var fits []fs.DirEntry
	for _, entry := range entries {
		is, err := filepath.Match(pattern, entry.Name())
		if err != nil {
			return nil, ListError(filepath.Join(dir, pattern), err)
		}
		if is {
			fits = append(fits, entry)
		}
	}
	return fits, nil
}

// Matches tells whether a path is one that Matching gives for the path that it was told as asked for.
func Matches(asked, path string) bool {
	dir, pattern := filepath.Split(asked)
	in, name := filepath.Split(path)
	if dir != in {
		return false
	}
	is, err := filepath.Match(pattern, name)
	return is && err == nil
}

// matchesNow tells the answer to what was asked from all others, also where that is an error.
func matchesNow(fsys fs.FS, asked string) uint64 {
	dir, pattern := filepath.Split(asked)
	entries, err := Matching(fsys, filepath.Clean(dir), pattern)
	if err != nil {
		return 0
	}
	return stampOfEntries(entries)
}
