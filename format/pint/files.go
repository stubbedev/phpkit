package pint

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	extension       = ".php"
	bladeFiles      = "*.blade.php"
	hiddenStart     = "."
	currentDir      = "./"
	msgPattern      = "a pattern that cannot be read"
	errPattern      = "%w: %s: %w"
	regexStart      = "^(?s:"
	regexEnd        = ")$"
	regexFlags      = "(?%s)%s"
	regexKeptFlags  = "ims"
	regexFreeFlags  = "uSADXJUxnr"
	delimiterPairs  = "{}()[]<>"
	noDelimiters    = "*? \\"
	shortestPattern = 3
	regexAnyName    = "[^/]*"
	regexAnyChar    = "[^/]"
	regexNegated    = "[^"
	globNegations   = "!^"
	groupOpen       = "("
	groupClose      = ")"
	groupOr         = "|"
)

// ErrPattern is given for a notName or notPath that is no pattern.
var ErrPattern = errors.New(msgPattern)

const (
	dirVendor         = "vendor"
	dirBootstrapCache = "bootstrap/cache"
	dirBuild          = "build"
	dirNodeModules    = "node_modules"
	dirStorage        = "storage"
	dirUnderscoreSVN  = "_svn"
	dirCVS            = "CVS"
	dirDarcs          = "_darcs"
	helperActions     = "_ide_helper_actions.php"
	helperModels      = "_ide_helper_models.php"
	helper            = "_ide_helper.php"
)

var (
	excludedDirs  = []string{dirVendor, dirBootstrapCache, dirBuild, dirNodeModules, dirStorage, dirUnderscoreSVN, dirCVS, dirDarcs}
	excludedNames = []string{helperActions, helperModels, helper, bladeFiles}
)

// Files tells which files of a project Pint formats when it is given none.
type Files struct {
	in, exclude []string
	notPath     []string
	notPathLike []*regexp.Regexp
	notNameLike []*regexp.Regexp
}

// Files gives the files that the configuration is for.
func (c Config) Files() (*Files, error) {
	f := &Files{exclude: slices.Concat(excludedDirs, c.Exclude)}
	for _, dir := range c.In {
		f.in = append(f.in, strings.Trim(strings.TrimPrefix(dir, currentDir), token.TextPathSeparator))
	}
	for _, name := range slices.Concat(excludedNames, c.NotName) {
		re, isRegex, err := regexOf(name)
		if err == nil && !isRegex {
			re, err = regexp.Compile(globRegex(name))
		}
		if err != nil {
			return nil, fmt.Errorf(errPattern, ErrPattern, name, err)
		}
		f.notNameLike = append(f.notNameLike, re)
	}
	for _, p := range c.NotPath {
		re, isRegex, err := regexOf(p)
		switch {
		case err != nil:
			return nil, fmt.Errorf(errPattern, ErrPattern, p, err)
		case isRegex:
			f.notPathLike = append(f.notPathLike, re)
		default:
			f.notPath = append(f.notPath, p)
		}
	}
	return f, nil
}

// Has tells whether Pint formats a file, whose path is that in the project, with slashes.
func (f *Files) Has(file string) bool {
	if len(f.in) == 0 {
		return f.accepts(file)
	}
	return slices.ContainsFunc(f.in, func(dir string) bool {
		rest, inside := below(dir, file)
		return inside && f.accepts(rest)
	})
}

// below gives a path from a directory on, which may be a pattern as glob() takes them.
func below(dir, file string) (string, bool) {
	if dir == token.TextNone || dir == hiddenStart {
		return file, true
	}
	at := 0
	for range strings.Count(dir, token.TextPathSeparator) + 1 {
		next := strings.IndexByte(file[at:], token.CharSlash)
		if next < 0 {
			return token.TextNone, false
		}
		at += next + 1
	}
	matched, err := path.Match(dir, file[:at-1])
	return file[at:], err == nil && matched
}

