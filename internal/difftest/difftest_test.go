package difftest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/difftest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
)

const (
	reportsEnvVar          = "DIFFTEST_REPORTS"
	inferEnvVar            = "DIFFTEST_INFER"
	sampleDir              = "testdata/sample"
	sampleReport           = "testdata/sample.json"
	sampleGolden           = "testdata/sample.txt"
	documentedDir          = "testdata/documented"
	documentedReport       = "testdata/documented.json"
	documentedGolden       = "testdata/documented.txt"
	pathsFile              = "testdata/paths.txt"
	runsFile               = "testdata/runs.txt"
	confirmationsFile      = "testdata/confirmations.txt"
	verifiedFile           = "testdata/verified.txt"
	verifiedDir            = "testdata/verified"
	refutedFile            = "testdata/refuted.txt"
	refutedDir             = "testdata/refuted"
	refutedHolds           = "true"
	refutedScript          = `require_once $argv[1]; echo $path . "\t" . var_export(eval(substr($source, strlen("` + token.TextOpenTag + `"))), true) . "\n";`
	thresholdsDir          = "testdata/thresholds"
	thresholdsGlob         = "*.txt"
	thresholdsExt          = ".txt"
	reportExt              = ".json"
	repoRoot               = "../.."
	thresholdMargin        = 0.02
	listLimit              = 1000
	sectionBreak           = "\n"
	msgNoReport            = "no reports to compare with (set " + reportsEnvVar + " to the directory reports.sh writes, one <run>" + reportExt + " per run in " + runsFile + ")"
	msgMetrics             = "the analyzer against %s:\n%s"
	msgUnexpected          = "%d issues %s does not report, the first %d:\n%s"
	msgMissed              = "%d issues %s reports that the analyzer does not, the first %d:\n%s"
	msgUnmapped            = "%s identifiers with no analyzer code:\n%s"
	errOutside             = "%s is outside the corpus %s"
	errStaleFile           = "%s belongs to no run in %s"
	errConfirmedUnexpected = "confirmed by the own report, the unexpected issues are\n%s\nwant\n%s"
	errConfirmedRecall     = "recall %s counts %d confirming findings"
	errUnused              = "%s:%d %s is verified for run %s, but the analyzer does not report it there"
	errNoRun               = "%s:%d %s is verified for run %s, which is not in %s"
	errNotReproduced       = "%s does not reproduce %s at level %d of run %s"
	errNotFound            = "%s:%d %s is refuted by %s, but no run of %s reports it"
	errNotRefuted          = "%s gives %s in PHP %s, so it does not refute %s:%d %s"
	corpusPHP              = token.PHP84
	includePrefix          = "- "
	bleedingEdgeInclude    = "conf/bleedingEdge.neon"
	strictRulesInclude     = "phpstan-strict-rules/rules.neon"
)

type sample struct {
	tool                difftest.Tool
	dir, report, golden string
}

var samples = [...]sample{
	{difftest.PHPStan, sampleDir, sampleReport, sampleGolden},
	{difftest.Psalm, documentedDir, documentedReport, documentedGolden},
}

func (s sample) compare(t *testing.T) difftest.Result {
	t.Helper()
	cb, files := codextest.Load(t, s.dir)
	findings := readReport(t, s.tool, s.report)
	difftest.ShareInTraits(findings, traitBodies(cb, files, filepath.ToSlash))
	return s.tool.Compare(s.issues(t, cb, files), findings, nil, nil)
}

func traitBodies(cb *codex.Codebase, files []codextest.File, named func(path string) string) []difftest.TraitBody {
	bodies := difftest.TraitBodies(cb, files)
	for i := range bodies {
		bodies[i].Path = named(bodies[i].Path)
	}
	return bodies
}

func (s sample) issues(t *testing.T, cb *codex.Codebase, files []codextest.File) []difftest.Issue {
	t.Helper()
	cfg := configure(t, analyzer.DefaultLevel, files)
	cfg.Pragmas = s.tool.Pragmas()
	issues := difftest.Analyze(cb, cfg, files)
	for i := range issues {
		issues[i].Path = filepath.ToSlash(issues[i].Path)
	}
	return issues
}

