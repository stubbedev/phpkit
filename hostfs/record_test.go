package hostfs_test

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/hostfs"
)

const (
	otherFile   = "other.php"
	otherLine   = "<?php echo 2;"
	settle      = 60 * time.Millisecond
	errChanges  = "%s: %q changed, want %q"
	errGoesOn   = "a recording that goes on from a record is of something else"
	errUnknown  = "a whole record is not known"
	errKnown    = "what changed since a damaged record is known"
	asRecorded  = "as recorded"
	stranger    = "a file nobody asked for beside one that was missing"
	nowThere    = "a file that was missing"
	fitting     = "a file whose name fits a pattern"
	fitsNames   = "fits*"
	fitsName    = "fits.php"
	rewritten   = "a file rewritten with its old time and size"
	replaced    = "a file replaced by another"
	listedMore  = "a file more in a listed directory"
	removedFile = "a file less"
	removedDir  = "a listed directory less"
	fileInstead = "a file in place of a directory"
	linkedElse  = "a link to something else"
	savedAnew   = "a file replaced by its next version"
	longBefore  = "a file written long before it was read"
	justBefore  = "a file written just before it was read"
	afterwards  = "a file written after it was read"
	linkedFile  = "linked.php"
)

// TestRecordings makes one change at a time after a project was recorded, and looks whether it is seen.
func TestRecordings(t *testing.T) {
	write := func(t *testing.T, path, src string) {
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name string
		do   func(t *testing.T, at func(names ...string) string)
		// changed are the paths that are others then.
		changed [][]string
		// relisted are those of them in which only the names are others.
		relisted [][]string
	}{
		{asRecorded, func(*testing.T, func(...string) string) {}, nil, nil},
		{stranger, func(t *testing.T, at func(...string) string) { write(t, at(otherFile), echoLine) }, nil, nil},
		{fitting, func(t *testing.T, at func(...string) string) { write(t, at(fitsName), echoLine) }, [][]string{{fitsNames}}, nil},
		{nowThere, func(t *testing.T, at func(...string) string) { write(t, at(missingFile), echoLine) }, [][]string{{missingFile}}, nil},
		{rewritten, func(t *testing.T, at func(...string) string) {
			was, err := os.Stat(at(subDir, phpFile))
			if err != nil {
				t.Fatal(err)
			}
			write(t, at(subDir, phpFile), otherLine)
			if err := os.Chtimes(at(subDir, phpFile), was.ModTime(), was.ModTime()); err != nil {
				t.Fatal(err)
			}
		}, [][]string{{subDir, phpFile}}, nil},
		{replaced, func(t *testing.T, at func(...string) string) {
			write(t, at(otherFile), echoLine)
			if err := os.Rename(at(otherFile), at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
		}, [][]string{{subDir, phpFile}}, nil},
		{savedAnew, func(t *testing.T, at func(...string) string) {
			write(t, at(subDir, otherFile), otherLine)
			if err := os.Rename(at(subDir, otherFile), at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
		}, [][]string{{subDir, phpFile}}, nil},
		{listedMore, func(t *testing.T, at func(...string) string) { write(t, at(subDir, otherFile), echoLine) }, [][]string{{subDir}}, [][]string{{subDir}}},
		{removedFile, func(t *testing.T, at func(...string) string) {
			if err := os.Remove(at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
		}, [][]string{{subDir}, {subDir, phpFile}}, [][]string{{subDir}}},
		{removedDir, func(t *testing.T, at func(...string) string) {
			if err := os.Remove(at(skippedDir)); err != nil {
				t.Fatal(err)
			}
		}, [][]string{{skippedDir}}, [][]string{{skippedDir}}},
		{fileInstead, func(t *testing.T, at func(...string) string) {
			if err := os.RemoveAll(at(subDir)); err != nil {
				t.Fatal(err)
			}
			write(t, at(subDir), echoLine)
		}, [][]string{{subDir}, {subDir, phpFile}, {linkName}}, nil},
		{linkedElse, func(t *testing.T, at func(...string) string) {
			if err := os.Remove(at(linkName)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(at(skippedDir), at(linkName)); err != nil {
				t.Skip(err)
			}
		}, [][]string{{linkName}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			at := func(names ...string) string { return filepath.Join(append([]string{dir}, names...)...) }
			for _, made := range []string{at(subDir), at(skippedDir)} {
				if err := os.Mkdir(made, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			write(t, at(subDir, phpFile), echoLine)
			if err := os.Symlink(at(subDir), at(linkName)); err != nil {
				t.Skip(err)
			}
			time.Sleep(settle)
			recording := hostfs.Record(hostfs.OS())
			fsys := recording.FS()
			if _, err := hostfs.ReadString(fsys, at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
			hostfs.IsDir(fsys, dir)
			hostfs.IsDir(fsys, at(subDir))
			if err := hostfs.Walk(fsys, at(subDir), func(string, bool) bool { return true }); err != nil {
				t.Fatal(err)
			}
			if err := hostfs.Walk(fsys, at(skippedDir), func(string, bool) bool { return true }); err != nil {
				t.Fatal(err)
			}
			if _, err := hostfs.ReadString(fsys, at(missingFile)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
			hostfs.IsDir(fsys, at(linkName))
			if found, err := hostfs.Matching(fsys, dir, fitsNames); len(found) > 0 || err != nil {
				t.Fatal(found, err)
			}
			record := recording.Encode()
			// One that goes on from a record is of the same.
			later := hostfs.Record(hostfs.OS())
			later.GoOn(compared(t, record))
			if !bytes.Equal(later.Encode(), record) {
				t.Error(errGoesOn)
			}
			read, looked, listed := hostfs.Read.Alone(), hostfs.Look.Alone(), hostfs.List.Alone()
			asked := map[string]hostfs.Accesses{at(missingFile): read, at(subDir, phpFile): read, at(linkName): looked, dir: looked, at(fitsNames): hostfs.Match.Alone(), at(subDir): looked | listed, at(skippedDir): listed}
			for _, of := range []*hostfs.Recording{recording, later} {
				if got := maps.Collect(of.Asked()); !maps.Equal(got, asked) {
					t.Errorf(errAsked, got, asked)
				}
			}
			later.End()
			hostfs.IsDir(later.FS(), dir)
			if got := maps.Collect(later.Asked()); len(got) > 0 {
				t.Errorf(errAsked, got, nil)
			}
			later = hostfs.Record(hostfs.OS())
			later.GoOn(compared(t, record))
			// What changes after that was compared is not taken for what was read.
			c.do(t, at)
			if !bytes.Equal(later.Encode(), record) {
				t.Error(errGoesOn)
			}
			paths := func(all [][]string) (paths []string) {
				for _, names := range all {
					paths = append(paths, at(names...))
				}
				return paths
			}
			want := paths(c.changed)
			since := compared(t, record)
			if relisted := since.Relisted(); !slices.Equal(relisted, paths(c.relisted)) {
				t.Errorf(errChanges, c.name, relisted, c.relisted)
			}
			if changed := since.Changed(); !slices.Equal(changed, want) {
				t.Errorf(errChanges, c.name, changed, want)
			}
			time.Sleep(settle)
			after := hostfs.Record(hostfs.OS())
			after.GoOn(since)
			if _, err := fs.Stat(after.FS(), hostfs.Name(at(otherFile))); err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
			next := after.Encode()
			if changed := compared(t, next).Changed(); len(changed) > 0 {
				t.Errorf(errChanges, c.name, changed, []string{})
			}
			if os.Remove(at(otherFile)) != nil {
				write(t, at(otherFile), otherLine)
			}
			if changed := compared(t, next).Changed(); !slices.Contains(changed, at(otherFile)) {
				t.Errorf(errChanges, c.name, changed, []string{at(otherFile)})
			}
			record[len(record)-1]++
			for _, damaged := range [][]byte{record, record[:1]} {
				if _, known := hostfs.Compare(hostfs.OS(), damaged); known {
					t.Error(errKnown)
				}
			}
		})
	}
}

func compared(t *testing.T, record []byte) *hostfs.Since {
	t.Helper()
	since, known := hostfs.Compare(hostfs.OS(), record)
	if !known {
		t.Fatal(errUnknown)
	}
	return since
}

// TestRecordingBesideWhatChanges has a directory change, after the recording began, in which a file is missing. That comes
// later, and is found also where the directory has the stamp that it was recorded with.
func TestRecordingBesideWhatChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, missingFile)
	recording := hostfs.Record(hostfs.OS())
	if err := os.WriteFile(filepath.Join(dir, otherFile), []byte(echoLine), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := hostfs.ReadString(recording.FS(), path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	record := recording.Encode()
	if changed := compared(t, record).Changed(); len(changed) > 0 {
		t.Errorf(errChanges, stranger, changed, []string{})
	}
	still := hostfs.Trace(hostfs.OS(), func(asked string, _ hostfs.Access) {
		if asked == path {
			if err := os.WriteFile(path, []byte(echoLine), 0o600); err != nil {
				t.Error(err)
			}
		}
	})
	since, known := hostfs.Compare(still, record)
	if !known {
		t.Fatal(errUnknown)
	}
	if changed := since.Changed(); !slices.Equal(changed, []string{path}) {
		t.Errorf(errChanges, nowThere, changed, []string{path})
	}
}

// TestRecordingWhileItChanges has a file change around the time it is read. Unless that was clearly before, it is taken for
// changed the next time, alone, and no more once it was read again.
func TestRecordingWhileItChanges(t *testing.T) {
	for _, c := range []struct {
		name          string
		before, after time.Duration
		written, seen bool
	}{
		{name: longBefore, before: settle},
		{name: justBefore, seen: true},
		{name: afterwards, before: settle, after: settle, written: true, seen: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path, other := filepath.Join(dir, phpFile), filepath.Join(dir, otherFile)
			write := func(path string) {
				if err := os.WriteFile(path, []byte(echoLine), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			read := func(from *hostfs.Recording) {
				for _, path := range []string{other, path} {
					if _, err := hostfs.ReadString(from.FS(), path); err != nil {
						t.Fatal(err)
					}
				}
			}
			write(other)
			time.Sleep(settle)
			recording := hostfs.Record(hostfs.OS())
			write(path)
			time.Sleep(c.before)
			read(recording)
			if c.written {
				time.Sleep(c.after)
				write(path)
			}
			var want []string
			if c.seen {
				want = []string{path}
			}
			since := compared(t, recording.Encode())
			if changed := since.Changed(); !slices.Equal(changed, want) {
				t.Errorf(errChanges, c.name, changed, want)
			}
			time.Sleep(settle)
			again := hostfs.Record(hostfs.OS())
			again.GoOn(since)
			read(again)
			if changed := compared(t, again.Encode()).Changed(); len(changed) > 0 {
				t.Errorf(errChanges, c.name, changed, []string{})
			}
		})
	}
}

// TestMatchingBesideWhatChanges has a file with a fitting name come right after the names were asked for. Who asked does not know
// of it, so it is found changed.
func TestMatchingBesideWhatChanges(t *testing.T) {
	dir := t.TempDir()
	recording := hostfs.Record(hostfs.OS())
	if _, err := hostfs.Matching(recording.FS(), dir, fitsNames); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fitsName), []byte(echoLine), 0o600); err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, fitsNames)}
	if changed := compared(t, recording.Encode()).Changed(); !slices.Equal(changed, want) {
		t.Errorf(errChanges, fitting, changed, want)
	}
	if !hostfs.Matches(want[0], filepath.Join(dir, fitsName)) || hostfs.Matches(want[0], filepath.Join(dir, otherFile)) || hostfs.Matches(want[0], filepath.Join(dir, subDir, fitsName)) {
		t.Errorf(errChanges, fitting, want, fitsName)
	}
}

// TestStatsOfARecord compares them for each kind of file there is, as a record may be made by one way and compared by the other.
func TestStatsOfARecord(t *testing.T) {
	dir := t.TempDir()
	file, link, dangling := filepath.Join(dir, phpFile), filepath.Join(dir, linkedFile), filepath.Join(dir, missingFile)
	if err := errors.Join(os.WriteFile(file, []byte(echoLine), 0o600), os.Symlink(file, link), os.Symlink(filepath.Join(dir, otherFile), dangling)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, file, link, dangling, filepath.Join(dir, otherFile), filepath.Join(file, otherFile), os.DevNull, string(filepath.Separator)} {
		hostfs.StatsAsOS(t, path)
	}
}

// TestGoingOnNotesOtherQuestions asks for a file that a record has: in the same way, which the record tells already, and for what
// is in it, which it does not.
func TestGoingOnNotesOtherQuestions(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, phpFile)
	write := func(line string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(settle)
	}
	for _, c := range []struct {
		ask     func(fsys fs.FS) error
		changed []string
	}{
		{func(fsys fs.FS) error { _, err := fs.Stat(fsys, hostfs.Name(file)); return err }, nil},
		{func(fsys fs.FS) error { _, err := fs.ReadFile(fsys, hostfs.Name(file)); return err }, []string{file}},
	} {
		write(echoLine)
		first := hostfs.Record(hostfs.OS())
		if _, err := fs.Stat(first.FS(), hostfs.Name(file)); err != nil {
			t.Fatal(err)
		}
		record := first.Encode()
		later := hostfs.Record(hostfs.OS())
		later.GoOn(compared(t, record))
		if err := c.ask(later.FS()); err != nil {
			t.Fatal(err)
		}
		next := later.Encode()
		if same := bytes.Equal(next, record); same != (c.changed == nil) {
			t.Error(errGoesOn)
		}
		write(otherLine)
		if changed := compared(t, next).Changed(); !slices.Equal(changed, c.changed) {
			t.Errorf(errChanges, file, changed, c.changed)
		}
	}
}
