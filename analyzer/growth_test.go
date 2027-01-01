package analyzer_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"weak"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	growthCases     = "growth.txt"
	growthSource    = "growth.php"
	growthRepeats   = 100
	growthLimit     = 3
	growthOperands  = 100
	bytesLimit      = 2
	operandFacts    = 8
	countedClass    = "Growth\\A"
	countedMethod   = "g"
	conditionCases  = "conditions.txt"
	traitSource     = "growthtrait.php"
	traitValue      = "/* value */"
	traitCases      = "traitusers.txt"
	traitUsers      = 250
	usersScale      = 4
	usersLimit      = 6
	allocatingCases = "allocating.txt"
	allocatingTimes = 200
	allocatingLimit = allocatingTimes / 2
	linkedCases     = "linkedobjects.txt"
	linkedObjects   = 20
	linkedScale     = 3
	linkedLimit     = linkedScale + 1
	aliasSource     = "aliases.php"
	aliasCases      = "aliases.txt"
	aliasRepeats    = 20
	aliasRuns       = 5
	aliasLimit      = 2 * aliasRepeats
	takenSource     = "takenover.php"
	takenCases      = "takenover.txt"
	takenMethods    = 20
	userFile        = "user@.php"
	sharedCases     = "sharedbodies.txt"
	sharedFile      = "shared.php"
	onceCases       = "followedonce.txt"
	onceRepeats     = 20
	joinsSource     = "growthjoins.php"
	joinsCases      = "growthjoins.txt"
	joinsItems      = "/* items */"
	joinsSeparator  = ", "
	foldedCases     = "folded.txt"
	foldedFiles     = "foldedfiles.txt"
	foldedFile      = "folded@.php"
	foldedOpening   = token.TextOpenTag + token.TextNewline
	foldedSteps     = 24
	foldedBytes     = 128 << 20
	nestedCases     = "nested.txt"
	nestedTop       = "nestedtop.php"
	walkedCases     = "calledwalks.txt"
	evaluatedCases  = "evaluations.txt"
	walkedSource    = "calledwalks.php"
	nestedCall      = "(new A)->g()"
	nestedSteps     = 14
	manyNamesCases  = "manynames.txt"
	manyNames       = 300
	straightCases   = "straight.txt"
	templateCases   = "straighttemplates.txt"
	straightPsalm   = "straightpsalm.txt"
	straightProof   = "straightproof.txt"
	straightFields  = 6
	straightSought  = 3
	inferringCases  = "straightundeclared.txt"
	straightRepeats = 400
	comparingCases  = "straightconstants.txt"
	writingCases    = "straightwrites.txt"
	contractCases   = "straightcontracts.txt"
	chainCases      = "straightchains.txt"
	chainLinks      = 4
	comparingTimes  = 40
	inferringTimes  = 100
	bodyCases       = "bodies.txt"
	lateCases       = "lateclauses.txt"
	lateClauses     = 100
	straightScale   = 4
	deepLevels      = 50
	straightLimit   = 5
	collections     = 3
	configuredPlain = "plain"
	configuredPsalm = "psalm"
	configuredProof = "proof"
	configuredTop   = "top"
	nestedReads     = 1 << (nestedSteps - 1)
	fewestJoins     = 4
	mostJoins       = 16
	joinsLimit      = 4
	errAllocating   = "analysing %d repetitions again allocates %v times"
	errLinked       = "%d objects that hold each other are followed %d times, %d are %d times"
	errAliases      = "analysing %d aliases of an object again allocates %v times"
	errGrowth       = "%d repetitions carry %d facts through their branches, %d carry %d"
	errBytes        = "a condition of %d operands takes %d bytes, one of %d takes %d"
	errFacts        = "a condition of %d operands carries %d facts"
	errCalls        = "the calls in a condition of %d operands are asked about %d times, in one of %d %d times"
	errJoins        = "%d branches build %d types, %d branches %d"
	errFolded       = "%d steps take %d bytes, want at most %d"
	errDepth        = "an array of %d levels behind %d others is found to have %d"
	errWidening     = "widening arrays of %d levels relates %d pairs and looks at %d levels, of %d levels %d and %d"
	errNoCase       = "%s names %s, which is no case of %s"
	errStraight     = "%d repetitions look at %d %s, %d at %d"
	errUnsought     = "%d repetitions look at only %d %s, want %d for each"
	errUnthrown     = "after %d clauses %d declared exceptions are never thrown, want %s"
	errTables       = "%d tables of references are not given back"
	errChunks       = "%d chunks of variables are not given back"
	errTree         = "%s: the tree of a file is held on to after its analysis"
	errNested       = "%d levels read the innermost call %d times, want 1 to %d"
	errEvaluated    = "a call is evaluated %d times, want %s"
	errShared       = "the first user of a body searches %d bytes of code, the second %d, want some and none"
	errOnce         = "one repetition searches %d bytes of code, %d search %d, want %d more for each"
	errUsers        = "the types of a trait with %d users take %d bytes, with %d users %d"
)

