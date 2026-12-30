package codextest

import (
	"fmt"
	"iter"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	lineFiltered  = "%s:%d:%d filtered %s %s"
	lineCallees   = "%s:%d:%d %s => %s"
	lineUse       = "%s %s"
	linePlaced    = "%d `%s`"
	lineText      = "%s %q"
	lineFinding   = "%T %+v"
	lineDoubt     = "%s %s"
	lineDeclarer  = "%s of %s"
	useUnknown    = "?"
	calleeSep     = ", "
	benchPlain    = "plain"
	benchExtended = "extensions"
)

type Filter func(f File, issues []analyzer.Issue) []analyzer.Issue

func Base(f File) string { return filepath.Base(f.Path) }

func Rel(tb testing.TB, root, path string) string {
	tb.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		tb.Fatal(err)
	}
	return filepath.ToSlash(rel)
}

func Relative(tb testing.TB, root string) func(File) string {
	return func(f File) string { return Rel(tb, root, f.Path) }
}

func Report(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return ReportFiltered(a, files, label, keepAll)
}

func ReportFiltered(a *analyzer.Analyzer, files []File, label func(File) string, filter Filter) string {
	var lines []string
	for _, f := range files {
		result := a.Inspect(f.Input(), types.NewArena())
		lines = AppendResult(lines, label(f), f.Tree, f.Src, result, filter(f, result.Issues()))
	}
	return strings.Join(lines, token.TextNewline)
}

func AppendResult(lines []string, name string, tree *ast.File, src string, result analyzer.Result, kept []analyzer.Issue) []string {
	positions := ast.NewLines(src)
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if n.Kind() == ast.KindAssign {
			line, _ := positions.Position(n.Span().Start)
			lines = append(lines, fmt.Sprintf(lineType, name, line+1, n.Span().Text(src), result.TypeOf(n.ID())))
		}
		return true
	})
	for _, issue := range result.Issues() {
		format := lineIssue
		if !slices.Contains(kept, issue) {
			format = lineFiltered
		}
		line, col := positions.Position(issue.Span.Start)
		lines = append(lines, fmt.Sprintf(format, name, line+1, col+1, issue.Code, issue.Message()))
	}
	return lines
}

// CalleeReport lists what Callees gives of each node.
// AppendFindings adds a line for each thing that a plugin found.
func AppendFindings[T any](lines []string, found iter.Seq[T]) []string {
	for f := range found {
		lines = append(lines, fmt.Sprintf(lineFinding, f, f))
	}
	return lines
}

func CalleeReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) (named []string) {
		for _, c := range result.Callees(n.ID()) {
			named = append(named, memberText(c.Class, c.Name))
		}
		return named
	})
}

// UseReport lists what Uses gives of each node, with the class that declares it where that
// is another one.
func UseReport(a *analyzer.Analyzer, cb *codex.Codebase, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) (named []string) {
		for _, u := range result.Uses(n.ID()) {
			what := useUnknown
			if u.Why != 0 {
				what = strings.TrimSpace(fmt.Sprintf(lineDoubt, u.Why, memberText(u.Class, u.Method)))
			}
			if u.Closure != 0 {
				what = placed(f, u.Closure)
			}
			if u.Kind == analyzer.UseInclude && u.Known() {
				what = filepath.Base(u.Name)
			}
			if d, ok := u.Declared(cb); ok {
				what = memberText(u.Class, u.Name)
				if u.Class != token.TextNone && d.Class.Name() != u.Class {
					what = fmt.Sprintf(lineDeclarer, what, d.Class.Name())
				}
			}
			named = append(named, fmt.Sprintf(lineUse, u.Kind, what))
		}
		return named
	})
}

// TextReport lists the parts of the text that each return gives.
func TextReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) (named []string) {
		st, ok := ast.As[ast.Return](n)
		if !ok || st.Value().IsNil() {
			return nil
		}
		for _, p := range result.Text(st.Value().ID()) {
			if p.Of != 0 {
				named = append(named, placed(f, p.Of))
			} else {
				named = append(named, fmt.Sprintf(lineText, p.Kind, p.Text))
			}
		}
		return named
	})
}

