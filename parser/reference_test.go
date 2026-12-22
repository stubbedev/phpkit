package parser

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	parseScript = `    try {
        token_get_all($source, TOKEN_PARSE);
        echo $path, "\tok\n";
    } catch (CompileError $e) {
        echo $path, "\t", $e->getLine(), ": ", str_replace("\n", " ", $e->getMessage()), "\n";
    }`
	lintScript = `    $lint = proc_open([PHP_BINARY, '-l'], [['pipe', 'r'], ['pipe', 'w'], ['pipe', 'w']], $pipes);
    fwrite($pipes[0], $source);
    fclose($pipes[0]);
    stream_get_contents($pipes[1]);
    stream_get_contents($pipes[2]);
    fclose($pipes[1]);
    fclose($pipes[2]);
    echo $path, "\t", proc_close($lint) === 0 ? "` + phpParsesClean + `" : "error", "\n";`
	phpParsesClean      = "ok"
	lineMessage         = "%d: %s"
	carriageReturn      = string(rune(token.CharCarriageReturn))
	mismatchShown       = 15
	errMismatch         = "%s\n    PHP: %s\n    us:  %s"
	errDisagreeWithPHP  = "%d of %d sources disagree with PHP %s on syntax errors, first: \n%s"
	errCompileDisagrees = "%q: PHP %s says %s, the parser disagrees"
)

func lineOf(src string, offset uint32) int {
	return strings.Count(src[:offset], token.TextNewline) + 1
}

func describe(src string, errs []ast.Error) string {
	if len(errs) == 0 {
		return phpParsesClean
	}
	return fmt.Sprintf(lineMessage, lineOf(src, errs[0].Start), errs[0].Message)
}

func compareWithPHP(t *testing.T, php phpref.PHP, sources map[string]string) {
	t.Helper()
	want := php.Run(t, parseScript, sources)
	var mismatches []string
	mismatch := func(name string, got []ast.Error) {
		mismatches = append(mismatches, fmt.Sprintf(errMismatch, name, want[name], describe(sources[name], got)))
	}
	rejected := map[string]string{}
	for name, src := range sources {
		switch got := mustParse(t, src, php.Version).Errors; {
		case want[name] != phpParsesClean && len(got) == 0:
			mismatch(name, got)
		case want[name] == phpParsesClean && len(got) > 0:
			rejected[name] = src
		}
	}
	for name, result := range php.Run(t, lintScript, rejected) {
		if result == phpParsesClean {
			mismatch(name, mustParse(t, sources[name], php.Version).Errors)
		}
	}
	sort.Strings(mismatches)
	if len(mismatches) > 0 {
		t.Errorf(errDisagreeWithPHP, len(mismatches), len(sources), php.Version, strings.Join(mismatches[:min(mismatchShown, len(mismatches))], token.TextNewline))
	}
}

// The corpus comparisons are the package's slowest tests, each version a PHP
// process and a parse of the whole corpus, so they run in parallel with each
// other and with TestOperatorTreesMatchPHPParser.
func TestParserAgreesWithPHPOnTheCorpus(t *testing.T) {
	t.Parallel()
	refs := phpref.Versions(t)
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	for _, php := range refs {
		t.Run(php.Version.String(), func(t *testing.T) {
			t.Parallel()
			compareWithPHP(t, php, sources)
		})
	}
}

func TestCompileErrorsAgreeWithPHP(t *testing.T) {
	sources := map[string]string{}
	for file, fields := range map[string]int{compileErrorCases: 3, lexicalErrorCases: 4, versionedSyntaxCases: 2, removedSyntaxCases: 3} {
		for i, c := range casefile.Fixed(t, file, fields) {
			sources[file+strconv.Itoa(i)] = c[0]
		}
	}
	for _, php := range phpref.Versions(t) {
		for name, result := range php.Run(t, lintScript, sources) {
			src := sources[name]
			if (result == phpParsesClean) != (len(mustParse(t, src, php.Version).Errors) == 0) {
				t.Errorf(errCompileDisagrees, src, php.Version, result)
			}
		}
	}
}
