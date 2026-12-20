package consteval

import (
	"path"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

func dirnameCall(args []Value) (Value, bool) {
	switch len(args) {
	case 1:
		return dirname(args[0], minDirnameLevels)
	case 2:
		levels, ok := args[1].Int()
		if !ok || levels < minDirnameLevels {
			return Value{}, false
		}
		return dirname(args[0], levels)
	}
	return Value{}, false
}

func dirname(v Value, levels int64) (Value, bool) {
	for range levels {
		switch v.kind {
		case ThisFile:
			v = pathValue(token.TextCurrentDir)
		case Path:
			v = pathValue(path.Join(v.text, token.TextParentDir))
		case String:
			v = StringValue(dirnameText(v.text))
		default:
			return Value{}, false
		}
	}
	return v, true
}

func dirnameText(s string) string {
	if s == token.TextNone {
		return token.TextNone
	}
	end := trimSeparators(s, len(s))
	if end == 0 {
		return token.TextPathSeparator
	}
	end = strings.LastIndex(s[:end], token.TextPathSeparator) + 1
	if end == 0 {
		return token.TextCurrentDir
	}
	end = trimSeparators(s, end)
	if end == 0 {
		return token.TextPathSeparator
	}
	return s[:end]
}

func trimSeparators(s string, end int) int {
	for end > 0 && s[end-1] == token.TextPathSeparator[0] {
		end--
	}
	return end
}

func appendToPath(dir, suffix string) (Value, bool) {
	if suffix == token.TextNone {
		return pathValue(dir), true
	}
	if !strings.HasPrefix(suffix, token.TextPathSeparator) && !takesName(dir) {
		return Value{}, false
	}
	joined := path.Clean(dir + suffix)
	if strings.HasSuffix(suffix, token.TextPathSeparator) {
		joined += token.TextPathSeparator
	}
	return pathValue(joined), true
}

func takesName(p string) bool {
	if strings.HasSuffix(p, token.TextPathSeparator) {
		return true
	}
	last := p[strings.LastIndex(p, token.TextPathSeparator)+1:]
	return last != token.TextCurrentDir && last != token.TextParentDir
}
