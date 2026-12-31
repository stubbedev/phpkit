package tests

import (
	"errors"

	"github.com/stubbedev/phpkit/token"
)

const msgInexact = "the runner cannot be told to run just this test"

// ErrInexact is given for a choice that a runner has no way to run without other tests.
var ErrInexact = errors.New(msgInexact)

// Choice is what is to be run: a file, a class in it, a test or one of its sets of data.
type Choice struct {
	file string
	id   ID
}

// Choose makes a choice of a test in a file, which is the In of a Test and not always where its
// method is written. An ID without a Name is all of the class, and an empty one all of the file.
// It gives false without a file, and for data that is of no test.
func Choose(file string, id ID) (Choice, bool) {
	if file == token.TextNone || id.Name == token.TextNone && id.Data != token.TextNone {
		return Choice{}, false
	}
	return Choice{file: file, id: id}, true
}

// Choice is the test itself, with all of its data.
func (t Test) Choice() Choice { return Choice{file: t.In, id: t.ID} }

func (c Choice) File() string { return c.file }

func (c Choice) ID() ID { return c.id }

// Command is a program with its arguments, none of which a shell may read. It is to run in the
// directory of the project.
type Command struct {
	// Binary is its name in the directory that Composer puts programs in.
	Binary string
	Args   []string
}
