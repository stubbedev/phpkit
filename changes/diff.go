package changes

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/token"
)

const (
	headGit        = "diff --git "
	headBefore     = "--- "
	headAfter      = "+++ "
	headHunk       = "@@ -"
	headRenameFrom = "rename from "
	headRenameTo   = "rename to "
	headCopyFrom   = "copy from "
	headNew        = "new file mode "
	headDeleted    = "deleted file mode "
	headBinary     = "Binary files "
	headGitBinary  = "GIT binary patch"
	noFile         = "/dev/null"
	noNewline      = `\`
	hunkMiddle     = " +"
	hunkEnd        = " @@"
	countMark      = ","
	pathSeparator  = "/"
	pathEnds       = "\t\r"
	gitPrefixEnd   = " b/"
	quoteMark      = string(rune(token.CharDoubleQuote))
	carriageReturn = string(rune(token.CharCarriageReturn))
	lineEnds       = carriageReturn + token.TextNewline

	decimal  = 10
	lineBits = 32

	msgBinary      = "a binary file has no text to restore"
	errDiffLine    = "line %d of the diff: %w"
	errRevert      = "undoing the change of %s: %w"
	errReadCurrent = "reading %s: %w"
	errDiffers     = "%w at line %d"
	errStrips      = "%w: %d of %s"
	msgPath        = "malformed path"
	msgStripped    = "a path has fewer directories than are to be taken off"
	msgHunkHeader  = "malformed hunk header"
	msgHunkFile    = "a hunk without the file it is of"
	msgHunkLines   = "a line that does not fit the counts of its hunk"
	msgHunkEnds    = "the diff ends within a hunk"
	msgNotCurrent  = "the text is not the one that the diff leads to"
)

var (
	ErrDiffPath    = errors.New(msgPath)
	ErrStripped    = errors.New(msgStripped)
	ErrHunkHeader  = errors.New(msgHunkHeader)
	ErrHunkFile    = errors.New(msgHunkFile)
	ErrHunkLines   = errors.New(msgHunkLines)
	ErrHunkEnds    = errors.New(msgHunkEnds)
	ErrNotCurrent  = errors.New(msgNotCurrent)
	ErrBinaryPatch = errors.New(msgBinary)
)

type LineKind uint8

const (
	LineKept LineKind = iota
	LineRemoved
	LineAdded
)

// Line is one of a hunk, with its line break if it has one.
type Line struct {
	Kind LineKind
	Text string
}

// Hunk is a run of lines. Before and After are the numbers of its first line in the two versions,
// or of the line that it is behind where it has none in one.
type Hunk struct {
	Before, After int
	Lines         []Line
}

// Patch is what a diff does to one file. A file that is added has no Before, and one that is
// removed no After.
type Patch struct {
	Before, After string
	Binary        bool
	Hunks         []Hunk
}

// ParseDiff reads a unified diff, as `git diff` and `diff -u` write it, with any number of lines around the
// changes. It takes strip directories off the paths: 1 for the a/ and b/ of git.
func ParseDiff(diff string, strip int) ([]Patch, error) {
	p := diffParser{strip: strip}
	for line := range strings.Lines(diff) {
		p.number++
		if err := p.line(line); err != nil {
			return nil, fmt.Errorf(errDiffLine, p.number, err)
		}
	}
	if p.before > 0 || p.after > 0 {
		return nil, fmt.Errorf(errDiffLine, p.number, ErrHunkEnds)
	}
	return p.patches, nil
}

type diffParser struct {
	strip   int
	number  int
	patches []Patch
	// open tells that the last patch is that of the head being read, and headed that it has paths.
	open, headed bool
	// before and after count the lines that the hunk still has.
	before, after int
}

func (p *diffParser) current() *Patch { return &p.patches[len(p.patches)-1] }

func (p *diffParser) begin() {
	p.patches = append(p.patches, Patch{})
	p.open, p.headed = true, false
}

func (p *diffParser) line(line string) error {
	if p.before > 0 || p.after > 0 {
		return p.inHunk(line)
	}
	text := strings.TrimRight(line, lineEnds)
	switch {
	case strings.HasPrefix(line, noNewline):
		return p.withoutNewline()
	case strings.HasPrefix(text, headGit):
		p.begin()
		return p.gitPaths(strings.TrimPrefix(text, headGit))
	case strings.HasPrefix(text, headBefore):
		if !p.open || p.headed || len(p.current().Hunks) > 0 {
			p.begin()
		}
		p.headed = true
		return p.path(&p.current().Before, strings.TrimPrefix(text, headBefore), p.strip)
	case !p.open:
		if strings.HasPrefix(text, headHunk) || strings.HasPrefix(text, headAfter) {
			return ErrHunkFile
		}
	case strings.HasPrefix(text, headAfter):
		return p.path(&p.current().After, strings.TrimPrefix(text, headAfter), p.strip)
	case strings.HasPrefix(text, headRenameFrom):
		return p.path(&p.current().Before, strings.TrimPrefix(text, headRenameFrom), 0)
	case strings.HasPrefix(text, headRenameTo):
		return p.path(&p.current().After, strings.TrimPrefix(text, headRenameTo), 0)
	case strings.HasPrefix(text, headCopyFrom), strings.HasPrefix(text, headNew):
		p.current().Before = token.TextNone
	case strings.HasPrefix(text, headDeleted):
		p.current().After = token.TextNone
	case strings.HasPrefix(text, headBinary), text == headGitBinary:
		p.current().Binary = true
	case strings.HasPrefix(text, headHunk):
		return p.hunk(text)
	}
	return nil
}

// gitPaths takes the paths from the first line of git, which later ones may correct.
func (p *diffParser) gitPaths(text string) error {
	before, after, ok := strings.Cut(text, gitPrefixEnd)
	if strings.HasPrefix(text, quoteMark) {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			return ErrDiffPath
		}
		before, after, ok = quoted, strings.TrimSpace(text[len(quoted):]), true
	} else if ok {
		after = gitPrefixEnd[1:] + after
	}
	if !ok {
		half := len(text) / 2
		before, after = text[:half], strings.TrimSpace(text[half:])
	}
	patch := p.current()
	if err := p.path(&patch.Before, before, p.strip); err != nil {
		return err
	}
	return p.path(&patch.After, after, p.strip)
}

func (p *diffParser) path(to *string, text string, strip int) error {
	if strings.HasPrefix(text, quoteMark) {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			return ErrDiffPath
		}
		if text, err = strconv.Unquote(quoted); err != nil {
			return ErrDiffPath
		}
	} else if end := strings.IndexAny(text, pathEnds); end >= 0 {
		text = text[:end]
	}
	if text == noFile {
		*to = token.TextNone
		return nil
	}
	path := text
	for range strip {
		_, rest, ok := strings.Cut(path, pathSeparator)
		if !ok {
			return fmt.Errorf(errStrips, ErrStripped, strip, text)
		}
		path = rest
	}
	*to = path
	return nil
}

func (p *diffParser) hunk(text string) error {
	ranges, _, ok := strings.Cut(strings.TrimPrefix(text, headHunk), hunkEnd)
	before, after, both := strings.Cut(ranges, hunkMiddle)
	if !ok || !both {
		return ErrHunkHeader
	}
	var h Hunk
	var err error
	if h.Before, p.before, err = hunkRange(before); err != nil {
		return err
	}
	if h.After, p.after, err = hunkRange(after); err != nil {
		return err
	}
	p.current().Hunks = append(p.current().Hunks, h)
	return nil
}

func hunkRange(text string) (first, count int, err error) {
	number, counted, many := strings.Cut(text, countMark)
	line, err := strconv.ParseUint(number, decimal, lineBits)
	lines := uint64(1)
	if err == nil && many {
		lines, err = strconv.ParseUint(counted, decimal, lineBits)
	}
	if err != nil || line == 0 && lines > 0 {
		return 0, 0, ErrHunkHeader
	}
	return int(line), int(lines), nil
}

func (p *diffParser) inHunk(line string) error {
	hunks := p.current().Hunks
	h := &hunks[len(hunks)-1]
	kind := LineKept
	switch line[0] {
	case token.CharBackslash:
		return p.withoutNewline()
	case token.CharMinus:
		kind = LineRemoved
	case token.CharPlus:
		kind = LineAdded
	case token.CharSpace:
	case token.CharNewline, token.CharCarriageReturn:
		// Some tools take the space off an empty line.
		line = string(rune(token.CharSpace)) + line
	default:
		return ErrHunkLines
	}
	if kind != LineAdded {
		p.before--
	}
	if kind != LineRemoved {
		p.after--
	}
	if p.before < 0 || p.after < 0 {
		return ErrHunkLines
	}
	h.Lines = append(h.Lines, Line{Kind: kind, Text: line[1:]})
	return nil
}

// withoutNewline takes the line break off the last line, which the diff has only for itself.
func (p *diffParser) withoutNewline() error {
	if !p.open || len(p.current().Hunks) == 0 {
		return ErrHunkFile
	}
	hunks := p.current().Hunks
	lines := hunks[len(hunks)-1].Lines
	if len(lines) == 0 {
		return ErrHunkLines
	}
	last := &lines[len(lines)-1]
	last.Text = strings.TrimSuffix(strings.TrimSuffix(last.Text, token.TextNewline), carriageReturn)
	return nil
}

// Revert gives the text from before the change by that from after it.
func (p Patch) Revert(after string) (string, error) {
	if p.Binary {
		return token.TextNone, fmt.Errorf(errRevert, p.After, ErrBinaryPatch)
	}
	now := strings.SplitAfter(after, token.TextNewline)
	if last := len(now) - 1; now[last] == token.TextNone {
		now = now[:last]
	}
	var b strings.Builder
	at := 0
	for _, h := range p.Hunks {
		first := h.After - 1
		if !h.keeps() {
			first = h.After
		}
		if first < at || first > len(now) {
			return token.TextNone, fmt.Errorf(errRevert, p.After, fmt.Errorf(errDiffers, ErrNotCurrent, h.After))
		}
		for ; at < first; at++ {
			b.WriteString(now[at])
		}
		for _, line := range h.Lines {
			if line.Kind != LineAdded {
				b.WriteString(line.Text)
			}
			if line.Kind == LineRemoved {
				continue
			}
			if at >= len(now) || now[at] != line.Text {
				return token.TextNone, fmt.Errorf(errRevert, p.After, fmt.Errorf(errDiffers, ErrNotCurrent, at+1))
			}
			at++
		}
	}
	for ; at < len(now); at++ {
		b.WriteString(now[at])
	}
	return b.String(), nil
}

// keeps tells whether the hunk has lines of the text from after the change.
func (h Hunk) keeps() bool {
	for _, line := range h.Lines {
		if line.Kind != LineRemoved {
			return true
		}
	}
	return false
}

// Files gives both versions of the files that patches change, with the current text by the paths of
// the diff. Those of binary files are left out.
func Files(patches []Patch, current func(path string) (string, error)) ([]File, error) {
	files := make([]File, 0, len(patches))
	for _, p := range patches {
		if p.Binary {
			continue
		}
		var f File
		now := token.TextNone
		if p.After != token.TextNone {
			src, err := current(p.After)
			if err != nil {
				return nil, fmt.Errorf(errReadCurrent, p.After, err)
			}
			f.After, now = &plugins.Source{Path: p.After, Src: src}, src
		} else if _, err := current(p.Before); err == nil {
			return nil, fmt.Errorf(errRevert, p.Before, ErrNotCurrent)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf(errReadCurrent, p.Before, err)
		}
		if p.Before != token.TextNone {
			was, err := p.Revert(now)
			if err != nil {
				return nil, err
			}
			f.Before = &plugins.Source{Path: p.Before, Src: was}
		}
		files = append(files, f)
	}
	return files, nil
}
