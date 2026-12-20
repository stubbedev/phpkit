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
	reportsEnvVar   = "DIFFTEST_REPORTS"
	sampleDir       = "testdata/sample"
	sampleReport    = "testdata/sample.json"
	sampleGolden    = "testdata/sample.txt"
	pathsFile       = "testdata/paths.txt"
	runsFile        = "testdata/runs.txt"
	thresholdsDir   = "testdata/thresholds"
	thresholdsGlob  = "*.txt"
	thresholdsExt   = ".txt"
	reportExt       = ".json"
	repoRoot        = "../.."
	thresholdMargin = 0.02
	listLimit       = 1000
	sectionBreak    = "\n"
	msgNoReport     = "no reports to compare with (set " + reportsEnvVar + " to the directory reports.sh writes, one <run>" + reportExt + " per run in " + runsFile + ")"
	msgMetrics      = "the analyzer against %s:\n%s"
	msgUnexpected   = "%d issues %s does not report, the first %d:\n%s"
	msgMissed       = "%d issues %s reports that the analyzer does not, the first %d:\n%s"
	msgUnmapped     = "%s identifiers with no analyzer code:\n%s"
	errOutside      = "%s is outside the corpus %s"
	errStaleFile    = "%s belongs to no run in %s"
	corpusPHP       = token.PHP84
)

func TestSample(t *testing.T) {
	cb, files := codextest.Load(t, sampleDir)
	findings := readReport(t, difftest.PHPStan, sampleReport)
	issues := difftest.Analyze(analyzer.New(cb, configure(analyzer.DefaultLevel, analysed(t, files))), files)
	for i := range issues {
		issues[i].Path = filepath.ToSlash(issues[i].Path)
	}
	result := difftest.PHPStan.Compare(issues, findings)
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

func TestRuns(t *testing.T) {
	runs := readRuns(t)
	thresholdFiles := map[string]bool{}
	for _, run := range runs {
		thresholdFiles[thresholdsFile(run)] = true
		t.Run(run.Name, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(repoRoot, run.Config)); err != nil {
				t.Error(err)
			}
			if err := readThresholds(t, run).Check(run.Tool.Compare(nil, nil).Metrics()); err != nil {
				t.Error(err)
			}
		})
	}
	present, err := filepath.Glob(filepath.Join(thresholdsDir, thresholdsGlob))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range present {
		if !thresholdFiles[path] {
			t.Errorf(errStaleFile, path, runsFile)
		}
	}
}

func TestReports(t *testing.T) {
	reports := os.Getenv(reportsEnvVar)
	if reports == token.TextNone {
		t.Skip(msgNoReport)
	}
	root := phpref.CorpusDir()
	cb, files := codextest.Composer(t, root).Load(t, corpusPHP, strings.Fields(readFile(t, pathsFile)))
	isAnalysed := analysed(t, files)
	for _, run := range readRuns(t) {
		t.Run(run.Name, func(t *testing.T) {
			findings := compared(t, root, isAnalysed, readReport(t, run.Tool, filepath.Join(reports, run.Name+reportExt)))
			issues := difftest.Analyze(analyzer.New(cb, configure(run.Level, isAnalysed)), files)
			for i := range issues {
				issues[i].Path = relative(t, root, issues[i].Path)
			}
			result := run.Tool.Compare(issues, findings)
			metrics := result.Metrics()
			t.Logf(msgMetrics, run.Tool, difftest.FormatMetrics(metrics))
			t.Logf(msgUnexpected, len(result.Unexpected), run.Tool, min(listLimit, len(result.Unexpected)), difftest.FormatIssues(result.Unexpected, listLimit))
			t.Logf(msgMissed, len(result.Missed), run.Tool, min(listLimit, len(result.Missed)), difftest.FormatFindings(result.Missed, listLimit))
			t.Logf(msgUnmapped, run.Tool, difftest.FormatUnmapped(result.Unmapped))
			thresholds := readThresholds(t, run)
			if golden.Updating() {
				golden.Check(t, thresholdsFile(run), difftest.FormatThresholds(metrics, thresholdMargin, thresholds))
				return
			}
			if err := thresholds.Check(metrics); err != nil {
				t.Error(err)
			}
		})
	}
}

func analysed(t *testing.T, files []codextest.File) func(path string) bool {
	t.Helper()
	paths := make(map[string]bool, len(files))
	for _, f := range files {
		abs, err := filepath.Abs(f.Path)
		if err != nil {
			t.Fatal(err)
		}
		paths[abs] = true
	}
	return func(path string) bool { return paths[path] }
}

func configure(level analyzer.Level, analysed func(path string) bool) analyzer.Config {
	cfg := analyzer.Configure(level)
	cfg.Analysed = analysed
	return cfg
}

func readRuns(t *testing.T) []difftest.Run {
	t.Helper()
	runs, err := difftest.ParseRuns(readFile(t, runsFile))
	if err != nil {
		t.Fatal(err)
	}
	return runs
}

func thresholdsFile(run difftest.Run) string {
	return filepath.Join(thresholdsDir, run.Name+thresholdsExt)
}

func readThresholds(t *testing.T, run difftest.Run) difftest.Thresholds {
	t.Helper()
	thresholds, err := difftest.ParseThresholds(readFile(t, thresholdsFile(run)))
	if err != nil {
		t.Fatal(err)
	}
	return thresholds
}

func relative(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatalf(errOutside, path, root)
	}
	return rel
}

func compared(t *testing.T, root string, isAnalysed func(path string) bool, findings []difftest.Finding) []difftest.Finding {
	t.Helper()
	kept := findings[:0]
	for _, f := range findings {
		if !isAnalysed(f.Path) {
			continue
		}
		f.Path = relative(t, root, f.Path)
		kept = append(kept, f)
	}
	return kept
}

func readReport(t *testing.T, tool difftest.Tool, path string) []difftest.Finding {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	findings, err := tool.ParseReport(f)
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