func growing(t testing.TB, source, body string, extenders ...analyzer.Extender) (*analyzer.Analyzer, analyzer.Input) {
	return growingWith(t, analyzer.Configure(analyzer.MaxLevel), source, body, extenders...)
}

func growingWith(t testing.TB, cfg analyzer.Config, source, body string, extenders ...analyzer.Extender) (*analyzer.Analyzer, analyzer.Input) {
	b := codextest.NewBuilder(t, nil, token.PHP84)
	f := b.Add(growthSource, strings.Replace(source, casefile.Place, body, 1))
	cfg.Extenders = extenders
	return analyzer.New(b.Codebase, cfg), f.Input()
}

func counting(calls *int) analyzer.Extender {
	return func(*codex.Codebase) analyzer.Extensions {
		return analyzer.Extensions{ReturnTypes: []analyzer.ReturnTypeExtension{callCounter{calls}}}
	}
}

type callCounter struct{ calls *int }

func (callCounter) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: countedClass, Name: countedMethod}}
}

func (c callCounter) ReturnType(analyzer.Call) (types.Type, bool) {
	*c.calls++
	return types.Type{}, false
}

func repeated(text, separator string, repeats int) string {
	var all strings.Builder
	for i := range repeats {
		if i > 0 {
			all.WriteString(separator)
		}
		all.WriteString(strings.ReplaceAll(text, casefile.Number, strconv.Itoa(i)))
	}
	return all.String()
}

func factsThroughBranches(t *testing.T, source, statement string, repeats int) int {
	a, in := growing(t, source, repeated(statement, token.TextNewline, repeats))
	return repeats * a.FactsCarried(in)
}

func ofOperands(condition []string, operands int) string {
	prepared := repeated(condition[0], token.TextNewline, operands)
	joined := repeated(condition[1], condition[2], operands)
	return prepared + strings.Replace(condition[3], casefile.Number, joined, 1)
}

func callsThroughCondition(t *testing.T, source string, condition []string, operands int) int {
	calls := 0
	a, in := growing(t, source, ofOperands(condition, operands), counting(&calls))
	a.File(in)
	return calls
}

func bytesThroughCondition(t *testing.T, source string, condition []string, operands int) uint64 {
	a, in := growing(t, source, ofOperands(condition, operands))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	a.File(in)
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func typesOfTraitUsers(t *testing.T, source string, c []string, users int) int {
	b := codextest.NewBuilder(t, nil, token.PHP84)
	body := strings.Replace(source, traitValue, c[1], 1)
	f := b.Add(traitSource, strings.Replace(body, casefile.Place, repeated(c[2], token.TextNewline, users), 1))
	arena := types.NewArena()
	analyzer.New(b.Codebase, analyzer.Configure(analyzer.MaxLevel)).Inspect(f.Input(), arena)
	return arena.Size()
}

func typesOfJoins(t *testing.T, source string, c []string, branches int) int {
	body := strings.Replace(c[1], joinsItems, repeated(c[2], joinsSeparator, branches), 1)
	body = strings.Replace(body, casefile.Place, repeated(c[3], token.TextNewline, branches), 1)
	a, in := growing(t, source, body)
	arena := types.NewArena()
	a.Inspect(in, arena)
	return arena.Size()
}

func growthTemplate(t testing.TB) string { return readTemplate(t, growthSource) }

func readTemplate(t testing.TB, name string) string {
	source, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func aliasing(t testing.TB, source string, c []string) func() {
	a, in := growing(t, source, repeated(c[1], token.TextNewline, aliasRepeats)+repeated(c[2], token.TextNewline, aliasRepeats))
	arena := types.NewArena()
	inspect := func() {
		arena.Reset()
		a.Inspect(in, arena)
	}
	inspect()
	return inspect
}

func TestAliasesAllocateNothingPerStatement(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	source := readTemplate(t, aliasSource)
	for _, c := range casefile.Fixed(t, aliasCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			if got := testing.AllocsPerRun(aliasRuns, aliasing(t, source, c)); got > aliasLimit {
				t.Errorf(errAliases, aliasRepeats, got)
			}
		})
	}
}

