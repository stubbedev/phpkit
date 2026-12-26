package session

// AsksLookedAt is how many asks it takes to tell what the first of a chain of files
// reaches, each of which asked for the one before it.
func AsksLookedAt(files int) (reached, looked int) {
	var a asked
	a.reset()
	for by := 1; by < files; by++ {
		a.add(ask{of: uint32(by - 1), by: uint32(by)})
	}
	return len(a.reached(0)), a.looked
}
