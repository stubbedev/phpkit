package hostfs_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stubbedev/phpkit/hostfs"
)

const (
	otherFile     = "other.php"
	otherLine     = "<?php echo 2;"
	settle        = 60 * time.Millisecond
	errUnchanged  = "%s: unchanged is %t, want %t"
	asRecorded    = "as recorded"
	stranger      = "a file nobody asked for beside one that was missing"
	nowThere      = "a file that was missing"
	rewritten     = "a file rewritten with its old time and size"
	replaced      = "a file replaced by another"
	listedMore    = "a file more in a listed directory"
	removedFile   = "a file less"
	linkedElse    = "a link to something else"
	damagedRecord = "a damaged record"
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
		same bool
	}{
		{asRecorded, func(*testing.T, func(...string) string) {}, true},
		{stranger, func(t *testing.T, at func(...string) string) { write(t, at(otherFile), echoLine) }, true},
		{nowThere, func(t *testing.T, at func(...string) string) { write(t, at(missingFile), echoLine) }, false},
		{rewritten, func(t *testing.T, at func(...string) string) {
			was, err := os.Stat(at(subDir, phpFile))
			if err != nil {
				t.Fatal(err)
			}
			write(t, at(subDir, phpFile), otherLine)
			if err := os.Chtimes(at(subDir, phpFile), was.ModTime(), was.ModTime()); err != nil {
				t.Fatal(err)
			}
		}, false},
		{replaced, func(t *testing.T, at func(...string) string) {
			write(t, at(otherFile), echoLine)
			if err := os.Rename(at(otherFile), at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
		}, false},
		{listedMore, func(t *testing.T, at func(...string) string) { write(t, at(subDir, otherFile), echoLine) }, false},
		{removedFile, func(t *testing.T, at func(...string) string) {
			if err := os.Remove(at(subDir, phpFile)); err != nil {
				t.Fatal(err)
			}
		}, false},
		{linkedElse, func(t *testing.T, at func(...string) string) {
			if err := os.Remove(at(linkName)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(at(skippedDir), at(linkName)); err != nil {
				t.Skip(err)
			}
		}, false},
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
			record, err := recording.Encode()
			if err != nil {
				t.Fatal(err)
			}
			c.do(t, at)
			if same := hostfs.Unchanged(hostfs.OS(), record); same != c.same {
				t.Errorf(errUnchanged, c.name, same, c.same)
			}
			record[len(record)-1]++
			if hostfs.Unchanged(hostfs.OS(), record) || hostfs.Unchanged(hostfs.OS(), record[:1]) {
				t.Errorf(errUnchanged, damagedRecord, true, false)
			}
		})
	}
}

// TestRecordingWhileItChanges has a file change after the recording began, with an older time.
func TestRecordingWhileItChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), phpFile)
	recording := hostfs.Record(hostfs.OS())
	if err := os.WriteFile(path, []byte(echoLine), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := hostfs.ReadString(recording.FS(), path); err != nil {
		t.Fatal(err)
	}
	if _, err := recording.Encode(); !errors.Is(err, hostfs.ErrChanging) {
		t.Error(err)
	}
}
