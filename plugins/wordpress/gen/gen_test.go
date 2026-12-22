package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/parser"
)

const (
	testdata        = "testdata"
	stubInput       = "stub.php"
	stubsGolden     = "stubs.txt"
	overlayGolden   = "overlay.txt"
	globalsGolden   = "globals.txt"
	constantsGolden = "constants.txt"
	unbracedInput   = "unbraced.php"
	bracedGolden    = "braced.txt"
	callsInput      = "calls.php"
	callsGolden     = "calls.txt"
	errInvalid      = "%s at %d: %s"
	msgAccepted     = "a constant defined by a call that is no concatenation was accepted"
)

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func check(t *testing.T, name, got string) {
	t.Helper()
	golden.Check(t, filepath.Join(testdata, name), got)
}

func TestReduce(t *testing.T) {
	r := newReducer()
	out, err := r.reduce(read(t, stubInput))
	if err != nil {
		t.Fatal(err)
	}
	check(t, stubsGolden, out.stubs)
	check(t, overlayGolden, out.overlay)
	check(t, globalsGolden, r.globalsSource())
}

func TestConstants(t *testing.T) {
	out, err := constantsSource(read(t, bootstrapFile), read(t, extensionConfig))
	if err != nil {
		t.Fatal(err)
	}
	check(t, constantsGolden, out)
	err = parser.Inspect(out, target, func(tree *ast.File) {
		for _, e := range tree.Errors {
			t.Errorf(errInvalid, constantsGolden, e.Start, e.Message)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestConstantsRejectOtherCalls(t *testing.T) {
	_, err := constantsSource(read(t, callsInput), read(t, extensionConfig))
	if err == nil {
		t.Fatal(msgAccepted)
	}
	check(t, callsGolden, err.Error())
}

func TestBracedNamespacesCompile(t *testing.T) {
	out, err := bracedNamespaces(read(t, unbracedInput))
	if err != nil {
		t.Fatal(err)
	}
	check(t, bracedGolden, out)
}
