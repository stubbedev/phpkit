package difftest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Refuted is a finding of a reference tool that running PHP proves wrong, with
// the script that proves it.
type Refuted struct {
	Tool       string
	Path       string
	Line       int
	Identifier string
	Proof      string
	Message    string
}

const (
	refutedName       = "refuted findings"
	refutedLayout     = "tool path line identifier proof" + openLayout
	errRefutedTwice   = "%s:%d %s is listed twice for %s"
	refutedFieldTool  = 0
	refutedFieldPath  = 1
	refutedFieldLine  = 2
	refutedFieldID    = 3
	refutedFieldProof = 4
	refutedMessage    = 5
)

func ParseRefuted(text string) ([]Refuted, error) {
	var refuted []Refuted
	err := eachLine(text, refutedName, refutedLayout, func(fields []string) error {
		line, err := strconv.Atoi(fields[refutedFieldLine])
		if err != nil {
			return err
		}
		next := Refuted{Tool: fields[refutedFieldTool], Path: fields[refutedFieldPath], Line: line, Identifier: fields[refutedFieldID], Proof: fields[refutedFieldProof], Message: strings.Join(fields[refutedMessage:], fieldSeparator)}
		if slices.ContainsFunc(refuted, func(r Refuted) bool {
			return r.Tool == next.Tool && r.Path == next.Path && r.Line == next.Line && r.Identifier == next.Identifier &&
				(strings.Contains(r.Message, next.Message) || strings.Contains(next.Message, r.Message))
		}) {
			return fmt.Errorf(errRefutedTwice, next.Path, next.Line, next.Identifier, next.Tool)
		}
		refuted = append(refuted, next)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return refuted, nil
}

func (r Refuted) covers(f Finding) bool {
	return r.Path == f.Path && r.Line == f.Line && r.Identifier == f.Identifier && strings.Contains(f.Message, r.Message)
}

// WithoutRefuted is the findings of the tool PHP does not disprove.
func (t Tool) WithoutRefuted(findings []Finding, refuted []Refuted) []Finding {
	return slices.DeleteFunc(slices.Clone(findings), func(f Finding) bool {
		return slices.ContainsFunc(refuted, func(r Refuted) bool { return r.Tool == t.String() && r.covers(f) })
	})
}

// ReportedIn tells whether one of the findings is the refuted one.
func (r Refuted) ReportedIn(findings []Finding) bool { return slices.ContainsFunc(findings, r.covers) }
