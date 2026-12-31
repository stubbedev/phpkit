package session_test

import (
	"fmt"
	"iter"
	"math"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
)

const (
	arrivalText        = "%d %d %s %v %d %v %v %v %v"
	errNearestDiffers  = "%s: going over the uses gives\n%s\nand over the steps\n%s"
	errNearestMiscount = "%s: %d uses with the %d that they leave out are not %d"
	mostAskedFiles     = 12
	fewTargets         = 2
)

func arrivalTexts(arrivals iter.Seq[session.Arrival]) (lines []string) {
	for a := range arrivals {
		lines = append(lines, fmt.Sprintf(arrivalText, a.From, a.To, a.Path, a.Span, a.Node, a.Certainty, a.By, a.Kind, a.On))
	}
	slices.Sort(lines)
	return lines
}

func withoutCount(uses iter.Seq2[session.Arrival, int]) iter.Seq[session.Arrival] {
	return func(yield func(session.Arrival) bool) {
		for a := range uses {
			if !yield(a) {
				return
			}
		}
	}
}

// TestNearestUsesAreThoseOfTheSteps compares what Callers finds use by use with what it finds step by step.
func TestNearestUsesAreThoseOfTheSteps(t *testing.T) {
	inEachProject(t, func(t *testing.T, _ project.Root, s *session.Session) {
		g := s.Graph()
		files := s.Files()
		for _, path := range files[:min(mostAskedFiles, len(files))] {
			found, err := g.To(t.Context(), session.Limit{ByName: true}, g.In(path)...)
			if err != nil {
				t.Fatal(err)
			}
			steps, uses := arrivalTexts(found.Arrivals()), arrivalTexts(withoutCount(found.Nearest(math.MaxInt)))
			if !slices.Equal(steps, uses) {
				t.Errorf(errNearestDiffers, path, only(uses, steps), only(steps, uses))
			}
			given, left := 0, 0
			for _, more := range found.Nearest(fewTargets) {
				given, left = given+1, left+more
			}
			if given+left != len(steps) {
				t.Errorf(errNearestMiscount, path, given, left, len(steps))
			}
		}
	})
}
