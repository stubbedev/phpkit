package calling

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
)

const (
	pathSlash      = "/"
	verbEnd        = " "
	parameterOpen  = "{"
	parameterClose = "}"
	schemeEnd      = "://"
	queryMarks     = "?#"
)

// Request gives the subject of a route by its method, or Any, and its path, where what is within
// braces stands for anything.
func Request(verb, path string) Subject {
	path = strings.Trim(path, pathSlash)
	return Subject{Name: verb + verbEnd + pathSlash + path, Like: verb + verbEnd + pathSlash + pattern(path)}
}

// Included gives a subject of a route as it is where another file includes it below a prefix.
func (s Subject) Included() Subject {
	if verb, path, ok := strings.Cut(s.Like, verbEnd); ok {
		s.Like = verb + verbEnd + Any + path
	} else {
		s.Like = Any + methodDot + s.Name
	}
	return s
}

// pattern gives the paths that a route is for.
func pattern(path string) string {
	var out strings.Builder
	for path != token.TextNone {
		before, rest, ok := strings.Cut(path, parameterOpen)
		out.WriteString(before)
		if !ok {
			break
		}
		out.WriteString(Any)
		_, path, _ = strings.Cut(rest, parameterClose)
	}
	return out.String()
}

// Requested gives the subjects of the routes that a request for the address in an expression may run.
// Named gives those that a call is of which makes an address, as that of a route by its name.
func (in Reading) Requested(verb string, x ast.Expr, named func(Called) ([]Subject, bool)) []Subject {
	var all []Subject
	for atom := range in.TypeOf(x.ID()).Atoms() {
		if text, ok := atom.StringValue(); ok {
			all = append(all, Subject{Name: verb + verbEnd + address(text)})
		}
	}
	if len(all) > 0 {
		return all
	}
	var path strings.Builder
	for _, part := range in.Result.Text(x.ID()) {
		if part.Of == 0 {
			if part.Kind == consteval.PartText {
				path.WriteString(part.Text)
			}
			continue
		}
		if c, ok := in.Written(in.Tree.Node(part.Of)); ok && named != nil {
			if subjects, ok := named(c); ok {
				return subjects
			}
		}
		path.WriteString(Any)
	}
	text := path.String()
	if strings.Trim(text, Any+pathSlash) == token.TextNone && strings.Contains(text, Any) {
		return []Subject{{Open: true}}
	}
	return []Subject{{Name: verb + verbEnd + address(text)}}
}

// address gives the path of an address, with a slash before it.
func address(text string) string {
	if _, rest, ok := strings.Cut(text, schemeEnd); ok {
		_, text, _ = strings.Cut(rest, pathSlash)
	}
	if end := strings.IndexAny(text, queryMarks); end >= 0 {
		text = text[:end]
	}
	return pathSlash + strings.Trim(text, pathSlash)
}
