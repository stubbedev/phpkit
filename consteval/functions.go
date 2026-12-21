package consteval

import (
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	explodeName     = "explode"
	implodeName     = "implode"
	joinName        = "join"
	trimName        = "trim"
	ltrimName       = "ltrim"
	rtrimName       = "rtrim"
	arrayFilterName = "array_filter"
	arrayMergeName  = "array_merge"
	parseURLName    = "parse_url"
	realpathName    = "realpath"
	gethostnameName = "gethostname"
	strtolowerName  = "strtolower"
	strtoupperName  = "strtoupper"

	trimChars = " \t\n\r\x00\x0B"
	trimRange = ".."

	urlScheme   = "scheme"
	urlHost     = "host"
	urlPort     = "port"
	urlUser     = "user"
	urlPass     = "pass"
	urlPath     = "path"
	urlQuery    = "query"
	urlFragment = "fragment"
	urlPortBits = 16
)

type Function struct {
	MinArgs, MaxArgs int
	Call             func(args []Value) Value
}

func (fn Function) accepts(args int) bool { return args >= fn.MinArgs && args <= fn.MaxArgs }

type Functions map[string]Function

func FunctionKey(name string) string { return token.ToLowerASCII(name) }

func MethodKey(class, method string) string { return string(appendMethodKey(nil, class, method)) }

func appendMethodKey(dst []byte, class, method string) []byte {
	dst = token.AppendLowerASCII(dst, class)
	dst = append(dst, token.TextDoubleColon...)
	return token.AppendLowerASCII(dst, method)
}

func Strict(minArgs, maxArgs int, call func(args []Value) Value) Function {
	return Function{MinArgs: minArgs, MaxArgs: maxArgs, Call: func(args []Value) Value {
		for _, arg := range args {
			if arg.kind == Unknown {
				return arg
			}
		}
		return call(args)
	}}
}

type Host struct {
	Realpath func(path string) (string, error)
	Hostname func() (string, error)
	Platform Platform
}

func OSHost() Host { return Host{Realpath: realpath, Hostname: os.Hostname, Platform: hostPlatform()} }

func realpath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return token.TextNone, err
	}
	return filepath.EvalSymlinks(abs)
}

func Builtins(h Host) Functions {
	return Functions{
		explodeName:       Strict(2, 2, explode),
		implodeName:       Strict(1, 2, implode),
		joinName:          Strict(1, 2, implode),
		trimName:          trimFunction(strings.Trim),
		ltrimName:         trimFunction(strings.TrimLeft),
		rtrimName:         trimFunction(strings.TrimRight),
		arrayFilterName:   Strict(1, 1, arrayFilter),
		arrayMergeName:    Strict(0, math.MaxInt, arrayMerge),
		parseURLName:      Strict(1, 2, parseURL),
		token.TextDirname: dirnameBuiltin,
		strtolowerName:    stringFunction(token.ToLowerASCII),
		strtoupperName:    stringFunction(token.ToUpperASCII),
		realpathName: Strict(1, 1, func(args []Value) Value {
			s, ok := scalarText(args[0])
			if !ok {
				return UnknownValue()
			}
			resolved, err := h.Realpath(s)
			if err != nil {
				return BoolValue(false)
			}
			return StringValue(resolved)
		}),
		gethostnameName: Strict(0, 0, func([]Value) Value {
			name, err := h.Hostname()
			if err != nil {
				return BoolValue(false)
			}
			return StringValue(name)
		}),
	}
}

func scalarText(v Value) (string, bool) {
	if !v.scalar() {
		return token.TextNone, false
	}
	return v.StringCast()
}

func optionalText(args []Value, i int, fallback string) (string, bool) {
	if i >= len(args) {
		return fallback, true
	}
	return scalarText(args[i])
}

func stringFunction(convert func(string) string) Function {
	return Strict(1, 1, func(args []Value) Value {
		s, ok := scalarText(args[0])
		if !ok {
			return UnknownValue()
		}
		return StringValue(convert(s))
	})
}

