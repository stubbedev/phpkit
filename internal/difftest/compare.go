package difftest

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
)

type Lines struct {
	First, Last int
}

type Issue struct {
	Path    string
	Lines   Lines
	Code    analyzer.Code
	Message string
}

type Ratio struct {
	Matched, Total int
}

func (r Ratio) Value() float64 {
	if r.Total == 0 {
		return 1
	}
	return float64(r.Matched) / float64(r.Total)
}

func (r Ratio) add(o Ratio) Ratio { return Ratio{r.Matched + o.Matched, r.Total + o.Total} }

type Result struct {
	mapping    mapping
	precision  map[analyzer.Code]Ratio
	recall     map[string]Ratio
	Unexpected []Issue
	Missed     []Finding
	Unmapped   map[string]int
	Unused     []Verified
	verified   []Verified
	used       []bool
}

func (t Tool) Compare(ours []Issue, theirs []Finding, verified []Verified) Result {
	r := Result{mapping: mappings[t], precision: map[analyzer.Code]Ratio{}, recall: map[string]Ratio{}, Unmapped: map[string]int{},
		verified: verified, used: make([]bool, len(verified))}
	oursByPath := map[string][]Issue{}
	for _, issue := range ours {
		if _, ok := slices.BinarySearch(r.mapping.mapped, issue.Code); ok {
			oursByPath[issue.Path] = append(oursByPath[issue.Path], issue)
		}
	}
	theirsByPath := map[string][]Finding{}
	for _, f := range theirs {
		if _, ok := r.mapping.codes[f.Identifier]; !ok {
			r.Unmapped[f.Identifier]++
			continue
		}
		theirsByPath[f.Path] = append(theirsByPath[f.Path], f)
	}
	paths := make(map[string]bool, len(oursByPath)+len(theirsByPath))
	for path := range oursByPath {
		paths[path] = true
	}
	for path := range theirsByPath {
		paths[path] = true
	}
	for path := range paths {
		issues, findings := oursByPath[path], theirsByPath[path]
		matchOf := r.mapping.match(issues, findings)
		r.unexpected(issues, matchOf)
		r.found(findings, matchOf)
	}
	slices.SortFunc(r.Unexpected, func(a, b Issue) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Lines.First, b.Lines.First), cmp.Compare(a.Code, b.Code),
			cmp.Compare(a.Lines.Last, b.Lines.Last), strings.Compare(a.Message, b.Message))
	})
	slices.SortFunc(r.Missed, compareFindings)
	for i, v := range r.verified {
		if !r.used[i] {
			r.Unused = append(r.Unused, v)
		}
	}
	return r
}

func (r *Result) isVerified(issue Issue) bool {
	i := slices.IndexFunc(r.verified, func(v Verified) bool { return v.covers(issue) })
	if i < 0 {
		return false
	}
	r.used[i] = true
	return true
}

func (r *Result) unexpected(issues []Issue, matchOf []int) {
	matched := make([]bool, len(issues))
	for _, i := range matchOf {
		if i >= 0 {
			matched[i] = true
		}
	}
	for i, issue := range issues {
		p := r.precision[issue.Code]
		p.Total++
		if matched[i] || r.isVerified(issue) {
			p.Matched++
		} else {
			r.Unexpected = append(r.Unexpected, issue)
		}
		r.precision[issue.Code] = p
	}
}

func (r *Result) found(findings []Finding, matchOf []int) {
	for j, f := range findings {
		q := r.recall[f.Identifier]
		q.Total++
		if matchOf[j] >= 0 {
			q.Matched++
		} else {
			r.Missed = append(r.Missed, f)
		}
		r.recall[f.Identifier] = q
	}
}

func (m mapping) compatible(issue Issue, f Finding) bool {
	return issue.Lines.First <= f.Line && f.Line <= issue.Lines.Last && slices.Contains(m.codes[f.Identifier], issue.Code)
}

func (m mapping) match(issues []Issue, findings []Finding) []int {
	matchOf := make([]int, len(findings))
	for j := range matchOf {
		matchOf[j] = -1
	}
	seen := make([]bool, len(findings))
	var augment func(i int) bool
	augment = func(i int) bool {
		for j, f := range findings {
			if seen[j] || !m.compatible(issues[i], f) {
				continue
			}
			seen[j] = true
			if matchOf[j] < 0 || augment(matchOf[j]) {
				matchOf[j] = i
				return true
			}
		}
		return false
	}
	for i := range issues {
		clear(seen)
		augment(i)
	}
	return matchOf
}

func (r Result) Metrics() []Metric {
	metrics := make([]Metric, 0, len(r.mapping.mapped)+len(r.mapping.identifiers)+2)
	var all Ratio
	for _, code := range r.mapping.mapped {
		all = all.add(r.precision[code])
		metrics = append(metrics, Metric{Key{Precision, code.String()}, r.precision[code]})
	}
	metrics = append(metrics, Metric{Key{Precision, metricAll}, all})
	all = Ratio{}
	for _, id := range r.mapping.identifiers {
		all = all.add(r.recall[id])
		metrics = append(metrics, Metric{Key{Recall, id}, r.recall[id]})
	}
	return append(metrics, Metric{Key{Recall, metricAll}, all})
}
