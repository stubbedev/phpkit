package analyzer_test

import (
	"bytes"
	"cmp"
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	testdata           = "testdata"
	goldenExt          = ".txt"
	lineIssue          = "%s:%d:%d %s %s"
	lineLevel          = "level %d: %s"
	lineType           = "%d:%d %s => %s"
	lineScope          = "%d:%d scope %s"
	linePaths          = "%d:%d paths %s"
	lineExists         = "%d:%d offset exists %s"
	lineOrigin         = "%d:%d origin %s => %s"
	lineNative         = "%s:%d:%d %s => %s, natively %s"
	lineDocumented     = "%s:%d:%d on PHPDoc: %s %s"
	lineEnforced       = "%d:%d enforced %s"
	lineVariable       = "$%s: %s"
	possiblyMark       = "?"
	listSeparator      = ", "
	codeSeparator      = ","
	noCodes            = "-"
	codeOff            = "!"
	configsFile        = "configs.txt"
	variantSeparator   = "."
	versionsFile       = "versions.txt"
	versionFields      = 1 + configFields
	versionGolden      = "%s.%s.txt"
	configFields       = 4
	featuresFile       = "features.txt"
	featuresProject    = "features"
	featuresLevel      = "9"
	featuresCodes      = "deprecated-usage"
	sourceExt          = ".php"
	dumpSource         = "dumptype.php"
	dumpFunction       = "dumpType"
	lineOnVersions     = "%d:%d [%s] %s"
	lineDump           = "%s => %s"
	lineCode           = "%s %s"
	bleedingEdge       = "bleeding-edge"
	internalUsage      = "internal-usage"
	loopOverwrites     = "loop-overwrites"
	strictRules        = "strict-rules"
	psalmRules         = "psalm-rules"
	proofRules         = "proof-rules"
	trustCallables     = "trust-callables"
	reportMagic        = "report-magic-members"
	psalmPragmas       = "psalm-pragmas"
	levelsProject      = "issues"
	levelsGolden       = "levels.txt"
	baselineGolden     = "baseline.txt"
	nativesProject     = "natives"
	inspectProject     = "inspect"
	unsettledFile      = "unsettledloops.php"
	inspectGolden      = "inspect.types.txt"
	readBeforeProject  = "readbefore"
	readBeforeRules    = psalmRules + codeSeparator + proofRules
	bodilessProject    = "bodiless"
	bodilessLoaded     = "loaded"
	bodilessAlone      = "loaded, not analysed"
	bodilessUnread     = "not loaded"
	errAskedAgain      = "Config.Load is asked %d times for %s, which gave nothing, want once"
	errUntold          = "Config.Asked is not told that %s asks for %s"
	lineBodies         = "%s, %s %s:"
	everyRule          = readBeforeRules + codeSeparator + strictRules + codeSeparator + bleedingEdge
	unresolvedProject  = "unresolved"
	lineUnresolved     = "%s:%d:%d %s => %s, unresolved %t"
	prefixesProject    = "prefixes"
	linePrefix         = "%s:%d:%d %s => %s starting with %q"
	extProject         = "extensions"
	anonProject        = "anonymous"
	partialProject     = "partial"
	partialSkipped     = "skipped.php"
	errPlace           = "%s: %v is no place in it for %s %s"
	errListedTwice     = "%s is listed twice"
	errUnsettled       = "%s: loops go past their last round: %t, want %t"
	errMismatch        = "output differs from %s:\n got:\n%s\nwant:\n%s"
	errUnknownCode     = "unknown code %q in %s"
	errUnknownFeatures = "unknown features %q in %s"
	errFiltered        = "the baseline leaves %d issues, want %d"
)

// configured leaves out inference, so that a case shows what a rule makes of the
// declared types alone. TestInferenceAmongRules has what it changes.
func configured(t *testing.T, level, features, extra string) analyzer.Config {
	t.Helper()
	n, err := strconv.Atoi(level)
	if err != nil {
		t.Fatal(err)
	}
	cfg := analyzer.Configure(analyzer.Level(n))
	cfg.Features &^= analyzer.FeatureInferUndeclared
	for feature := range strings.SplitSeq(features, codeSeparator) {
		switch feature {
		case noCodes:
		case bleedingEdge:
			cfg.Features |= analyzer.BleedingEdge
		case internalUsage:
			cfg.Features |= analyzer.FeatureCheckInternalUsage
		case loopOverwrites:
			cfg.Features |= analyzer.BleedingEdge | analyzer.FeatureReportLoopOverwrites
		case strictRules:
			cfg.EnableStrictRules()
		case psalmRules:
			cfg.EnablePsalmRules()
		case proofRules:
			cfg.EnableProofRules()
		case trustCallables:
			cfg.Features |= analyzer.FeatureTrustCallables
		case reportMagic:
			cfg.Features |= analyzer.FeatureReportMagicMethods | analyzer.FeatureReportMagicProperties
		case psalmPragmas:
			cfg.Pragmas = analyzer.PsalmPragmas
		default:
			t.Fatalf(errUnknownFeatures, features, configsFile)
		}
	}
	if extra == noCodes {
		return cfg
	}
	for name := range strings.SplitSeq(extra, codeSeparator) {
		severity := analyzer.Warning
		if off, ok := strings.CutPrefix(name, codeOff); ok {
			name, severity = off, analyzer.Off
		}
		code, ok := analyzer.ParseCode(name)
		if !ok {
			t.Fatalf(errUnknownCode, name, configsFile)
		}
		cfg.Severities[code] = severity
	}
	return cfg
}

