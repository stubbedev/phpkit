package fixes_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir       = "testdata/project"
	corpus           = "../analyzer/testdata"
	written          = "testdata/fixed.txt"
	phpFiles         = ".php"
	corpusFile       = "Corpus.php"
	errFix           = "%s: %q of %s %q: %v\n%s"
	errStays         = "%s: %q leaves %s %q\n%s"
	errNew           = "%s: %q of %s %q gives rise to %s\n%s"
	errNone          = "no fix of %s was tried"
	lineFix          = "%s: %s\n  %s%s\n"
	lineChoice       = ", if somebody chooses to"
	lineEdit         = "  %d: %q becomes %q\n"
	lineIssue        = "%s %s"
	noProject        = "no project in %s"
	shards           = 4
	patternAnonymous = `\.php:\d+`
)

var anonymousAt = regexp.MustCompile(patternAnonymous)

// every reports what any fix is for.
func every() analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features |= analyzer.FeatureReportUnnecessaryCoalesces | analyzer.FeatureReportUnusedParameters | analyzer.FeatureReportDeadWrites | analyzer.FeatureCheckSwitchCases
	for _, code := range fixes.Codes() {
		cfg.Severities[code] = analyzer.Error
	}
	return cfg
}

func opened(t *testing.T) (root string, s *session.Session) {
	t.Helper()
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	at := project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}
	s, err = session.Open(at, every())
	if err != nil {
		t.Fatal(err)
	}
	return dir, s
}

// told is an issue without the place that the name of an anonymous class has.
func told(issue analyzer.Issue) string {
	return fmt.Sprintf(lineIssue, issue.Code, anonymousAt.ReplaceAllString(issue.Message(), token.TextNone))
}

// uncovered are the rules that may have more to say once code is gone: of what only that code used,
// of code that is now left without a use, and of checks that it left open.
var uncovered = []analyzer.Code{
	analyzer.UnreadVariable, analyzer.UnusedAssignment, analyzer.UnusedAssignmentFlow, analyzer.OverwrittenAssignment, analyzer.RedundantAssignment, analyzer.UnusedStep, analyzer.OverwrittenStep,
	analyzer.UnusedArrayItem, analyzer.UnusedForeachValue, analyzer.UnusedForeachKey, analyzer.OverwrittenForeachValue, analyzer.OverwrittenForeachKey,
	analyzer.UnusedLocalParameter, analyzer.UnusedConstructorParameter, analyzer.UnusedClosureUse, analyzer.UnusedMethod, analyzer.UnreadProperty,
	analyzer.UnusedExpression, analyzer.UnusedPureResult, analyzer.VoidWithoutEffects, analyzer.DeadCatch, analyzer.TooWideThrowsType, analyzer.TooWideReturnType,
	analyzer.RedundantCondition, analyzer.ImpossibleCondition, analyzer.UnreachableCode, analyzer.NonNullableCoalesce,
}

// uncovers are the rules whose fixes take code away. Some calls and cases, which never mattered to
// PHP, told the analyzer more of a value than it knows without them.
var uncovers = map[analyzer.Code][]analyzer.Code{
	analyzer.RedundantCondition:    {analyzer.InvalidArgument},
	analyzer.ImpossibleCondition:   {analyzer.InvalidReturnStatement, analyzer.PossiblyNullPropertyAccess},
	analyzer.RedundantIsset:        nil,
	analyzer.RedundantEmpty:        nil,
	analyzer.UnreachableCode:       nil,
	analyzer.RedundantAssignment:   nil,
	analyzer.UnusedAssignment:      nil,
	analyzer.UnreadVariable:        {analyzer.MixedArrayAccess, analyzer.PossiblyInvalidArgument, analyzer.UnknownVarTagVariable},
	analyzer.UnusedExpression:      nil,
	analyzer.UnusedPureResult:      {analyzer.PossiblyUndefinedVariable, analyzer.InvalidArgument, analyzer.UnresolvableArgument, analyzer.PossiblyNullMethodCall, analyzer.PossiblyInvalidReturnStatement, analyzer.FailingArgument},
	analyzer.ImpossibleSwitchCase:  {analyzer.InvalidArgument},
	analyzer.DuplicateSwitchCase:   nil,
	analyzer.RedundantFunctionCall: nil,
}

// followed gives the rules that may have more to say once an issue of another is met.
func followed(code analyzer.Code) []analyzer.Code {
	if more, ok := uncovers[code]; ok {
		return append(slices.Clone(uncovered), more...)
	}
	return follows[code]
}

