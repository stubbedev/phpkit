package settings

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/xmlattr"
	"github.com/stubbedev/phpkit/token"
)

const (
	psalmFile     = "psalm.xml"
	psalmFileDist = "psalm.xml.dist"

	elemProjectFiles = "projectFiles"
	elemIgnoreFiles  = "ignoreFiles"
	elemDirectory    = "directory"
	elemFile         = "file"
	elemHandlers     = "issueHandlers"
	elemErrorLevel   = "errorLevel"
	attrErrorLevel   = "errorLevel"
	attrType         = "type"
	attrName         = "name"
	attrVersion      = "phpVersion"
	attrBaseline     = "errorBaseline"
	attrSource       = "src"
	attrOccurrences  = "occurrences"
	elemCode         = "code"
	elemInclude      = "include"

	severitySuppress = "suppress"
	severityInfo     = "info"
	severityError    = "error"

	psalmDefaultLevel = 2
	unreadIssue       = "%s: no rule for the issue %s"
	unreadSeverity    = "%s: the level %s of %s is not followed for some files only"
	unreadCondition   = "%s: %s of %s is not followed"
)

// psalmLevels are the PHPStan levels that report about as much as those of Psalm, of which 1 is
// the strictest.
var psalmLevels = [...]analyzer.Level{1: 9, 2: 8, 3: 7, 4: 6, 5: 5, 6: 4, 7: 2, 8: 1}

var severitiesOfPsalm = map[string]analyzer.Severity{severitySuppress: analyzer.Off, severityInfo: analyzer.Info, severityError: analyzer.Error}

var codesOfPsalm = sync.OnceValue(func() map[string][]analyzer.Code {
	return maps.Collect(analyzer.PsalmIssueTypes())
})

// Psalm reads the configuration of Psalm of the project in a directory, with its baseline. The
// error is fs.ErrNotExist when it has none.
func Psalm(fsys fs.FS, dir string) (Settings, error) {
	path, ok := first(fsys, dir, psalmFile, psalmFileDist)
	if !ok {
		return Settings{}, fmt.Errorf(errSettings, filepath.Join(dir, psalmFile), fs.ErrNotExist)
	}
	r := &psalmReader{path: path, out: Settings{Path: path, Psalm: true, HasLevel: true, Severities: map[analyzer.Code]analyzer.Severity{}}}
	if err := eachElement(fsys, path, r.open, r.close); err != nil {
		return r.out, err
	}
	if r.baseline == token.TextNone {
		return r.out, nil
	}
	r.out.baseline, r.out.accept = r.absolute(r.baseline), acceptedByPsalm
	b := &psalmBaseline{psalmReader: r}
	return r.out, eachElement(fsys, r.absolute(r.baseline), b.open, b.close)
}

func eachElement(fsys fs.FS, path string, open func([]string, xml.StartElement), end func([]string)) error {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		return fmt.Errorf(errSettings, path, err)
	}
	decoder := xml.NewDecoder(strings.NewReader(src))
	decoder.Strict = false
	var within []string
	for {
		t, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf(errSettings, path, err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			open(within, t)
			within = append(within, t.Name.Local)
		case xml.EndElement:
			within = within[:len(within)-1]
			end(within)
		}
	}
}

type psalmReader struct {
	path, baseline string
	out            Settings
	// issue is the handler that is read, and part what one of its levels says of some files.
	issue    string
	part     known
	severity string
	parted   bool
}

func (r *psalmReader) absolute(name string) string {
	if name = filepath.FromSlash(name); !filepath.IsAbs(name) {
		name = filepath.Join(filepath.Dir(r.path), name)
	}
	return filepath.Clean(name)
}

func attribute(e xml.StartElement, name string) string { return xmlattr.Value(e, token.TextNone, name) }

func last(within []string) string {
	if len(within) == 0 {
		return token.TextNone
	}
	return within[len(within)-1]
}

