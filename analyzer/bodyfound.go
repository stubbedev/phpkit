package analyzer

// bodyFound is what was found once of the whole of a body for all questions about it.
type bodyFound struct {
	written *writtenIn
	tested  map[testedMethod]bool
	touched map[string]bool
	outward outward
}
