package phpunit

import (
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	fileSettings     = "phpunit.xml"
	fileSettingsDist = "phpunit.dist.xml"
	fileDistSettings = "phpunit.xml.dist"
	suffixTest       = "Test.php"
	suffixPHP        = ".php"
	groupSeparator   = ","
	operatorAtLeast  = ">="
	wordAtLeast      = "ge"
	operatorAfter    = ">"
	wordAfter        = "gt"
	operatorBefore   = "<"
	wordBefore       = "lt"
	operatorAtMost   = "<="
	wordAtMost       = "le"
	operatorSame     = "="
	operatorEqual    = "=="
	wordEqual        = "eq"
	operatorNot      = "!="
	operatorApart    = "<>"
	wordDiffers      = "ne"
	textNot          = "false"
	fileCache        = ".phpunit.result.cache"
	errVersion       = "%q is no version of PHP: %w"
	versionParts     = 3
	errOperator      = "%q is no operator for a version"
	errSettings      = "reading %s: %w"
)

// settingsFiles are the files that PHPUnit looks for, in this order.
var settingsFiles = [...]string{fileSettings, fileSettingsDist, fileDistSettings}

type xmlEntry struct {
	Path     string  `xml:",chardata"`
	Prefix   string  `xml:"prefix,attr"`
	Suffix   string  `xml:"suffix,attr"`
	Groups   string  `xml:"groups,attr"`
	Version  string  `xml:"phpVersion,attr"`
	Operator string  `xml:"phpVersionOperator,attr"`
	Coverage *string `xml:"includeInCodeCoverage,attr"`
}

type xmlSuite struct {
	Name        string     `xml:"name,attr"`
	Directories []xmlEntry `xml:"directory"`
	Files       []xmlEntry `xml:"file"`
	Excludes    []string   `xml:"exclude"`
}

type xmlSelection struct {
	Directories []xmlEntry `xml:"directory"`
	Files       []xmlEntry `xml:"file"`
}

type xmlSource struct {
	Include xmlSelection `xml:"include"`
	Exclude xmlSelection `xml:"exclude"`
}

type xmlSettings struct {
	Bootstrap string `xml:"bootstrap,attr"`
	Cache     string `xml:"cacheDirectory,attr"`
	// CacheFile is there up to PHPUnit 11.
	CacheFile string     `xml:"cacheResultFile,attr"`
	Suites    []xmlSuite `xml:"testsuites>testsuite"`
	Suite     []xmlSuite `xml:"testsuite"`
	Source    xmlSource  `xml:"source"`
	Coverage  xmlSource  `xml:"coverage"`
}

// Settings reads the phpunit.xml of the project, or the one it is made from.
func (r Runner) Settings() (tests.Settings, error) {
	dir := r.project.Autoload.Dir()
	for _, name := range settingsFiles {
		path := filepath.Join(dir, name)
		data, err := hostfs.ReadFile(r.project.Host.FS, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return tests.Settings{}, hostfs.ReadError(path, err)
		}
		return ParseSettings(path, data, r.project.Version)
	}
	return tests.Settings{}, nil
}

// ParseSettings reads the text of a phpunit.xml at path. It leaves out what a suite has for other
// releases of PHP, which it tells apart by their minor version. Before PHPUnit 10 the source is
// what the coverage includes.
func ParseSettings(path string, data []byte, version token.Version) (tests.Settings, error) {
	var written xmlSettings
	if err := xml.Unmarshal(data, &written); err != nil {
		return tests.Settings{}, fmt.Errorf(errSettings, path, err)
	}
	at := located{dir: filepath.Dir(path), version: version}
	out := tests.Settings{File: path, Source: at.source(written.Source)}
	if len(out.Source.Include) == 0 {
		out.Source = at.source(written.Coverage)
	}
	if bootstrap := strings.TrimSpace(written.Bootstrap); bootstrap != token.TextNone {
		out.Bootstrap = at.absolute(bootstrap)
	}
	for _, cache := range [...]string{cmp.Or(written.Cache, written.CacheFile, fileCache), written.CacheFile} {
		if cache = at.absolute(cache); cache != at.dir && !slices.Contains(out.Cache, cache) {
			out.Cache = append(out.Cache, cache)
		}
	}
	for _, suite := range append(written.Suites, written.Suite...) {
		read, err := at.suite(suite)
		if err != nil {
			return tests.Settings{}, fmt.Errorf(errSettings, path, err)
		}
		out.Suites = append(out.Suites, read)
	}
	return out, nil
}

