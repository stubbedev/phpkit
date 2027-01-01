package settings

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// globChars are what makes a path a pattern.
const globChars = string(token.CharAsterisk) + string(token.CharQuestion) + string(token.CharLeftBracket)

// fnmatch tells whether all of a path is as a pattern of fnmatch() of PHP says, whose * also goes over slashes.
func fnmatch(pattern, path string) bool {
	at, last, from := 0, -1, 0
	for i := 0; i < len(path); {
		if at < len(pattern) && pattern[at] == token.CharAsterisk {
			at++
			last, from = at, i
			continue
		}
		if length := matchOne(pattern[at:], path[i]); length > 0 {
			at += length
			i++
			continue
		}
		if last < 0 {
			return false
		}
		from++
		at, i = last, from
	}
	return strings.Trim(pattern[at:], string(token.CharAsterisk)) == token.TextNone
}

// matchOne gives how much of the pattern stands for a character, and nothing where it begins with another one.
func matchOne(pattern string, c byte) (length int) {
	if pattern == token.TextNone {
		return 0
	}
	length = 1
	switch pattern[0] {
	case token.CharQuestion:
		return length
	case token.CharLeftBracket:
		if length, has := matchSet(pattern, c); length > 0 {
			if !has {
				return 0
			}
			return length
		}
	case token.CharBackslash:
		if len(pattern) == 1 {
			return 0
		}
		length++
	}
	if pattern[length-1] != c {
		return 0
	}
	return length
}

// matchSet gives the length of the set that the pattern begins with, and whether a character is in it. One that does not end
// is none.
func matchSet(pattern string, c byte) (length int, has bool) {
	at := 1
	not := at < len(pattern) && (pattern[at] == token.CharBang || pattern[at] == token.CharCaret)
	if not {
		at++
	}
	char := func() (one byte, ok bool) {
		if at < len(pattern) && pattern[at] == token.CharBackslash {
			at++
		}
		if at >= len(pattern) {
			return 0, false
		}
		at++
		return pattern[at-1], true
	}
	for first := at; at < len(pattern); {
		if pattern[at] == token.CharRightBracket && at > first {
			return at + 1, has != not
		}
		low, ok := char()
		if !ok {
			return 0, false
		}
		high := low
		if at+1 < len(pattern) && pattern[at] == token.CharMinus && pattern[at+1] != token.CharRightBracket {
			at++
			if high, ok = char(); !ok {
				return 0, false
			}
		}
		has = has || low <= c && c <= high
	}
	return 0, false
}
