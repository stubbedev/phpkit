package lexer

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	errorCaseFile      = "errors.txt"
	errorCaseFields    = 4
	modeNameFile       = "file"
	modeNameCode       = "code"
	errorSeparator     = "; "
	offsetSeparator    = "-"
	parsesScript       = `    try { @token_get_all($source, TOKEN_PARSE); echo $path, "\t` + parsedResult + `\n"; } catch (Error $e) { echo $path, "\t", get_class($e), "\n"; }`
	parsedResult       = "parsed"
	truncationsPer     = 12
	truncatedFiles     = 150
	pastNestingLimit   = maxNesting + 1
	interpolatedSource = `<?php $a = "x {$b["y $c"]} $d[0]"; __halt_compiler();`
	unterminatedSource = `<?php "a $b`

	errCaseVersion = "%q: %v"
	errCaseMode    = "%q: unknown mode %q"
	errErrors      = "%s in mode %d %q:\n got %q\nwant %q"
	errOffsets     = "%q: error %+v is outside the source or before %+v"
	errSyntaxOnly  = "%q: errors %v, without whitespace tokens %v"
	errParses      = "PHP parses %q, got %s"
	errValidAllocs = "reading a valid source for errors allocates %v times"
	errNesting     = "past the nesting limit got %v, want one error of kind %d at [%d,%d)"
	errKeepsErrors = "AppendErrors keeps the errors already in dst: %v"
)

type errorCase struct {
	src     string
	want    string
	version token.Version
	mode    Mode
}

func errorCases(tb testing.TB) []errorCase {
	tb.Helper()
	modes := map[string]Mode{modeNameFile: ModeFile, modeNameCode: ModeCode}
	var cases []errorCase
	for _, fields := range casefile.Fixed(tb, errorCaseFile, errorCaseFields) {
		version, err := token.ParseVersion(fields[0])
		if err != nil {
			tb.Fatalf(errCaseVersion, fields, err)
		}
		mode, ok := modes[fields[1]]
		if !ok {
			tb.Fatalf(errCaseMode, fields, fields[1])
		}
		cases = append(cases, errorCase{src: fields[2], want: fields[3], version: version, mode: mode})
	}
	return cases
}

func (c errorCase) tokens() []Token {
	if c.mode == ModeCode {
		return LexCode(c.src, c.version)
	}
	return Lex(c.src, c.version)
}

func showErrors(errs []Error) string {
	shown := make([]string, len(errs))
	for i, e := range errs {
		shown[i] = strconv.Itoa(int(e.Start)) + offsetSeparator + strconv.Itoa(int(e.End)) + space + e.Kind.Message()
	}
	return strings.Join(shown, errorSeparator)
}

func checkErrors(t *testing.T, src string, tokens []Token, version token.Version) []Error {
	t.Helper()
	errs := AppendErrors(nil, src, tokens, version)
	before := Error{}
	for _, e := range errs {
		if e.Start < before.Start || e.End < e.Start || int(e.End) > len(src) {
			t.Fatalf(errOffsets, src, e, before)
		}
		before = e
	}
	if syntax := AppendErrors(nil, src, withoutWhitespace(slices.Clone(tokens)), version); !slices.Equal(errs, syntax) {
		t.Fatalf(errSyntaxOnly, src, errs, syntax)
	}
	return errs
}

func TestErrors(t *testing.T) {
	for _, c := range errorCases(t) {
		if got := showErrors(checkErrors(t, c.src, c.tokens(), c.version)); got != c.want {
			t.Errorf(errErrors, c.version, c.mode, c.src, got, c.want)
		}
	}
}

func TestPHPRejectsEverySourceWithErrors(t *testing.T) {
	for _, php := range phpref.Versions(t) {
		t.Run(php.Version.String(), func(t *testing.T) {
			sources := phpref.ReadAll(t, phpref.Corpus(t))
			paths := slices.Sorted(maps.Keys(sources))
			for i := 0; i < len(paths); i += max(len(paths)/truncatedFiles, 1) {
				src := sources[paths[i]]
				for n := 1; n < truncationsPer; n++ {
					sources[paths[i]+offsetSeparator+strconv.Itoa(n)] = src[:len(src)*n/truncationsPer]
				}
			}
			for i, src := range snippetsAnd(t, snippetCases, malformedSnippetCases, versionSnippetCases, triviaSnippetCases) {
				sources[sourceNamePrefix+strconv.Itoa(i)] = src
			}
			for i, c := range errorCases(t) {
				if c.mode == ModeFile {
					sources[errorCaseFile+strconv.Itoa(i)] = c.src
				}
			}
			rejected := map[string]string{}
			errs := map[string][]Error{}
			for name, src := range sources {
				if found := checkErrors(t, src, Lex(src, php.Version), php.Version); len(found) > 0 {
					rejected[name], errs[name] = src, found
				}
			}
			for name, result := range php.Run(t, parsesScript, rejected) {
				if result == parsedResult {
					t.Errorf(errParses, rejected[name], showErrors(errs[name]))
				}
			}
		})
	}
}

func TestInterpolationNestedTooDeepIsTheLastError(t *testing.T) {
	open := openTagAndSpace + strings.Repeat(nestedInterpolation, pastNestingLimit)
	start := uint32(len(open) - len(nestedInterpolation) + len(interpolationOpen))
	for _, src := range []string{open, open[:start+1], open + open} {
		want := []Error{{Start: start, End: uint32(len(src)), Kind: InterpolationTooDeep}}
		if got := AppendErrors(nil, src, Lex(src, token.Latest), token.Latest); !slices.Equal(got, want) {
			t.Errorf(errNesting, got, want[0].Kind, want[0].Start, want[0].End)
		}
	}
}

func TestValidSourcesAllocateNothingForErrors(t *testing.T) {
	tokens := Lex(interpolatedSource, token.Latest)
	if got := testing.AllocsPerRun(allocRuns, func() { AppendErrors(nil, interpolatedSource, tokens, token.Latest) }); got != 0 {
		t.Errorf(errValidAllocs, got)
	}
}

func TestAppendErrorsKeepsDst(t *testing.T) {
	kept := Error{Start: uint32(len(keptSrc)), End: uint32(len(keptSrc)), Kind: InvalidCharacter}
	got := AppendErrors([]Error{kept}, unterminatedSource, Lex(unterminatedSource, token.Latest), token.Latest)
	if len(got) != 2 || got[0] != kept || got[1].Kind != UnterminatedString {
		t.Errorf(errKeepsErrors, got)
	}
}