// OriginReport lists the origins of what each return gives.
func OriginReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) (named []string) {
		value := returnedAt(n)
		if value.IsNil() {
			return nil
		}
		origins, all := result.Origins(value.ID())
		for _, id := range origins {
			named = append(named, placed(f, id))
		}
		if !all {
			named = append(named, useUnknown)
		}
		return named
	})
}

// returnedAt gives the expression that a return or an arrow function returns.
func returnedAt(n ast.Node) ast.Expr {
	switch n.Kind() {
	case ast.KindReturn:
		return ast.Narrow[ast.Return](n).Value()
	case ast.KindArrowFunction:
		return ast.Narrow[ast.ArrowFunction](n).Body()
	}
	return ast.Expr{}
}

func placed(f File, id ast.NodeID) string {
	n := f.Tree.Node(id)
	line, _ := ast.NewLines(f.Src).Position(n.Span().Start)
	return fmt.Sprintf(linePlaced, line+1, firstLine(n, f))
}

func firstLine(n ast.Node, f File) string {
	text, _, _ := strings.Cut(n.Span().Text(f.Src), token.TextNewline)
	return text
}

// UnreachedReport lists the echo statements that control may not get to.
func UnreachedReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) []string {
		if n.Kind() != ast.KindEcho {
			return nil
		}
		if reach := result.Reach(n.ID()); reach != analyzer.Reached {
			return []string{reach.String()}
		}
		return nil
	})
}

// ThrowReport lists what Throws gives of each body.
func ThrowReport(a *analyzer.Analyzer, files []File, label func(File) string) string {
	return nodeReport(a, files, label, func(f File, result analyzer.Result, n ast.Node) []string {
		var body ast.Node
		switch n.Kind() {
		case ast.KindFunctionDecl:
			body = ast.Narrow[ast.FunctionDecl](n).Body().Node()
		case ast.KindMethod:
			body = ast.Narrow[ast.Method](n).Body().Node()
		case ast.KindClosure:
			body = ast.Narrow[ast.Closure](n).Body().Node()
		case ast.KindArrowFunction:
			body = ast.Narrow[ast.ArrowFunction](n).Body().Node()
		default:
			return nil
		}
		if body.IsNil() {
			return nil
		}
		classes, extent := result.Throws(body.ID())
		return append(classes, extent.String())
	})
}

func memberText(class, name string) string {
	if class == token.TextNone {
		return name
	}
	return class + token.TextDoubleColon + name
}

func nodeReport(a *analyzer.Analyzer, files []File, label func(File) string, tell func(File, analyzer.Result, ast.Node) []string) string {
	var lines []string
	for _, f := range files {
		name := label(f)
		result := a.Inspect(f.Input(), types.NewArena())
		positions := ast.NewLines(f.Src)
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			named := tell(f, result, n)
			if len(named) == 0 {
				return true
			}
			line, col := positions.Position(n.Span().Start)
			lines = append(lines, fmt.Sprintf(lineCallees, name, line+1, col+1, firstLine(n, f), strings.Join(named, calleeSep)))
			return true
		})
	}
	return strings.Join(lines, token.TextNewline)
}

func keepAll(_ File, issues []analyzer.Issue) []analyzer.Issue { return issues }

func BenchmarkAnalyze(b *testing.B, cb *codex.Codebase, files []File, plain, extended analyzer.Config) {
	for _, c := range [...]struct {
		name string
		cfg  analyzer.Config
	}{{benchPlain, plain}, {benchExtended, extended}} {
		b.Run(c.name, func(b *testing.B) {
			a := analyzer.New(cb, c.cfg)
			b.ReportAllocs()
			for b.Loop() {
				for _, f := range files {
					a.File(f.Input())
				}
			}
		})
	}
}