// TestObjectsHeldByEachOtherAreFollowedOnce has objects of which each write reaches all others.
func TestObjectsHeldByEachOtherAreFollowedOnce(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnableProofRules()
	for _, c := range casefile.Fixed(t, linkedCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			followed := func(objects int) int {
				a, in := growingWith(t, cfg, c[1], repeated(c[2], token.TextNewline, objects))
				return a.ObjectsFollowed(in)
			}
			few, many := followed(linkedObjects), followed(linkedScale*linkedObjects)
			t.Logf(errLinked, linkedObjects, few, linkedScale*linkedObjects, many)
			if few == 0 || many > linkedLimit*few {
				t.Errorf(errLinked, linkedObjects, few, linkedScale*linkedObjects, many)
			}
		})
	}
}

// TestRepeatedCodeAllocatesNothingAgain has an analyzer that knows the code already.
func TestRepeatedCodeAllocatesNothingAgain(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	for _, c := range casefile.Fixed(t, allocatingCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			a, in := growing(t, c[1], repeated(c[2], token.TextNewline, allocatingTimes))
			again := func() { a.File(in) }
			again()
			if got := testing.AllocsPerRun(aliasRuns, again); got > allocatingLimit {
				t.Errorf(errAllocating, allocatingTimes, got)
			}
		})
	}
}

func BenchmarkInspectAliases(b *testing.B) {
	source := readTemplate(b, aliasSource)
	for _, c := range casefile.Fixed(b, aliasCases, 3) {
		b.Run(c[0], func(b *testing.B) {
			inspect := aliasing(b, source, c)
			b.ReportAllocs()
			for b.Loop() {
				inspect()
			}
		})
	}
}

func BenchmarkFirstInspectOfTraitUsers(b *testing.B) {
	source := readTemplate(b, takenSource)
	for _, c := range casefile.Fixed(b, takenCases, 2) {
		project := codextest.NewBuilder(b, nil, token.PHP84)
		trait := project.Add(takenSource, strings.Replace(source, casefile.Place, repeated(c[1], token.TextNewline, takenMethods), 1))
		for i := range traitUsers {
			number := strconv.Itoa(i)
			project.Add(strings.ReplaceAll(userFile, casefile.Number, number), strings.ReplaceAll(c[0], casefile.Number, number))
		}
		in := trait.Input()
		b.ReportAllocs()
		for b.Loop() {
			analyzer.New(project.Codebase, analyzer.Configure(analyzer.MaxLevel)).Inspect(in, types.NewArena())
		}
	}
}

func TestFactsThroughRepeatedStatementsGrowLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, growthCases, 2) {
		t.Run(c[0], func(t *testing.T) {
			t.Parallel()
			once, twice := factsThroughBranches(t, source, c[1], growthRepeats), factsThroughBranches(t, source, c[1], 2*growthRepeats)
			if twice > growthLimit*once {
				t.Errorf(errGrowth, growthRepeats, once, 2*growthRepeats, twice)
			}
		})
	}
}

func TestBytesOfLongConditionsGrowLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, conditionCases, 5) {
		t.Run(c[0], func(t *testing.T) {
			once, twice := bytesThroughCondition(t, source, c[1:], growthOperands), bytesThroughCondition(t, source, c[1:], 2*growthOperands)
			if twice > bytesLimit*once {
				t.Errorf(errBytes, growthOperands, once, 2*growthOperands, twice)
			}
		})
	}
}

func TestFactsOfLongConditionsGrowLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, conditionCases, 5) {
		t.Run(c[0], func(t *testing.T) {
			a, in := growing(t, source, ofOperands(c[1:], growthOperands))
			if facts := a.FactsCarried(in); facts > operandFacts*growthOperands {
				t.Errorf(errFacts, growthOperands, facts)
			}
		})
	}
}

func TestCallsInLongConditionsAreAskedAboutLinearly(t *testing.T) {
	source := growthTemplate(t)
	for _, c := range casefile.Fixed(t, conditionCases, 5) {
		t.Run(c[0], func(t *testing.T) {
			once, twice := callsThroughCondition(t, source, c[1:], growthOperands), callsThroughCondition(t, source, c[1:], 2*growthOperands)
			if twice > growthLimit*once {
				t.Errorf(errCalls, 2*growthOperands, twice, growthOperands, once)
			}
		})
	}
}

func TestTypesOfTraitUsersGrowLinearly(t *testing.T) {
	source := readTemplate(t, traitSource)
	for _, c := range casefile.Fixed(t, traitCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			few, many := typesOfTraitUsers(t, source, c, traitUsers), typesOfTraitUsers(t, source, c, usersScale*traitUsers)
			if many > usersLimit*few {
				t.Errorf(errUsers, traitUsers, few, usersScale*traitUsers, many)
			}
		})
	}
}

func TestTypesOfJoinedBranchesGrowPolynomially(t *testing.T) {
	source := readTemplate(t, joinsSource)
	for _, c := range casefile.Fixed(t, joinsCases, 4) {
		t.Run(c[0], func(t *testing.T) {
			few := typesOfJoins(t, source, c, fewestJoins)
			for branches := 2 * fewestJoins; branches <= mostJoins; branches *= 2 {
				many := typesOfJoins(t, source, c, branches)
				if many > joinsLimit*few {
					t.Fatalf(errJoins, branches/2, few, branches, many)
				}
				t.Logf(errJoins, branches/2, few, branches, many)
				few = many
			}
		})
	}
}

func foldedText(c []string) string {
	return foldedOpening + nestedText(c[0], c[1], casefile.Numbered(c[2], foldedSteps), c[3], c[4], foldedSteps)
}

func nestedText(before, step, innermost, closing, after string, depth int) string {
	var steps, closings strings.Builder
	for at := range depth {
		steps.WriteString(token.TextNewline + casefile.Numbered(step, at+1))
		closings.WriteString(token.TextNewline + casefile.Numbered(closing, depth-at))
	}
	return before + steps.String() + token.TextNewline + innermost + closings.String() + after
}

func foldedAcross(c []string) []string {
	files := []string{foldedOpening + c[0]}
	for step := range foldedSteps {
		files = append(files, foldedOpening+casefile.Numbered(c[1], step+1))
	}
	return append(files, foldedOpening+casefile.Numbered(c[2], foldedSteps))
}

