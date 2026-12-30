package tree

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	phpast "github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	sourceFiles   = "testdata/*.php"
	treeExtension = ".tree"
	php74File     = "testdata/php74.php"
	brokenFile    = "testdata/broken.txt"
	kindFile      = "kind.go"

	treeLine      = "%d %s %d %d\n"
	lineComment   = "SingleLineComment"
	hashComment   = "HashComment"
	blockComment  = "MultiLineComment"
	errLine       = "%s, line %d: %s and not %s"
	errGap        = "%s: %q at %d is not in the tree"
	errOverlap    = "%s: %s at %d starts before %d"
	errOutside    = "%s: %s at %d is not within its parent or not in order"
	errParent     = "%s: %s at %d has the wrong parent"
	errRole       = "%s: %s at %d has no role"
	errCount      = "%s: %d lines and not %d"
	errNoSuchKind = "no file has a %s"
	errNoError    = "%v is not the error of a syntax"
)

// TestTrees compares the trees with those that mago 1.74.0 gives with "mago ast --json". A line is the
// depth, the kind and the span of a node, and comments follow. They differ in one line: mago drops the
// comma of clone($a,).
func TestTrees(t *testing.T) {
	files, err := filepath.Glob(sourceFiles)
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	names := kindNames(t)
	var seen [numKinds]bool
	var p Parser
	for _, file := range files {
		version := token.Latest
		if filepath.ToSlash(file) == php74File {
			version = token.PHP74
		}
		tree, err := p.Parse(file, read(t, file), version)
		if err != nil {
			t.Error(file, err)
			continue
		}
		checkShape(t, file, tree, names)
		for _, n := range tree.nodes[tree.Root():] {
			seen[n.kind] = true
		}
		compare(t, file, dump(tree, names), read(t, strings.TrimSuffix(file, filepath.Ext(file))+treeExtension))
	}
	for k := range Statement {
		if !seen[k] {
			t.Errorf(errNoSuchKind, names[k])
		}
	}
}

func TestBroken(t *testing.T) {
	_, err := Parse(brokenFile, read(t, brokenFile), token.Latest)
	var syntax *phpast.SyntaxError
	if !errors.As(err, &syntax) || syntax.Line != 2 {
		t.Errorf(errNoError, err)
	}
}

func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// kindNames gives the names of the constants of Kind.
func kindNames(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(gotoken.NewFileSet(), kindFile, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		if group, ok := d.(*ast.GenDecl); ok && group.Tok == gotoken.CONST {
			names := make([]string, len(group.Specs))
			for i, s := range group.Specs {
				names[i] = s.(*ast.ValueSpec).Names[0].Name
			}
			return names
		}
	}
	return nil
}

func dump(tree *Tree, names []string) string {
	var out strings.Builder
	var walk func(n ID, depth int)
	walk = func(n ID, depth int) {
		for _, c := range tree.Children(n) {
			fmt.Fprintf(&out, treeLine, depth, names[tree.Kind(c)], tree.Start(c), tree.End(c))
			walk(c, depth+1)
		}
	}
	walk(tree.Root(), 1)
	for _, c := range tree.Comments {
		name := lineComment
		switch {
		case c.IsBlock:
			name = blockComment
		case c.IsHash:
			name = hashComment
		}
		fmt.Fprintf(&out, treeLine, 0, name, c.Start, c.End)
	}
	return out.String()
}

func compare(t *testing.T, file, got, want string) {
	t.Helper()
	gotLines, wantLines := strings.Split(got, token.TextNewline), strings.Split(want, token.TextNewline)
	for i := range min(len(gotLines), len(wantLines)) {
		if gotLines[i] != wantLines[i] {
			t.Errorf(errLine, file, i+1, gotLines[i], wantLines[i])
			return
		}
	}
	if len(gotLines) != len(wantLines) {
		t.Errorf(errCount, file, len(gotLines), len(wantLines))
	}
}

// checkShape sees that children are in order and within their parent, and that the leaves and the
// comments are all of the source but white space, each byte once.
func checkShape(t *testing.T, file string, tree *Tree, names []string) {
	t.Helper()
	type span struct {
		start, end uint32
		name       string
	}
	var spans []span
	for _, c := range tree.Comments {
		spans = append(spans, span{c.Start, c.End, blockComment})
	}
	var walk func(n ID)
	walk = func(n ID) {
		children := tree.Children(n)
		if len(children) == 0 && !tree.Is(n, MissingArrayElement) {
			spans = append(spans, span{tree.Start(n), tree.End(n), names[tree.Kind(n)]})
		}
		at := tree.Start(n)
		for _, c := range children {
			name := names[tree.Kind(c)]
			if tree.Parent(c) != n {
				t.Errorf(errParent, file, name, tree.Start(c))
			}
			if tree.Role(c) == NoRole && !tree.Is(n, Terminator) {
				t.Errorf(errRole, file, name, tree.Start(c))
			}
			if tree.Start(c) < at && !isBeforeParent(tree, c) || tree.End(c) > tree.End(n) {
				t.Errorf(errOutside, file, name, tree.Start(c))
			}
			at = max(at, tree.Start(c))
			if !tree.Is(c, MissingArrayElement) {
				at = max(at, tree.End(c))
			}
			walk(c)
		}
	}
	walk(tree.Root())
	slices.SortStableFunc(spans, func(a, b span) int { return int(a.start) - int(b.start) })
	at := uint32(0)
	for _, s := range append(spans, span{start: uint32(len(tree.Src))}) {
		if s.start < at {
			t.Errorf(errOverlap, file, s.name, s.start, at)
			continue
		}
		if gap := tree.Src[at:s.start]; strings.Trim(gap, token.TextSpaces) != token.TextNone {
			t.Errorf(errGap, file, gap, at)
		}
		at = max(s.start, s.end)
	}
}

// isBeforeParent holds for the children that mago leaves out of the span of their parent.
func isBeforeParent(tree *Tree, n ID) bool {
	parent := tree.Parent(n)
	return tree.Role(n) == RoleAttribute && tree.In(parent, Constant, ClassLikeConstant) ||
		tree.Role(n) == RoleByRef && tree.Is(parent, FunctionLikeParameter)
}
