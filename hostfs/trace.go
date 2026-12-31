package hostfs

import "io/fs"

// Access is how something of a file system was asked for.
type Access uint8

const (
	// Read is for what is in a file.
	Read Access = iota
	// Skim is for what is in a file that turned out to have nothing of interest to who read it.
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
	asked Asked
}

// Trace gives fsys as it is, and tells of all that is asked of it. What was made of the answers is as it was as long as
// they are.
func Trace(fsys fs.FS, asked Asked) fs.FS { return traced{fsys, asked} }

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
