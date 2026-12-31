package choosing_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/internal/runnertest"
	"github.com/stubbedev/phpkit/tests"
)

const (
	testdata    = "testdata"
	binary      = "tool"
	fileForm    = "tests/Shop/Order%dTest.php"
	nameForm    = `Tests\Shop\Order%d::testTotal`
	files       = 2000
	most        = 32767
	filterParts = 2
	delimiters  = "{}sD"
	errLong     = "a command has %d bytes of arguments"
	errChosen   = "test %d is run by %d commands with its file"
	errOnce     = "%d commands for %d tests"
)

// TestNamedSplits has more tests than one command can take, and looks for each in the commands.
func TestNamedSplits(t *testing.T) {
	chosen := make([]tests.Choice, files)
	for i := range chosen {
		chosen[i], _ = tests.Choose(fmt.Sprintf(fileForm, i), tests.ID{Name: fmt.Sprintf(nameForm, i)})
	}
	commands, err := choosing.Named(binary, nil, choosing.Files(runnertest.Installed(t, testdata), chosen), true, func(id tests.ID) (string, bool) {
		return choosing.Quote(id.Name), true
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) < 2 || len(commands) > files/2 {
		t.Errorf(errOnce, len(commands), files)
	}
	runs := make([]int, files)
	for _, command := range commands {
		size := 0
		for _, arg := range command.Args {
			size += len(arg) + 1
		}
		if size > most {
			t.Errorf(errLong, size)
		}
		filter := regexp.MustCompile(strings.Trim(command.Args[filterParts-1], delimiters))
		given := map[string]bool{}
		for _, path := range command.Args[filterParts:] {
			given[path] = true
		}
		for i := range runs {
			if given[fmt.Sprintf(fileForm, i)] && filter.MatchString(fmt.Sprintf(nameForm, i)) {
				runs[i]++
			}
		}
	}
	for i, count := range runs {
		if count != 1 {
			t.Errorf(errChosen, i, count)
		}
	}
}
