package main

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	membersReflection = "testdata/members.php"
	membersStorm      = "testdata/members_storm.php"
	membersGolden     = "testdata/members.txt"
)

func TestMissingMembers(t *testing.T) {
	b := scanBase(t, membersReflection)
	files, m := readStormFixture(t, membersStorm)
	var out strings.Builder
	for v := token.PHP74; v <= target; v++ {
		decls, err := missingMembers(files, m, b, v)
		if err != nil {
			t.Fatal(err)
		}
		var p printer
		p.file(decls)
		out.WriteString(v.String() + token.TextNewline + p.b.String())
	}
	golden.Check(t, membersGolden, out.String())
}
