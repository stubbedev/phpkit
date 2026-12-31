package laravel

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	codeUnknownRoute       = "laravel-unknown-route"
	codeUnknownConfig      = "laravel-unknown-config"
	codeUnknownTranslation = "laravel-unknown-translation"
	codeUnknownMiddleware  = "laravel-unknown-middleware"
	codeUnknownBinding     = "laravel-unknown-binding"

	msgUnknownRoute       = `no route has the name "%s"`
	msgUnknownConfig      = `configuration key "%s" does not exist`
	msgUnknownTranslation = `translation "%s" does not exist`
	msgUnknownMiddleware  = `middleware "%s" does not exist`
	msgUnknownBinding     = `nothing is bound as "%s" in the container`

	methodBound   = "bound"
	configChanges = methodSet + " " + methodPrepend + " " + methodPush
	keyWildcard   = "*"
)

var (
	unknownRoute       = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownRoute, Format: msgUnknownRoute})
	unknownConfig      = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownConfig, Format: msgUnknownConfig})
	unknownTranslation = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownTranslation, Format: msgUnknownTranslation})
	unknownMiddleware  = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownMiddleware, Format: msgUnknownMiddleware})
	unknownBinding     = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownBinding, Format: msgUnknownBinding})
)

// checks are the names that are reported where nothing gives them. An ability is not among them: a
// gate may decide on any in before().
func checks() []naming.Check {
	has := []string{methodHas}
	return []naming.Check{
		{Kind: naming.Route, Code: unknownRoute, Asking: has, Allowing: []string{methodCurrentRouteName}},
		{Kind: naming.Config, Code: unknownConfig, Asking: has, Allowing: list(configChanges), Nullable: true, Optional: hasDefault, Sayable: inKnownGroup},
		{Kind: naming.Translation, Code: unknownTranslation, Asking: []string{methodHas, methodHasForLocale}, Sayable: inKnownGroup},
		{Kind: naming.Middleware, Code: unknownMiddleware, Classes: true, Sayable: noClass},
		{Kind: naming.Service, Code: unknownBinding, Asking: []string{methodBound, methodHas}, Classes: true, Sayable: noClass},
	}
}

func hasDefault(c analyzer.Call, at int) bool { return len(c.Args) > at+1 }

// inKnownGroup tells whether the file is known that a key would be in. What has none may be one of a
// package, or a text that is its own translation.
func inKnownGroup(name string, known func(string) bool) bool {
	group, key, ok := strings.Cut(name, keySeparator)
	return ok && key != token.TextNone && !strings.Contains(name, keyWildcard) && known(group)
}

// noClass tells whether a name does not look like that of a class, of which others tell when it is not there.
func noClass(name string, _ func(string) bool) bool {
	return name != token.TextNone && !strings.Contains(name, token.TextNamespaceSeparator) && token.ToLowerASCII(name[:1]) == name[:1]
}
