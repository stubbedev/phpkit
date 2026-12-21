package main

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	packageDir  = "../.."
	errMissing  = "PHP %s: Constant(%s) is missing"
	errExtra    = "PHP %s: Constant(%s) = %v, which the stubs do not declare"
	errValue    = "PHP %s: Constant(%s) is %+v, the stubs give %+v"
	errDecoding = "PHP %s: %v"
)

func TestTableIsCurrent(t *testing.T) {
	src, err := tableSource()
	if err != nil {
		t.Fatal(err)
	}
	golden.Check(t, filepath.Join(packageDir, tablePath), string(src))
}

func TestConstantGivesTheStubValues(t *testing.T) {
	declared := map[string]bool{}
	stubs := make([]map[string]entry, token.Latest+1)
	for v := token.PHP74; v <= token.Latest; v++ {
		stubs[v] = map[string]entry{}
		for name, value := range stubValues(v) {
			want, err := entryOf(v, name, value)
			if err != nil {
				t.Fatalf(errDecoding, v, err)
			}
			stubs[v][name] = want
			declared[name] = true
		}
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		for name := range declared {
			want, ok := stubs[v][name]
			value, found := builtins.Constant(v, name)
			switch {
			case !ok && found:
				t.Errorf(errExtra, v, name, value)
			case ok && !found:
				t.Errorf(errMissing, v, name)
			case ok:
				got, err := entryOf(v, name, value)
				if err != nil || got != want {
					t.Errorf(errValue, v, name, got, want)
				}
			}
		}
	}
}
