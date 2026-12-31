package codecoverage

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

// Standing is what a file or directory is to the code that is measured.
type Standing uint8

const (
	// Missing is not there.
	Missing Standing = iota
	// Foreign is there, and none of the code that is measured.
	Foreign
	Measured
)

// Disk tells of the files of a project.
type Disk interface {
	// Text gives the source of a file.
	Text(path string) (string, error)
	// Stands gives the path by which a file or directory is known, which may be written relative to
	// where the tests run, and what it is.
	Stands(path string) (known string, is Standing, err error)
}

// Counting is how much of what a test ran counts for it.
type Counting uint8

const (
	// CountsAll is of a test that names nothing.
	CountsAll Counting = iota
	// CountsNamed is of one that names what it covers.
	CountsNamed
	// CountsNone is of a test that covers nothing by its own word, or that PHPUnit takes nothing of.
	CountsNone
)

// Scope is what counts for a test. It may be asked from several goroutines.
type Scope struct {
	covers, uses named
	// Notices are what PHPUnit says of the targets of the test, in its words.
	Notices  []string
	Counting Counting
	// lenient is of a test that may run what it does not name.
	lenient bool
	methods bool
}

// named has lines by their file.
type named map[string][]stretch

// stretch is the lines from first to last, counted from 1.
type stretch struct{ first, last uint32 }

func (s stretch) has(line uint32) bool { return s.first <= line && line <= s.last }

func (n named) has(path string, line uint32) bool {
	return slices.ContainsFunc(n[path], func(s stretch) bool { return s.has(line) })
}

// Counts tells whether a line that the test ran counts as covered by it.
func (s *Scope) Counts(path string, line uint32) bool {
	return s.Counting == CountsAll || s.Counting == CountsNamed && s.covers.has(path, line)
}

const (
	textDirectoryName = "Directory"
	textTreeName      = "Directory (recursively)"
	textExtendingName = "Classes that extend class"
	textImplementers  = "Classes that implement interface"
	textClassName     = "Class"
	textTraitName     = "Trait"
	textMethodName    = "Method"
	textFunctionName  = "Function"
	textNamespaceName = "Namespace"
	textFileName      = "File"
	noticeInvalid     = "%s %s is not a valid target for code coverage"
	noticeForeign     = "%s %s is outside of the code that is configured to be first-party code using <source>, the attribute is ignored"
	noticeUnnamed     = "This test executed code that is not listed as code to be covered or used:"
	unnamedItem       = token.TextNewline + "- "
	unnamedLine       = "%s:%d"
	classComparator   = `SebastianBergmann\Comparator\Comparator`
	errMeasured       = "looking whether %s is measured: %w"
	errText           = "reading the lines of %s: %w"
	errStands         = "looking for %s, which a test covers or uses: %w"
)

var targetNames = [...]string{
	tests.TargetClass: textClassName, tests.TargetTrait: textTraitName, tests.TargetMethod: textMethodName, tests.TargetFunction: textFunctionName,
	tests.TargetNamespace: textNamespaceName, tests.TargetExtending: textExtendingName, tests.TargetImplementing: textImplementers,
	tests.TargetFile: textFileName, tests.TargetDirectory: textDirectoryName, tests.TargetTree: textTreeName,
}

// told gives a notice of a target as php-code-coverage describes it.
func told(notice string, of tests.Target) string {
	name := of.Name
	if of.Kind == tests.TargetMethod {
		name += token.TextDoubleColon + of.Method
	}
	return fmt.Sprintf(notice, targetNames[of.Kind], name)
}

// Scoper tells what counts for the tests of a project, as PHPUnit has it unless it is told to
// disregard what they name.
type Scoper struct {
	project Declarations
	disk    Disk
	release Release
	files   map[string]*codex.File
	lines   map[string]ast.Lines
	places  map[tests.Target]found
	units   map[string][]unit
	// measured tells it of the files that were asked for.
	measured map[string]bool
}

// found is what a target stands for.
type found struct {
	lines named
	is    Standing
}

// unit is a function or method.
type unit struct {
	name string
	// class is empty for a function.
	class string
	stretch
}

func NewScoper(project Declarations, disk Disk, release Release) *Scoper {
	s := &Scoper{project: project, disk: disk, release: release, files: map[string]*codex.File{}, lines: map[string]ast.Lines{}, places: map[tests.Target]found{}, units: map[string][]unit{}, measured: map[string]bool{}}
	for f := range project.Files() {
		s.files[f.Path()] = f
	}
	return s
}

