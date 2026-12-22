package hostfs_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	walkFileCases  = "walk_files.txt"
	phpFile        = "a.php"
	bigFile        = "big.php"
	smallFile      = "small.php"
	emptyFile      = "empty.php"
	missingFile    = "missing.php"
	echoLine       = token.TextOpenTag + " echo 1;\n"
	echoLines      = 10000
	invalidName    = "../x"
	etcDir         = "etc"
	etcFile        = "x.php"
	subDir         = "b"
	skippedDir     = "skip"
	missingDir     = "missing"
	realDir        = "real"
	linkName       = "link"
	longDirElement = "d"
	longDirLength  = 50
	longPath       = 600
	nulSuffix      = "\x00.txt"
	visitFormat    = "%s %t"
	errReadFile    = "ReadFile(%q) = %q, %v"
	errIsDir       = "IsDir(%q) and IsDir(%q) disagree with the host"
	errWalked      = "walked %q, %v"
	errOpenedBad   = "opened an invalid name"
	errOnVolume    = "OnVolumeOf(%q, %q) = %q, want %q"
	errOnVolumeOf  = "OnVolumeOf(%q, itself) = %q"
	errRead        = "%T: Read(%s) = %d bytes, %v; want %d bytes"
	errMissing     = "%T: missing file: %v"
	errWalk        = "Walk(%q):\n host %v, %v\n fs   %v, %v"
	errNoLinks     = "no symbolic links here: %v"
	errReadLink    = "ReadLink(%q) = %q, %v; Lstat mode %v, %v; want %q and a link"
	errNoLinkType  = "this system's directory listing does not report symbolic links"
	errWalkLinks   = "Walk = %q, %v; want %q"
	errReadLong    = "Read of a %d-byte path = %q, %v"
	errReadNul     = "Read of a path with a NUL byte succeeded"
)

func TestOS(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, phpFile)
	if err := os.WriteFile(file, []byte(token.TextOpenTag), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := hostfs.ReadFile(hostfs.OS(), file)
	if err != nil || string(data) != token.TextOpenTag {
		t.Errorf(errReadFile, file, data, err)
	}
	if !hostfs.IsDir(hostfs.OS(), dir) || hostfs.IsDir(hostfs.OS(), file) {
		t.Errorf(errIsDir, dir, file)
	}
	var walked []string
	err = hostfs.Walk(hostfs.OS(), dir, func(abs string, _ bool) bool {
		walked = append(walked, strings.Clone(abs))
		return true
	})
	if err != nil || !slices.Equal(walked, []string{dir, file}) {
		t.Errorf(errWalked, walked, err)
	}
	if _, err := hostfs.OS().Open(invalidName); err == nil {
		t.Error(errOpenedBad)
	}
}

func TestOnVolumeOf(t *testing.T) {
	ref := filepath.Join(t.TempDir(), phpFile)
	rooted := string(filepath.Separator) + filepath.Join(etcDir, etcFile)
	want := filepath.Join(filepath.VolumeName(ref)+string(filepath.Separator), etcDir, etcFile)
	if got := hostfs.OnVolumeOf(rooted, ref); got != want {
		t.Errorf(errOnVolume, rooted, ref, got, want)
	}
	if got := hostfs.OnVolumeOf(ref, ref); got != ref {
		t.Errorf(errOnVolumeOf, ref, got)
	}
}

func TestReader(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat(echoLine, echoLines)
	files := map[string]string{bigFile: big, smallFile: token.TextOpenTag, emptyFile: token.TextNone}
	mapped := fstest.MapFS{}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		mapped[hostfs.Name(filepath.Join(dir, name))] = &fstest.MapFile{Data: []byte(src)}
	}
	for _, fsys := range []fs.FS{hostfs.OS(), mapped} {
		reads := [...]func(string) ([]byte, error){
			hostfs.NewReader(fsys).Read,
			func(abs string) ([]byte, error) { return hostfs.ReadFile(fsys, abs) },
		}
		for _, name := range []string{bigFile, smallFile, emptyFile, bigFile} {
			for _, read := range reads {
				data, err := read(filepath.Join(dir, name))
				if err != nil || string(data) != files[name] {
					t.Errorf(errRead, fsys, name, len(data), err, len(files[name]))
				}
			}
		}
		for _, read := range reads {
			if _, err := read(filepath.Join(dir, missingFile)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf(errMissing, fsys, err)
			}
		}
	}
}

func TestWalkMatchesFSWalk(t *testing.T) {
	dir := t.TempDir()
	files := casefile.Strings(t, walkFileCases)
	mapped := fstest.MapFS{}
	for _, f := range files {
		abs := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		mapped[hostfs.Name(abs)] = &fstest.MapFile{}
	}
	type visited struct {
		path string
		dir  bool
	}
	walk := func(fsys fs.FS, root string) ([]visited, error) {
		var seen []visited
		err := hostfs.Walk(fsys, root, func(abs string, dir bool) bool {
			seen = append(seen, visited{strings.Clone(abs), dir})
			return filepath.Base(abs) != skippedDir
		})
		return seen, err
	}
	for _, root := range []string{dir, filepath.Join(dir, subDir), filepath.Join(dir, phpFile), filepath.Join(dir, skippedDir), filepath.Join(dir, missingDir)} {
		got, gotErr := walk(hostfs.OS(), root)
		want, wantErr := walk(mapped, root)
		if !slices.Equal(got, want) || errors.Is(gotErr, fs.ErrNotExist) != errors.Is(wantErr, fs.ErrNotExist) {
			t.Errorf(errWalk, root, got, gotErr, want, wantErr)
		}
	}
}

func TestWalkVisitsLinksWithoutFollowing(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, realDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, realDir, phpFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, realDir), filepath.Join(dir, linkName)); err != nil {
		t.Skipf(errNoLinks, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == linkName }); entries[i].Type()&fs.ModeSymlink == 0 {
		t.Skip(errNoLinkType)
	}
	var got []string
	err = hostfs.Walk(hostfs.OS(), dir, func(abs string, dir bool) bool {
		got = append(got, fmt.Sprintf(visitFormat, filepath.Base(abs), dir))
		return true
	})
	want := []string{fmt.Sprintf(visitFormat, filepath.Base(dir), true), fmt.Sprintf(visitFormat, linkName, false), fmt.Sprintf(visitFormat, realDir, true), fmt.Sprintf(visitFormat, phpFile, false)}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf(errWalkLinks, got, err, want)
	}
}

func TestReadsLinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, realDir)
	link := filepath.Join(dir, linkName)
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf(errNoLinks, err)
	}
	got, err := fs.ReadLink(hostfs.OS(), hostfs.Name(link))
	info, lerr := fs.Lstat(hostfs.OS(), hostfs.Name(link))
	if err != nil || got != target || lerr != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Errorf(errReadLink, link, got, err, info, lerr, target)
	}
}

func TestReaderPaths(t *testing.T) {
	long := t.TempDir()
	for len(long) < longPath {
		long = filepath.Join(long, strings.Repeat(longDirElement, longDirLength))
	}
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(long, phpFile)
	if err := os.WriteFile(file, []byte(token.TextOpenTag), 0o600); err != nil {
		t.Fatal(err)
	}
	r := hostfs.NewReader(hostfs.OS())
	if data, err := r.Read(file); err != nil || string(data) != token.TextOpenTag {
		t.Errorf(errReadLong, len(file), data, err)
	}
	if _, err := r.Read(file + nulSuffix); err == nil {
		t.Error(errReadNul)
	}
}
