package fixes

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/session"
)

// All gives the edits that meet every issue of a file with one fix only that nobody has to finish
// or to choose, of those that take is true for. Of fixes that change the same place it has the first. What one
// uncovers is for another call, once the session has the file with these edits: until there are
// none. The session itself is not changed.
func All(s *session.Session, path string, seen session.Inspection, take func(analyzer.Issue) bool) ast.TextEdits {
	var taken []Fix
	for _, issue := range seen.Issues() {
		if !take(issue) {
			continue
		}
		found := For(s, path, seen, issue)
		if len(found) != 1 || found[0].Unfinished || found[0].Choice || found[0].Path != path {
			continue
		}
		if !slices.ContainsFunc(taken, found[0].meets) {
			taken = append(taken, found[0])
		}
	}
	var edits ast.TextEdits
	for _, fix := range taken {
		edits = append(edits, fix.Edits...)
	}
	return edits
}

// meets tells whether two fixes cannot be made together: they change the same place or places
// next to each other. Use statements can stand together if they are not the same.
func (x Fix) meets(y Fix) bool {
	if x.imports && y.imports {
		return slices.Equal(x.Edits, y.Edits)
	}
	return slices.ContainsFunc(x.Edits, func(a ast.TextEdit) bool {
		return slices.ContainsFunc(y.Edits, func(b ast.TextEdit) bool {
			return a.Span.Start <= b.Span.End && b.Span.Start <= a.Span.End
		})
	})
}
