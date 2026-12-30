package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	classComponent         = `Illuminate\View\Component`
	classComponentVariable = `Illuminate\View\InvokableComponentVariable`
	classLivewireComponent = `Livewire\Component`
	methodRender           = "render"
	methodBuild            = "build"
	methodContent          = "content"
	propertyExcept         = "except"
	methodData             = "data"
	methodResolve          = "resolve"
	methodResolveView      = "resolveView"
	methodShouldRender     = "shouldRender"
	methodWithName         = "withName"
	methodWithAttributes   = "withAttributes"
	methodFlushCache       = "flushCache"
	methodForgetFactory    = "forgetFactory"
	methodForgetResolver   = "forgetComponentsResolver"
	methodResolveUsing     = "resolveComponentsUsing"
)

// owners are the classes with templates of their own.
var owners = [...]naming.Owner{
	{Class: classComponent, Methods: []string{methodRender}, Passes: ofComponent},
	{Class: classMailable, Methods: []string{methodBuild, methodContent}, Passes: addedTo(classMailable)},
	{Class: classLivewireComponent, Methods: []string{methodRender}, Passes: addedTo(classLivewireComponent)},
}

// notPassed are the names that Component::ignoredMethods() gives.
var notPassed = [...]string{
	methodData, methodRender, methodResolve, methodResolveView, methodShouldRender, methodView, methodWithName, methodWithAttributes,
	methodFlushCache, methodForgetFactory, methodForgetResolver, methodResolveUsing,
}

// ofComponent gives the public properties of a component, and its public methods as what can be
// called.
func ofComponent(dst *types.Arena, of codex.Class, member codex.Lookup) (types.Type, bool) {
	name := member.Name()
	if member.Visibility() != symbols.Public || strings.HasPrefix(name, token.TextMagicPrefix) || slices.Contains(notPassed[:], name) || excepted(of, name) {
		return types.Type{}, false
	}
	switch {
	case isObjectProperty(member):
		return member.Type(dst), true
	case member.Member().Kind() != symbols.Method:
		return types.Type{}, false
	case member.Member().NumParams() == 0:
		return dst.Named(classComponentVariable, types.Exact), true
	}
	return dst.Named(token.TextClosure, types.Exact), true
}

// excepted tells whether a component names a member in its $except.
func excepted(of codex.Class, name string) bool {
	except, ok := of.Property(propertyExcept)
	if !ok {
		return false
	}
	for item := range except.Member().Value().Elems() {
		if text, ok := item.Value().StringValue(); ok && text == name {
			return true
		}
	}
	return false
}

// addedTo gives the public properties that classes add to one of a framework.
func addedTo(base string) func(*types.Arena, codex.Class, codex.Lookup) (types.Type, bool) {
	return func(dst *types.Arena, _ codex.Class, member codex.Lookup) (types.Type, bool) {
		if member.Visibility() != symbols.Public || !isObjectProperty(member) || strings.EqualFold(member.Declaring().Name(), base) {
			return types.Type{}, false
		}
		return member.Type(dst), true
	}
}

func isObjectProperty(member codex.Lookup) bool {
	return member.Member().Kind() == symbols.Property && member.Member().Flags()&symbols.Static == 0
}
