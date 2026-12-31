package settings

import (
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/neon"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpstanFile     = "phpstan.neon"
	phpstanFileDist = "phpstan.neon.dist"
	phpstanDistFile = "phpstan.dist.neon"
	phpstanPackage  = "phpstan/phpstan"
	extInstaller    = "phpstan/extension-installer"
	strictRules     = "phpstan/phpstan-strict-rules"
	strictRulesDir  = "phpstan-strict-rules"

	keyIncludes     = "includes"
	keyParameters   = "parameters"
	keyLevel        = "level"
	keyOwnRules     = "customRulesetUsed"
	keyPaths        = "paths"
	keyPath         = "path"
	keyExclude      = "excludePaths"
	keyAnalyse      = "analyse"
	keyAnalyseScan  = "analyseAndScan"
	keyIgnoreErrors = "ignoreErrors"
	keyMessage      = "message"
	keyMessages     = "messages"
	keyRawMessage   = "rawMessage"
	keyIdentifier   = "identifier"
	keyIdentifiers  = "identifiers"
	keyRawMessages  = "rawMessages"
	keyCount        = "count"
	keyPHPVersion   = "phpVersion"
	keyMin          = "min"
	keyTypeAliases  = "typeAliases"

	levelMax       = "max"
	optionalMark   = "(?)"
	markWorkingDir = "%currentWorkingDirectory%"
	markRootDir    = "%rootDir%"
	markPercent    = "%%"
	percent        = "%"
	neonFile       = ".neon"
	flagsStart     = "(?"
	flagsEnd       = ")"
	knownFlags     = "ims"

	versionParts  = 100
	versionLayout = "%d.%d"

	unreadInclude    = "%s: %s is neither NEON nor PHP"
	unreadComputed   = "%s: what it computes when PHPStan runs it is not read"
	unreadIdentifier = "%s: no rule for the identifier %s"
	unreadMessage    = "%s: the pattern %s: %v"
	unreadAlias      = "%s: the type alias %s is not one: %s"
	errSettings      = "reading %s: %w"
)

// PHPStan reads the configuration of PHPStan of the project in a directory, with the files that
// it includes, such as a baseline. The error is fs.ErrNotExist when it has none.
//
// PHPStan words its messages in its own way. What it ignores is thus told by the identifier, the
// file and the count, and by the message only for an entry without an identifier.
func PHPStan(host composer.Host, dir string) (Settings, error) {
	path, ok := first(host.FS, dir, phpstanFile, phpstanFileDist, phpstanDistFile)
	if !ok {
		return Settings{}, fmt.Errorf(errSettings, filepath.Join(dir, phpstanFile), fs.ErrNotExist)
	}
	r := &phpstanReader{fsys: host.FS, dir: dir, seen: map[string]bool{}, out: Settings{Path: path, baseline: path, accept: acceptedByPHPStan}}
	if layout, err := composer.Locate(host, dir); err == nil {
		r.vendor = layout.VendorDir
		r.installed()
	}
	return r.out, r.file(path)
}

type phpstanReader struct {
	fsys        fs.FS
	dir, vendor string
	seen        map[string]bool
	out         Settings
}

// installed adds the rules that extension-installer puts in by itself.
func (r *phpstanReader) installed() {
	packages, err := composer.Installed(r.fsys, r.vendor)
	if err != nil {
		return
	}
	names := map[string]bool{}
	for _, p := range packages {
		names[p.Name] = true
	}
	r.out.Strict = names[extInstaller] && names[strictRules]
}

