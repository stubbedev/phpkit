package session_test

import (
	"fmt"
	"iter"
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	arrivalText        = "%d %d %s %v %d %v %v %v %v"
	errNearestDiffers  = "%s: going over the uses gives\n%s\nand over the steps\n%s"
	errOpenMiscount    = "%s: counted %v open uses, want %v"
	errNearestMiscount = "%s: %d uses with the %d that they leave out are not %d"
	mostAskedFiles     = 12
	fewTargets         = 2
	stepText           = "%d %v %s %v"
	moreText           = "%s, %d more"
	openText           = "%s %v %d %v"
	mostEmptied        = 12
	errTurnedDiffers   = "%s with %d bytes: the graph that was there gives\n%s\nand a new one\n%s"
)

func arrivalTexts(arrivals iter.Seq[session.Arrival]) (lines []string) {
	for a := range arrivals {
		lines = append(lines, fmt.Sprintf(arrivalText, a.From, a.To, a.Path, a.Span, a.Node, a.Certainty, a.By, a.Kind, a.On))
	}
	slices.Sort(lines)
	return lines
}

func openTexts(uses iter.Seq[session.Unresolved]) (lines []string) {
	for open := range uses {
		lines = append(lines, fmt.Sprintf(openText, open.Path, open.Span, open.To, open.Use))
	}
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
			open, counted := map[int]int{}, maps.Collect(found.NumOpen())
			for one := range found.Open() {
				open[one.To]++
			}
			if !maps.Equal(open, counted) {
				t.Errorf(errOpenMiscount, path, counted, open)
			}
			nearest := map[session.Unresolved]int{}
			wanted := func(yield func(session.Unresolved) bool) {
				for open := range found.Open() {
					of := open
					of.To = 0
					if first, known := nearest[of]; known && first != open.To {
						continue
					}
					nearest[of] = open.To
					if !yield(open) {
						return
					}
				}
			}
			if open, want := openTexts(found.NearestOpen()), openTexts(wanted); !slices.Equal(open, want) {
				t.Errorf(errNearestDiffers, path, only(open, want), only(want, open))
			}
		}
	})
}

// nearestText gives the steps to some code, their uses with how many each leaves out, and what may use them.
func nearestText(t *testing.T, g *session.Graph, asked [][]session.Code) (lines []string) {
	t.Helper()
	for _, of := range asked {
		found, err := g.To(t.Context(), session.Limit{ByName: true}, of...)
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
		lines = append(append(append(lines, uses...), arrivalTexts(found.Arrivals())...), openTexts(found.Open())...)
	}
	return lines
}

// firstOther gives the first of some lines that is another one than that in its place.
func firstOther(lines, than []string) string {
	for i, line := range lines {
		if i >= len(than) || line != than[i] {
			return line
		}
	}
	return token.TextNone
}

// TestAGraphIsAsANewOneWhenFilesAreReadAgain takes the code of one file after the other away and puts it back.
func TestAGraphIsAsANewOneWhenFilesAreReadAgain(t *testing.T) {
	inEachProject(t, func(t *testing.T, _ project.Root, s *session.Session) {
		g, files := s.Graph(), s.Files()
		var asked [][]session.Code
		for _, path := range files[:min(mostAskedFiles, len(files))] {
			asked = append(asked, g.In(path))
		}
		nearestText(t, g, asked)
		for _, path := range files[max(0, len(files)-mostEmptied):] {
			src, err := s.Source(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, now := range [...]string{token.TextNone, src} {
				change, err := s.Set(path, now)
				if err != nil {
					t.Fatal(err)
				}
				g.Update(change)
				if got, want := nearestText(t, g, asked), nearestText(t, s.Graph(), asked); !slices.Equal(got, want) {
					t.Errorf(errTurnedDiffers, path, len(now), firstOther(got, want), firstOther(want, got))
				}
			}
		}
	})
}
