// Package settings reads what the configuration of PHPStan and Psalm says about a project: how
// strict to be, which files to look at, and what is known and not to be reported.
package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	anyText    = ".*"
	anyChar    = "."
	wild       = '*'
	wildOne    = '?'
	globChars  = "*?["
	patternEnd = "$"
	patternAny = "^"
)

// Settings is what the configuration of a tool says.
type Settings struct {
	// Path is the file that it was read from.
	Path string
	// Level is the PHPStan level that is as strict. HasLevel is false where nothing says it.
	Level    analyzer.Level
	HasLevel bool
	// OwnRules tells that the tool runs no rules of a level, only those that the project wrote or
	// included itself. It means nothing with a level.
	OwnRules bool
	// Strict and Psalm ask for the rules of phpstan-strict-rules and for those of Psalm.
	Strict, Psalm bool
	// Version is the PHP that the code is for. HasVersion is false where nothing says it.
	Version    token.Version
	HasVersion bool
	// Severities are of the rules that have one of their own.
	Severities map[analyzer.Code]analyzer.Severity
	// Unread are parts of the configuration that cannot be followed, each with the reason.
	Unread []string

	paths, excludes []pathPattern
	// baseline is the file that known issues are added to, by the tool that reads it.
	baseline string
	accept   func(src, name string, code analyzer.Code) []Known
	known    []known
	aliases  []typeAlias
}

// known are issues that are not to be reported: some rules in some files, up to a number.
type known struct {
	codes    map[analyzer.Code]bool
	messages []*regexp.Regexp
	paths    []pathPattern
	// count is how many there are, or all if it is not limited.
	count   int
	limited bool
}

// pathPattern is a file, a directory with all that is in it, or a pattern for the whole path.
type pathPattern struct {
	path    string
	pattern *regexp.Regexp
}

func pathPatternOf(path string) pathPattern {
	p := pathPattern{path: filepath.Clean(path)}
	if strings.ContainsAny(path, globChars) {
		if pattern, err := regexp.Compile(patternAny + globText(filepath.ToSlash(path)) + patternEnd); err == nil {
			p.pattern = pattern
		}
	}
	return p
}

// globText writes a pattern of fnmatch, whose * also goes over slashes.
func globText(glob string) string {
	var b strings.Builder
	for _, c := range glob {
		switch c {
		case wild:
			b.WriteString(anyText)
		case wildOne:
			b.WriteString(anyChar)
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}

func (p pathPattern) has(path string) bool {
	if p.pattern != nil {
		return p.pattern.MatchString(filepath.ToSlash(path))
	}
	if path == p.path {
		return true
	}
	_, inside := hostfs.Within(p.path, path)
	return inside
}

func anyHas(patterns []pathPattern, path string) bool {
	return slices.ContainsFunc(patterns, func(p pathPattern) bool { return p.has(path) })
}

// Covers tells whether the tool looks at a file. Without paths of its own it looks at all.
func (s *Settings) Covers(path string) bool {
	return (len(s.paths) == 0 || anyHas(s.paths, path)) && !anyHas(s.excludes, path)
}

// Config gives the configuration of the analyzer that follows the settings, of a level that is used
// where they have none. With OwnRules the level is for what the analyzer infers, not for its rules.
func (s *Settings) Config(otherwise analyzer.Level) analyzer.Config {
	if s.HasLevel {
		otherwise = s.Level
	}
	cfg := analyzer.Configure(otherwise)
	if s.OwnRules && !s.HasLevel {
		clear(cfg.Severities[:])
	}
	if s.Strict {
		cfg.EnableStrictRules()
	}
	if s.Psalm {
		cfg.EnablePsalmRules()
	}
	for code, severity := range s.Severities {
		cfg.Severities[code] = severity
	}
	return cfg
}

// PHP gives the version that the code of a project is for: that of the settings, or what its
// composer.json asks for, or else the latest.
func (s *Settings) PHP(fsys fs.FS, manifest string) (token.Version, error) {
	if s.HasVersion {
		return s.Version, nil
	}
	data, err := hostfs.ReadFile(fsys, manifest)
	if errors.Is(err, fs.ErrNotExist) {
		return token.Latest, nil
	}
	if err != nil {
		return token.Latest, hostfs.ReadError(manifest, err)
	}
	version, err := composer.PHPVersion(data)
	if errors.Is(err, composer.ErrNoRelease) {
		return token.Latest, nil
	}
	return version, err
}

// Read gives the settings of the project in a directory: those of PHPStan, or of Psalm where it has
// none of PHPStan. The error is fs.ErrNotExist when it has neither.
func Read(host composer.Host, dir string) (Settings, error) {
	set, err := PHPStan(host, dir)
	if errors.Is(err, fs.ErrNotExist) && set.Path == token.TextNone {
		return Psalm(host.FS, dir)
	}
	return set, err
}

func (k *known) has(path string, issue analyzer.Issue) bool {
	if len(k.paths) > 0 && !anyHas(k.paths, path) {
		return false
	}
	if len(k.codes) > 0 {
		// The other tool words its messages in its own way, so the rule and the file decide.
		return k.codes[issue.Code]
	}
	return len(k.messages) == 0 || slices.ContainsFunc(k.messages, func(m *regexp.Regexp) bool { return m.MatchString(issue.Message()) })
}

// Filter gives the issues of a file that the configuration does not have as known, which is none
// for a file that it leaves out.
func (s *Settings) Filter(path string, issues []analyzer.Issue) []analyzer.Issue {
	if !s.Covers(path) {
		return nil
	}
	if len(s.known) == 0 || len(issues) == 0 {
		return issues
	}
	used := map[int]int{}
	kept := make([]analyzer.Issue, 0, len(issues))
	for _, issue := range issues {
		if !s.accepts(path, issue, used) {
			kept = append(kept, issue)
		}
	}
	return kept
}

func (s *Settings) accepts(path string, issue analyzer.Issue, used map[int]int) bool {
	for i := range s.known {
		k := &s.known[i]
		if k.limited && used[i] >= k.count || !k.has(path, issue) {
			continue
		}
		used[i]++
		return true
	}
	return false
}

// Known is one way to write down an issue as known: by a name that the tool has for its rule.
type Known struct {
	Name string
	Edit ast.TextEdit
}

// Accept gives what to write, and in which file, for the tool to have one more issue of a rule in
// a file as known. There are several where the tool tells apart what is one rule here, and only
// somebody who sees its report knows which it is. There is none where the tool has no name for
// the rule, or where its file is written in a way that is left to somebody.
func (s *Settings) Accept(fsys fs.FS, path string, code analyzer.Code) (file string, known []Known, err error) {
	if s.accept == nil {
		return token.TextNone, nil, nil
	}
	src, err := hostfs.ReadString(fsys, s.baseline)
	if err != nil {
		return token.TextNone, nil, fmt.Errorf(errSettings, s.baseline, err)
	}
	name, err := filepath.Rel(filepath.Dir(s.baseline), path)
	if err != nil {
		return token.TextNone, nil, fmt.Errorf(errSettings, s.baseline, err)
	}
	return s.baseline, s.accept(src, filepath.ToSlash(name), code), nil
}

// first gives the first of some files of a directory that exists.
func first(fsys fs.FS, dir string, names ...string) (path string, ok bool) {
	for _, name := range names {
		path = filepath.Join(dir, name)
		if info, err := fs.Stat(fsys, hostfs.Name(path)); err == nil && !info.IsDir() {
			return path, true
		}
	}
	return token.TextNone, false
}
