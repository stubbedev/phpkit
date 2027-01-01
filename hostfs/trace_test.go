package hostfs_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/hostfs"
)

const (
	errAsked = "asked for %v, want %v"
	// madeSum is no access, so that the sum is told from these.
	madeSum = 99
)

type access struct {
	path string
	by   hostfs.Access
}

func TestTrace(t *testing.T) {
	dir := t.TempDir()
	at := func(names ...string) string { return filepath.Join(append([]string{dir}, names...)...) }
	for _, made := range []string{at(subDir), at(skippedDir)} {
		if err := os.Mkdir(made, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(made, phpFile), []byte(echoLine), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var asked []access
	note := func(abs string, by hostfs.Access) { asked = append(asked, access{strings.Clone(abs), by}) }
	fsys := hostfs.Trace(hostfs.OS(), note)
	read := func(abs string) error { _, err := hostfs.ReadString(fsys, abs); return err }
	reader := hostfs.NewReader(fsys).Clone()
	pick := func(from *hostfs.Reader, text string) error {
		_, err := from.Pick(at(subDir, phpFile), func(src []byte) bool { return strings.Contains(string(src), text) })
		return err
	}
	passing := func(path string) *hostfs.Reader {
		return hostfs.NewReader(hostfs.TraceSkims(hostfs.OS(), note, hostfs.Skims{Passed: func(abs string) bool { return abs == path }})).Clone()
	}
	summing := hostfs.NewReader(hostfs.TraceSkims(hostfs.OS(), note, hostfs.Skims{Made: func(abs string, sum uint64) { note(abs, hostfs.Access(sum)) }}))
	for _, c := range []struct {
		do   func() error
		want []access
		err  error
	}{
		{func() error { return read(at(subDir, phpFile)) }, []access{{at(subDir, phpFile), hostfs.Read}}, nil},
		{func() error { return read(at(missingFile)) }, []access{{at(missingFile), hostfs.Read}}, fs.ErrNotExist},
		{func() error { _, err := reader.Read(at(subDir, phpFile)); return err }, []access{{at(subDir, phpFile), hostfs.Read}}, nil},
		{func() error { return pick(reader, echoLine) }, []access{{at(subDir, phpFile), hostfs.Skim}}, nil},
		{func() error { reader.Took(at(subDir, phpFile)); return nil }, []access{{at(subDir, phpFile), hostfs.Read}}, nil},
		{func() error { reader.Made(at(subDir, phpFile), func() uint64 { return madeSum }); return nil }, []access{{at(subDir, phpFile), hostfs.Read}}, nil},
		{func() error { reader.Made(at(subDir, phpFile), func() uint64 { return 0 }); return nil }, nil, nil},
		{func() error { summing.Made(at(subDir, phpFile), func() uint64 { return madeSum }); return nil }, []access{{at(subDir, phpFile), madeSum}}, nil},
		{func() error { return pick(reader, otherLine) }, []access{{at(subDir, phpFile), hostfs.Skim}}, nil},
		{func() error { return pick(hostfs.NewReader(hostfs.Trace(fsys, note)), otherLine) }, []access{{at(subDir, phpFile), hostfs.Skim}, {at(subDir, phpFile), hostfs.Skim}}, nil},
		{func() error { return pick(passing(at(subDir, phpFile)), echoLine) }, []access{{at(subDir, phpFile), hostfs.Skim}}, nil},
		{func() error { return pick(passing(at(missingFile)), echoLine) }, []access{{at(subDir, phpFile), hostfs.Skim}}, nil},
		{func() error { _, err := fs.Stat(fsys, hostfs.Name(at(missingFile))); return err }, []access{{at(missingFile), hostfs.Look}}, fs.ErrNotExist},
		{func() error { _, err := fs.Lstat(fsys, hostfs.Name(at(subDir))); return err }, []access{{at(subDir), hostfs.Look}}, nil},
		{func() error { _, err := fs.ReadLink(fsys, hostfs.Name(at(linkName))); return err }, []access{{at(linkName), hostfs.Look}}, fs.ErrNotExist},
		{func() error { _, err := fs.ReadDir(fsys, hostfs.Name(at(subDir))); return err }, []access{{at(subDir), hostfs.List}}, nil},
		{func() error {
			return hostfs.Walk(fsys, dir, func(abs string, _ bool) bool { return abs != at(skippedDir) })
		}, []access{{dir, hostfs.List}, {at(subDir), hostfs.List}}, nil},
	} {
		asked = nil
		if err := c.do(); !errors.Is(err, c.err) {
			t.Error(err)
		}
		if !slices.Equal(asked, c.want) {
			t.Errorf(errAsked, asked, c.want)
		}
	}
}
