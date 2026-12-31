package pest

import (
	"strings"

	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	// Pest matches its filter against the data of a test since 4.0.
	dataMajor = 4
	dataMinor = 0

	// replaced is any character that is an underscore in the name of the method.
	replaced = `[^\w\x80-\xff]`
	groupAt  = "(?:"
	groupEnd = ")"
	either   = "|"
)

// Only runs the files, with a filter for the descriptions of the tests in them, which is what Pest
// compares it with. It fails with ErrInexact for a set of data before Pest 4, whose filter does not
// see the data.
func (r Runner) Only(chosen []tests.Choice) ([]tests.Command, error) {
	seesData := choosing.Since(r.project, packagePest, dataMajor, dataMinor)
	return choosing.Named(name, nil, choosing.Files(r.project, chosen), phpunit.TakesPaths(r.project), func(id tests.ID) (string, bool) {
		described, ours := strings.CutPrefix(id.Name, methodPrefix)
		if id.Name != token.TextNone && !ours {
			return phpunit.Pattern(id), true
		}
		class := tests.ID{Class: strings.TrimPrefix(id.Class, classPrefix)}
		if !ours {
			return phpunit.Pattern(class), true
		}
		if id.Data != token.TextNone && !seesData {
			return token.TextNone, false
		}
		return choosing.Quote(class.Class) + token.TextDoubleColon + description(described) + phpunit.DataPattern(id.Data), true
	})
}

// All runs the test classes of PHPUnit as well.
func (r Runner) All() (run tests.Command, besides []string) {
	own, _ := r.Runner.All()
	return tests.Command{Binary: name}, []string{own.Binary}
}

// description matches the descriptions that Pest gives a method of this name. They are one in any
// file, as PHP allows no two methods of a name.
func description(method string) string {
	var b strings.Builder
	for method != token.TextNone {
		plain := strings.TrimLeft(method, underscore)
		b.WriteString(underscores(len(method) - len(plain)))
		end := strings.Index(plain, underscore)
		if end < 0 {
			end = len(plain)
		}
		b.WriteString(choosing.Quote(plain[:end]))
		method = plain[end:]
	}
	return b.String()
}

// underscores matches what is written as so many of them: two for an underscore, and one for each
// character that a name cannot have. It halves them, with an underscore over the middle or not, so
// that the pattern stays short.
func underscores(count int) string {
	switch count {
	case 0:
		return token.TextNone
	case 1:
		return replaced
	}
	half := count / 2
	return groupAt + underscores(half) + underscores(count-half) + either +
		underscores(half-1) + underscore + underscores(count-half-1) + groupEnd
}