func bytesOfFolding(t *testing.T, sources ...string) uint64 {
	b := codextest.NewBuilder(t, nil, token.PHP84)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var last codextest.File
	for i, source := range sources {
		last = b.Add(strings.ReplaceAll(foldedFile, casefile.Number, strconv.Itoa(i)), source)
	}
	analyzer.New(b.Codebase, analyzer.Configure(analyzer.MaxLevel)).File(last.Input())
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func TestFoldedValuesStayBounded(t *testing.T) {
	cases := map[string][]string{}
	for _, c := range casefile.Fixed(t, foldedCases, 6) {
		cases[c[0]] = []string{foldedText(c[1:])}
	}
	for _, c := range casefile.Fixed(t, foldedFiles, 4) {
		cases[foldedFiles+c[0]] = foldedAcross(c[1:])
	}
	for name, sources := range cases {
		t.Run(name, func(t *testing.T) {
			if bytes := bytesOfFolding(t, sources...); bytes > foldedBytes {
				t.Errorf(errFolded, foldedSteps, bytes, foldedBytes)
			} else {
				t.Logf(errFolded, foldedSteps, bytes, foldedBytes)
			}
		})
	}
}

func TestReadsOfNestedCodeGrowPolynomially(t *testing.T) {
	plain := func(*analyzer.Config) {}
	for name, at := range map[string]struct {
		file   string
		enable func(*analyzer.Config)
	}{
		configuredPlain: {growthSource, plain},
		configuredPsalm: {growthSource, (*analyzer.Config).EnablePsalmRules},
		configuredProof: {growthSource, (*analyzer.Config).EnableProofRules},
		configuredTop:   {nestedTop, plain},
	} {
		source := readTemplate(t, at.file)
		for _, c := range casefile.Fixed(t, nestedCases, 5) {
			t.Run(filepath.Join(name, c[0]), func(t *testing.T) {
				t.Parallel()
				cfg := analyzer.Configure(analyzer.MaxLevel)
				at.enable(&cfg)
				calls := 0
				a, in := growingWith(t, cfg, source, nestedText(c[1], c[2], nestedCall, c[3], c[4], nestedSteps), counting(&calls))
				a.File(in)
				if calls == 0 || calls > nestedReads {
					t.Errorf(errNested, nestedSteps, calls, nestedReads)
				}
			})
		}
	}
}

// TestMethodsAreWalkedForWhatTheyAssign counts how often a method is walked that is
// called on $this: once more than for its own issues only if it may assign a property.
func TestMethodsAreWalkedForWhatTheyAssign(t *testing.T) {
	eachEvaluates(t, walkedSource, walkedCases)
}

// TestExpressionsAreEvaluatedAsOftenAsKnown counts the evaluations of an expression in each
// kind of code around it. A case that takes fewer than it says is to say so.
func TestExpressionsAreEvaluatedAsOftenAsKnown(t *testing.T) {
	eachEvaluates(t, growthSource, evaluatedCases)
}

func eachEvaluates(t *testing.T, template, cases string) {
	source := readTemplate(t, template)
	for _, c := range casefile.Fixed(t, cases, 3) {
		t.Run(c[0], func(t *testing.T) {
			calls := 0
			a, in := growing(t, source, c[2], counting(&calls))
			a.File(in)
			if strconv.Itoa(calls) != c[1] {
				t.Errorf(errEvaluated, calls, c[1])
			}
		})
	}
}

func TestWritesReachEveryNameOfAnObject(t *testing.T) {
	for _, c := range casefile.Fixed(t, manyNamesCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			a, in := straightFile(t, analyzer.Configure(analyzer.MaxLevel), c, manyNames)
			for _, issue := range a.File(in).Issues() {
				t.Error(issue.Message())
			}
		})
	}
}

func straightFile(t testing.TB, cfg analyzer.Config, c []string, repeats int) (*analyzer.Analyzer, analyzer.Input) {
	b := codextest.NewBuilder(t, nil, token.PHP84)
	f := b.Add(growthSource, casefile.Repeated(c[1], c[2], repeats))
	return analyzer.New(b.Codebase, cfg), f.Input()
}

func straightWork(t *testing.T, cfg analyzer.Config, c []string, repeats int) map[string]int {
	a, in := straightFile(t, cfg, c, repeats)
	return a.Work(in)
}

func TestStraightCodeGrowsLinearly(t *testing.T) {
	straightGrowsLinearly(t, straightCases, analyzer.Configure(analyzer.MaxLevel), straightRepeats)
}

func forPsalm() analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnablePsalmRules()
	return cfg
}

// TestStraightCodeGrowsLinearlyForPsalm takes the same code with the rules of Psalm,
// which keep more of a type apart and ask more of a statement.
func TestStraightCodeGrowsLinearlyForPsalm(t *testing.T) {
	eachGrowsLinearly(t, straightDiffering(t, straightPsalm), forPsalm(), straightRepeats)
}

// TestStraightCodeGrowsLinearlyForProof takes it with the proof rules, for which code that
// runs elsewhere may write any object.
func TestStraightCodeGrowsLinearlyForProof(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnableProofRules()
	eachGrowsLinearly(t, straightDiffering(t, straightProof), cfg, straightRepeats)
}

