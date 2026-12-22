package analyzer

func (a *Analyzer) FactsCarried() int {
	carried := 0
	for _, s := range a.spare {
		carried = max(carried, cap(s.facts))
	}
	return carried
}
