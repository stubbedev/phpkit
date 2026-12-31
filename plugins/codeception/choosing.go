package codeception

import (
	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	binary     = "codecept"
	commandRun = "run"
	anyTest    = ".*"
)

// Only runs one file with each command, as Codeception takes no more, with a filter for the
// signatures of the tests in it. It fails with ErrInexact for a set of data: the filter sees the
// number of an example, and the ID has a hash of it.
func (r Runner) Only(chosen []tests.Choice) ([]tests.Command, error) {
	return choosing.Named(binary, []string{commandRun}, choosing.Files(r.project, chosen), false, func(id tests.ID) (string, bool) {
		switch {
		case id.Data != token.TextNone:
			return token.TextNone, false
		case id.Name == token.TextNone:
			return choosing.Quote(id.Class+idMark) + anyTest, true
		}
		return choosing.Quote(r.Write(id)) + phpunit.DataPattern(token.TextNone), true
	})
}

func (r Runner) All() (run tests.Command, besides []string) {
	return tests.Command{Binary: binary, Args: []string{commandRun}}, nil
}
