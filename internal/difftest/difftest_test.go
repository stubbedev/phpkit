package difftest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/difftest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	reportEnvVar    = "PHPSTAN_REPORT"
	sampleDir       = "testdata/sample"
	sampleReport    = "testdata/sample.json"
	sampleGolden    = "testdata/sample.txt"
	pathsFile       = "testdata/paths.txt"
	thresholdsFile  = "testdata/thresholds.txt"
	thresholdMargin = 0.02
	listLimit       = 1000
	sectionBreak    = "\n"
	msgNoReport     = "no PHPStan report to compare with (set " + reportEnvVar + " to the JSON PHPStan writes over the paths in " + pathsFile + ")"
	msgMetrics      = "the analyzer against PHPStan:\n%s"
	msgUnexpected   = "%d issues PHPStan does not report, the first %d:\n%s"
	msgMissed       = "%d issues PHPStan reports that the analyzer does not, the first %d:\n%s"
	msgUnmapped     = "PHPStan identifiers with no analyzer code:\n%s"
	errOutside      = "%s is outside the corpus %s"
	phpstanPHP      = token.PHP84
)

func TestSample(t *testing.T) {
	cb, files := codextest.Load(t, sampleDir)
	findings := readReport(t, sampleReport)
	issues := difftest.Analyze(analyzer.New(cb, analysedOnly(t, files)), files)
	for i := range issues {
		issues[i].Path = filepath.ToSlash(issues[i].Path)
	}
	result := difftest.Compare(issues, findings)
	got := difftest.FormatMetrics(result.Metrics()) + sectionBreak +
		difftest.FormatIssues(result.Unexpected, listLimit) + sectionBreak +
		difftest.FormatFindings(result.Missed, listLimit) + sectionBreak +
		difftest.FormatUnmapped(result.Unmapped)
	golden.Check(t, sampleGolden, got)
	metrics := result.Metrics()
	thresholds, err := difftest.ParseThresholds(difftest.FormatThresholds(metrics, thresholdMargin, nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := thresholds.Check(metrics); err != nil {
		t.Error(err)
	}
}

func TestThresholdsFollowTheMapping(t *testing.T) {
	thresholds, err := difftest.ParseThresholds(readFile(t, thresholdsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := thresholds.Check(difftest.Compare(nil, nil).Metrics()); err != nil {
		t.Error(err)
	}
}

func TestPHPStan(t *testing.T) {
	report := os.Getenv(reportEnvVar)
	if report == token.TextNone {
		t.Skip(msgNoReport)
	}
	root := phpref.CorpusDir()
	findings := readReport(t, report)
	for i := range findings {
		findings[i].Path = relative(t, root, findings[i].Path)
	}
	cb, files := codextest.Composer(t, root).Load(t, phpstanPHP, strings.Fields(readFile(t, pathsFile)))
	issues := difftest.Analyze(analyzer.New(cb, analysedOnly(t, files)), files)
	for i := range issues {
		issues[i].Path = relative(t, root, issues[i].Path)
	}
	result := difftest.Compare(issues, findings)
	metrics := result.Metrics()
	t.Logf(msgMetrics, difftest.FormatMetrics(metrics))
	t.Logf(msgUnexpected, len(result.Unexpected), min(listLimit, len(result.Unexpected)), difftest.FormatIssues(result.Unexpected, listLimit))
	t.Logf(msgMissed, len(result.Missed), min(listLimit, len(result.Missed)), difftest.FormatFindings(result.Missed, listLimit))
	t.Logf(msgUnmapped, difftest.FormatUnmapped(result.Unmapped))
	thresholds, err := difftest.ParseThresholds(readFile(t, thresholdsFile))
	if err != nil {
		t.Fatal(err)
	}
	if golden.Updating() {
		golden.Check(t, thresholdsFile, difftest.FormatThresholds(metrics, thresholdMargin, thresholds))
		return
	}
	if err := thresholds.Check(metrics); err != nil {
		t.Error(err)
	}
}

func analysedOnly(t *testing.T, files []codextest.File) analyzer.Config {
	t.Helper()
	analysed := make(map[string]bool, len(files))
	for _, f := range files {
		abs, err := filepath.Abs(f.Path)
		if err != nil {
			t.Fatal(err)
		}
		analysed[abs] = true
	}
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Analysed = func(path string) bool { return analysed[path] }
	return cfg
}

func relative(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatalf(errOutside, path, root)
	}
	return rel
}

func readReport(t *testing.T, path string) []difftest.Finding {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	findings, err := difftest.ParseReport(f)
	if err != nil {
		t.Fatal(err)
	}
	return findings
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
