// Package gherkin reads .feature files: the scenarios of a feature with their steps, tags and rows
// of examples, each with its place. It reads them in any language that Cucumber has the words of.
//
// It takes a line for what it starts with, as Cucumber and Behat do, and tells nothing of what is
// wrong: a line that is nothing else is a description.
package gherkin

import (
	"bytes"
	"iter"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const noRow = -1

// Extension is what the names of the files end in.
const Extension = ".feature"

// Range is a part of one of the lists of a Document, from its first item to the one after its last.
type Range struct{ From, To uint32 }

// Document is what a file holds, in the order that it is written.
type Document struct {
	// Language is the one that the file says it is in, or that which it is taken for.
	Language string
	// Feature is empty when the file has none.
	Feature     Heading
	Rules       []Heading
	Backgrounds []Background
	Scenarios   []Scenario
	// Rows are those of the examples, without the first of each table, which names the columns.
	Rows  []Row
	Steps []Step
	Tags  []Tag
}

// Heading is a line with a keyword and a title.
type Heading struct {
	Title string
	// Span begins at the keyword and ends with what the heading is of.
	Span ast.Span
	// Tags are the ones written at it.
	Tags Range
}

// Background has the steps that run before every scenario of the feature, or of a rule.
type Background struct {
	Heading
	// Rule is the place in Rules of the one it is in, and -1 when it is in none.
	Rule  int32
	Steps Range
}

// Scenario is a scenario or an outline of some, which runs once for each of its Rows.
type Scenario struct {
	Heading
	// Rule is the place in Rules of the one it is in, and -1 when it is in none.
	Rule    int32
	Steps   Range
	Rows    Range
	Outline bool
}

// Row is a row of examples with the tags of its table.
type Row struct {
	Span ast.Span
	Tags Range
}

// Step is a line that a scenario runs.
type Step struct {
	Text string
	Span ast.Span
	Kind StepKind
}

// StepKind is what a step is for, by its keyword.
type StepKind uint8

const (
	// Any is a step written with *, or by a word that a language has for several kinds.
	Any StepKind = iota
	Given
	When
	Then
	And
	But
	numStepKinds
)

const (
	nameAny   = "Any"
	nameGiven = "Given"
	nameWhen  = "When"
	nameThen  = "Then"
	nameAnd   = "And"
	nameBut   = "But"
)

var stepNames = [numStepKinds]string{Any: nameAny, Given: nameGiven, When: nameWhen, Then: nameThen, And: nameAnd, But: nameBut}

func (k StepKind) String() string { return stepNames[k] }

// Tag is a tag, whose Name is without the @.
type Tag struct {
	Name string
	Span ast.Span
}

// TagsOf gives the tags that count for a scenario: its own, and those of its rule and feature,
// which come first.
func (d *Document) TagsOf(s Scenario) iter.Seq[Tag] {
	return func(yield func(Tag) bool) {
		ranges := [...]Range{d.Feature.Tags, {}, s.Tags}
		if s.Rule >= 0 {
			ranges[1] = d.Rules[s.Rule].Tags
		}
		for _, r := range ranges {
			for _, tag := range d.Tags[r.From:r.To] {
				if !yield(tag) {
					return
				}
			}
		}
	}
}

// Run is one time that a scenario runs. Row is the place in Rows of the one that an outline runs
// with, and -1 for a scenario that is none.
type Run struct {
	Scenario int
	Row      int
}

// Runs gives what runs of the document, in order. An outline without rows does not run.
func (d *Document) Runs() iter.Seq[Run] {
	return func(yield func(Run) bool) {
		for i, s := range d.Scenarios {
			if !s.Outline {
				if !yield(Run{Scenario: i, Row: noRow}) {
					return
				}
				continue
			}
			for row := s.Rows.From; row < s.Rows.To; row++ {
				if !yield(Run{Scenario: i, Row: int(row)}) {
					return
				}
			}
		}
	}
}

// Cells gives what the text of a row has between its bars.
func Cells(row string) iter.Seq[string] {
	return func(yield func(string) bool) {
		var cell []byte
		inside := false
		for i := 0; i < len(row); i++ {
			switch c := row[i]; {
			case c == token.CharVerticalBar:
				if inside && !yield(string(bytes.TrimSpace(cell))) {
					return
				}
				inside, cell = true, cell[:0]
			case c == token.CharBackslash && i+1 < len(row) && (row[i+1] == token.CharVerticalBar || row[i+1] == token.CharBackslash):
				i++
				cell = append(cell, row[i])
			default:
				cell = append(cell, c)
			}
		}
	}
}