func issueLines(tb testing.TB, a *analyzer.Analyzer, files []codextest.File) []string {
	tb.Helper()
	var lines []string
	for _, f := range files {
		lines = appendIssues(tb, lines, f, a.File(f.Input()).Issues())
	}
	for _, f := range files {
		lines = appendIssues(tb, lines, f, a.Collected(f.Scan))
	}
	return lines
}

func appendIssues(tb testing.TB, lines []string, f codextest.File, issues []analyzer.Issue) []string {
	tb.Helper()
	positions := ast.NewLines(f.Src)
	for _, issue := range issues {
		if !placedIn(f.Src, issue.Span) {
			tb.Errorf(errPlace, f.Path, issue.Span, issue.Code, issue.Message())
		}
		line, col := positions.Position(issue.Span.Start)
		lines = append(lines, fmt.Sprintf(lineIssue, filepath.Base(f.Path), line+1, col+1, issue.Code, issue.Message()))
	}
	return lines
}

// placedIn tells whether a span may be one of the source: it lies within it and does not
// begin in the middle of a word.
func placedIn(src string, at ast.Span) bool {
	if at.Start > at.End || int(at.End) > len(src) {
		return false
	}
	return at.Start == 0 || int(at.Start) == len(src) || !inWord(src[at.Start-1]) || !inWord(src[at.Start])
}

func inWord(c byte) bool { return token.IsLetterASCII(c) || token.IsDigit(c) }

func projectOf(configuration string) string {
	project, _, _ := strings.Cut(configuration, variantSeparator)
	return filepath.Join(testdata, project)
}

func TestAnalyzer(t *testing.T) {
	for _, c := range casefile.Fixed(t, configsFile, configFields) {
		t.Run(c[0], func(t *testing.T) {
			t.Parallel()
			cb, files := codextest.Load(t, projectOf(c[0]))
			cfg := configured(t, c[1], c[2], c[3])
			cfg.Load = codextest.Loader(t, files)
			a := analyzer.New(cb, cfg)
			paths := make([]string, 0, 2*len(files))
			for _, f := range files {
				abs, err := filepath.Abs(f.Path)
				if err != nil {
					t.Fatal(err)
				}
				paths = append(paths, abs, filepath.ToSlash(f.Path))
			}
			out := strings.NewReplacer(paths...).Replace(strings.Join(issueLines(t, a, files), token.TextNewline))
			golden.Check(t, filepath.Join(testdata, c[0]+goldenExt), out)
			if a.Unsettled() > 0 {
				t.Errorf(errUnsettled, c[0], true, false)
			}
		})
	}
}

func TestReusedAnalyzer(t *testing.T) {
	for _, project := range [...]string{featuresProject, inspectProject} {
		t.Run(project, func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, project))
			a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
			first := issueLines(t, a, files)
			if second := issueLines(t, a, files); !slices.Equal(first, second) {
				t.Errorf(errMismatch, project, strings.Join(second, token.TextNewline), strings.Join(first, token.TextNewline))
			}
		})
	}
}

func inspected(tb testing.TB, f codextest.File, r analyzer.Result) []string {
	tb.Helper()
	lines := appendIssues(tb, nil, f, r.Issues())
	for id := range f.Tree.NumNodes() {
		n := ast.NodeID(id)
		vars, _ := r.Variables(n)
		paths, _ := r.Paths(n)
		lines = append(lines, fmt.Sprint(r.TypeOf(n), r.NativeTypeOf(n), vars, paths, r.Callees(n)))
	}
	return lines
}

func TestInspectionOutlivesTheNextFile(t *testing.T) {
	for _, project := range [...]string{featuresProject, inspectProject} {
		cb, files := codextest.Load(t, filepath.Join(testdata, project))
		a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
		want := make([][]string, len(files))
		results := make([]analyzer.Result, len(files))
		for i, f := range files {
			results[i] = a.Inspect(f.Input(), types.NewArena())
			want[i] = inspected(t, f, results[i])
		}
		for i, f := range files {
			if got := inspected(t, f, results[i]); !slices.Equal(got, want[i]) {
				t.Errorf(errMismatch, f.Path, strings.Join(got, token.TextNewline), strings.Join(want[i], token.TextNewline))
			}
		}
	}
}

func TestAnalysisRestsOnNoFileReadBefore(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, readBeforeProject))
	cfg := configured(t, strconv.Itoa(int(analyzer.MaxLevel)), everyRule, noCodes)
	var issues []string
	want := make([][]string, len(files))
	for i, f := range files {
		r := analyzer.New(cb, cfg).Inspect(f.Input(), types.NewArena())
		issues, want[i] = appendIssues(t, issues, f, r.Issues()), inspected(t, f, r)
	}
	golden.Check(t, filepath.Join(testdata, readBeforeProject+goldenExt), strings.Join(issues, token.TextNewline))
	for _, order := range [...]iter.Seq2[int, codextest.File]{slices.All(files), slices.Backward(files)} {
		a := analyzer.New(cb, cfg)
		for i, f := range order {
			if got := inspected(t, f, a.Inspect(f.Input(), types.NewArena())); !slices.Equal(got, want[i]) {
				t.Errorf(errMismatch, f.Path, strings.Join(got, token.TextNewline), strings.Join(want[i], token.TextNewline))
			}
		}
	}
}

