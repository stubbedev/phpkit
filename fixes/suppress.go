package fixes

import (
	"fmt"
	"maps"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	titleSuppress = "Suppress %s"
	ignorePHPStan = "// @phpstan-ignore %s"
	ignoreMago    = "// @mago-ignore analysis:%s"
)

// identifiers are those of PHPStan by the rule that they stand for, of the rules that have only
// one: of several it would depend on the code which one PHPStan gives.
var identifiers = func() map[analyzer.Code]string {
	of, several := map[analyzer.Code]string{}, map[analyzer.Code]bool{}
	for id, codes := range analyzer.PHPStanIdentifiers() {
		for _, code := range codes {
			_, known := of[code]
			of[code], several[code] = id, several[code] || known
		}
	}
	maps.DeleteFunc(of, func(code analyzer.Code, _ string) bool { return several[code] })
	return of
}()

// Suppress gives the comment that keeps an issue from being reported: that of PHPStan if it has one
// identifier for the rule, and else that of Mago. It stands on the line before the issue, or at the
// end of the line where PHP would not read one before it as a comment. It is false where neither
// can be. The path of the fix is left empty.
func Suppress(seen session.Inspection, issue analyzer.Issue) (Fix, bool) {
	comment := fmt.Sprintf(ignoreMago, issue.Code)
	if id, ok := identifiers[issue.Code]; ok {
		comment = fmt.Sprintf(ignorePHPStan, id)
	}
	title := fmt.Sprintf(titleSuppress, issue.Code)
	line := uint32(strings.LastIndexByte(seen.Src[:issue.Span.Start], token.CharNewline) + 1)
	indent := phpedit.Indentation(seen.Src, line)
	before := phpedit.Insertion(line, indent+comment+token.TextNewline)
	if comments(seen, before, len(indent)) {
		return Fix{Title: title, Edits: ast.TextEdits{before}}, true
	}
	end := uint32(len(seen.Src))
	if n := strings.IndexByte(seen.Src[line:], token.CharNewline); n >= 0 {
		end = line + uint32(n)
	}
	end = line + uint32(len(strings.TrimRight(seen.Src[line:end], phpedit.Spaces)))
	behind := phpedit.Insertion(end, phpedit.Space+comment)
	return Fix{Title: title, Edits: ast.TextEdits{behind}}, comments(seen, behind, len(phpedit.Space))
}

// comments tells whether PHP reads the text of an edit from some place on as a comment.
func comments(seen session.Inspection, edit ast.TextEdit, from int) bool {
	out, err := ast.TextEdits{edit}.Apply(seen.Src)
	if err != nil {
		return false
	}
	at := edit.Span.Start + uint32(from)
	for _, t := range lexer.Lex(out, seen.Tree.Version) {
		if t.Start >= at {
			return t.Start == at && t.Kind == token.Comment
		}
	}
	return false
}
