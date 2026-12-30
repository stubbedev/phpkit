package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	routeAlias = "Route"
	routeCall  = routeAlias + token.TextDoubleColon

	routeName         = "name"
	routeAs           = "as"
	routeGroup        = "group"
	routeOnly         = "only"
	routeExcept       = "except"
	routeNamesOf      = "names"
	resourceMethod    = "resource"
	apiResourceMethod = "apiresource"
	resourcesMethod   = "resources"
	apiResources      = "apiresources"
	singletonResource = "singleton"
	apiSingleton      = "apisingleton"
	actionIndex       = "index"
	actionCreate      = "create"
	actionStore       = "store"
	actionShow        = "show"
	actionEdit        = "edit"
	actionUpdate      = "update"
	actionDestroy     = "destroy"
)

// resourceActions are those that a method makes a route for each of, by its name in lower case.
var resourceActions = map[string][]string{
	resourceMethod:    {actionIndex, actionCreate, actionStore, actionShow, actionEdit, actionUpdate, actionDestroy},
	apiResourceMethod: {actionIndex, actionStore, actionShow, actionUpdate, actionDestroy},
	singletonResource: {actionShow, actionEdit, actionUpdate},
	apiSingleton:      {actionShow, actionUpdate},
}

// manyResources are the methods that take an array of what another one takes one of.
var manyResources = map[string]string{resourcesMethod: resourceMethod, apiResources: apiResourceMethod}

// routeNames adds the names of the routes that a file registers with the Route facade, with the
// prefixes of the groups around them in the file. A prefix of the group that includes the file is
// not known.
func routeNames(f *phpfile.File, add naming.Add) {
	(routeReader{File: f, add: add}).within(f.Tree.Program().Node(), token.TextNone)
}

type routeReader struct {
	*phpfile.File
	add naming.Add
	// isRouter tells whether an expression is an object that takes routes.
	isRouter func(ast.Node) bool
}

type link struct {
	method string
	args   ast.ArgList
}

func (r routeReader) within(n ast.Node, prefix string) {
	ast.Walk(n, func(n ast.Node) bool {
		links, ok := r.chain(n)
		if ok {
			r.registered(links, prefix)
		}
		return !ok
	})
}

// chain gives the calls that begin with one of the Route facade, in the order in which they run.
func (r routeReader) chain(n ast.Node) (links []link, ok bool) {
	for {
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			links = append(links, link{strings.ToLower(r.Identifier(call.Name())), call.Args()})
			n = call.Object().Node()
			continue
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			links = append(links, link{strings.ToLower(r.Identifier(call.Name())), call.Args()})
			slices.Reverse(links)
			class := r.ClassName(call.Class())
			return links, strings.EqualFold(class, classRouteFacade) || strings.EqualFold(class, routeAlias)
		case ast.KindVariable, ast.KindPropertyFetch:
			slices.Reverse(links)
			return links, len(links) > 0 && r.isRouter != nil && r.isRouter(n)
		}
		return nil, false
	}
}

func (l link) arg(i int) ast.Expr {
	if i >= l.args.Args().Len() {
		return ast.Expr{}
	}
	return l.args.Args().At(i).Value()
}

func (r routeReader) registered(links []link, prefix string) {
	name, at := token.TextNone, ast.Span{}
	named := func(x ast.Expr) {
		if text, ok := r.Text(x); !x.IsNil() && ok {
			name, at = name+text, x.Span()
		}
	}
	for i, l := range links {
		if l.method == routeGroup {
			if attributes, ok := ast.As[ast.Array](l.arg(0)); ok {
				if as, ok := r.Item(attributes, routeAs); ok {
					named(as)
				}
			}
			for _, arg := range l.args.Args().All() {
				r.within(arg.Node(), prefix+name)
			}
			return
		}
		if actions, ok := resourceActions[l.method]; ok {
			r.resource(l.arg(0), actions, links[i+1:], prefix+name)
			return
		}
		if one, ok := manyResources[l.method]; ok {
			if all, ok := ast.As[ast.Array](l.arg(0)); ok {
				for _, item := range all.Items().All() {
					r.resource(item.Key(), resourceActions[one], links[i+1:], prefix+name)
				}
			}
			return
		}
		if l.method == routeName || l.method == routeAs {
			named(l.arg(0))
			continue
		}
		for _, arg := range l.args.Args().All() {
			if action, ok := ast.As[ast.Array](arg.Value()); ok {
				if as, ok := r.Item(action, routeAs); ok {
					named(as)
				}
			}
		}
	}
	if name != token.TextNone {
		r.add(prefix+name, at)
	}
}

// resource adds a name for each action of a resource, which only(), except(), names() and name()
// behind it change.
func (r routeReader) resource(x ast.Expr, actions []string, behind []link, prefix string) {
	if x.IsNil() {
		return
	}
	resource, ok := r.Text(x)
	if !ok {
		return
	}
	base := resource[strings.LastIndex(resource, slash)+1:]
	own := map[string]ast.Expr{}
	for _, l := range behind {
		switch l.method {
		case routeOnly:
			only := r.texts(l)
			actions = slices.DeleteFunc(slices.Clone(actions), func(a string) bool { return !slices.Contains(only, a) })
		case routeExcept:
			except := r.texts(l)
			actions = slices.DeleteFunc(slices.Clone(actions), func(a string) bool { return slices.Contains(except, a) })
		case routeName:
			if action, ok := r.Text(l.arg(0)); ok && !l.arg(1).IsNil() {
				own[action] = l.arg(1)
			}
		case routeNamesOf:
			names, listed := ast.As[ast.Array](l.arg(0))
			if text, ok := r.Text(l.arg(0)); !listed && ok {
				base = text
			}
			if !listed {
				continue
			}
			for _, action := range actions {
				if name, ok := r.Item(names, action); ok {
					own[action] = name
				}
			}
		}
	}
	for _, action := range actions {
		name, at := base+keySeparator+action, x.Span()
		if x, ok := own[action]; ok {
			if name, ok = r.Text(x); !ok {
				continue
			}
			at = x.Span()
		}
		r.add(prefix+name, at)
	}
}

// texts gives the strings that a call is given, one by one or as an array.
func (r routeReader) texts(l link) (all []string) {
	for _, arg := range l.args.Args().All() {
		if array, ok := ast.As[ast.Array](arg.Value()); ok {
			for _, item := range array.Items().All() {
				if text, ok := r.Text(item.Value()); ok {
					all = append(all, text)
				}
			}
		} else if text, ok := r.Text(arg.Value()); ok {
			all = append(all, text)
		}
	}
	return all
}