func TestSample(t *testing.T) {
	for _, s := range samples {
		t.Run(s.tool.String(), func(t *testing.T) {
			result := s.compare(t)
			got := difftest.FormatMetrics(result.Metrics()) + sectionBreak +
				difftest.FormatIssues(result.Unexpected, listLimit) + sectionBreak +
				difftest.FormatFindings(result.Missed, listLimit) + sectionBreak +
				difftest.FormatUnmapped(result.Unmapped)
			golden.Check(t, s.golden, got)
			metrics := result.Metrics()
			thresholds, err := difftest.ParseThresholds(difftest.FormatThresholds(metrics, thresholdMargin, nil))
			if err != nil {
				t.Fatal(err)
			}
			if err := thresholds.Check(metrics); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestConfirmed(t *testing.T) {
	cb, files := codextest.Load(t, sampleDir)
	issues, findings := samples[0].issues(t, cb, files), readReport(t, difftest.PHPStan, sampleReport)
	own := difftest.PHPStan.Compare(issues, findings, nil, nil)
	confirmed := difftest.PHPStan.Compare(issues, nil, nil, []difftest.Reference{{Tool: difftest.PHPStan, Findings: findings}})
	if got, want := difftest.FormatIssues(confirmed.Unexpected, listLimit), difftest.FormatIssues(own.Unexpected, listLimit); got != want {
		t.Errorf(errConfirmedUnexpected, got, want)
	}
	for _, m := range confirmed.Metrics() {
		if m.Key.Kind == difftest.Recall && m.Ratio.Total != 0 {
			t.Errorf(errConfirmedRecall, m.Key.Name, m.Ratio.Total)
		}
	}
}

func TestRuns(t *testing.T) {
	runs := readRuns(t)
	readConfirmations(t, runs)
	thresholdFiles := map[string]bool{}
	for _, run := range runs {
		thresholdFiles[thresholdsFile(run)] = true
		t.Run(run.Name, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(repoRoot, run.Config)); err != nil {
				t.Error(err)
			}
			if err := readThresholds(t, run).Check(run.Tool.Compare(nil, nil, nil, nil).Metrics()); err != nil {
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

// The thresholds are of what is found without inference. With inferEnvVar set the test tells
// only what inference finds and leaves out beside the tools.
func TestReports(t *testing.T) {
	reports := os.Getenv(reportsEnvVar)
	if reports == token.TextNone {
		t.Skip(msgNoReport)
	}
	root := phpref.CorpusDir()
	cb, files := codextest.Composer(t, root).Load(t, corpusPHP, strings.Fields(readFile(t, pathsFile)))
	isAnalysed, infers := analysed(t, files), os.Getenv(inferEnvVar) != token.TextNone
	verified, refuted := readVerified(t), readRefuted(t)
	runs := readRuns(t)
	bodies := traitBodies(cb, files, func(path string) string { return relative(t, root, path) })
	confirmers := readConfirmations(t, runs)
	findings := make(map[string][]difftest.Finding, len(runs))
	for _, run := range runs {
		findings[run.Name] = compared(t, root, isAnalysed, readReport(t, run.Tool, filepath.Join(reports, run.Name+reportExt)))
		difftest.ShareInTraits(findings[run.Name], bodies)
	}
	for _, r := range refuted {
		reports := func(run difftest.Run) bool { return run.Tool.String() == r.Tool && r.ReportedIn(findings[run.Name]) }
		if !slices.ContainsFunc(runs, reports) {
			t.Errorf(errNotFound, r.Path, r.Line, r.Identifier, r.Proof, r.Tool)
		}
	}
	for _, run := range runs {
		t.Run(run.Name, func(t *testing.T) {
			confirming := make([]difftest.Reference, len(confirmers[run.Name]))
			for i, by := range confirmers[run.Name] {
				confirming[i] = difftest.Reference{Tool: by.Tool, Findings: findings[by.Name]}
			}
			cfg := configureRun(t, run, files)
			if infers {
				cfg.Features |= analyzer.FeatureInferUndeclared
				cfg.Load = loadedAsBySession(cfg.Load, isAnalysed)
			}
			issues := difftest.Analyze(cb, cfg, files)
			for i := range issues {
				issues[i].Path = relative(t, root, issues[i].Path)
			}
			theirs := run.Tool.WithoutRefuted(findings[run.Name], refuted)
			result := run.Tool.Compare(issues, theirs, verifiedFor(verified, run), confirming)
			for _, v := range result.Unused {
				t.Errorf(errUnused, v.Path, v.Line, v.Code, v.Run)
			}
			metrics := result.Metrics()
			t.Logf(msgMetrics, run.Tool, difftest.FormatMetrics(metrics))
			t.Logf(msgUnexpected, len(result.Unexpected), run.Tool, min(listLimit, len(result.Unexpected)), difftest.FormatIssues(result.Unexpected, listLimit))
			t.Logf(msgMissed, len(result.Missed), run.Tool, min(listLimit, len(result.Missed)), difftest.FormatFindings(result.Missed, listLimit))
			t.Logf(msgUnmapped, run.Tool, difftest.FormatUnmapped(result.Unmapped))
			if infers {
				return
			}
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

// loadedAsBySession keeps the bodies of files that are not analysed from inference.
func loadedAsBySession(load func(path string) analyzer.Input, isAnalysed func(path string) bool) func(path string) analyzer.Input {
	return func(path string) analyzer.Input {
		if !isAnalysed(path) {
			return analyzer.Input{}
		}
		return load(path)
	}
}

func TestVerified(t *testing.T) {
	verified := readVerified(t)
	if len(verified) == 0 {
		return
	}
	runs := readRuns(t)
	cb, files := codextest.Load(t, verifiedDir)
	for _, v := range verified {
		i := slices.IndexFunc(runs, func(run difftest.Run) bool { return run.Name == v.Run })
		if i < 0 {
			t.Errorf(errNoRun, v.Path, v.Line, v.Code, v.Run, runsFile)
			continue
		}
		repro := filepath.Join(verifiedDir, v.Repro)
		issues := difftest.Analyze(cb, configureRun(t, runs[i], files), files)
		if !slices.ContainsFunc(issues, func(issue difftest.Issue) bool { return issue.Path == repro && issue.Code == v.Code }) {
			t.Errorf(errNotReproduced, repro, v.Code, runs[i].Level, v.Run)
		}
	}
}

func TestRefuted(t *testing.T) {
	refuted := readRefuted(t)
	php := phpref.LocalPHP(t, corpusPHP)
	proofs := map[string]string{}
	for _, r := range refuted {
		proofs[r.Proof] = readFile(t, filepath.Join(refutedDir, r.Proof))
	}
	results := php.Run(t, refutedScript, proofs, phpref.Autoload())
	for _, r := range refuted {
		if got := results[r.Proof]; got != refutedHolds {
			t.Errorf(errNotRefuted, r.Proof, got, php.Version, r.Path, r.Line, r.Identifier)
		}
	}
}

func readRefuted(t *testing.T) []difftest.Refuted {
	t.Helper()
	refuted, err := difftest.ParseRefuted(readFile(t, refutedFile))
	if err != nil {
		t.Fatal(err)
	}
	return refuted
}

func readVerified(t *testing.T) []difftest.Verified {
	t.Helper()
	verified, err := difftest.ParseVerified(readFile(t, verifiedFile))
	if err != nil {
		t.Fatal(err)
	}
	return verified
}

func verifiedFor(verified []difftest.Verified, run difftest.Run) []difftest.Verified {
	var own []difftest.Verified
	for _, v := range verified {
		if v.Run == run.Name {
			own = append(own, v)
		}
	}
	return own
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

// configure leaves out inference, which PHPStan and Psalm have no counterpart of.
func configure(t *testing.T, level analyzer.Level, files []codextest.File) analyzer.Config {
	t.Helper()
	cfg := analyzer.Configure(level)
	cfg.Features &^= analyzer.FeatureInferUndeclared
	cfg.Analysed = analysed(t, files)
	cfg.Load = codextest.Loader(t, files)
	return cfg
}

func configureRun(t *testing.T, run difftest.Run, files []codextest.File) analyzer.Config {
	t.Helper()
	cfg := configure(t, run.Level, files)
	cfg.Features, cfg.Pragmas = run.Tool.Features(), run.Tool.Pragmas()
	if run.Tool == difftest.Psalm {
		cfg.EnableStrictRules()
		cfg.EnablePsalmRules()
	}
	for line := range strings.Lines(readFile(t, filepath.Join(repoRoot, run.Config))) {
		include, ok := strings.CutPrefix(strings.TrimSpace(line), includePrefix)
		if !ok {
			continue
		}
		switch {
		case strings.HasSuffix(include, bleedingEdgeInclude):
			cfg.Features |= analyzer.BleedingEdge
		case strings.HasSuffix(include, strictRulesInclude):
			cfg.EnableStrictRules()
		}
	}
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

func readConfirmations(t *testing.T, runs []difftest.Run) map[string][]difftest.Run {
	t.Helper()
	confirmers, err := difftest.ParseConfirmations(readFile(t, confirmationsFile), runs)
	if err != nil {
		t.Fatal(err)
	}
	return confirmers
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