func (r *psalmReader) open(within []string, e xml.StartElement) {
	name := e.Name.Local
	switch {
	case len(within) == 0:
		r.root(e)
	case last(within) == elemHandlers:
		r.issue = name
		r.handle(attribute(e, attrErrorLevel))
	case r.issue != token.TextNone && name == elemErrorLevel:
		r.part, r.parted = known{codes: r.codes(r.issue)}, true
		r.severity = attribute(e, attrType)
	case r.parted && (name == elemDirectory || name == elemFile):
		r.part.paths = append(r.part.paths, r.pattern(e))
	case r.parted:
		r.out.Unread = append(r.out.Unread, fmt.Sprintf(unreadCondition, r.path, name, r.issue))
		r.parted = false
	case name == elemDirectory || name == elemFile:
		switch last(within) {
		case elemProjectFiles:
			r.out.paths = append(r.out.paths, r.pattern(e))
		case elemIgnoreFiles:
			r.out.excludes = append(r.out.excludes, r.pattern(e))
		}
	}
}

func (r *psalmReader) pattern(e xml.StartElement) pathPattern {
	name := attribute(e, attrName)
	if !strings.Contains(name, anyName) {
		return pathPattern{path: r.absolute(name)}
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(globEscapes.Replace(filepath.Dir(r.path)), name)
	}
	name = filepath.ToSlash(filepath.Clean(name))
	if e.Name.Local == elemFile {
		return pathPattern{name, globFile}
	}
	for strings.HasSuffix(name, token.TextPathSeparator+anyDepth) {
		name = strings.TrimSuffix(name, token.TextPathSeparator+anyDepth)
	}
	return pathPattern{name, globBelow}
}

func (r *psalmReader) close(within []string) {
	switch last(within) {
	case elemHandlers:
		r.issue = token.TextNone
	case r.issue:
		if r.parted && r.severity != severitySuppress {
			r.out.Unread = append(r.out.Unread, fmt.Sprintf(unreadSeverity, r.path, r.severity, r.issue))
		} else if r.parted && len(r.part.codes) > 0 {
			r.out.known = append(r.out.known, r.part)
		}
		r.parted = false
	}
}

func (r *psalmReader) root(e xml.StartElement) {
	level := psalmDefaultLevel
	if n, err := strconv.Atoi(attribute(e, attrErrorLevel)); err == nil && n > 0 && n < len(psalmLevels) {
		level = n
	}
	r.out.Level = psalmLevels[level]
	if v, err := token.ParseVersion(attribute(e, attrVersion)); err == nil {
		r.out.Version, r.out.HasVersion = v, true
	}
	r.baseline = attribute(e, attrBaseline)
}

func (r *psalmReader) codes(issue string) map[analyzer.Code]bool {
	codes, ok := codesOfPsalm()[issue]
	if !ok {
		r.out.Unread = append(r.out.Unread, fmt.Sprintf(unreadIssue, r.path, issue))
	}
	of := map[analyzer.Code]bool{}
	for _, code := range codes {
		of[code] = true
	}
	return of
}

func (r *psalmReader) handle(level string) {
	severity, ok := severitiesOfPsalm[level]
	if !ok {
		return
	}
	for code := range r.codes(r.issue) {
		r.out.Severities[code] = severity
	}
}

// psalmBaseline reads the issues that are known by file and type, and their number.
type psalmBaseline struct {
	*psalmReader
	file  string
	entry known
}

func (b *psalmBaseline) open(within []string, e xml.StartElement) {
	switch len(within) {
	case 1:
		b.file = attribute(e, attrSource)
	case 2:
		b.entry = known{codes: b.codes(e.Name.Local), paths: []pathPattern{{path: b.absolute(b.file)}}, limited: true}
		if n, err := strconv.Atoi(attribute(e, attrOccurrences)); err == nil {
			b.entry.count = n
		}
	case 3:
		if e.Name.Local == elemCode && attribute(e, attrOccurrences) == token.TextNone {
			b.entry.count++
		}
	}
}

func (b *psalmBaseline) close(within []string) {
	if len(within) == 2 && len(b.entry.codes) > 0 {
		b.out.known = append(b.out.known, b.entry)
	}
}
