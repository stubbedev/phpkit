package phpunit

import (
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	dataMark      = "#"
	dataNumbered  = " with data set #"
	dataNamed     = ` with data set "`
	nameQuote     = `"`
	repeatedAgain = ` \((?:repetition|attempt) \d+ of \d+\)$`
)

var repeated = regexp.MustCompile(repeatedAgain)

// IDs writes and reads the IDs of tests as PHPUnit and what is built on it do.
type IDs struct{}

// Write gives the ID that PHPUnit has for a test in its events and coverage, such as
// Tests\OrderTest::testTotal#empty cart.
func (IDs) Write(id tests.ID) string {
	if id.Data == token.TextNone {
		return id.Member()
	}
	return id.Member() + dataMark + id.Data
}

// Read takes what Write gives, and the longer form of PHPUnit's output and filters, in which
// the data is told as with data set "empty cart". It leaves out which repetition or attempt of the test it was.
func (IDs) Read(written string) (tests.ID, bool) {
	for {
		short := repeated.ReplaceAllString(written, token.TextNone)
		if short == written {
			break
		}
		written = short
	}
	class, rest, ok := strings.Cut(written, token.TextDoubleColon)
	if !ok || class == token.TextNone {
		return tests.ID{}, false
	}
	end := 0
	for end < len(rest) && lexer.IsLabelChar(rest[end]) {
		end++
	}
	id := tests.ID{Class: class, Name: rest[:end]}
	if id.Name == token.TextNone {
		return tests.ID{}, false
	}
	rest = rest[end:]
	if rest == token.TextNone {
		return id, true
	}
	name, named := strings.CutPrefix(rest, dataNamed)
	if !named {
		name, named = strings.CutPrefix(rest, nameQuote)
	}
	if named {
		id.Data, ok = strings.CutSuffix(name, nameQuote)
		return id, ok
	}
	if id.Data, ok = strings.CutPrefix(rest, dataNumbered); !ok {
		id.Data, ok = strings.CutPrefix(rest, dataMark)
	}
	return id, ok
}