// TestBodiesAtHand shows what is known of a file with and without the bodies of the
// other one. A Config.Load that gives an empty input is like none.
func TestBodiesAtHand(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, bodilessProject))
	other, f := files[0], files[1]
	load := codextest.Loader(t, files)
	analyse := func(load func(string) analyzer.Input, analysed func(string) bool) analyzer.Result {
		cfg := configured(t, strconv.Itoa(int(analyzer.MaxLevel)), everyRule, noCodes)
		cfg.Features |= analyzer.FeatureInferUndeclared
		cfg.Load, cfg.Analysed = load, analysed
		return analyzer.New(cb, cfg).Inspect(f.Input(), types.NewArena())
	}
	alone := func(path string) bool { return path == f.Scan.Path() }
	unread := analyse(nil, nil)
	var lines []string
	for _, c := range []struct {
		name string
		analyzer.Result
	}{
		{bodilessLoaded, analyse(load, nil)},
		{bodilessAlone, analyse(load, alone)},
		{bodilessUnread, unread},
	} {
		lines = appendIssues(t, append(lines, fmt.Sprintf(lineBodies, filepath.Base(f.Path), filepath.Base(other.Path), c.name)), f, c.Issues())
	}
	golden.Check(t, filepath.Join(testdata, bodilessProject+goldenExt), strings.Join(lines, token.TextNewline))
	empty := analyse(func(string) analyzer.Input { return analyzer.Input{} }, nil)
	if want, got := inspected(t, f, unread), inspected(t, f, empty); !slices.Equal(got, want) {
		t.Errorf(errMismatch, f.Path, strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline))
	}
}

// TestLoadIsAskedOnceForAFile gives the bodies of a trait only once the class that
// uses it was analysed without them. Its constructor, which is in a third file,
// leads to the trait too, but it is the analysis of the class that rests on that.
func TestLoadIsAskedOnceForAFile(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, bodilessProject))
	f, trait := files[1], files[2].Scan.Path()
	cfg := configured(t, strconv.Itoa(int(analyzer.MaxLevel)), everyRule, noCodes)
	load := codextest.Loader(t, files)
	cfg.Load = load
	loaded := inspected(t, f, analyzer.New(cb, cfg).Inspect(f.Input(), types.NewArena()))
	loads, given := 0, false
	cfg.Load = func(path string) analyzer.Input {
		if path != trait {
			return load(path)
		}
		loads++
		if !given {
			return analyzer.Input{}
		}
		return load(path)
	}
	told := map[string]bool{}
	cfg.Asked = func(asked analyzer.Asked) { told[asked.By] = told[asked.By] || asked.Of == trait }
	a := analyzer.New(cb, cfg)
	for range 2 {
		loads = 0
		clear(told)
		a.File(f.Input())
		if loads != 1 {
			t.Errorf(errAskedAgain, loads, trait)
		}
		if by := []string{f.Scan.Path()}; !slices.Equal(slices.Sorted(maps.Keys(told)), by) || !told[by[0]] {
			t.Errorf(errUntold, f.Path, trait)
		}
	}
	given = true
	if got := inspected(t, f, a.Inspect(f.Input(), types.NewArena())); !slices.Equal(got, loaded) {
		t.Errorf(errMismatch, f.Path, strings.Join(got, token.TextNewline), strings.Join(loaded, token.TextNewline))
	}
}

func TestVersions(t *testing.T) {
	for _, c := range casefile.Fixed(t, versionsFile, versionFields) {
		version, err := token.ParseVersion(c[1])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(c[0]+c[1], func(t *testing.T) {
			cb, files := codextest.LoadAt(t, filepath.Join(testdata, c[0]), version)
			a := analyzer.New(cb, configured(t, c[2], c[3], c[4]))
			golden.Check(t, filepath.Join(testdata, fmt.Sprintf(versionGolden, c[0], c[1])), strings.Join(issueLines(t, a, files), token.TextNewline))
		})
	}
}

type featureLine struct {
	line, col int
	text      string
}

func TestFeatures(t *testing.T) {
	for _, c := range casefile.Read(t, featuresFile) {
		t.Run(c[0], func(t *testing.T) {
			on := map[featureLine][]string{}
			for _, text := range c[1:] {
				version, err := token.ParseVersion(text)
				if err != nil {
					t.Fatal(err)
				}
				for _, l := range featureLines(t, c[0]+sourceExt, version) {
					on[l] = append(on[l], text)
				}
			}
			sorted := slices.SortedFunc(maps.Keys(on), func(a, b featureLine) int {
				return cmp.Or(a.line-b.line, a.col-b.col, strings.Compare(a.text, b.text))
			})
			lines := make([]string, len(sorted))
			for i, l := range sorted {
				lines[i] = fmt.Sprintf(lineOnVersions, l.line, l.col, strings.Join(slices.Compact(on[l]), listSeparator), l.text)
			}
			golden.Check(t, filepath.Join(testdata, featuresProject, c[0]+goldenExt), strings.Join(lines, token.TextNewline))
		})
	}
}