func trimFunction(trim func(s, cutset string) string) Function {
	return Strict(1, 2, func(args []Value) Value {
		s, ok := scalarText(args[0])
		chars, charsOK := optionalText(args, 1, trimChars)
		if !ok || !charsOK || strings.Contains(chars, trimRange) {
			return UnknownValue()
		}
		return StringValue(trim(s, chars))
	})
}

func explode(args []Value) Value {
	sep, sepOK := scalarText(args[0])
	s, ok := scalarText(args[1])
	if !sepOK || !ok || sep == token.TextNone {
		return UnknownValue()
	}
	parts := strings.Split(s, sep)
	b := NewArrayBuilder(len(parts), IndexRuleUnknown)
	for _, part := range parts {
		b.Push(StringValue(part))
	}
	return b.Value()
}

func implode(args []Value) Value {
	sep := token.TextNone
	if len(args) > 1 {
		var ok bool
		if sep, ok = scalarText(args[0]); !ok {
			return UnknownValue()
		}
	}
	list := args[len(args)-1]
	if list.kind != Array || !list.Complete() {
		return UnknownValue()
	}
	parts := make([]string, len(list.items))
	for i, item := range list.items {
		s, ok := scalarText(item.Value)
		if !ok {
			return UnknownValue()
		}
		parts[i] = s
	}
	return StringValue(strings.Join(parts, sep))
}

func arrayFilter(args []Value) Value {
	from := args[0]
	if from.kind != Array {
		return UnknownValue()
	}
	b := NewArrayBuilder(len(from.items), IndexRuleUnknown)
	b.partial = from.partial
	for _, item := range from.items {
		truth, known := item.Value.BoolCast()
		switch {
		case !known:
			b.partial = true
		case !truth:
		case item.Key.kind == Unknown:
			b.pushUnknown(item.Value)
		default:
			b.set(item.Key, item.Value)
		}
	}
	return b.Value()
}

func arrayMerge(args []Value) Value {
	b := NewArrayBuilder(0, IndexRuleUnknown)
	for _, arg := range args {
		if arg.kind != Array {
			return UnknownValue()
		}
		b.Merge(arg)
	}
	return b.Value()
}

type urlComponent struct {
	name  string
	value Value
	set   bool
}

func parseURL(args []Value) Value {
	s, ok := scalarText(args[0])
	if !ok {
		return UnknownValue()
	}
	parsed, err := url.Parse(s)
	if err != nil {
		return UnknownValue()
	}
	components, ok := urlComponents(parsed)
	if !ok {
		return BoolValue(false)
	}
	if len(args) == 1 {
		b := NewArrayBuilder(len(components), IndexRuleUnknown)
		for _, c := range components {
			if c.set {
				b.set(StringValue(c.name), c.value)
			}
		}
		return b.Value()
	}
	index := args[1]
	if index.kind != Int || index.num < 0 || index.num >= int64(len(components)) {
		return UnknownValue()
	}
	if c := components[index.num]; c.set {
		return c.value
	}
	return Value{}
}

func urlComponents(u *url.URL) ([]urlComponent, bool) {
	port, hasPort, ok := urlPortNumber(u.Port())
	if !ok {
		return nil, false
	}
	password, hasPassword := u.User.Password()
	return []urlComponent{
		{urlScheme, StringValue(u.Scheme), u.Scheme != token.TextNone},
		{urlHost, StringValue(u.Hostname()), u.Hostname() != token.TextNone},
		{urlPort, IntValue(port), hasPort},
		{urlUser, StringValue(u.User.Username()), u.User != nil},
		{urlPass, StringValue(password), hasPassword},
		{urlPath, StringValue(u.Path), u.Path != token.TextNone},
		{urlQuery, StringValue(u.RawQuery), u.RawQuery != token.TextNone},
		{urlFragment, StringValue(u.Fragment), u.Fragment != token.TextNone},
	}, true
}

func urlPortNumber(port string) (n int64, present, valid bool) {
	if port == token.TextNone {
		return 0, false, true
	}
	p, err := strconv.ParseUint(port, decimal, urlPortBits)
	return int64(p), true, err == nil
}
