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
)

// Asked is called with each path that something is asked of, also where there is nothing. Several goroutines may call it
// at the same time, and the path is only valid during the call.
type Asked func(abs string, by Access)

// traced is a file system that tells what it is asked for.
type traced struct {
	fs.FS
	asked  Asked
	passed func(abs string) bool
}

// Trace gives fsys as it is, and tells of all that is asked of it. What was made of the answers is as it was as long as
// they are.
func Trace(fsys fs.FS, asked Asked) fs.FS { return traced{FS: fsys, asked: asked} }

// TracePassing is Trace where it is known of some files that nothing in them is of interest to those that Pick them.
// These are told as Skim without being read. Several goroutines may call passed at the same time.
func TracePassing(fsys fs.FS, asked Asked, passed func(abs string) bool) fs.FS {
	return traced{fsys, asked, passed}
}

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