func featureLines(t *testing.T, name string, version token.Version) []featureLine {
	t.Helper()
	b := codextest.NewBuilder(t, nil, version)
	source := filepath.Join(testdata, featuresProject, name)
	files := b.Read([]string{filepath.Join(testdata, dumpSource), source}, func(path string) bool { return path == source })
	cfg := configured(t, featuresLevel, noCodes, featuresCodes)
	cfg.Load = codextest.Loader(t, files)
	a := analyzer.New(b.Codebase, cfg)
	var lines []featureLine
	for _, f := range files {
		positions := ast.NewLines(f.Src)
		at := func(span ast.Span, text string) {
			line, col := positions.Position(span.Start)
			lines = append(lines, featureLine{line + 1, col + 1, codextest.SlashPaths(text, f.Path)})
		}
		result := a.Inspect(f.Input(), types.NewArena())
		for id := range f.Tree.NumNodes() {
			call, ok := ast.As[ast.Call](f.Tree.Node(ast.NodeID(id)))
			if !ok || call.Callee().Span().Text(f.Src) != dumpFunction {
				continue
			}
			dumped := call.Args().Args().At(0).Value()
			at(dumped.Span(), fmt.Sprintf(lineDump, dumped.Span().Text(f.Src), result.TypeOf(dumped.ID())))
		}
		for _, issue := range append(result.Issues(), a.Collected(f.Scan)...) {
			at(issue.Span, fmt.Sprintf(lineCode, issue.Code, issue.Message()))
		}
	}
	return lines
}

func TestIdentifiersAreListedOnce(t *testing.T) {
	for _, identifiers := range [...]iter.Seq2[string, []analyzer.Code]{analyzer.PHPStanIdentifiers(), analyzer.PsalmIssueTypes()} {
		seen := map[string]bool{}
		for id := range identifiers {
			if seen[id] {
				t.Errorf(errListedTwice, id)
			}
			seen[id] = true
		}
	}
}

func TestAnonymousClasses(t *testing.T) {
	b := codextest.NewBuilder(t, nil, token.Latest)
	files := b.Read(codextest.Sources(t, filepath.Join(testdata, anonProject)), func(string) bool { return true })
	a := analyzer.New(b.Codebase, analyzer.Configure(analyzer.DefaultLevel))
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.Path
	}
	golden.Check(t, filepath.Join(testdata, anonProject+goldenExt), codextest.SlashPaths(strings.Join(issueLines(t, a, files), token.TextNewline), paths...))
}

func TestPartialAnalysis(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, partialProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Analysed = func(path string) bool { return filepath.Base(path) != partialSkipped }
	analysed := slices.DeleteFunc(files, func(f codextest.File) bool { return !cfg.Analysed(f.Path) })
	a := analyzer.New(cb, cfg)
	golden.Check(t, filepath.Join(testdata, partialProject+goldenExt), strings.Join(issueLines(t, a, analysed), token.TextNewline))
}

func TestLevels(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, levelsProject))
	var lines []string
	for level := range analyzer.MaxLevel + 1 {
		a := analyzer.New(cb, analyzer.Configure(level))
		seen := map[analyzer.Code]bool{}
		var reported []string
		for _, f := range files {
			for _, issue := range a.File(f.Input()).Issues() {
				if !seen[issue.Code] {
					seen[issue.Code] = true
					reported = append(reported, issue.Code.String())
				}
			}
		}
		lines = append(lines, fmt.Sprintf(lineLevel, level, strings.Join(reported, listSeparator)))
	}
	golden.Check(t, filepath.Join(testdata, levelsGolden), strings.Join(lines, token.TextNewline))
}

func TestBaseline(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, levelsProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Load = codextest.Loader(t, files)
	a := analyzer.New(cb, cfg)
	var b analyzer.Baseline
	for _, f := range files {
		b.Add(filepath.Base(f.Path), a.File(f.Input()).Issues())
	}
	var out bytes.Buffer
	if _, err := b.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	golden.Check(t, filepath.Join(testdata, baselineGolden), out.String())
	read, err := analyzer.ReadBaseline(&out)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		issues := a.File(f.Input()).Issues()
		if left := read.Filter(filepath.Base(f.Path), issues); len(left) != 0 {
			t.Errorf(errFiltered, len(left), 0)
		}
		var partial analyzer.Baseline
		partial.Add(filepath.Base(f.Path), issues[1:])
		if left := partial.Filter(filepath.Base(f.Path), issues); len(left) != 1 {
			t.Errorf(errFiltered, len(left), 1)
		}
	}
}

func TestInspect(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, inspectProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Features = analyzer.BleedingEdge
	a := analyzer.New(cb, cfg)
	reused := types.NewArena()
	for _, arena := range [...]func() *types.Arena{types.NewArena, func() *types.Arena { reused.Reset(); return reused }} {
		golden.Check(t, filepath.Join(testdata, inspectGolden), strings.Join(inspectLines(t, a, files, arena), token.TextNewline))
	}
}

func TestUnresolvedResults(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, unresolvedProject))
	a := analyzer.New(cb, analyzer.Configure(analyzer.MaxLevel))
	var lines []string
	for _, f := range files {
		result := a.Inspect(f.Input(), types.NewArena())
		positions := ast.NewLines(f.Src)
		for id := range f.Tree.NumNodes() {
			as, ok := ast.As[ast.Assign](f.Tree.Node(ast.NodeID(id)))
			if !ok {
				continue
			}
			value := as.Value()
			line, col := positions.Position(value.Span().Start)
			typ := result.TypeOf(value.ID())
			lines = append(lines, fmt.Sprintf(lineUnresolved, filepath.Base(f.Path), line+1, col+1, value.Span().Text(f.Src), typ, typ.Unresolved()))
		}
	}
	golden.Check(t, filepath.Join(testdata, unresolvedProject+goldenExt), strings.Join(lines, token.TextNewline))
}

