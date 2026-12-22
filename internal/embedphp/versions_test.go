package embedphp_test

import (
	"bytes"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/internal/embedphp"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	testdata      = "testdata"
	versionsGlob  = "versions/*.php"
	extension     = "extension.php"
	mergedArchive = "merged.gz"
	errText       = "version %d reads %q, want %q"
	errRepeated   = "the merged versions repeat %q"
	errAccepted   = "reading %s of version %d reports no error"
	sharedLine    = "function kept() {}\n"
)

func packed(t *testing.T, text []byte) *fstest.MapFile {
	t.Helper()
	data, err := genfile.Gzip(text)
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: data}
}

func versions(t *testing.T) [][]byte {
	t.Helper()
	dir := os.DirFS(testdata)
	names, err := fs.Glob(dir, versionsGlob)
	if err != nil {
		t.Fatal(err)
	}
	texts := make([][]byte, len(names))
	for i, name := range names {
		if texts[i], err = fs.ReadFile(dir, name); err != nil {
			t.Fatal(err)
		}
	}
	return texts
}

func TestReadVersionGivesBackEachMergedText(t *testing.T) {
	texts := versions(t)
	after, err := fs.ReadFile(os.DirFS(testdata), extension)
	if err != nil {
		t.Fatal(err)
	}
	merged := embedphp.Merge(texts)
	if bytes.Count(merged, []byte(sharedLine)) != 1 {
		t.Errorf(errRepeated, sharedLine)
	}
	fsys := fstest.MapFS{mergedArchive: packed(t, merged), extension: packed(t, after)}
	for v, text := range texts {
		got, err := embedphp.ReadVersion(fsys, mergedArchive, v)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(text) {
			t.Errorf(errText, v, got, text)
		}
		if len(text) == 0 {
			continue
		}
		got, err = embedphp.ReadVersion(fsys, mergedArchive, v, extension)
		if err != nil {
			t.Fatal(err)
		}
		if want := string(text) + strings.TrimPrefix(string(after), token.TextOpenTag); got != want {
			t.Errorf(errText, v, got, want)
		}
	}
}

func TestReadVersionRejectsWhatTheArchiveLacks(t *testing.T) {
	texts := versions(t)
	merged := embedphp.Merge(texts)
	whole := fstest.MapFS{mergedArchive: packed(t, merged)}
	cut := fstest.MapFS{mergedArchive: packed(t, merged[:len(merged)-1])}
	for _, tc := range []struct {
		fsys    fs.FS
		version int
	}{{whole, len(texts)}, {whole, -1}, {cut, 0}, {fstest.MapFS{}, 0}} {
		if _, err := embedphp.ReadVersion(tc.fsys, mergedArchive, tc.version); err == nil {
			t.Errorf(errAccepted, mergedArchive, tc.version)
		}
	}
}
