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
	stepText           = "%d %v %s %v"
	moreText           = "%s, %d more"
	addedLine          = "\n"
	errOrderDiffers    = "%s: after files were read again the order is\n%s\nand in a new graph\n%s"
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

// nearestText gives the steps to the code of some files, and their uses with how many each leaves out, as they come.
func nearestText(t *testing.T, g *session.Graph, paths []string) (lines []string) {
	t.Helper()
	for _, path := range paths {
		found, err := g.To(t.Context(), session.Limit{ByName: true}, g.In(path)...)
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range found.Steps {
			lines = append(lines, fmt.Sprintf(stepText, step.Depth, step.Symbol, step.Path, step.Certainty))
		}
		var uses []string
		for a, more := range found.Nearest(fewTargets) {
			uses = append(uses, fmt.Sprintf(moreText, fmt.Sprintf(arrivalText, a.From, a.To, a.Path, a.Span, a.Node, a.Certainty, a.By, a.Kind, a.On), more))
		}
		slices.Sort(uses)
		lines = append(lines, uses...)
	}
	return lines
}

// TestTheOrderOfStepsStandsWhenFilesAreReadAgain reads each file again, from the last to the first, which numbers all anew.
func TestTheOrderOfStepsStandsWhenFilesAreReadAgain(t *testing.T) {
	inEachProject(t, func(t *testing.T, _ project.Root, s *session.Session) {
		g, files := s.Graph(), s.Files()
		asked := files[:min(mostAskedFiles, len(files))]
		want := nearestText(t, g, asked)
		for _, path := range slices.Backward(files) {
			src, err := s.Source(path)
			if err != nil {
				t.Fatal(err)
			}
			change, err := s.Set(path, src+addedLine)
			if err != nil {
				t.Fatal(err)
			}
			g.Update(change)
			if err := g.ReadAll(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		if got := nearestText(t, g, asked); !slices.Equal(got, want) {
			t.Errorf(errOrderDiffers, asked, only(got, want), only(want, got))
		}
	})
}
