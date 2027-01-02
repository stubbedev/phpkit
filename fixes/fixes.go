// Package fixes gives the changes of a file that make an issue of the analyzer go away. It has
// one only where the issue leaves no doubt of what to write, or a choice between few names.
package fixes

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/session"
)

// Fix is one way to make an issue go away. Path is the file that the edits are of, which another
// one than that of the issue may be when that declares what is missing. Unfinished tells that it
// is left to somebody to say what the new code does, or which values it takes. Choice tells that
// the code may be wrong in another way, so that somebody has to choose the fix: a condition that
// never holds may be a mistake, and a docblock that decides one may not be true.
type Fix struct {
	Title      string
	Path       string
	Edits      ast.TextEdits
	Unfinished bool
	Choice     bool
	// imports tells that the edits only add a use statement.
	imports bool
}

type fixer struct {
	s     *session.Session
	path  string
	seen  session.Inspection
	issue analyzer.Issue
	in    session.Declarations
	found []Fix
}

var byCode = map[analyzer.Code]func(*fixer){
	analyzer.ArrayValuesOfList:           (*fixer).arrayValues,
	analyzer.FileWhitespace:              (*fixer).whitespace,
	analyzer.FinalPrivateMethod:          (*fixer).finalMethod,
	analyzer.ImplicitlyNullableParameter: (*fixer).nullableParameter,
	analyzer.IncorrectClassCase:          (*fixer).nameCase,
	analyzer.IncorrectNameCase:           (*fixer).nameCase,
	analyzer.InvalidOverrideAttribute:    (*fixer).unmarkOverride,
	analyzer.MatchNotExhaustive:          (*fixer).matchArms,
	analyzer.MissingArgument:             (*fixer).arguments,
	analyzer.MissingReturnType:           (*fixer).returnType,
	analyzer.NonExistentMethod:           (*fixer).method,
	analyzer.NonExistentProperty:         (*fixer).property,
	analyzer.TooFewArguments:             (*fixer).arguments,
	analyzer.MissingOverrideAttribute:    (*fixer).markOverride,
	analyzer.NonExistentClass:            (*fixer).imports,
	analyzer.NonExistentConstant:         (*fixer).imports,
	analyzer.NonExistentFunction:         (*fixer).imports,
	analyzer.StaticClosureArgument:       (*fixer).staticClosure,
	analyzer.UnimplementedAbstractMethod: (*fixer).missingMethods,
	analyzer.UnnecessaryCoalesce:         (*fixer).coalesce,
	analyzer.UnnecessaryNullsafe:         (*fixer).nullsafe,
	analyzer.UnusedClosureUse:            (*fixer).closureUse,
	analyzer.UnusedLabel:                 (*fixer).label,
	analyzer.DuplicateSwitchCase:         (*fixer).switchCase,
	analyzer.ImpossibleCondition:         (*fixer).condition,
	analyzer.ImpossibleSwitchCase:        (*fixer).switchCase,
	analyzer.RedundantAssignment:         (*fixer).assignment,
	analyzer.RedundantCondition:          (*fixer).condition,
	analyzer.RedundantEmpty:              (*fixer).emptiness,
	analyzer.RedundantFunctionCall:       (*fixer).sameResult,
	analyzer.RedundantIsset:              (*fixer).isset,
	analyzer.UnreachableCode:             (*fixer).unreachable,
	analyzer.UnreadVariable:              (*fixer).assignment,
	analyzer.UnusedAssignment:            (*fixer).assignment,
	analyzer.UnusedExpression:            (*fixer).unused,
	analyzer.UnusedPureResult:            (*fixer).unused,
	analyzer.UselessCast:                 (*fixer).cast,
	analyzer.UselessVoidCast:             (*fixer).cast,
}

// Codes gives the rules that have fixes, though not each of their issues has one.
func Codes() []analyzer.Code {
	codes := make([]analyzer.Code, 0, len(byCode))
	for code := range byCode {
		codes = append(codes, code)
	}
	slices.SortFunc(codes, func(a, b analyzer.Code) int { return cmp.Compare(a, b) })
	return codes
}

// For gives the fixes of an issue in a file, as the session found it there with Inspect. A template
// has none.
func For(s *session.Session, path string, seen session.Inspection, issue analyzer.Issue) []Fix {
	fix, ok := byCode[issue.Code]
	if !ok || seen.Tree.Template != nil {
		return nil
	}
	f := &fixer{s: s, path: path, seen: seen, issue: issue}
	s.Read(func(in session.Declarations) {
		f.in = in
		fix(f)
	})
	return f.found
}

func (f *fixer) offer(title string, edits ...ast.TextEdit) {
	f.found = append(f.found, Fix{Title: title, Path: f.path, Edits: edits})
}

// choose offers what somebody has to choose, unless it is sure.
func (f *fixer) choose(sure bool, title string, edits ...ast.TextEdit) {
	f.found = append(f.found, Fix{Title: title, Path: f.path, Edits: edits, Choice: !sure})
}

// stub offers code that somebody has to finish.
func (f *fixer) stub(title, path string, edits ...ast.TextEdit) {
	f.found = append(f.found, Fix{Title: title, Path: path, Edits: edits, Unfinished: true})
}

func (f *fixer) text(at ast.Span) string { return at.Text(f.seen.Src) }

// around gives the innermost node of a type that a place lies in and that takes it.
func around[T ast.View[T]](f *fixer, at ast.Span, takes func(T) bool) (found T, ok bool) {
	ast.Covering(f.seen.Tree, at, func(n ast.Node) bool {
		if as, is := ast.As[T](n); is && takes(as) {
			found, ok = as, true
		}
		return true
	})
	return found, ok
}
