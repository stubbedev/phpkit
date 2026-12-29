package config

import (
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
)

// toolsConfig is what configurePackage() of a provider says of its configuration files.
type toolsConfig struct {
	name  consteval.Value
	files []string
	// known tells that files are all that there are.
	known bool
}

// describes is of a method of the Package of spatie/laravel-package-tools.
func (r *reader) describes(c call) {
	p := r.building
	if p == nil {
		return
	}
	r.did++
	switch {
	case strings.EqualFold(c.name, nameMethod):
		_, p.name, _ = c.arg(0, nameParam)
		if !c.sure {
			p.name = consteval.UnknownValue()
		}
	case strings.EqualFold(c.name, hasConfigMethod):
		_, v, given := c.arg(0, configNameParam)
		if !given && !c.args.partly || v.Kind() == consteval.Null {
			v = p.name
			if name, ok := v.Text(); ok {
				if _, after, found := strings.Cut(name, packagePrefix); found {
					v = consteval.StringValue(after)
				}
			}
		}
		if name, ok := v.Text(); ok {
			p.files, p.known = []string{name}, c.sure
			return
		}
		p.files, p.known = texts(v)
		p.known = p.known && c.sure
	}
}

// registersPackage is of PackageServiceProvider::register().
func (r *reader) registersPackage(c call) {
	r.own(c, registeringHook)
	around := r.building
	r.building = &toolsConfig{known: true}
	r.own(c, configureHook)
	p := *r.building
	r.building = around
	r.packageConfigs(c, p)
	r.own(c, registeredHook)
}

func (r *reader) packageConfigs(c call, p toolsConfig) {
	k, ok := r.code.codebase.Class(c.object)
	if !ok || r.cached {
		return
	}
	for _, method := range []string{newPackageMethod, baseDirMethod, configsMethod} {
		look, ok := k.Method(method)
		if ok && !token.HasPrefixFold(look.Declaring().Name(), toolsNamespace) && !token.HasPrefixFold(look.Member().File().Path(), toolsNamespace) && look.Declaring().Name() != toolsProvider {
			r.opens(c.frame, c.node, token.TextNone, analyzer.Use{Class: look.Declaring().Name(), Name: method, Why: analyzer.UnknownBody})
			return
		}
	}
	if !p.known {
		r.opens(c.frame, c.node, token.TextNone, analyzer.Use{Class: toolsPackage, Name: hasConfigMethod, Why: analyzer.UnknownValue})
	}
	base := filepath.Dir(k.Decl().File().Path())
	if filepath.Base(base) == packageProviders {
		base = filepath.Dir(base)
	}
	for _, name := range p.files {
		name = strings.ReplaceAll(name, token.TextNamespaceSeparator, token.TextPathSeparator)
		file := filepath.Join(base, packageConfigDir, filepath.FromSlash(name)+phpExtension)
		if r.exists(file) {
			r.merge(file, split(strings.ReplaceAll(name, token.TextPathSeparator, separator)), (*state).merged, c.sure && p.known)
		}
	}
}