// Of gives what counts for a test.
func (s *Scoper) Of(test *tests.Test) (Scope, error) {
	if test.CoversNothing {
		return Scope{Counting: CountsNone}, nil
	}
	of := Scope{lenient: slices.Contains(test.Groups, phpunit.GroupMedium) || slices.Contains(test.Groups, phpunit.GroupLarge)}
	var invalid [2][]string
	for _, target := range test.Targets {
		if s.release == Release12 && target.Kind.OnDisk() {
			continue
		}
		at, err := s.find(target)
		if err != nil {
			return of, err
		}
		switch at.is {
		case Missing:
			invalid[target.Use] = append(invalid[target.Use], told(noticeInvalid, target))
		case Foreign:
			of.Notices = append(of.Notices, told(noticeForeign, target))
		case Measured:
			into := &of.covers
			if target.Use == tests.Uses {
				into = &of.uses
			} else {
				of.Counting = CountsNamed
			}
			of.methods = of.methods || target.Kind == tests.TargetMethod
			if *into == nil {
				*into = named{}
			}
			for path, lines := range at.lines {
				(*into)[path] = append((*into)[path], lines...)
			}
		}
	}
	slices.Sort(of.Notices)
	of.Notices = slices.Compact(of.Notices)
	for _, wrong := range invalid {
		if len(wrong) > 0 {
			of.Notices = append(of.Notices, strings.Join(wrong, token.TextNewline))
			of.Counting = CountsNone
		}
	}
	return of, nil
}

func (s *Scoper) find(target tests.Target) (found, error) {
	target.Use = tests.Covers
	if at, known := s.places[target]; known {
		return at, nil
	}
	at, err := s.locate(target)
	if err == nil {
		s.places[target] = at
	}
	return at, err
}

func (s *Scoper) locate(target tests.Target) (found, error) {
	if target.Kind.OnDisk() {
		known, is, err := s.disk.Stands(target.Name)
		if err != nil {
			return found{}, fmt.Errorf(errStands, target.Name, err)
		}
		if is != Measured {
			return found{is: is}, nil
		}
		target.Name = known
	}
	var err error
	places := Locate(s.project, func(path string) bool {
		is, known := s.measured[path]
		if !known && err == nil {
			var stands Standing
			if _, stands, err = s.disk.Stands(path); err != nil {
				err = fmt.Errorf(errMeasured, path, err)
			}
			is = stands == Measured
			s.measured[path] = is
		}
		return is
	}, target)
	at := found{lines: named{}}
	for _, place := range places {
		if err != nil {
			break
		}
		at.is = Measured
		var lines stretch
		lines, err = s.stretch(place)
		at.lines[place.File] = append(at.lines[place.File], lines)
	}
	return at, err
}

func (s *Scoper) stretch(of tests.Place) (stretch, error) {
	if of.Span == (ast.Span{}) {
		return stretch{0, ^uint32(0)}, nil
	}
	lines, known := s.lines[of.File]
	if !known {
		src, err := s.disk.Text(of.File)
		if err != nil {
			return stretch{}, fmt.Errorf(errText, of.File, err)
		}
		lines = ast.NewLines(src)
		s.lines[of.File] = lines
	}
	first, _ := lines.Position(of.Span.Start)
	last, _ := lines.Position(of.Span.End - 1)
	return stretch{uint32(first) + 1, uint32(last) + 1}, nil
}

// Unnamed gives the code of a line that a test ran, where it neither covers nor uses it and
// PHPUnit minds that when it is strict.
func (s *Scoper) Unnamed(of *Scope, path string, line uint32) (code string, is bool, err error) {
	if of.Counting != CountsNamed || of.lenient || of.covers.has(path, line) || of.uses.has(path, line) {
		return token.TextNone, false, nil
	}
	units, err := s.unitsOf(path)
	if err != nil {
		return token.TextNone, false, err
	}
	for _, u := range slices.Backward(units) {
		if !u.has(line) {
			continue
		}
		if u.class == token.TextNone {
			return u.name, true, nil
		}
		if k, ok := s.project.Class(u.class); ok && k.Extends(classComparator) {
			return token.TextNone, false, nil
		}
		if of.methods && s.release == Release14 {
			return u.name, true, nil
		}
		return u.class, true, nil
	}
	return fmt.Sprintf(unnamedLine, path, line), true, nil
}

func (s *Scoper) unitsOf(path string) ([]unit, error) {
	units, known := s.units[path]
	f := s.files[path]
	if known || f == nil {
		return units, nil
	}
	add := func(m codex.Member, class string) error {
		lines, err := s.stretch(tests.Place{File: path, Span: m.Span()})
		name := m.Name()
		if class != token.TextNone {
			name = class + token.TextDoubleColon + name
		}
		units = append(units, unit{name, class, lines})
		return err
	}
	for k := range f.Classes() {
		if _, _, anonymous := codex.ParseAnonymousClassName(k.Name()); anonymous {
			continue
		}
		for m := range k.Members(codex.Unnoted{}) {
			if m.Kind() != symbols.Method {
				continue
			}
			if err := add(m, k.Name()); err != nil {
				return nil, err
			}
		}
	}
	for m := range f.Functions() {
		if err := add(m, token.TextNone); err != nil {
			return nil, err
		}
	}
	s.units[path] = units
	return units, nil
}

// Refuse takes everything from a test that ran code which Unnamed gave.
func (s *Scope) Refuse(code map[string]struct{}) {
	var b strings.Builder
	b.WriteString(noticeUnnamed)
	for _, name := range slices.Sorted(maps.Keys(code)) {
		b.WriteString(unnamedItem + name)
	}
	s.Notices = append(s.Notices, b.String())
	s.Counting = CountsNone
}