func TestNatives(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, nativesProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Load = codextest.Loader(t, files)
	a := analyzer.New(cb, cfg)
	var lines []string
	for _, f := range files {
		result := a.Inspect(f.Input(), types.NewArena())
		positions := ast.NewLines(f.Src)
		name := filepath.Base(f.Path)
		for id := range f.Tree.NumNodes() {
			n := f.Tree.Node(ast.NodeID(id))
			if typ, native := result.TypeOf(n.ID()), result.NativeTypeOf(n.ID()); !types.Equal(typ, native) {
				line, col := positions.Position(n.Span().Start)
				lines = append(lines, fmt.Sprintf(lineNative, name, line+1, col+1, n.Span().Text(f.Src), typ, native))
			}
		}
		for _, issue := range result.Issues() {
			if issue.RestsOnPHPDoc() {
				line, col := positions.Position(issue.Span.Start)
				lines = append(lines, fmt.Sprintf(lineDocumented, name, line+1, col+1, issue.Code, issue.Message()))
			}
		}
	}
	golden.Check(t, filepath.Join(testdata, nativesProject+goldenExt), strings.Join(lines, token.TextNewline))
}

func inspectLines(t *testing.T, a *analyzer.Analyzer, files []codextest.File, arena func() *types.Arena) []string {
	t.Helper()
	var lines []string
	for _, f := range files {
		earlier := a.Unsettled()
		result := a.Inspect(f.Input(), arena())
		if got, want := a.Unsettled() > earlier, filepath.Base(f.Path) == unsettledFile; got != want {
			t.Errorf(errUnsettled, f.Path, got, want)
		}
		positions := ast.NewLines(f.Src)
		for id := range f.Tree.NumNodes() {
			n := f.Tree.Node(ast.NodeID(id))
			line, col := positions.Position(n.Span().Start)
			if typ := result.TypeOf(n.ID()); !typ.IsNil() {
				lines = append(lines, fmt.Sprintf(lineType, line+1, col+1, n.Span().Text(f.Src), typ))
			}
			if origin, ok := result.TypeOf(n.ID()).Origin(); ok {
				lines = append(lines, fmt.Sprintf(lineOrigin, line+1, col+1, n.Span().Text(f.Src), origin))
			}
			if result.OffsetExists(n.ID()) {
				lines = append(lines, fmt.Sprintf(lineExists, line+1, col+1, n.Span().Text(f.Src)))
			}
			if result.Enforced(n.ID()) {
				lines = append(lines, fmt.Sprintf(lineEnforced, line+1, col+1, n.Span().Text(f.Src)))
			}
			if vars, ok := result.Variables(n.ID()); ok {
				lines = append(lines, fmt.Sprintf(lineScope, line+1, col+1, scopeText(vars)))
				if at := result.VariablesAt(n.Span().Start); scopeText(at) != scopeText(vars) {
					t.Errorf(errMismatch, inspectGolden, scopeText(at), scopeText(vars))
				}
			}
			if paths, ok := result.Paths(n.ID()); ok && len(paths) > 0 {
				lines = append(lines, fmt.Sprintf(linePaths, line+1, col+1, scopeText(paths)))
			}
			if typ := result.TypeOf(n.ID()); !typ.IsNil() && n.Kind() == ast.KindVariable {
				if at, atType := result.TypeAt(n.Span().Start); at.ID() != n.ID() || atType != typ {
					t.Errorf(errMismatch, inspectGolden, atType, typ)
				}
			}
		}
		for _, issue := range result.Issues() {
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssue, filepath.Base(f.Path), line+1, col+1, issue.Code, issue.Message()))
		}
	}
	return lines
}

func TestPrefixes(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, prefixesProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Features = analyzer.BleedingEdge
	cfg.Load = codextest.Loader(t, files)
	a := analyzer.New(cb, cfg)
	var lines []string
	for _, f := range files {
		result := a.Inspect(f.Input(), types.NewArena())
		lines = appendIssues(t, append(lines, prefixLines(f, result)...), f, result.Issues())
		analysed, inspected := appendIssues(t, nil, f, a.File(f.Input()).Issues()), appendIssues(t, nil, f, result.Issues())
		if !slices.Equal(analysed, inspected) {
			t.Errorf(errMismatch, f.Path, inspected, analysed)
		}
	}
	golden.Check(t, filepath.Join(testdata, prefixesProject+goldenExt), strings.Join(lines, token.TextNewline))
}

func prefixLines(f codextest.File, result analyzer.Result) []string {
	var lines []string
	positions := ast.NewLines(f.Src)
	for id := range f.Tree.NumNodes() {
		n := f.Tree.Node(ast.NodeID(id))
		typ := result.TypeOf(n.ID())
		if n.Kind() != ast.KindVariable || typ.IsNil() {
			continue
		}
		prefix, _ := typ.Prefix()
		line, col := positions.Position(n.Span().Start)
		lines = append(lines, fmt.Sprintf(linePrefix, filepath.Base(f.Path), line+1, col+1, n.Span().Text(f.Src), typ, prefix))
	}
	return lines
}

func scopeText(vars []analyzer.Variable) string {
	parts := make([]string, 0, len(vars))
	for _, v := range vars {
		part := fmt.Sprintf(lineVariable, v.Name, v.Type)
		if v.Possibly {
			part += possiblyMark
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, listSeparator)
}

const (
	extResolve    = `Ext\resolve`
	extContainer  = `Ext\Container`
	extMake       = "make"
	extCheck      = `Ext\check`
	extMagic      = `Ext\Magic`
	extMagicName  = "magic"
	extMagicParam = "value"
	extMagicEach  = "each"
	extEachParam  = "callback"
	extWidget     = `Ext\Widget`
	extProperty   = "prop"
)

type resolver struct{}

func (resolver) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Name: extResolve}, {Class: extContainer, Name: extMake}}
}

