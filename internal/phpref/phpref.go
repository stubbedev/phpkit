package phpref

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	tokenizersEnvVar = "PHP_TOKENIZERS"
	ciEnvVar         = "CI"
	defaultCommand   = "php"
	commandSeparator = ";"
	runCodeFlag      = "-r"
	iniFlag          = "-d"
	versionProbe     = `if (!function_exists("token_get_all")) exit(1); echo PHP_MAJOR_VERSION, ".", PHP_MINOR_VERSION;`
	fatalPrefix      = "fatal: "
	resultSeparator  = "\t"
	recordSeparator  = "\n"
	scriptFile       = "script.php"
	scriptMode       = 0o644
	autoloadFile     = "autoload.php"
	minCorpusFiles   = 100
	maxResultLine    = 1 << 30
	scriptPrologue   = "<?php\nregister_shutdown_function(function () use (&$path) { $e = error_get_last(); if ($e && $e['type'] === E_COMPILE_ERROR) { echo $path, \"" + resultSeparator + fatalPrefix + "\", str_replace(\"\\n\", ' ', $e['message']), \"\\n\"; } });\nwhile (($path = fgets(STDIN)) !== false) {\n    $path = rtrim($path, \"\\n\");\n    $length = (int) fgets(STDIN);\n    $source = $length > 0 ? stream_get_contents(STDIN, $length) : '';\n"
	scriptEpilogue   = "\n}\n"
	msgPoolSkip      = "sync.Pool drops items at random under -race"
	msgRaceSkip      = "compared with PHP in a run without -race"
	msgNoTokenizer   = "skipping %s: no PHP with the tokenizer extension: %v"
	msgCommandFailed = "%s: %v"
	msgOutsideRange  = "skipping %s: PHP %s is outside the lexer's %s to %s"
	msgNoPHP         = "no PHP %s to %s with the tokenizer extension (set " + tokenizersEnvVar + " to commands separated by '" + commandSeparator + "')"
	msgRunFailed     = "running PHP %s: %v at %s\n%s"
	corpusMissing    = "the corpus isn't installed: run composer install in testdata/corpus"
	corpusVendorDir  = "testdata/corpus/vendor"
	iniShortOpenTag  = "short_open_tag=0"
	iniMemoryLimit   = "memory_limit=-1"
	iniDisplayErrors = "display_errors=stderr"
)

var iniSettings = []string{iniShortOpenTag, iniMemoryLimit, iniDisplayErrors}

type PHP struct {
	Command []string
	Version token.Version
}

func SkipPooledAllocs(t *testing.T) {
	t.Helper()
	if raceDetector {
		t.Skip(msgPoolSkip)
	}
}

// Versions are the PHPs to compare with, from PHP_TOKENIZERS. Under the
// race detector it skips the test: the comparisons parse the whole corpus
// once per PHP on one goroutine each, which -race makes several times slower
// without anything to find, so CI runs them in a job of their own without it.
func Versions(t testing.TB) []PHP {
	t.Helper()
	if raceDetector {
		t.Skip(msgRaceSkip)
	}
	commands := os.Getenv(tokenizersEnvVar)
	if commands == token.TextNone {
		commands = defaultCommand
	}
	var refs []PHP
	for command := range strings.SplitSeq(commands, commandSeparator) {
		argv := strings.Fields(command)
		out, err := exec.Command(argv[0], append(argv[1:], runCodeFlag, versionProbe)...).Output()
		if err != nil {
			t.Logf(msgNoTokenizer, command, err)
			continue
		}
		version, err := token.ParseVersion(string(out))
		if errors.Is(err, token.ErrFutureVersion) {
			t.Logf(msgOutsideRange, command, out, token.PHP74, token.Latest)
			continue
		}
		if err != nil {
			t.Fatalf(msgCommandFailed, command, err)
		}
		if version.String() != string(out) {
			t.Logf(msgOutsideRange, command, out, token.PHP74, token.Latest)
			continue
		}
		refs = append(refs, PHP{argv, version})
	}
	if len(refs) == 0 {
		skipOutsideCI(t, fmt.Sprintf(msgNoPHP, token.PHP74, token.Latest))
	}
	return refs
}

func skipOutsideCI(t testing.TB, reason string) {
	t.Helper()
	if os.Getenv(ciEnvVar) != token.TextNone {
		t.Fatal(reason)
	}
	t.Skip(reason)
}

// Root is the directory of the repository.
func Root() string {
	_, here, _, _ := runtime.Caller(0)
	dir, err := filepath.Abs(filepath.Join(filepath.Dir(here), token.TextParentDir, token.TextParentDir))
	if err != nil {
		panic(err)
	}
	return dir
}

// VendorDir is the Composer vendor tree of testdata/corpus, the PHP sources
// the lexer and parser are compared with PHP and nikic/php-parser over.
func VendorDir() string { return filepath.Join(Root(), corpusVendorDir) }

func CorpusDir() string { return filepath.Dir(VendorDir()) }

func Autoload() string {
	return filepath.Join(VendorDir(), autoloadFile)
}

func Corpus(t testing.TB) []string {
	t.Helper()
	var files []string
	_ = filepath.WalkDir(VendorDir(), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
			files = append(files, path)
		}
		return nil
	})
	if len(files) < minCorpusFiles {
		skipOutsideCI(t, corpusMissing)
	}
	return files
}

func SkipWithoutCorpus(b *testing.B) {
	b.Helper()
	if _, err := os.Stat(Autoload()); err != nil {
		b.Skip(corpusMissing)
	}
}

func (php PHP) Run(t testing.TB, script string, sources map[string]string, args ...string) map[string]string {
	t.Helper()
	path := filepath.Join(t.TempDir(), scriptFile)
	if err := os.WriteFile(path, []byte(scriptPrologue+script+scriptEpilogue), scriptMode); err != nil {
		t.Fatal(err)
	}
	cmdArgs := append([]string{}, php.Command[1:]...)
	for _, setting := range iniSettings {
		cmdArgs = append(cmdArgs, iniFlag, setting)
	}
	cmdArgs = append(append(cmdArgs, path), args...)
	names := make([]string, 0, len(sources))
	for name := range sources {
		names = append(names, name)
	}
	sort.Strings(names)
	results := map[string]string{}
	for len(names) > 0 {
		cmd := exec.Command(php.Command[0], cmdArgs...)
		var input strings.Builder
		for _, name := range names {
			input.WriteString(name + recordSeparator + strconv.Itoa(len(sources[name])) + recordSeparator + sources[name])
		}
		cmd.Stdin = strings.NewReader(input.String())
		out, err := cmd.Output()
		fatal := token.TextNone
		scanner := bufio.NewScanner(strings.NewReader(string(out)))
		scanner.Buffer(nil, maxResultLine)
		for scanner.Scan() {
			name, result, _ := strings.Cut(scanner.Text(), resultSeparator)
			results[name] = result
			if strings.HasPrefix(result, fatalPrefix) {
				fatal = name
			}
		}
		if err == nil {
			break
		}
		names = slices.DeleteFunc(names, func(name string) bool {
			_, done := results[name]
			return done
		})
		if fatal == token.TextNone {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			t.Fatalf(msgRunFailed, php.Version, err, names[:min(len(names), 1)], exit.Stderr)
		}
	}
	return results
}

func ReadAll(t testing.TB, paths []string) map[string]string {
	t.Helper()
	sources := make(map[string]string, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sources[path] = string(data)
	}
	return sources
}
