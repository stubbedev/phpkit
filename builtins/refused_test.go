package builtins_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	refusedScript = "testdata/refused.php"
	refusedAsked  = "%s %d %s\n"
	refusedSeen   = "%s %d"
	refusedTried  = "tried.txt"
	errRefused    = "%s: PHP refuses every value that is not accepted: %t, listed: %t"
)

type refusable struct {
	function string
	at       int
}

func (r refusable) String() string { return fmt.Sprintf(refusedSeen, r.function, r.at) }

// TestRefusedAreThoseOfPHP passes values to the functions of the PHP of the image that it is
// not said to accept.
func TestRefusedAreThoseOfPHP(t *testing.T) {
	php := phpref.ImagePHP(t)
	script, err := filepath.Abs(refusedScript)
	if err != nil {
		t.Fatal(err)
	}
	var asked bytes.Buffer
	var places []refusable
	for r, values := range refusables(t) {
		places = append(places, r)
		fmt.Fprintf(&asked, refusedAsked, r.function, r.at, values)
	}
	cmd := exec.Command(php.Command[0], append(php.Command[1:len(php.Command):len(php.Command)], script)...)
	cmd.Dir, cmd.Stdin = t.TempDir(), &asked
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	refused := strings.Split(string(out), token.TextNewline)
	for _, r := range places {
		if seen, listed := slices.Contains(refused, r.String()), builtins.RefusedBy(r.function, token.PHP85).Has(r.at); seen != listed {
			t.Errorf(errRefused, r, seen, listed)
		}
	}
}

// refusables gives the arguments that functions accept only some values for, with the
// numbers, texts and arrays that they do not. Where texts are accepted by name, others may be too.
func refusables(t *testing.T) func(yield func(refusable, []byte) bool) {
	check := types.NewChecker(codextest.NewBuilder(t, nil, token.PHP85).Codebase)
	tried := triedValues(t)
	return func(yield func(refusable, []byte) bool) {
		for m := range codex.Builtins(token.PHP85).Functions() {
			accepting, ok := codex.Accepting(token.TextNone, m.Name())
			if !ok {
				continue
			}
			native := slices.Collect(m.Params())
			for at, p := range slices.Collect(accepting.Params()) {
				if p.DocType().IsNil() || at >= len(native) || native[at].Native().IsNil() {
					continue
				}
				var outside []json.RawMessage
				named := slices.ContainsFunc(slices.Collect(p.DocType().Atoms()), isText)
				for _, value := range tried {
					if named && isText(value.typ) {
						continue
					}
					if check.Contains(native[at].Native(), value.typ) && check.Disjoint(p.DocType(), value.typ) {
						outside = append(outside, value.written)
					}
				}
				if len(outside) == 0 {
					continue
				}
				text, err := json.Marshal(outside)
				if err != nil {
					t.Fatal(err)
				}
				if !yield(refusable{m.Name(), at}, text) {
					return
				}
			}
		}
	}
}

func isText(t types.Type) bool { return t.Kind() == types.KindStringLit }

type triedValue struct {
	written json.RawMessage
	typ     types.Type
}

func triedValues(t *testing.T) []triedValue {
	arena := types.NewArena()
	var values []triedValue
	for _, written := range casefile.Strings(t, refusedTried) {
		var text string
		var number int64
		typ := arena.Shape(types.ShapeSpec{})
		if json.Unmarshal([]byte(written), &text) == nil {
			typ = arena.StringLit(text)
		} else if json.Unmarshal([]byte(written), &number) == nil {
			typ = arena.IntLit(number)
		}
		values = append(values, triedValue{json.RawMessage(written), typ})
	}
	return values
}
