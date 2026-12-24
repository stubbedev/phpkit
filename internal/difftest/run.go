package difftest

import (
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/stubbedev/phpkit/analyzer"
)

type Tool uint8

const (
	PHPStan Tool = iota
	Psalm
	numTools
)

const (
	toolPHPStan = "phpstan"
	toolPsalm   = "psalm"
)

var (
	toolNames = [numTools]string{PHPStan: toolPHPStan, Psalm: toolPsalm}
	mappings  = [numTools]mapping{PHPStan: newMapping(analyzer.PHPStanIdentifiers()), Psalm: newMapping(analyzer.PsalmIssueTypes())}
	parsers   = [numTools]func(io.Reader) ([]Finding, error){PHPStan: parsePHPStan, Psalm: parsePsalm}
	features  = [numTools]analyzer.Feature{PHPStan: analyzer.FeatureReportMagicMethods | analyzer.FeatureReportMagicProperties | analyzer.FeatureTrustCallables, Psalm: analyzer.BleedingEdge | analyzer.FeatureTrustCallables}
	pragmas   = [numTools]analyzer.Pragmas{PHPStan: analyzer.PHPStanPragmas, Psalm: analyzer.PsalmPragmas}
)

func (t Tool) String() string { return toolNames[t] }

func (t Tool) Features() analyzer.Feature { return features[t] }

func (t Tool) Pragmas() analyzer.Pragmas { return pragmas[t] }

func (t Tool) ParseReport(r io.Reader) ([]Finding, error) { return parsers[t](r) }

type Run struct {
	Name   string
	Tool   Tool
	Level  analyzer.Level
	Config string
}

const (
	runsName      = "runs"
	runLayout     = "name tool level config"
	levelBase     = 10
	levelBits     = 8
	errUnknown    = "unknown tool %q"
	errLevelAbove = "level %d is above the maximum %d"
	errRunTwice   = "run %s is listed twice"

	confirmationsName   = "confirmations"
	confirmationsLayout = "run confirmer"
	errNoSuchRun        = "run %s is not in the runs"
	errSelfConfirmed    = "run %s cannot confirm itself"
	errConfirmerLevel   = "run %s at level %d cannot confirm run %s at the stricter level %d"
	errConfirmedTwice   = "run %s is listed twice as a confirmer of run %s"
)

func ParseRuns(text string) ([]Run, error) {
	var runs []Run
	seen := map[string]bool{}
	err := eachLine(text, runsName, runLayout, func(fields []string) error {
		tool := slices.Index(toolNames[:], fields[1])
		if tool < 0 {
			return fmt.Errorf(errUnknown, fields[1])
		}
		level, err := strconv.ParseUint(fields[2], levelBase, levelBits)
		if err != nil {
			return err
		}
		if analyzer.Level(level) > analyzer.MaxLevel {
			return fmt.Errorf(errLevelAbove, level, analyzer.MaxLevel)
		}
		if seen[fields[0]] {
			return fmt.Errorf(errRunTwice, fields[0])
		}
		seen[fields[0]] = true
		runs = append(runs, Run{Name: fields[0], Tool: Tool(tool), Level: analyzer.Level(level), Config: fields[3]})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return runs, nil
}

func ParseConfirmations(text string, runs []Run) (map[string][]Run, error) {
	byName := make(map[string]Run, len(runs))
	for _, run := range runs {
		byName[run.Name] = run
	}
	confirmers := map[string][]Run{}
	err := eachLine(text, confirmationsName, confirmationsLayout, func(fields []string) error {
		run, ok := byName[fields[0]]
		if !ok {
			return fmt.Errorf(errNoSuchRun, fields[0])
		}
		by, ok := byName[fields[1]]
		switch {
		case !ok:
			return fmt.Errorf(errNoSuchRun, fields[1])
		case by.Name == run.Name:
			return fmt.Errorf(errSelfConfirmed, run.Name)
		case by.Level < run.Level:
			return fmt.Errorf(errConfirmerLevel, by.Name, by.Level, run.Name, run.Level)
		case slices.Contains(confirmers[run.Name], by):
			return fmt.Errorf(errConfirmedTwice, by.Name, run.Name)
		}
		confirmers[run.Name] = append(confirmers[run.Name], by)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return confirmers, nil
}