func (r *phpstanReader) file(path string) error {
	if r.seen[path] {
		return nil
	}
	r.seen[path] = true
	src, err := hostfs.ReadString(r.fsys, path)
	if err != nil {
		return fmt.Errorf(errSettings, path, err)
	}
	entries := []neon.Entry(nil)
	if filepath.Ext(path) != token.TextSourceExtension {
		entries = neon.Parse(src)
	} else {
		all := false
		if entries, all, err = phpEntries(path, src); err != nil {
			return fmt.Errorf(errSettings, path, err)
		}
		if !all {
			r.out.Unread = append(r.out.Unread, fmt.Sprintf(unreadComputed, path))
		}
	}
	at := section{reader: r, path: path, entries: entries}
	// A file overrides what it includes.
	for _, i := range at.under(neon.NoParent, keyIncludes) {
		for _, include := range neon.Children(entries, i) {
			if err := at.include(entries[include].Value); err != nil {
				return err
			}
		}
	}
	for _, i := range at.under(neon.NoParent, keyParameters) {
		for _, p := range neon.Children(entries, i) {
			at.parameter(p)
		}
	}
	return nil
}

// section is a file that is read.
type section struct {
	reader  *phpstanReader
	path    string
	entries []neon.Entry
}

func (s section) under(parent int, key string) (found []int) {
	for _, i := range neon.Children(s.entries, parent) {
		if s.entries[i].Key == key {
			found = append(found, i)
		}
	}
	return found
}

func (s section) include(name string) error {
	r := s.reader
	if strings.HasPrefix(name, composer.PharScheme) {
		// It is of PHPStan itself, as that for its bleeding edge.
		return nil
	}
	path := s.absolute(name)
	if _, inside := hostfs.Within(r.vendor, path); inside && r.vendor != token.TextNone {
		// The files of packages register services, which are nothing to an analyzer other than PHPStan.
		r.out.Strict = r.out.Strict || strings.Contains(filepath.ToSlash(path), strictRulesDir)
		return nil
	}
	extension := filepath.Ext(path)
	if extension != token.TextSourceExtension && extension != neonFile && !strings.HasSuffix(path, phpstanFileDist) {
		r.out.Unread = append(r.out.Unread, fmt.Sprintf(unreadInclude, s.path, name))
		return nil
	}
	// What is accepted is written into NEON.
	if extension != token.TextSourceExtension && strings.Contains(filepath.Base(path), baselineWord) {
		r.out.baseline = path
	}
	return r.file(path)
}

func (s section) absolute(name string) string {
	name = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(name), optionalMark))
	name = strings.NewReplacer(markWorkingDir, s.reader.dir, markRootDir, filepath.Join(s.reader.vendor, filepath.FromSlash(phpstanPackage)), markPercent, percent).Replace(name)
	if name = filepath.FromSlash(name); !filepath.IsAbs(name) {
		name = filepath.Join(filepath.Dir(s.path), name)
	}
	return filepath.Clean(name)
}

// values gives the text of an entry, or of its items.
func (s section) values(at int) (texts []string) {
	children := neon.Children(s.entries, at)
	if e := s.entries[at]; len(children) == 0 && e.Value != token.TextNone {
		return []string{e.Value}
	}
	for _, i := range children {
		texts = append(texts, s.entries[i].Value)
	}
	return texts
}

func (s section) patterns(at int) (found []pathPattern) {
	for _, path := range s.values(at) {
		found = append(found, pathPatternOf(s.absolute(path)))
	}
	return found
}

func (s section) parameter(at int) {
	out := &s.reader.out
	e := s.entries[at]
	switch e.Key {
	case keyLevel:
		if e.Value == levelMax {
			out.Level, out.HasLevel = analyzer.MaxLevel, true
		} else if n, err := strconv.ParseUint(e.Value, 10, 8); err == nil {
			out.Level, out.HasLevel = min(analyzer.Level(n), analyzer.MaxLevel), true
		}
	case keyOwnRules:
		out.OwnRules = strings.EqualFold(e.Value, token.TextTrue)
	case keyPaths:
		out.paths = append(out.paths, s.patterns(at)...)
	case keyExclude:
		nested := append(s.under(at, keyAnalyse), s.under(at, keyAnalyseScan)...)
		for _, i := range nested {
			out.excludes = append(out.excludes, s.patterns(i)...)
		}
		if len(nested) == 0 {
			out.excludes = append(out.excludes, s.patterns(at)...)
		}
	case keyPHPVersion:
		value := e.Value
		for _, i := range s.under(at, keyMin) {
			value = s.entries[i].Value
		}
		if id, err := strconv.Atoi(value); err == nil {
			version, err := token.ParseVersion(fmt.Sprintf(versionLayout, id/versionParts/versionParts, id/versionParts%versionParts))
			out.Version, out.HasVersion = version, err == nil
		}
	case keyTypeAliases:
		for _, i := range neon.Children(s.entries, at) {
			s.alias(s.entries[i])
		}
	case keyIgnoreErrors:
		for _, i := range neon.Children(s.entries, at) {
			s.ignore(i)
		}
	}
}

