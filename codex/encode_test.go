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

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/frozentest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	sourceSuffix         = " "
	scribble             = 'x'
	caseOtherSource      = "other source"
	caseOtherPath        = "other path"
	caseOtherVersion     = "other version"
	caseOtherMode        = "other mode"
	caseFlippedByte      = "flipped byte"
	caseTruncated        = "truncated"
	caseEmpty            = "empty"
	errDecodedDiffers    = "%s: decoded file differs:\n%s"
	decoderCopying       = "copying"
	decoderBorrowing     = "borrowing"
	borrowedAllocs       = 2
	errBorrowedAllocs    = "%s: decoding allocates %v times, want at most %d"
	errMisalignedDecoded = "%s: decoded from misaligned bytes"
	errDecodeRejects     = "%s: %v, want %v"
	errPath              = "%s: %v"
	errSourceChanged     = "%s: the file changed with its source:\n%s"
	errEncodingDepends   = "%s: the encoding changed after scanning other files"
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

type decoder func(tb testing.TB, data []byte, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) (*codex.File, error)

var decoders = map[string]decoder{
	decoderCopying: func(_ testing.TB, data []byte, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) (*codex.File, error) {
		return codex.Decode(bytes.NewReader(data), path, src, version, mode)
	},
	decoderBorrowing: func(tb testing.TB, data []byte, path string, src lexer.Stamp, version token.Version, mode lexer.Mode) (*codex.File, error) {
		return codex.DecodeBorrowed(frozentest.Copy(tb, data), path, src, version, mode)
	},
}

func eachDecoder(t *testing.T, test func(t *testing.T, decode decoder)) {
	for name, decode := range decoders {
		t.Run(name, func(t *testing.T) { test(t, decode) })
	}
}

func TestEncodeRoundTrips(t *testing.T) {
	eachDecoder(t, func(t *testing.T, decode decoder) {
		for path, src := range scanSources(t) {
			f := scan(t, path, src)
			decoded, err := decode(t, encode(t, f, src), path, lexer.StampOf(src), token.Latest, lexer.ModeFile)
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
	})
}

func TestDecodeTrustedRoundTrips(t *testing.T) {
	for path, src := range scanSources(t) {
		f := scan(t, path, src)
		head, body := encodeTrusted(t, f)
		head, body = frozentest.Copy(t, head), frozentest.Copy(t, body)
		decoded := new(codex.File)
		if err := decoded.DecodeTrusted(head, body, path, token.Latest, lexer.ModeFile); err != nil {
			t.Fatalf(errPath, path, err)
		}
		if got, want := describe(decoded, src), describe(f, src); !slices.Equal(got, want) {
			t.Errorf(errDecodedDiffers, path, golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline)))
		}
	}
}

func encodeTrusted(tb testing.TB, f *codex.File) (head, body []byte) {
	tb.Helper()
	var heads, bodies bytes.Buffer
	if err := errors.Join(f.EncodeHead(&heads), f.EncodeBody(&bodies)); err != nil {
		tb.Fatal(err)
	}
	if heads.Len() != codex.HeadSize || bodies.Len() != f.BodySize() {
		tb.Fatal(heads.Len(), bodies.Len())
	}
	return heads.Bytes(), bodies.Bytes()
}

func TestDecodeTrustedRejects(t *testing.T) {
	for path, src := range scanSources(t) {
		f := scan(t, path, src)
		head, body := encodeTrusted(t, f)
		stamped := encode(t, f, src)
		for _, c := range []struct {
			name    string
			head    []byte
			body    []byte
			path    string
			version token.Version
			mode    lexer.Mode
			want    error
		}{
			{caseOtherSource, stamped[:codex.HeadSize], body, path, token.Latest, lexer.ModeFile, codex.ErrStale},
			{caseOtherPath, head, body, path + sourceSuffix, token.Latest, lexer.ModeFile, codex.ErrStale},
			{caseOtherVersion, head, body, path, token.PHP80, lexer.ModeFile, codex.ErrStale},
			{caseOtherMode, head, body, path, token.Latest, lexer.ModeFile + 1, codex.ErrStale},
			{caseTruncated, head, body[:len(body)-1], path, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
			{caseEmpty, nil, nil, path, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
		} {
			if err := new(codex.File).DecodeTrusted(frozentest.Copy(t, c.head), frozentest.Copy(t, c.body), c.path, c.version, c.mode); !errors.Is(err, c.want) {
				t.Errorf(errDecodeRejects, c.name, err, c.want)
			}
		}
	}
}

func TestDecodeBorrowedNeedsAlignedBytes(t *testing.T) {
	for path, src := range scanSources(t) {
		data := frozentest.Copy(t, append([]byte{0}, encode(t, scan(t, path, src), src)...))
		if _, err := codex.DecodeBorrowed(data[1:], path, lexer.StampOf(src), token.Latest, lexer.ModeFile); err == nil {
			t.Errorf(errMisalignedDecoded, path)
		}
	}
}

func TestDecodeBorrowedAllocatesOnlyTheFile(t *testing.T) {
	for path, src := range scanSources(t) {
		data := frozentest.Copy(t, encode(t, scan(t, path, src), src))
		stamp := lexer.StampOf(src)
		if got := testing.AllocsPerRun(walkAllocRuns, func() {
			if _, err := codex.DecodeBorrowed(data, path, stamp, token.Latest, lexer.ModeFile); err != nil {
				t.Fatal(err)
			}
		}); got > borrowedAllocs {
			t.Errorf(errBorrowedAllocs, path, got, borrowedAllocs)
		}
	}
}

func TestDecodeRejects(t *testing.T) { eachDecoder(t, testDecodeRejects) }

func testDecodeRejects(t *testing.T, decode decoder) {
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
			if _, err := decode(t, c.data, c.path, lexer.StampOf(c.src), c.version, c.mode); !errors.Is(err, c.want) {
				t.Errorf(errDecodeRejects, path+sourceSuffix+c.name, err, c.want)
			}
		}
	}
}

func TestScanKeepsNoPartOfTheSource(t *testing.T) {
	for path, src := range scanSources(t) {
		buf := []byte(src)
		f := scan(t, path, memory.BorrowString(buf))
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