func (f *Files) accepts(file string) bool {
	dir, name := path.Split(file)
	if !strings.HasSuffix(name, extension) || isHidden(file) {
		return false
	}
	if slices.ContainsFunc(f.exclude, func(d string) bool { return hasDir(dir, d) }) {
		return false
	}
	like := func(text string) func(*regexp.Regexp) bool {
		return func(re *regexp.Regexp) bool { return re.MatchString(text) }
	}
	return !slices.ContainsFunc(f.notNameLike, like(name)) && !slices.ContainsFunc(f.notPathLike, like(file)) &&
		!slices.ContainsFunc(f.notPath, func(p string) bool { return strings.Contains(file, p) })
}

func isHidden(file string) bool {
	return strings.HasPrefix(file, hiddenStart) || strings.Contains(file, token.TextPathSeparator+hiddenStart)
}

// hasDir tells whether a path, which ends in a slash, goes through a directory: one that starts with a
// slash is in the project itself, any other one anywhere.
func hasDir(dir, excluded string) bool {
	excluded = strings.TrimRight(excluded, token.TextPathSeparator)
	if excluded == token.TextNone {
		return false
	}
	return strings.Contains(token.TextPathSeparator+dir, anywhere(excluded)+token.TextPathSeparator) &&
		(excluded[0] != token.CharSlash || strings.HasPrefix(dir, excluded[1:]+token.TextPathSeparator))
}

func anywhere(dir string) string {
	return token.TextPathSeparator + strings.TrimPrefix(dir, token.TextPathSeparator)
}

// regexOf reads a pattern that has the delimiters of a regular expression, and gives false for one that
// has none.
func regexOf(pattern string) (*regexp.Regexp, bool, error) {
	body := strings.TrimRight(pattern, regexKeptFlags+regexFreeFlags)
	if len(body) < shortestPattern {
		return nil, false, nil
	}
	first, last := body[0], body[len(body)-1]
	pair := strings.IndexByte(delimiterPairs, first)
	if first == last {
		if token.IsLetterASCII(first) || token.IsDigit(first) || strings.IndexByte(noDelimiters, first) >= 0 {
			return nil, false, nil
		}
	} else if pair < 0 || pair%2 != 0 || delimiterPairs[pair+1] != last {
		return nil, false, nil
	}
	flags := strings.Map(func(r rune) rune {
		if strings.ContainsRune(regexKeptFlags, r) {
			return r
		}
		return -1
	}, pattern[len(body):])
	expression := body[1 : len(body)-1]
	if flags != token.TextNone {
		expression = fmt.Sprintf(regexFlags, flags, expression)
	}
	re, err := regexp.Compile(expression)
	return re, true, err
}

// globRegex gives the regular expression for a pattern of a name: *, ?, [a-z], {a,b} and \ before any.
func globRegex(glob string) string {
	var b strings.Builder
	b.WriteString(regexStart)
	depth := 0
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; {
		case c == token.CharBackslash && i+1 < len(glob):
			i++
			b.WriteString(regexp.QuoteMeta(glob[i : i+1]))
		case c == token.CharAsterisk:
			b.WriteString(regexAnyName)
		case c == token.CharQuestion:
			b.WriteString(regexAnyChar)
		case c == token.CharLeftBrace && strings.IndexByte(glob[i:], token.CharRightBrace) > 0:
			depth++
			b.WriteString(groupOpen)
		case c == token.CharRightBrace && depth > 0:
			depth--
			b.WriteString(groupClose)
		case c == token.CharComma && depth > 0:
			b.WriteString(groupOr)
		case c == token.CharLeftBracket:
			if end := strings.IndexByte(glob[i+1:], token.CharRightBracket); end > 0 {
				b.WriteString(classRegex(glob[i+1 : i+1+end]))
				i += end + 1
				continue
			}
			b.WriteString(regexp.QuoteMeta(glob[i : i+1]))
		default:
			b.WriteString(regexp.QuoteMeta(glob[i : i+1]))
		}
	}
	b.WriteString(regexEnd)
	return b.String()
}

func classRegex(class string) string {
	negated := strings.TrimLeft(class, globNegations)
	open := string(rune(token.CharLeftBracket))
	if len(negated) < len(class) {
		open, class = regexNegated, class[1:]
	}
	return open + strings.ReplaceAll(class, string(rune(token.CharBackslash)), token.TextNone) + string(rune(token.CharRightBracket))
}
