package difftest

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

type Finding struct {
	Path       string
	Line       int
	Identifier string
	Message    string
	Repeats    int
	span       span
	shared     string
}

type span struct {
	firstColumn, lastLine, lastColumn int
}

type phpstanReport struct {
	Files map[string]struct {
		Messages []struct {
			Message    string `json:"message"`
			Line       int    `json:"line"`
			Identifier string `json:"identifier"`
		} `json:"messages"`
	} `json:"files"`
	Errors []string `json:"errors"`
}

type psalmIssue struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	FilePath   string `json:"file_path"`
	LineFrom   int    `json:"line_from"`
	LineTo     int    `json:"line_to"`
	ColumnFrom int    `json:"column_from"`
	ColumnTo   int    `json:"column_to"`
}

const (
	traitContext     = " (in context of "
	errorSeparator   = "; "
	errDecodePHPStan = "decoding the PHPStan report: %w"
	errDecodePsalm   = "decoding the Psalm report: %w"
	errGeneral       = "the PHPStan report has errors outside files: %s"

	psalmUnknownReturn  = "Could not infer a return type"
	psalmPossiblyReturn = "Possibly-mixed return value"
)

func parsePHPStan(r io.Reader) ([]Finding, error) {
	var rep phpstanReport
	if err := json.NewDecoder(r).Decode(&rep); err != nil {
		return nil, fmt.Errorf(errDecodePHPStan, err)
	}
	if len(rep.Errors) > 0 {
		return nil, fmt.Errorf(errGeneral, strings.Join(rep.Errors, errorSeparator))
	}
	var findings []Finding
	for file, f := range rep.Files {
		path, _, _ := strings.Cut(file, traitContext)
		for _, m := range f.Messages {
			findings = append(findings, Finding{Path: path, Line: m.Line, Identifier: m.Identifier, Message: m.Message})
		}
	}
	return sortFindings(findings), nil
}

func parsePsalm(r io.Reader) ([]Finding, error) {
	var issues []psalmIssue
	if err := json.NewDecoder(r).Decode(&issues); err != nil {
		return nil, fmt.Errorf(errDecodePsalm, err)
	}
	findings := make([]Finding, len(issues))
	for i, issue := range issues {
		if issue.Message == psalmPossiblyReturn {
			issue.Message = psalmUnknownReturn
		}
		findings[i] = Finding{Path: issue.FilePath, Line: issue.LineFrom, Identifier: issue.Type, Message: issue.Message, span: span{issue.ColumnFrom, issue.LineTo, issue.ColumnTo}}
	}
	return sortFindings(findings), nil
}

func sortFindings(findings []Finding) []Finding {
	slices.SortFunc(findings, func(a, b Finding) int { return cmp.Or(compareFindings(a, b), compareSpans(a.span, b.span)) })
	distinct := findings[:0]
	for _, f := range findings {
		if last := len(distinct) - 1; last >= 0 && compareFindings(distinct[last], f) == 0 {
			distinct[last].Repeats++
			continue
		}
		distinct = append(distinct, f)
	}
	return distinct
}

func compareSpans(a, b span) int {
	return cmp.Or(cmp.Compare(a.firstColumn, b.firstColumn), cmp.Compare(a.lastLine, b.lastLine), cmp.Compare(a.lastColumn, b.lastColumn))
}

func compareFindings(a, b Finding) int {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line),
		cmp.Compare(a.Identifier, b.Identifier), cmp.Compare(a.Message, b.Message))
}