type located struct {
	dir     string
	version token.Version
}

func (l located) absolute(path string) string {
	path = strings.TrimSpace(path)
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(l.dir, path)
}

func (l located) suite(written xmlSuite) (tests.Suite, error) {
	out := tests.Suite{Name: written.Name}
	for _, in := range [...]struct {
		entries []xmlEntry
		suffix  string
	}{{entries: written.Directories, suffix: suffixTest}, {entries: written.Files}} {
		for _, entry := range in.entries {
			runs, err := l.runs(entry)
			if err != nil {
				return tests.Suite{}, err
			}
			if runs {
				out.Include = append(out.Include, l.pattern(entry, in.suffix))
			}
		}
	}
	for _, path := range written.Excludes {
		out.Exclude = append(out.Exclude, tests.Pattern{Path: l.absolute(path)})
	}
	return out, nil
}

func (l located) runs(entry xmlEntry) (bool, error) {
	if entry.Version == token.TextNone {
		return true, nil
	}
	wanted, err := versionID(entry.Version)
	if err != nil {
		return false, err
	}
	switch order := cmp.Compare(l.version.ID(), wanted); entry.Operator {
	case token.TextNone, operatorAtLeast, wordAtLeast:
		return order >= 0, nil
	case operatorAfter, wordAfter:
		return order > 0, nil
	case operatorBefore, wordBefore:
		return order < 0, nil
	case operatorAtMost, wordAtMost:
		return order <= 0, nil
	case operatorSame, operatorEqual, wordEqual:
		return order == 0, nil
	case operatorNot, operatorApart, wordDiffers:
		return order != 0, nil
	}
	return false, fmt.Errorf(errOperator, entry.Operator)
}

// versionID is the token.Version.ID of a release, which may be one that phpkit does not know yet.
func versionID(written string) (int64, error) {
	var id int64
	step := int64(token.MajorIDStep)
	for i, part := range strings.SplitN(written, token.VersionSeparator, versionParts) {
		number, err := strconv.ParseInt(part, 10, 32)
		if i == versionParts-1 {
			break
		}
		if err != nil {
			return 0, fmt.Errorf(errVersion, written, err)
		}
		id += number * step
		step = token.MinorIDStep
	}
	return id, nil
}

func (l located) source(written xmlSource) tests.Selection {
	var out tests.Selection
	for _, one := range [...]struct {
		from xmlSelection
		to   *[]tests.Pattern
	}{{from: written.Include, to: &out.Include}, {from: written.Exclude, to: &out.Exclude}} {
		for _, entry := range one.from.Directories {
			l.choose(one.to, &out, entry, suffixPHP)
		}
		for _, entry := range one.from.Files {
			l.choose(one.to, &out, entry, token.TextNone)
		}
	}
	return out
}

func (l located) choose(to *[]tests.Pattern, out *tests.Selection, entry xmlEntry, suffix string) {
	if entry.Coverage != nil && *entry.Coverage == textNot {
		to = &out.Exclude
	}
	*to = append(*to, l.pattern(entry, suffix))
}

func (l located) pattern(entry xmlEntry, suffix string) tests.Pattern {
	if entry.Suffix != token.TextNone {
		suffix = entry.Suffix
	}
	out := tests.Pattern{Path: l.absolute(entry.Path), Prefix: entry.Prefix, Suffix: suffix}
	for group := range strings.SplitSeq(entry.Groups, groupSeparator) {
		if group = strings.TrimSpace(group); group != token.TextNone {
			out.Groups = append(out.Groups, group)
		}
	}
	return out
}
