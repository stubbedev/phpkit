package codex_test

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	sourceSuffix       = " "
	scribble           = 'x'
	caseOtherSource    = "other source"
	caseOtherPath      = "other path"
	caseOtherVersion   = "other version"
	caseOtherMode      = "other mode"
	caseFlippedByte    = "flipped byte"
	caseTruncated      = "truncated"
	caseEmpty          = "empty"
	errDecodedDiffers  = "%s: decoded file differs:\n%s"
	errDecodeRejects   = "%s: %v, want %v"
	errPath            = "%s: %v"
	errSourceChanged   = "%s: the file changed with its source:\n%s"
	errEncodingDepends = "%s: the encoding changed after scanning other files"
)

func scanSources(tb testing.TB) map[string]string {
	tb.Helper()
	paths, err := filepath.Glob(filepath.Join(scanDir, sourceGlob))
	if err != nil || len(paths) == 0 {
		tb.Fatalf(errGlob, scanDir)
	}
	sources := map[string]string{}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		sources[path] = string(src)
	}
	return sources
}

func encode(tb testing.TB, f *codex.File, src string) []byte {
	tb.Helper()
	var buf bytes.Buffer
	if err := f.Encode(&buf, lexer.StampOf(src)); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

func TestEncodeRoundTrips(t *testing.T) {
	for path, src := range scanSources(t) {
		f := scan(t, path, src)
		decoded, err := codex.Decode(bytes.NewReader(encode(t, f, src)), path, lexer.StampOf(src), token.Latest, lexer.ModeFile)
		if err != nil {
			t.Fatalf(errPath, path, err)
		}
		got, want := describe(decoded, src), describe(f, src)
		if !slices.Equal(got, want) {
			t.Errorf(errDecodedDiffers, path, golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline)))
		}
		if again := encode(t, decoded, src); !bytes.Equal(again, encode(t, f, src)) {
			t.Errorf(errDecodedDiffers, path, again)
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	for path, src := range scanSources(t) {
		encoded := encode(t, scan(t, path, src), src)
		flipped := slices.Clone(encoded)
		flipped[len(flipped)-1] ^= 1
		for _, c := range []struct {
			name    string
			data    []byte
			path    string
			src     string
			version token.Version
			mode    lexer.Mode
			want    error
		}{
			{caseOtherSource, encoded, path, src + sourceSuffix, token.Latest, lexer.ModeFile, codex.ErrStale},
			{caseOtherPath, encoded, path + sourceSuffix, src, token.Latest, lexer.ModeFile, codex.ErrStale},
			{caseOtherVersion, encoded, path, src, token.PHP80, lexer.ModeFile, codex.ErrStale},
			{caseOtherMode, encoded, path, src, token.Latest, lexer.ModeFile + 1, codex.ErrStale},
			{caseFlippedByte, flipped, path, src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
			{caseTruncated, encoded[:len(encoded)-1], path, src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
			{caseEmpty, nil, path, src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
		} {
			if _, err := codex.Decode(bytes.NewReader(c.data), c.path, lexer.StampOf(c.src), c.version, c.mode); !errors.Is(err, c.want) {
				t.Errorf(errDecodeRejects, path+sourceSuffix+c.name, err, c.want)
			}
		}
	}
}

func TestScanKeepsNoPartOfTheSource(t *testing.T) {
	for path, src := range scanSources(t) {
		buf := []byte(src)
		f := scan(t, path, unsafe.String(unsafe.SliceData(buf), len(buf)))
		for i := range buf {
			buf[i] = scribble
		}
		if got, want := describe(f, src), describe(scan(t, path, src), src); !slices.Equal(got, want) {
			t.Errorf(errSourceChanged, path, golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline)))
		}
	}
}

func TestEncodeIndependentOfEarlierScans(t *testing.T) {
	sources := scanSources(t)
	paths := slices.Sorted(maps.Keys(sources))
	alone := map[string][]byte{}
	for _, path := range paths {
		alone[path] = encode(t, scan(t, path, sources[path]), sources[path])
	}
	for _, path := range paths {
		for _, other := range paths {
			scan(t, other, sources[other])
		}
		if got := encode(t, scan(t, path, sources[path]), sources[path]); !bytes.Equal(got, alone[path]) {
			t.Errorf(errEncodingDepends, path)
		}
	}
}
