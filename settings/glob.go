package settings

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	// anyName stands for a name in a pattern of glob(), and anyDepth for directories in each other, or none.
	anyName  = string(token.CharAsterisk)
	anyDepth = anyName + anyName
	hidden   = string(token.CharDot)
)

// globEscapes has a path stand for itself in a pattern of glob().
var globEscapes = strings.NewReplacer(
	string(token.CharBackslash), string(token.CharBackslash)+string(token.CharBackslash),
	string(token.CharAsterisk), string(token.CharLeftBracket)+string(token.CharAsterisk)+string(token.CharRightBracket),
	string(token.CharQuestion), string(token.CharLeftBracket)+string(token.CharQuestion)+string(token.CharRightBracket),
	string(token.CharLeftBracket), string(token.CharLeftBracket)+string(token.CharLeftBracket)+string(token.CharRightBracket),
)

// globFile tells whether glob() of PHP would find a file by a pattern, in which ** stands for directories in each other.
func globFile(pattern, path string) bool { return globs(pattern, path, false) }

// globBelow tells whether glob() would find a directory that a file is in.
func globBelow(pattern, path string) bool { return globs(pattern, path, true) }

func globs(pattern, path string, below bool) bool {
	part, parts, more := strings.Cut(pattern, token.TextPathSeparator)
	name, names, inside := strings.Cut(path, token.TextPathSeparator)
	if more && part == anyDepth {
		return globs(parts, path, below) || inside && !strings.HasPrefix(name, hidden) && globs(pattern, names, below)
	}
	if strings.HasPrefix(name, hidden) && !strings.HasPrefix(part, hidden) || !fnmatch(part, name) {
		return false
	}
	if more {
		return inside && globs(parts, names, below)
	}
	return inside == below
}
