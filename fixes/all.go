package fixes

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/session"
)

// All gives the edits that meet every issue of a file with one fix only that nobody has to finish
// or to choose, of those that take is true for. Of fixes that change the same place or places next to each other it
// has the first, but use statements can stand together if they are not the same. What one
// uncovers is for another call, once the session has the file with these edits: until there are
// none. The session itself is not changed.
func All(s *session.Session, path string, seen session.Inspection, take func(analyzer.Issue) bool) ast.TextEdits {
	var edits ast.TextEdits
	var changed, imported phpedit.Taken
	var imports []ast.TextEdits
	for _, issue := range seen.Issues() {
		if !take(issue) {
			continue
		}
		found := For(s, path, seen, issue)
		if len(found) != 1 || found[0].Unfinished || found[0].Choice || found[0].Path != path {
			continue
		}
		fix := found[0]
		switch same := func(other ast.TextEdits) bool { return slices.Equal(fix.Edits, other) }; {
		case changed.Meets(fix.Edits), !fix.imports && imported.Meets(fix.Edits), fix.imports && slices.ContainsFunc(imports, same):
			continue
		case fix.imports:
			imported.Edits(fix.Edits)
			imports = append(imports, fix.Edits)
		default:
			changed.Edits(fix.Edits)
		}
		edits = append(edits, fix.Edits...)
	}
	return edits
}
