package gherkin

import (
	_ "embed"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	english      = "en"
	fieldSplit   = "\t"
	keywordSplit = "|"
	keywordAny   = "* "
)

// languages has a line for each language: its code, and then the keywords for each of the columns
// below, as Cucumber has them in gherkin-languages.json.
//
//go:embed languages.tsv
var languages string

type column uint8

const (
	columnFeature column = iota
	columnBackground
	columnRule
	columnScenario
	columnOutline
	columnExamples
	columnSteps
	numColumns = columnSteps + column(numStepKinds) - 1
)

// dialect are the keywords of a language.
type dialect struct {
	name    string
	columns [numColumns]string
}

func dialectOf(name string) (dialect, bool) {
	at := 0
	if !strings.HasPrefix(languages, name+fieldSplit) {
		at = strings.Index(languages, token.TextNewline+name+fieldSplit) + len(token.TextNewline)
		if at < len(token.TextNewline) {
			return dialect{}, false
		}
	}
	line, _, _ := strings.Cut(languages[at:], token.TextNewline)
	found := dialect{name: name}
	_, rest, _ := strings.Cut(line, fieldSplit)
	for i := range found.columns {
		found.columns[i], rest, _ = strings.Cut(rest, fieldSplit)
	}
	return found, true
}

// heads gives the title of a line that starts with a keyword and a colon.
func (d dialect) heads(line string, by column) (title string, ok bool) {
	for keyword := range strings.SplitSeq(d.columns[by], keywordSplit) {
		if rest, found := strings.CutPrefix(line, keyword); found && strings.HasPrefix(rest, colon) {
			return strings.TrimSpace(rest[len(colon):]), true
		}
	}
	return token.TextNone, false
}

// step gives the kind and the text of a line that starts with the longest keyword of a step.
func (d dialect) step(line string) (kind StepKind, text string, ok bool) {
	longest := 0
	for each := Given; each < numStepKinds; each++ {
		for keyword := range strings.SplitSeq(d.columns[columnSteps+column(each-Given)], keywordSplit) {
			if len(keyword) < longest || !strings.HasPrefix(line, keyword) {
				continue
			}
			if len(keyword) == longest {
				kind = Any
				continue
			}
			kind, longest = each, len(keyword)
		}
	}
	if strings.HasPrefix(line, keywordAny) {
		kind = Any
	}
	return kind, strings.TrimSpace(line[longest:]), longest > 0
}