// straightDiffering gives the straight code with what is sought of it as a file tells of
// the cases that differ with other rules.
func straightDiffering(t *testing.T, file string) [][]string {
	differs := map[string][]string{}
	for _, c := range casefile.Fixed(t, file, 4) {
		differs[c[0]] = c[1:]
	}
	cases := casefile.Fixed(t, straightCases, straightFields)
	for _, c := range cases {
		if with, ok := differs[c[0]]; ok {
			copy(c[straightSought:], with)
			delete(differs, c[0])
		}
	}
	for name := range differs {
		t.Errorf(errNoCase, file, name, straightCases)
	}
	return cases
}

// TestLackingTemplateArgumentsGrowLinearly has many new objects that lack an argument in one
// body, which is read once for all of them.
func TestLackingTemplateArgumentsGrowLinearly(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features |= analyzer.BleedingEdge
	straightGrowsLinearly(t, templateCases, cfg, straightRepeats)
}

func TestStraightUndeclaredCodeGrowsLinearly(t *testing.T) {
	straightGrowsLinearly(t, inferringCases, inferring(nil), inferringTimes)
}

func TestUnreadWritesGrowLinearly(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.Features |= analyzer.FeatureReportDeadWrites
	straightGrowsLinearly(t, writingCases, cfg, straightRepeats)
}

func TestComparisonsWithConstantsGrowLinearly(t *testing.T) {
	straightGrowsLinearly(t, comparingCases, analyzer.Configure(analyzer.MaxLevel), comparingTimes)
}

func TestComparisonsWithConstantsGrowLinearlyForPsalm(t *testing.T) {
	straightGrowsLinearly(t, comparingCases, forPsalm(), comparingTimes)
}

func TestContractsGrowLinearly(t *testing.T) {
	straightGrowsLinearly(t, contractCases, forPsalm(), straightRepeats)
}

// TestBodiesAreFollowedOnce calls one method on heirs of its class, and functions with what
// their parameter refuses if it is worth following.
func TestBodiesAreFollowedOnce(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnableProofRules()
	searches := func(c []string, repeats int) int {
		a, in := straightFile(t, cfg, c, repeats)
		return a.Searches(in)
	}
	for _, c := range casefile.Fixed(t, onceCases, 4) {
		t.Run(c[0], func(t *testing.T) {
			each, err := strconv.Atoi(c[3])
			if err != nil {
				t.Fatal(err)
			}
			if once, often := searches(c, 1), searches(c, onceRepeats); often-once != each*(onceRepeats-1) {
				t.Errorf(errOnce, once, onceRepeats, often, each)
			}
		})
	}
}

// TestBodiesAreFollowedOnceForAllFiles has two files call what is in a third one.
func TestBodiesAreFollowedOnceForAllFiles(t *testing.T) {
	for _, c := range casefile.Fixed(t, sharedCases, 3) {
		t.Run(c[0], func(t *testing.T) {
			b := codextest.NewBuilder(t, nil, token.PHP84)
			files := []codextest.File{b.Add(sharedFile, c[1]), b.Add(casefile.Numbered(userFile, 1), c[2]), b.Add(casefile.Numbered(userFile, 2), c[2])}
			cfg := analyzer.Configure(analyzer.MaxLevel)
			cfg.EnableProofRules()
			cfg.Load = codextest.SessionLoader(files)
			a := analyzer.New(b.Codebase, cfg)
			if first, second := a.Searches(files[1].Input()), a.Searches(files[2].Input()); first == 0 || second != 0 {
				t.Errorf(errShared, first, second)
			}
		})
	}
}

// TestChainsOfVariablesGrowLinearly has each variable of a chain use the one before twice, of
// which it is asked with the proof rules what it may hold.
func TestChainsOfVariablesGrowLinearly(t *testing.T) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnableProofRules()
	straightGrowsLinearly(t, chainCases, cfg, chainLinks)
}

func straightGrowsLinearly(t *testing.T, cases string, cfg analyzer.Config, repeats int) {
	eachGrowsLinearly(t, casefile.Fixed(t, cases, straightFields), cfg, repeats)
}