func (s section) alias(e neon.Entry) {
	out := &s.reader.out
	a := typeAlias{name: e.Key, typ: strings.Join(strings.Fields(e.Value), string(rune(token.CharSpace)))}
	if !a.valid() {
		out.Unread = append(out.Unread, fmt.Sprintf(unreadAlias, s.path, e.Key, e.Value))
		return
	}
	out.aliases = append(out.aliases, a)
}

var codesOfPHPStan = sync.OnceValue(func() map[string][]analyzer.Code {
	return maps.Collect(analyzer.PHPStanIdentifiers())
})

func (s section) ignore(at int) {
	out := &s.reader.out
	var k known
	var messages, identifiers []string
	if value := s.entries[at].Value; len(neon.Children(s.entries, at)) == 0 {
		messages = []string{value}
	}
	for _, i := range neon.Children(s.entries, at) {
		switch s.entries[i].Key {
		case keyMessage, keyMessages:
			messages = append(messages, s.values(i)...)
		case keyRawMessage, keyRawMessages:
			for _, raw := range s.values(i) {
				messages = append(messages, regexp.QuoteMeta(raw))
			}
		case keyIdentifier, keyIdentifiers:
			identifiers = append(identifiers, s.values(i)...)
		case keyPath, keyPaths:
			k.paths = append(k.paths, s.patterns(i)...)
		case keyCount:
			n, err := strconv.Atoi(s.entries[i].Value)
			k.count, k.limited = n, err == nil
		}
	}
	for _, identifier := range identifiers {
		codes, ok := codesOfPHPStan()[identifier]
		if !ok {
			out.Unread = append(out.Unread, fmt.Sprintf(unreadIdentifier, s.path, identifier))
		}
		if len(codes) == 0 {
			continue
		}
		// PHPStan counts the errors of each identifier by itself.
		one := k
		one.codes = make(map[analyzer.Code]bool, len(codes))
		for _, code := range codes {
			one.codes[code] = true
		}
		out.known = append(out.known, one)
	}
	if len(identifiers) > 0 {
		return
	}
	for _, message := range messages {
		pattern, err := pcre(message)
		if err != nil {
			out.Unread = append(out.Unread, fmt.Sprintf(unreadMessage, s.path, message, err))
			continue
		}
		one := k
		one.messages = []*regexp.Regexp{pattern}
		out.known = append(out.known, one)
	}
	if len(k.paths) > 0 && len(messages) == 0 {
		out.known = append(out.known, k)
	}
}

// pcre reads a pattern with the delimiters and flags that PHP has around it.
func pcre(pattern string) (*regexp.Regexp, error) {
	if pattern == token.TextNone {
		return regexp.Compile(pattern)
	}
	end := strings.LastIndexByte(pattern, pattern[0])
	if closing := strings.IndexByte(delimitersOpen, pattern[0]); closing >= 0 {
		end = strings.LastIndexByte(pattern, delimitersClose[closing])
	}
	if end <= 0 {
		return regexp.Compile(pattern)
	}
	body, flags := pattern[1:end], strings.Map(func(r rune) rune {
		if strings.ContainsRune(knownFlags, r) {
			return r
		}
		return -1
	}, pattern[end+1:])
	if flags != token.TextNone {
		body = flagsStart + flags + flagsEnd + body
	}
	return regexp.Compile(body)
}

const (
	delimitersOpen  = "([{<"
	delimitersClose = ")]}>"
)
