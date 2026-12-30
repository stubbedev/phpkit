package session_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	flowsProject     = "../internal/soundness/testdata/flows"
	restoringProject = "../internal/soundness/testdata/restoring"
	originsGolden    = "testdata/origins.txt"
	restoringGolden  = "testdata/restoring.txt"
	reachesGolden    = "testdata/reaches.txt"
	flowSink         = "sink("
	flowPlace        = "%s:%d %s"
	flowSymbol       = "%v %s"
	flowEnd          = "\t%s%s"
	flowKinds        = " (%v)"
	flowUnknown      = "\topen: %s: %v"
	kindSeparator    = ", "
)

type flowReport struct {
	t     *testing.T
	s     *session.Session
	flow  *session.Flow
	lines []string
}

func newFlowReport(t *testing.T, project string) *flowReport {
	_, s := openAt(t, project, analyzer.Configure(analyzer.DefaultLevel))
	return &flowReport{t: t, s: s, flow: s.Flow()}
}

func (r *flowReport) each(visit func(path string, seen session.Inspection, n ast.Node)) {
	for _, path := range r.s.Files() {
		seen := r.inspected(path)
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			visit(path, seen, n)
			return true
		})
	}
}

func (r *flowReport) inspected(path string) session.Inspection {
	r.t.Helper()
	seen, err := r.s.Inspect(path)
	if err != nil {
		r.t.Fatal(err)
	}
	return seen
}

func (r *flowReport) place(path string, node ast.NodeID) string {
	seen := r.inspected(path)
	n := seen.Tree.Node(node)
	line, _ := ast.NewLines(seen.Src).Position(n.Span().Start)
	text, _, _ := strings.Cut(n.Span().Text(seen.Src), token.TextNewline)
	return fmt.Sprintf(flowPlace, filepath.Base(path), line+1, text)
}

func (r *flowReport) asked(path string, node ast.NodeID, walk session.FlowWalk, err error, shows func(session.FlowStep) bool) {
	r.t.Helper()
	if err != nil {
		r.t.Fatal(err)
	}
	r.lines = append(r.lines, r.place(path, node))
	for i, step := range walk.Steps {
		if !shows(step) {
			continue
		}
		var kinds []string
		for _, at := range walk.Way(i)[1:] {
			kinds = append(kinds, walk.Steps[at].Kind.String())
		}
		at := fmt.Sprintf(flowSymbol, step.Symbol.Kind, analyzer.Callee{Class: step.Symbol.Class, Name: step.Symbol.Name})
		if step.Node != 0 {
			at = r.place(step.Path, step.Node)
		}
		by := token.TextNone
		if len(kinds) > 0 {
			by = fmt.Sprintf(flowKinds, strings.Join(kinds, kindSeparator))
		}
		r.lines = append(r.lines, fmt.Sprintf(flowEnd, at, by))
	}
	for _, o := range walk.Open {
		r.lines = append(r.lines, fmt.Sprintf(flowUnknown, r.place(o.Path, o.Node), o.Use.Why))
	}
}

func (r *flowReport) check(name string) {
	golden.Check(r.t, name, strings.Join(r.lines, token.TextNewline)+token.TextNewline)
}

// sinkArgument gives what a call of sink() is given.
func sinkArgument(n ast.Node, src string) (ast.Expr, bool) {
	if n.Kind() != ast.KindCall || !strings.HasPrefix(n.Span().Text(src), flowSink) {
		return ast.Expr{}, false
	}
	return ast.ArgsOf(n).Args().At(0).Value(), true
}

func TestOrigins(t *testing.T) {
	t.Parallel()
	for project, golden := range map[string]string{flowsProject: originsGolden, restoringProject: restoringGolden} {
		t.Run(golden, func(t *testing.T) { originsOf(t, project, golden) })
	}
}

func originsOf(t *testing.T, project, golden string) {
	r := newFlowReport(t, project)
	r.each(func(path string, seen session.Inspection, n ast.Node) {
		if of, ok := sinkArgument(n, seen.Src); ok {
			walk, err := r.flow.Origins(t.Context(), path, of.ID(), nil)
			r.asked(path, of.ID(), walk, err, func(step session.FlowStep) bool { return step.End })
		}
	})
	r.check(golden)
}

func TestReaches(t *testing.T) {
	t.Parallel()
	r := newFlowReport(t, flowsProject)
	type place struct {
		path string
		node ast.NodeID
	}
	sinks := map[place]bool{}
	r.each(func(path string, seen session.Inspection, n ast.Node) {
		if of, ok := sinkArgument(n, seen.Src); ok {
			sinks[place{path, of.ID()}] = true
		}
	})
	r.each(func(path string, seen session.Inspection, n ast.Node) {
		if n.Kind() == ast.KindLiteral || n.Kind() == ast.KindParam {
			walk, err := r.flow.Reaches(t.Context(), path, n.ID(), nil)
			r.asked(path, n.ID(), walk, err, func(step session.FlowStep) bool { return sinks[place{step.Path, step.Node}] })
		}
	})
	r.check(reachesGolden)
}
