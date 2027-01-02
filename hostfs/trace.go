package hostfs

import "io/fs"

// Access is how something of a file system was asked for.
type Access uint8

const (
	// Read is for what is in a file.
	Read Access = iota
	// Skim is for what is in a file that somebody looks into. It had nothing of interest unless it is told as Read too.
	Skim
	// Look is for whether something is there and what it is.
	Look
	// List is for the names in a directory.
	List
	// Match is for the names in a directory that fit a pattern. The path is that of the directory with the pattern in it, as
	// Matches takes it, and not one of a file.
	Match
)

// Accesses is a set of the ways that something was asked for.
type Accesses uint32

// Alone is the set of this way only.
func (a Access) Alone() Accesses { return 1 << a }

func (a Accesses) Has(by Access) bool { return a&by.Alone() != 0 }

// Content tells whether what is in the file was asked for.
func (a Accesses) Content() bool { return a.Has(Read) || a.Has(Skim) }

// OfPath tells whether something was asked of the path itself, and not only for names in a directory.
func (a Accesses) OfPath() bool { return a&^(List.Alone()|Match.Alone()) != 0 }

// Asked is called with each path that something is asked of, also where there is nothing. Several goroutines may call it
// at the same time, and the path is only valid during the call.
type Asked func(abs string, by Access)

// traced is a file system that tells what it is asked for.
type traced struct {
	fs.FS
	asked Asked
	Skims
}

// Skims is for what somebody makes of files that they look into. Several goroutines may call these at the same time.
type Skims struct {
	// Passed tells the files that are known to have nothing of interest to anybody, which are told as Skim without being read.
	Passed func(abs string) bool
	// Made is told a sum of what was made of a file that had something of interest, which is another once something else would
	// be made of it. The path is only valid during the call.
	Made func(abs string, sum uint64)
	// Known gives what the one of that name found in a file, if that is known and the file did not change since.
	Known func(abs, by string) ([]byte, bool)
	// Found is told that for who asks the next time, also where it is nothing. The data is not written to anymore.
	Found func(abs, by string, data []byte)
}

// Trace gives fsys as it is, and tells of all that is asked of it. What was made of the answers is as it was as long as
// they are.
func Trace(fsys fs.FS, asked Asked) fs.FS { return traced{FS: fsys, asked: asked} }

// TraceSkims is Trace for who wants to know more of the files that somebody only looks into.
func TraceSkims(fsys fs.FS, asked Asked, skims Skims) fs.FS { return traced{fsys, asked, skims} }

func (t traced) Open(name string) (fs.File, error) {
	t.asked(Abs(name), Read)
	return t.FS.Open(name)
}

func (t traced) ReadFile(name string) ([]byte, error) {
	t.asked(Abs(name), Read)
	return fs.ReadFile(t.FS, name)
}

func (t traced) ReadDir(name string) ([]fs.DirEntry, error) {
	t.asked(Abs(name), List)
	return fs.ReadDir(t.FS, name)
}

func (t traced) Stat(name string) (fs.FileInfo, error) {
	t.asked(Abs(name), Look)
	return fs.Stat(t.FS, name)
}

func (t traced) Lstat(name string) (fs.FileInfo, error) {
	t.asked(Abs(name), Look)
	return fs.Lstat(t.FS, name)
}

func (t traced) ReadLink(name string) (string, error) {
	t.asked(Abs(name), Look)
	return fs.ReadLink(t.FS, name)
}

// entered tells of the directories that a walk lists.
func (t traced) entered(visit Visit) Visit {
	return func(abs string, dir bool) bool {
		enter := visit(abs, dir)
		if enter && dir {
			t.asked(abs, List)
		}
		return enter
	}
}
