package readmetest_test

import (
	"fmt"
	"iter"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	_ "github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/token"
)

const (
	rulesFile  = "docs/rules.md"
	rulesHead  = "# Rules\n\nEvery rule, by what turns it on. This page is written by the tests: `go test ./internal/readmetest -update`.\n\nA rule of PHPStan's bleeding edge also needs its feature, see [the analyzer](analyzer.md#features).\n"
	groupHead  = "\n## %s\n"
	noRules    = "\nNo rule of its own: it makes others stricter.\n"
	tableHead  = "\n| Rule | PHPStan | Psalm |\n| --- | --- | --- |\n"
	ruleLine   = "| `%s` | %s | %s |\n"
	quotedName = "`%s`"
	nameSep    = ", "
	levelGroup = "Level %d"

	pluginGroup = "Rules of plugins: only with the plugin"
	strictGroup = "Strict rules: `EnableStrictRules`"
	psalmGroup  = "Psalm rules: `EnablePsalmRules`"
	proofGroup  = "Proof rules: `EnableProofRules`"
	singleGroup = "Off until given a severity"
)

type ruleGroup struct {
	title string
	has   func(analyzer.Code) bool
}

// TestRulesAreListed writes the rules from the table that the analyzer itself goes by.
func TestRulesAreListed(t *testing.T) {
	phpstan, psalm := namesOf(analyzer.PHPStanIdentifiers()), namesOf(analyzer.PsalmIssueTypes())
	var page strings.Builder
	page.WriteString(rulesHead)
	listed := map[analyzer.Code]bool{}
	for _, group := range ruleGroups() {
		var names []string
		for c := range analyzer.Code(analyzer.MaxCodes) {
			if name := c.String(); name != token.TextNone && !listed[c] && group.has(c) {
				listed[c] = true
				names = append(names, fmt.Sprintf(ruleLine, name, quoted(phpstan[c]), quoted(psalm[c])))
			}
		}
		slices.Sort(names)
		fmt.Fprintf(&page, groupHead, group.title)
		if len(names) == 0 {
			page.WriteString(noRules)
			continue
		}
		page.WriteString(tableHead)
		page.WriteString(strings.Join(names, token.TextNone))
	}
	golden.Check(t, filepath.Join(phpref.Root(), rulesFile), page.String())
}

func ruleGroups() []ruleGroup {
	groups := []ruleGroup{{pluginGroup, analyzer.Code.Registered}}
	for level := range analyzer.MaxLevel + 1 {
		groups = append(groups, ruleGroup{fmt.Sprintf(levelGroup, level), turnedOn(analyzer.Configure(level))})
	}
	var strict, psalm, proof analyzer.Config
	strict.EnableStrictRules()
	psalm.EnablePsalmRules()
	proof.EnableProofRules()
	return append(groups,
		ruleGroup{strictGroup, turnedOn(strict)},
		ruleGroup{psalmGroup, turnedOn(psalm)},
		ruleGroup{proofGroup, turnedOn(proof)},
		ruleGroup{singleGroup, func(analyzer.Code) bool { return true }},
	)
}

func turnedOn(cfg analyzer.Config) func(analyzer.Code) bool {
	return func(c analyzer.Code) bool { return cfg.Severities[c] != analyzer.Off }
}

func namesOf(identifiers iter.Seq2[string, []analyzer.Code]) map[analyzer.Code][]string {
	names := map[analyzer.Code][]string{}
	for name, codes := range identifiers {
		for _, c := range codes {
			names[c] = append(names[c], fmt.Sprintf(quotedName, name))
		}
	}
	return names
}

func quoted(names []string) string {
	slices.Sort(names)
	return strings.Join(slices.Compact(names), nameSep)
}
