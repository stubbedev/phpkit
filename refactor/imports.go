package refactor

import (
	"encoding/json"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/format/csfixer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	ruleUnused  = "no_unused_imports"
	ruleOrdered = "ordered_imports"
	// orderPSR12 has the kinds one after another, where fixes put new use statements.
	orderPSR12 = `{"imports_order": ["class", "function", "const"]}`
)

// OrganizeImports removes the use statements that neither the code nor a comment has a word of and
// orders the others by kind and name. None are given for a file that is in order already, and an
// error for one that PHP cannot parse. Those of a template are left as they are.
func OrganizeImports(path string, seen session.Inspection) (ast.TextEdits, error) {
	if seen.Tree.Template != nil {
		return nil, nil
	}
	style := csfixer.DefaultStyle()
	style.Version = seen.Tree.Version
	if strings.Contains(seen.Src, token.TextCRLF) {
		style.Newline = token.TextCRLF
	}
	organizer, err := csfixer.New(style, []csfixer.Rule{{Name: ruleUnused}, {Name: ruleOrdered, Options: json.RawMessage(orderPSR12)}})
	if err != nil {
		return nil, err
	}
	result, err := organizer.Format(path, seen.Src)
	if err != nil {
		return nil, err
	}
	return format.Edits(seen.Src, result.Source), nil
}
