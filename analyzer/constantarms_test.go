package analyzer_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	constantArms = "constantarms.txt"
	sameMark     = "/* same */"
	sameName     = "$same"
	sameAssigned = sameName + " = "

	armIssue = "%s: %s"
	errArms  = "with constants:\n%s\nassigned:\n%s"
)

// armsRead gives the issues of a file and the types of its variables and matches.
func armsRead(t *testing.T, source, before string) []string {
	a, in := bodyFile(t, strings.ReplaceAll(source, sameMark, before))
	result := a.Inspect(in, types.NewArena())
	var read []string
	for id := range in.Tree.NumNodes() {
		n := in.Tree.Node(ast.NodeID(id))
		if n.Kind() == ast.KindVariable && n.Span().Text(in.Src) != sameName || n.Kind() == ast.KindMatch {
			read = append(read, result.TypeOf(n.ID()).String(), result.NativeTypeOf(n.ID()).String())
		}
	}
	for _, issue := range result.Issues() {
		message := strings.ReplaceAll(issue.Message(), sameAssigned, token.TextNone)
		read = append(read, fmt.Sprintf(armIssue, issue.Code, message))
	}
	return read
}

func TestConstantArmsReadLikeAssignedOnes(t *testing.T) {
	for _, c := range casefile.Fixed(t, constantArms, 2) {
		t.Run(c[0], func(t *testing.T) {
			t.Parallel()
			constant, assigned := armsRead(t, c[1], token.TextNone), armsRead(t, c[1], sameAssigned)
			if !slices.Equal(constant, assigned) {
				t.Errorf(errArms, strings.Join(constant, token.TextNewline), strings.Join(assigned, token.TextNewline))
			}
		})
	}
}