func eachGrowsLinearly(t *testing.T, cases [][]string, cfg analyzer.Config, repeats int) {
	most := straightScale * repeats
	for _, c := range cases {
		t.Run(c[0], func(t *testing.T) {
			t.Parallel()
			few, many := straightWork(t, cfg, c, repeats), straightWork(t, cfg, c, most)
			sought, faster := c[straightSought], strings.Fields(c[5])
			times, err := strconv.Atoi(c[4])
			if err != nil {
				t.Fatal(err)
			}
			if many[sought] < times*most {
				t.Errorf(errUnsought, most, many[sought], sought, times)
			}
			for counted := range many {
				t.Logf(errStraight, repeats, few[counted], counted, most, many[counted])
				if linear := many[counted] <= straightLimit*few[counted]; linear == slices.Contains(faster, counted) {
					t.Errorf(errStraight, repeats, few[counted], counted, most, many[counted])
				}
			}
		})
	}
}

func TestWideningDeepArraysGrowsLinearly(t *testing.T) {
	work := func(levels int) (pairs, looked int) {
		a, _ := growing(t, token.TextOpenTag, token.TextNone)
		return a.WorkWideningDeep(levels)
	}
	pairs, levels := work(deepLevels)
	morePairs, moreLevels := work(straightScale * deepLevels)
	if levels == 0 || morePairs > straightLimit*pairs || moreLevels > straightLimit*levels {
		t.Errorf(errWidening, deepLevels, pairs, levels, straightScale*deepLevels, morePairs, moreLevels)
	}
}

func TestDepthsAreForgottenWithTheirTypes(t *testing.T) {
	a, in := growing(t, token.TextOpenTag, token.TextNone)
	for others := range 3 {
		if depth := a.DepthBehind(in, others, deepLevels); depth != deepLevels {
			t.Errorf(errDepth, deepLevels, others, depth)
		}
	}
}

func TestClausesAreDeadWhereverTheyStand(t *testing.T) {
	for _, c := range casefile.Fixed(t, lateCases, 4) {
		t.Run(c[0], func(t *testing.T) {
			for _, clauses := range [...]int{1, lateClauses} {
				a, in := bodyFile(t, casefile.Repeated(c[1], c[2], clauses))
				unthrown := 0
				for _, issue := range a.File(in).Issues() {
					if issue.Code == analyzer.TooWideThrowsType {
						unthrown++
					}
				}
				if strconv.Itoa(unthrown) != c[3] {
					t.Errorf(errUnthrown, clauses, unthrown, c[3])
				}
			}
		})
	}
}

func bodyFile(t *testing.T, source string) (*analyzer.Analyzer, analyzer.Input) {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnablePsalmRules()
	cfg.EnableProofRules()
	cfg.Features |= analyzer.FeatureCheckSwitchCases
	return growingWith(t, cfg, source, token.TextNone)
}

func TestWhatScopesHoldComesBack(t *testing.T) {
	for _, c := range casefile.Fixed(t, bodyCases, 2) {
		t.Run(c[0], func(t *testing.T) {
			a, in := bodyFile(t, c[1])
			if lost := a.ChunksLost(in); lost != 0 {
				t.Errorf(errChunks, lost)
			}
			if lost := a.ReferencesLost(in); lost != 0 {
				t.Errorf(errTables, lost)
			}
		})
	}
}

func TestTreeOfAnalysedFileIsLetGo(t *testing.T) {
	for _, c := range casefile.Fixed(t, bodyCases, 2) {
		var a *analyzer.Analyzer
		var tree weak.Pointer[ast.File]
		t.Run(c[0], func(t *testing.T) {
			analysing, in := bodyFile(t, c[1])
			analysing.File(in)
			a, tree = analysing, weak.Make(in.Tree)
		})
		if isHeld(tree) {
			t.Errorf(errTree, c[0])
		}
		runtime.KeepAlive(a)
	}
}

func isHeld(tree weak.Pointer[ast.File]) bool {
	for range collections {
		runtime.GC()
	}
	return tree.Value() != nil
}