func (resolver) ReturnType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindClassStringLit {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Args[0].Class(), types.Exact), true
}

type nonNull struct{}

func (nonNull) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extCheck}} }

func (nonNull) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.AssertsIfTrue {
		return nil
	}
	return []analyzer.Narrowing{{Arg: 0, Type: c.Arena.Null(), Negated: true}}
}

type magic struct{}

func (magic) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Class.Name() != extMagic {
		return analyzer.ResolvedMethod{}, false
	}
	switch x.Name {
	case extMagicName:
		param := dst.Param(types.ParamSpec{Type: dst.Int(), Name: extMagicParam})
		return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: dst.String(0)})}, true
	case extMagicEach:
		widget := dst.Param(types.ParamSpec{Type: dst.Named(extWidget, types.Exact)})
		callback := dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{widget}, Return: dst.Mixed(types.MixedAny)})
		param := dst.Param(types.ParamSpec{Type: callback, Name: extEachParam})
		return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: dst.Void()})}, true
	}
	return analyzer.ResolvedMethod{}, false
}

func (magic) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if x.Class.Name() != extMagic || x.Name != extProperty {
		return types.Type{}, false
	}
	return dst.String(0), true
}

const (
	extDump        = `Ext\dump`
	extDumpCode    = "ext-dump"
	extDumpID      = "ext.dump"
	extDumpFormat  = "dump of %s in %s, names %s"
	extApp         = `Ext\App`
	extTool        = `Ext\Tool`
	extBox         = `Ext\Box`
	extDynamic     = `Ext\Dynamic`
	extSpecial     = "special"
	extOffsetGet   = "offsetGet"
	extBuilder     = `Ext\Builder`
	extReset       = "reset"
	extFlags       = `Ext\Flags`
	extPick        = "pick"
	extFlag        = "flag"
	extGlobal      = "tool"
	extHookPrefix  = "hook_"
	extSeparator   = `\`
	extListJoin    = "|"
	extNoCaller    = "main"
	extTotalIssues = "%d issues, %d after the baseline"
)

var dumpCode = analyzer.RegisterCode(analyzer.CodeSpec{Name: extDumpCode, Format: extDumpFormat, PHPStan: extDumpID})

type dumper struct{}

func (dumper) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extDump}} }

func (dumper) CheckCall(c analyzer.Call) {
	parts := make([]string, len(c.Args))
	for i, arg := range c.Args {
		parts[i] = arg.String()
	}
	caller := c.Caller.Name
	switch {
	case c.Caller.Class != token.TextNone && caller != token.TextNone:
		caller = c.Caller.Class + token.TextDoubleColon + caller
	case caller == token.TextNone:
		caller = extNoCaller
	}
	c.Report(dumpCode, analyzer.WholeCall, strings.Join(parts, listSeparator), caller, strings.Join(c.Names, extListJoin))
}

const (
	extHas          = `Ext\has`
	extNeed         = `Ext\need`
	extTopic        = "ext"
	extLegacy       = "legacy"
	extAuditCode    = "ext-audit"
	extAuditID      = "ext.audit"
	extAuditFormat  = "audited %s"
	extNeedCode     = "ext-need"
	extNeedID       = "ext.need"
	extNeedFormat   = "%s is not guarded"
	extLegacyCode   = "ext-legacy"
	extLegacyID     = "ext.legacy"
	extLegacyFormat = "declared %s"
)

var (
	auditCode  = analyzer.RegisterCode(analyzer.CodeSpec{Name: extAuditCode, Format: extAuditFormat, PHPStan: extAuditID})
	needCode   = analyzer.RegisterCode(analyzer.CodeSpec{Name: extNeedCode, Format: extNeedFormat, PHPStan: extNeedID})
	legacyCode = analyzer.RegisterCode(analyzer.CodeSpec{Name: extLegacyCode, Format: extLegacyFormat, PHPStan: extLegacyID})
)

type audit struct{}

func (audit) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: extContainer, Name: extMake}, {Class: extContainer}, {Class: extContainer, Name: extMake}}
}

func (audit) CheckCall(c analyzer.Call) {
	at := c.Span()
	c.Report(auditCode, analyzer.WholeCall, c.File().Src[at.Start:at.End])
}

type needs struct{}

func (needs) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extNeed}} }

func (needs) CheckCall(c analyzer.Call) {
	if name := c.Args[0].Literal(); !c.Guarded(analyzer.Guard{Topic: extTopic, Subject: name}) {
		c.Report(needCode, 0, name)
	}
}

func (needs) Guards(c analyzer.Call, when codex.AssertKind) []analyzer.Guard {
	if when != codex.AssertsIfTrue {
		return nil
	}
	return []analyzer.Guard{{Topic: extTopic, Subject: c.Args[0].Literal()}}
}

type guards struct{ needs }

func (guards) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extHas}} }

type legacy struct{}

func (legacy) CheckDeclaration(d analyzer.Declaration) {
	var name string
	switch d.Kind {
	case analyzer.ClassDeclaration:
		name = d.Class.Name()
	case analyzer.MethodDeclaration, analyzer.FunctionDeclaration:
		name = d.Member.Name()
	}
	if strings.Contains(strings.ToLower(name), extLegacy) {
		d.Report(legacyCode, d.Node.Span(), name)
	}
}

type refiner struct{}

func (refiner) PropertyType(dst *types.Arena, x analyzer.MemberAccess, _ types.Type) (types.Type, bool) {
	if x.Class.Name() != extApp {
		return types.Type{}, false
	}
	if x.Name == extGlobal {
		return dst.Named(extTool, types.Exact), true
	}
	return dst.Named(extContainer, types.Exact), true
}

func (refiner) Global(dst *types.Arena, name string) (types.Type, bool) {
	if name != extGlobal {
		return types.Type{}, false
	}
	return dst.Named(extTool, types.Exact), true
}

func (refiner) Contracted(fn analyzer.Callee) bool {
	name := fn.Name[strings.LastIndex(fn.Name, extSeparator)+1:]
	return strings.HasPrefix(name, extHookPrefix)
}

type specials struct{}

func (specials) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: extDynamic, Name: extSpecial}, {Class: extBox, Name: extOffsetGet}}
}

func (specials) ReturnType(c analyzer.Call) (types.Type, bool) {
	if c.Callee.Name == extOffsetGet && (c.Args[0].Kind() != types.KindStringLit || c.Args[0].Literal() != extSpecial) {
		return types.Type{}, false
	}
	return c.Arena.String(0), true
}

type resetter struct{}

func (resetter) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: extBuilder, Name: extReset}}
}

func (resetter) SelfOut(c analyzer.Call) (types.Type, bool) {
	return c.Arena.Named(extBuilder, types.Exact, c.Arena.String(0)), true
}

type flags struct{}

func (flags) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Class.Name() != extFlags || x.Name != extPick {
		return analyzer.ResolvedMethod{}, false
	}
	param := dst.Param(types.ParamSpec{Type: dst.Bool(), Default: dst.True(), Name: extFlag, Optional: true})
	returns := dst.Conditional(types.ConditionalSpec{Subject: dst.ParamRef(extFlag), Target: dst.True(), Then: dst.Int(), Else: dst.String(0)})
	return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: returns})}, true
}

const (
	usesProject         = "uses"
	throwsProject       = "throws"
	reachedProject      = "reached"
	originsProject      = "origins"
	textProject         = "text"
	fixedVersionProject = "fixedversion"
	calleesProject      = "callees"
	calleesFacade       = `Callees\Facade`
	calleesTarget       = `Callees\Target`
	calleesForward      = "forward"
	calleesVirtual      = "virtual"
)

type forwarder struct{}

func (forwarder) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Class.Name() != calleesFacade {
		return analyzer.ResolvedMethod{}, false
	}
	callable := dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Int()})
	switch x.Name {
	case calleesForward:
		return analyzer.ResolvedMethod{Callable: callable, Callee: analyzer.Callee{Class: calleesTarget, Name: calleesForward}}, true
	case calleesVirtual:
		return analyzer.ResolvedMethod{Callable: callable}, true
	}
	return analyzer.ResolvedMethod{}, false
}

func TestCallees(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, calleesProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extenders = []analyzer.Extender{func() analyzer.Extensions {
		return analyzer.Extensions{Methods: []analyzer.MethodsExtension{forwarder{}}}
	}}
	golden.Check(t, filepath.Join(testdata, calleesProject+goldenExt), codextest.CalleeReport(analyzer.New(cb, cfg), files, codextest.Base))
}

func checkNodes(t *testing.T, project string, report func(*analyzer.Analyzer, *codex.Codebase, []codextest.File) string) {
	t.Helper()
	cb, files := codextest.Load(t, filepath.Join(testdata, project))
	golden.Check(t, filepath.Join(testdata, project+goldenExt), report(analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel)), cb, files))
}

func TestUses(t *testing.T) {
	checkNodes(t, usesProject, func(a *analyzer.Analyzer, cb *codex.Codebase, files []codextest.File) string {
		return codextest.UseReport(a, cb, files, codextest.Base)
	})
}

// answers gives what a result tells of a node.
func answers(r analyzer.Result, n ast.Node) string {
	id := n.ID()
	variables, known := r.Variables(id)
	paths, _ := r.Paths(id)
	classes, extent, unstated := r.ThrowsBesides(id)
	origins, all := r.Origins(id)
	return fmt.Sprint(n.Kind(), r.TypeOf(id), r.NativeTypeOf(id), r.Enforced(id), r.OffsetExists(id), r.Uses(id), r.Callees(id), classes, extent, unstated, origins, all, r.Text(id), variables, paths, known, r.Reach(id))
}

func TestWhatIsUsedIsTheSameWheneverItIsAsked(t *testing.T) {
	for _, project := range [...]string{usesProject, throwsProject, originsProject, textProject, inspectProject} {
		cb, files := codextest.Load(t, filepath.Join(testdata, project))
		a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
		for _, f := range files {
			later, atOnce := a.Inspect(f.Input(), types.NewArena()), a.InspectUses(f.Input(), types.NewArena())
			ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
				if got, want := answers(later, n), answers(atOnce, n); got != want {
					t.Errorf(errMismatch, f.Path, got, want)
				}
				return true
			})
		}
	}
}

func TestAFileIsReadTheSameAfterAnyOther(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, usesProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	read := func(a *analyzer.Analyzer, f codextest.File) (told []string) {
		r := a.InspectUses(f.Input(), types.NewArena())
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			told = append(told, answers(r, n))
			return true
		})
		return told
	}
	for _, f := range files {
		want := read(analyzer.New(cb, cfg), f)
		for _, before := range files {
			a := analyzer.New(cb, cfg)
			a.InspectUses(before.Input(), types.NewArena())
			if got := read(a, f); !slices.Equal(got, want) {
				t.Errorf(errMismatch, before.Path+f.Path, strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline))
			}
		}
	}
}

func TestReached(t *testing.T) {
	checkNodes(t, reachedProject, func(a *analyzer.Analyzer, _ *codex.Codebase, files []codextest.File) string {
		return codextest.UnreachedReport(a, files, codextest.Base)
	})
}

func TestOrigins(t *testing.T) {
	checkNodes(t, originsProject, func(a *analyzer.Analyzer, _ *codex.Codebase, files []codextest.File) string {
		return codextest.OriginReport(a, files, codextest.Base)
	})
}

func TestText(t *testing.T) {
	checkNodes(t, textProject, func(a *analyzer.Analyzer, _ *codex.Codebase, files []codextest.File) string {
		return codextest.TextReport(a, files, codextest.Base)
	})
}

func TestFixedVersion(t *testing.T) {
	var reports []string
	for _, v := range [...]token.Version{token.PHP81, token.PHP84} {
		cb, files := codextest.LoadAt(t, filepath.Join(testdata, fixedVersionProject), v)
		cfg := analyzer.Configure(analyzer.DefaultLevel)
		cfg.Features |= analyzer.FeatureFixVersion
		a := analyzer.New(cb, cfg)
		reports = append(reports, v.String(), codextest.Report(a, files, codextest.Base), codextest.UnreachedReport(a, files, codextest.Base))
	}
	golden.Check(t, filepath.Join(testdata, fixedVersionProject+goldenExt), strings.Join(reports, token.TextNewline))
}

func TestThrows(t *testing.T) {
	checkNodes(t, throwsProject, func(a *analyzer.Analyzer, _ *codex.Codebase, files []codextest.File) string {
		return codextest.ThrowReport(a, files, codextest.Base)
	})
}

func TestExtensions(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, extProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Severities[analyzer.UnusedParameter] = analyzer.Error
	cfg.Extenders = []analyzer.Extender{func() analyzer.Extensions {
		return analyzer.Extensions{
			ReturnTypes:   []analyzer.ReturnTypeExtension{resolver{}},
			Checks:        []analyzer.CallCheckExtension{dumper{}},
			Guards:        []analyzer.GuardingExtension{guards{}},
			Declarations:  []analyzer.DeclarationExtension{legacy{}},
			Specifiers:    []analyzer.TypeSpecifyingExtension{nonNull{}},
			SelfOuts:      []analyzer.SelfOutExtension{resetter{}},
			Methods:       []analyzer.MethodsExtension{magic{}},
			Properties:    []analyzer.PropertiesExtension{magic{}},
			PropertyTypes: []analyzer.PropertyTypeExtension{refiner{}},
			Globals:       []analyzer.GlobalsExtension{refiner{}},
			Contracts:     []analyzer.ContractExtension{refiner{}},
		}
	}, func() analyzer.Extensions {
		return analyzer.Extensions{
			ReturnTypes: []analyzer.ReturnTypeExtension{specials{}},
			Checks:      []analyzer.CallCheckExtension{audit{}, needs{}},
			Methods:     []analyzer.MethodsExtension{flags{}},
		}
	}}
	a := analyzer.New(cb, cfg)
	lines := issueLines(t, a, files)
	var b analyzer.Baseline
	total := 0
	for _, f := range files {
		issues := a.File(f.Input()).Issues()
		total += len(issues)
		b.Add(filepath.Base(f.Path), issues)
	}
	var out bytes.Buffer
	if _, err := b.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	read, err := analyzer.ReadBaseline(&out)
	if err != nil {
		t.Fatal(err)
	}
	left := 0
	for _, f := range files {
		left += len(read.Filter(filepath.Base(f.Path), a.File(f.Input()).Issues()))
	}
	lines = append(lines, fmt.Sprintf(extTotalIssues, total, left))
	golden.Check(t, filepath.Join(testdata, extProject+goldenExt), strings.Join(lines, token.TextNewline))
}

const (
	reloadProject  = "reload"
	reloadEdited   = "edited"
	reloadConsumer = "service.php"
	reloadTrait    = "boots.php"
	reloadGolden   = "reload.txt"
	lineReloadStep = "%s:"
	stepLoaded     = "loaded"
	stepEdited     = "after editing " + reloadTrait
	errNoPanic     = "Load returning a stale scan did not panic"
)

func TestReloadedFile(t *testing.T) {
	b := codextest.NewBuilder(t, nil, token.Latest)
	project := filepath.Join(testdata, reloadProject)
	inputs := map[string]analyzer.Input{}
	add := func(dir, name string) codextest.File {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		f := b.Add(filepath.Join(project, name), string(src))
		inputs[f.Path] = f.Input()
		return f
	}
	consumer := []codextest.File{add(project, reloadConsumer)}
	loaded := add(project, reloadTrait)
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Load = func(path string) analyzer.Input { return inputs[path] }
	a := analyzer.New(b.Codebase, cfg)
	lines := append([]string{fmt.Sprintf(lineReloadStep, stepLoaded)}, issueLines(t, a, consumer)...)
	add(filepath.Join(project, reloadEdited), reloadTrait)
	lines = append(append(lines, fmt.Sprintf(lineReloadStep, stepEdited)), issueLines(t, a, consumer)...)
	golden.Check(t, filepath.Join(testdata, reloadGolden), strings.Join(lines, token.TextNewline))
	inputs[loaded.Path] = loaded.Input()
	defer func() {
		if recover() == nil {
			t.Error(errNoPanic)
		}
	}()
	analyzer.New(b.Codebase, cfg).File(consumer[0].Input())
}
