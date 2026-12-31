package behat

import (
	"github.com/stubbedev/phpkit/internal/choosing"
	"github.com/stubbedev/phpkit/internal/features"
	"github.com/stubbedev/phpkit/tests"
)

const (
	// Behat takes more than one path since 3.23.
	pathsMajor = 3
	pathsMinor = 23
)

// Only gives the lines of the scenarios and rows.
func (r Runner) Only(chosen []tests.Choice) ([]tests.Command, error) {
	places := choosing.Places(choosing.Files(r.Project, chosen), features.AtLine)
	if choosing.Since(r.Project, packageBehat, pathsMajor, pathsMinor) {
		return choosing.Split(name, nil, places), nil
	}
	return choosing.Each(name, nil, places), nil
}

func (r Runner) All() (run tests.Command, besides []string) {
	return tests.Command{Binary: name}, nil
}