// follows are the rules that may have more to say once another is met: of a class that is
// known at last, of code that no longer hides what it does, of new methods, of a value that
// only stands for one, and of a result of which the declared type says less than its code did.
var follows = map[analyzer.Code][]analyzer.Code{
	analyzer.UnimplementedAbstractMethod: {analyzer.MissingOverrideAttribute, analyzer.MissingReturnType, analyzer.MissingParameterType, analyzer.MissingIterableValueType, analyzer.UnusedLocalParameter},
	analyzer.UnnecessaryNullsafe:         {analyzer.NonNullableCoalesce, analyzer.ImpossibleCoalesce, analyzer.ImpossibleCondition, analyzer.RedundantCondition},
	analyzer.NonExistentMethod:           {analyzer.UnusedLocalParameter, analyzer.MissingIterableValueType},
	analyzer.NonExistentProperty:         {analyzer.UnreadProperty},
	analyzer.TooFewArguments:             {analyzer.InvalidArgument},
	analyzer.MissingReturnType:           {analyzer.VoidWithoutEffects, analyzer.VoidResultUsed, analyzer.MixedMethodCall, analyzer.MixedConversion, analyzer.InvalidArgument, analyzer.PossiblyInvalidArgument, analyzer.InvalidOperand, analyzer.InvalidReturnStatement, analyzer.PossiblyInvalidReturnStatement, analyzer.PossiblyInvalidFunctionCall, analyzer.ImpossibleCondition, analyzer.RedundantCondition, analyzer.TooWideReturnType, analyzer.UnusedAssignment, analyzer.UnreadVariable},
	analyzer.UselessVoidCast:             {analyzer.UnusedPureResult},
	analyzer.UnusedClosureUse:            {analyzer.UnusedClosureUse, analyzer.UnreadVariable, analyzer.UnusedForeachValue, analyzer.RedundantAssignment, analyzer.UnusedConstructorParameter, analyzer.UnusedLocalParameter, analyzer.RedundantCondition},
	analyzer.UnnecessaryCoalesce:         {analyzer.TooWideReturnType, analyzer.UnreadVariable},
	analyzer.UselessCast:                 {analyzer.ImpossibleCondition, analyzer.RedundantCondition},
	analyzer.IncorrectClassCase:          {analyzer.ImpossibleCondition, analyzer.RedundantCondition, analyzer.UnreachableCode},
}

// naming are the rules whose fixes make a name or a member known, of which any rule may then have more to say.
var naming = []analyzer.Code{analyzer.NonExistentClass, analyzer.NonExistentFunction, analyzer.NonExistentConstant, analyzer.NonExistentMethod, analyzer.NonExistentProperty}

func issuesOf(t *testing.T, s *session.Session, path string) (seen session.Inspection, count map[string]int) {
	t.Helper()
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	count = map[string]int{}
	for _, issue := range seen.Issues() {
		count[told(issue)]++
	}
	return seen, count
}

// tried applies each fix of a file by itself and looks at what the analyzer then finds.
func tried(t *testing.T, s *session.Session, path, name string, use func(analyzer.Issue, fixes.Fix)) {
	t.Helper()
	seen, before := issuesOf(t, s, path)
	src := seen.Src
	issues := slices.Clone(seen.Issues())
	offered := make([][]fixes.Fix, len(issues))
	for i, issue := range issues {
		offered[i] = fixes.For(s, path, seen, issue)
	}
	for i, issue := range issues {
		about := told(issue)
		fixed := issue.Code
		for _, fix := range offered[i] {
			was, err := s.Source(fix.Path)
			if err != nil {
				t.Fatal(err)
			}
			out, err := fix.Edits.Apply(was)
			if err == nil {
				_, err = s.Set(fix.Path, out)
			}
			if err != nil {
				t.Errorf(errFix, name, fix.Title, issue.Code, issue.Message(), err, out)
				continue
			}
			again, after := issuesOf(t, s, path)
			if err := again.Tree.Err(name, again.Src); err != nil && seen.Tree.Clean() {
				t.Errorf(errFix, name, fix.Title, issue.Code, issue.Message(), err, golden.Diff(out, src))
			}
			if after[about] >= before[about] && !slices.Contains(followed(fixed), fixed) {
				t.Errorf(errStays, name, fix.Title, issue.Code, issue.Message(), golden.Diff(out, src))
			}
			for _, issue := range again.Issues() {
				if other := told(issue); after[other] > before[other] && !slices.Contains(followed(fixed), issue.Code) && !slices.Contains(naming, fixed) {
					t.Errorf(errNew, name, fix.Title, fixed, about, other, golden.Diff(out, src))
				}
			}
			use(issue, fix)
			if _, err := s.Set(fix.Path, was); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestFixes(t *testing.T) {
	root, s := opened(t)
	var out strings.Builder
	used := map[analyzer.Code]bool{}
	for _, path := range s.Files() {
		seen, _ := issuesOf(t, s, path)
		name := filepath.ToSlash(strings.TrimPrefix(path, root+string(filepath.Separator)))
		tried(t, s, path, name, func(issue analyzer.Issue, fix fixes.Fix) {
			used[issue.Code] = true
			choice := token.TextNone
			if fix.Choice {
				choice = lineChoice
			}
			fmt.Fprintf(&out, lineFix, name, issue.Message(), fix.Title, choice)
			out.WriteString(shownEdits(seen.Src, fix.Edits))
		})
	}
	golden.Check(t, written, out.String())
	for _, code := range fixes.Codes() {
		if !used[code] {
			t.Errorf(errNone, code)
		}
	}
}

// TestFixesOfCorpus tries the fixes on all code that the analyzer is tested with.
func TestFixesOfCorpus(t *testing.T) {
	var files []string
	err := filepath.WalkDir(corpus, func(path string, d fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(path) == phpFiles {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for shard := range shards {
		t.Run(strconv.Itoa(shard), func(t *testing.T) {
			t.Parallel()
			root, s := opened(t)
			path := filepath.Join(root, corpusFile)
			for i := shard; i < len(files); i += shards {
				src, err := os.ReadFile(files[i])
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.Set(path, string(src)); err != nil {
					t.Fatal(err)
				}
				tried(t, s, path, files[i], func(analyzer.Issue, fixes.Fix) {})
				fixedAll(t, s, path, files[i], func(int, string) {})
			}
		})
	}
}
