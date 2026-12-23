package soundness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	silentGolden       = "testdata/silenterrors.txt"
	unrelatedPath      = "testdata/unrelatedcodes.txt"
	engineTests        = "*.phpt"
	engineTestName     = "test.php"
	sectionPattern     = `(?m)^--([A-Z_]+)--\r?\n`
	sectionFile        = "FILE"
	sectionExpect      = "EXPECT"
	sectionExpectf     = "EXPECTF"
	sectionExpectRegex = "EXPECTREGEX"
	compileError       = `(?:Fatal|Parse) error: (.*)`
	errorUncaught      = "Uncaught"
	errorMemory        = "Allowed memory"
	errorLimit         = "Maximum"
	messageEnd         = " in %s"
	inheritanceError   = `^(?:Could not (?:check|find)|Type of|Declaration of)`
	silentLine         = "%s\t%s\n"
	logSilent          = "%d of the %d compile errors in PHP's own tests are not reported"
	errNoCompileErrors = "found no compile errors in PHP's own tests"
)

var (
	sectionHeader  = regexp.MustCompile(sectionPattern)
	expectedError  = regexp.MustCompile(compileError)
	inherited      = regexp.MustCompile(inheritanceError)
	expectSections = [...]string{sectionExpectf, sectionExpect, sectionExpectRegex}
	// runTimeErrors start the fatal errors that depend on what a script does.
	runTimeErrors = [...]string{errorUncaught, errorMemory, errorLimit}
)

// TestCompileErrorsAreReported lists the fatal errors PHP's own tests expect that
// neither the parser nor the analyzer reports. The codes in unrelatedcodes.txt say
// nothing about whether PHP compiles a file, so they count as no report. A class
// that does not exist is one of them, but it is what keeps PHP from comparing a
// member with the one it overrides and from using a trait.
func TestCompileErrorsAreReported(t *testing.T) {
	version := phpref.ImagePHP(t).Version
	root := phpref.SourceFiles(t, engineTests)
	unrelated := map[string]bool{}
	for _, code := range words(t, unrelatedPath) {
		unrelated[code] = true
	}
	var silent strings.Builder
	found, missed := 0, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src, message := compileErrorOf(string(text))
		if message == token.TextNone {
			return nil
		}
		found++
		if !reported(t, version, src, func(code analyzer.Code) bool {
			return !unrelated[code.String()] || code == analyzer.NonExistentClass && inherited.MatchString(message)
		}) {
			missed++
			fmt.Fprintf(&silent, silentLine, codextest.Rel(t, root, path), message)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal(errNoCompileErrors)
	}
	t.Logf(logSilent, missed, found)
	golden.Check(t, silentGolden, silent.String())
}

func compileErrorOf(test string) (src, message string) {
	sections := map[string]string{}
	headers := sectionHeader.FindAllStringSubmatchIndex(test, -1)
	for i, h := range headers {
		end := len(test)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		sections[test[h[2]:h[3]]] = test[h[1]:end]
	}
	for _, name := range expectSections {
		for _, m := range expectedError.FindAllStringSubmatch(sections[name], -1) {
			if !hasAnyPrefix(m[1], runTimeErrors[:]) {
				message, _, _ = strings.Cut(m[1], messageEnd)
				return sections[sectionFile], strings.TrimSpace(message)
			}
		}
	}
	return token.TextNone, token.TextNone
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func reported(t *testing.T, version token.Version, src string, counts func(analyzer.Code) bool) bool {
	t.Helper()
	b := codextest.NewBuilder(t, nil, version)
	f := b.Add(engineTestName, src)
	if len(f.Tree.Errors) > 0 {
		return true
	}
	for _, issue := range analyzer.New(b.Codebase, analyzer.Configure(analyzer.DefaultLevel)).Inspect(f.Input(), types.NewArena()).Issues() {
		if counts(issue.Code) {
			return true
		}
	}
	return false
}
