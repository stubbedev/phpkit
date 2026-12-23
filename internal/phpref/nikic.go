package phpref

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	Skipped          = "skip"
	nikicMinVersion  = token.PHP84
	imageVersion     = token.PHP85
	containerCommand = "docker"
	nikicPrologue    = `    static $parser;
    if (!$parser) {
        if (!@include $argv[1]) { echo $path, "\t` + Skipped + `\n"; continue; }
        $parser = (new PhpParser\ParserFactory)->createForVersion(PhpParser\PhpVersion::fromString($argv[2]));
    }
    try { $stmts = $parser->parse($source); } catch (PhpParser\Error $e) { echo $path, "\t` + Skipped + `\n"; continue; }
    $lines = [];
`
	nikicEpilogue = `
    sort($lines);
    echo $path, "\t", base64_encode(implode("\n", $lines)), "\n";`
	imageEnvVar      = "PHPKIT_IN_IMAGE"
	sourceArchive    = "/usr/src/php.tar.xz"
	tarCommand       = "tar"
	tarExtract       = "-xJf"
	tarDirectory     = "-C"
	tarTopLevel      = "--strip-components=1"
	tarWildcards     = "--wildcards"
	errSource        = "unpacking %s from %s: %v\n%s"
	msgOutsideImage  = "needs PHP with every extension: run it with just test"
	msgNoLocalPHP    = "needs a local PHP %s or later to load the corpus"
	msgDecoding      = "decoding the result for %s: %v"
	spanFormat       = "%d-%d"
	nikicOnly        = "  nikic only: "
	oursOnly         = "  ours only:  "
	excerptSeparator = "  "
	shownPerSide     = 3
	excerptLength    = 70
	excerptEllipsis  = "…"
	excerptFormat    = "%q"
)

func NikicPHP(t testing.TB) PHP {
	t.Helper()
	return LocalPHP(t, nikicMinVersion)
}

// ImagePHP gives the PHP of the image that docker/Dockerfile builds, which has
// the extensions the builtin stubs describe.
func ImagePHP(t testing.TB) PHP {
	t.Helper()
	needsImage(t)
	return LocalPHP(t, imageVersion)
}

// SourceFiles unpacks the files of PHP's own source that match a pattern of tar
// and gives their directory.
func SourceFiles(t testing.TB, pattern string) string {
	t.Helper()
	needsImage(t)
	dir := t.TempDir()
	if out, err := exec.Command(tarCommand, tarExtract, sourceArchive, tarDirectory, dir, tarTopLevel, tarWildcards, pattern).CombinedOutput(); err != nil {
		t.Fatalf(errSource, pattern, sourceArchive, err, out)
	}
	return dir
}

func needsImage(t testing.TB) {
	t.Helper()
	if os.Getenv(imageEnvVar) == token.TextNone {
		t.Skip(msgOutsideImage)
	}
}

func LocalPHP(t testing.TB, minimum token.Version) PHP {
	t.Helper()
	var found *PHP
	for _, ref := range Versions(t) {
		if ref.Version >= minimum && !strings.Contains(ref.Command[0], containerCommand) {
			found = &ref
		}
	}
	if found == nil {
		t.Skipf(msgNoLocalPHP, minimum)
	}
	return *found
}

func (php PHP) RunNikic(t testing.TB, visit string, sources map[string]string, version token.Version) map[string]string {
	t.Helper()
	results := php.Run(t, nikicPrologue+visit+nikicEpilogue, sources, Autoload(), version.String())
	for path, encoded := range results {
		if encoded == Skipped {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf(msgDecoding, path, err)
		}
		results[path] = string(data)
	}
	return results
}

func NikicMisreads(src string, version token.Version) bool {
	return !token.Attribute.In(version) && strings.Contains(src, token.TextAttribute)
}

func LineDiff(src, got, want string) string {
	g, w := strings.Split(got, token.TextNewline), strings.Split(want, token.TextNewline)
	gs, ws := map[string]bool{}, map[string]bool{}
	for _, l := range g {
		gs[l] = true
	}
	for _, l := range w {
		ws[l] = true
	}
	var out []string
	for _, l := range w {
		if !gs[l] && len(out) < shownPerSide {
			out = append(out, nikicOnly+l+excerptSeparator+excerpt(src, l))
		}
	}
	for _, l := range g {
		if !ws[l] && len(out) < 2*shownPerSide {
			out = append(out, oursOnly+l+excerptSeparator+excerpt(src, l))
		}
	}
	return strings.Join(out, token.TextNewline)
}

func excerpt(src, line string) string {
	var start, end int
	if _, err := fmt.Sscanf(line, spanFormat, &start, &end); err != nil || end > len(src) || start > end {
		return token.TextNone
	}
	text := src[start:end]
	if len(text) > excerptLength {
		text = text[:excerptLength] + excerptEllipsis
	}
	return fmt.Sprintf(excerptFormat, text)
}
