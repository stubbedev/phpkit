package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

var errNoArray = errors.New(msgNoArray)

type reader struct {
	Config
	env       discovery.Environment
	installed discovery.Installation
	// shippedDir is the directory of the framework, with a separator behind it.
	shippedDir string
	functions  consteval.Functions
	boots      bootstrap
	cached     bool
	seen       map[Open]bool
	// waiting are what may run once all providers have booted.
	waiting []func()
	booted  bool
	// registered are the providers that have yet to boot.
	registered []codex.Class
	known      map[string]bool
	building   *toolsConfig
	depth      int
	runs       int
	// idle has the bodies that do nothing to the configuration, whatever they are given.
	idle map[ranBody]bool
	// did counts what the code has done, and decided tells that what it is given chose what ran.
	did     int
	decided bool
	failed  error
}

// Read reads the configuration of a project that installed laravel/framework. The Sources of
// the project are not used.
func Read(p plugins.Project) (*Config, error) {
	c, err := newCode(p)
	if err != nil {
		return nil, fmt.Errorf(errReading, p.Autoload.Dir(), err)
	}
	r := &reader{env: laravel.EnvironmentOf(p), seen: map[Open]bool{}, known: map[string]bool{}, idle: map[ranBody]bool{}}
	r.state, r.code, r.arena = newState(p.Version), c, types.NewArena()
	if err := r.read(p); err != nil {
		return nil, fmt.Errorf(errReading, p.Autoload.Dir(), err)
	}
	return &r.Config, nil
}

func (r *reader) read(p plugins.Project) error {
	var err error
	if r.installed, err = r.installation(); err != nil {
		return err
	}
	r.shippedDir = p.Autoload.Physical(r.installed.Dir) + string(filepath.Separator)
	r.functions = r.env.Options(r.env.Root).Functions
	get := consteval.Function{MinArgs: 1, MaxArgs: 2, Call: r.config}
	r.functions[consteval.FunctionKey(configHelper)] = get
	for _, class := range []string{classConfigFacade, aliasConfig} {
		r.functions[consteval.MethodKey(class, getMethod)] = get
	}
	if r.boots, err = r.bootstrap(); err != nil {
		return err
	}
	if err := r.load(); err != nil {
		return err
	}
	if err := r.provide(); err != nil {
		return err
	}
	return r.failed
}

// config evaluates config($key, $default). Open code that may set any key is left out: it may set
// those too that get their value from here.
func (r *reader) config(args []consteval.Value) consteval.Value {
	key, ok := args[0].Text()
	if !ok {
		return consteval.UnknownValue()
	}
	e := r.Get(key)
	switch {
	case e.Is == discovery.Missing && len(args) > 1:
		return args[1]
	case e.Is == discovery.Missing:
		return consteval.Value{}
	case e.Is == discovery.Unknown || slices.ContainsFunc(r.open, func(o Open) bool { return o.Key != token.TextNone && o.covers(key) }):
		return consteval.UnknownValue()
	}
	return e.Value
}

// write sets a key, surely or by code that may not run.
func (r *reader) write(key []string, v consteval.Value, at Place, sure bool) {
	r.did++
	if sure {
		r.set(key, v)
		r.origins = slices.DeleteFunc(r.origins, func(o origin) bool { return len(o.key) >= len(key) && slices.Equal(o.key[:len(key)], key) })
	} else {
		r.maySet(key, v)
	}
	r.origins = append(r.origins, origin{key: key, value: v, at: at})
}

// writeAll sets the keys of an array.
func (r *reader) writeAll(f *frame, x ast.Expr, v consteval.Value, use analyzer.Use, sure bool) {
	if v.Kind() != consteval.Array {
		r.opens(f, x.Node(), token.TextNone, use)
		return
	}
	array, literal := ast.As[ast.Array](x)
	if !v.Complete() {
		prefixes := []string{token.TextNone}
		if literal {
			prefixes = f.unknownKeys(array)
		}
		for _, prefix := range prefixes {
			r.opens(f, x.Node(), prefix, use)
		}
	}
	for _, item := range v.Items().All() {
		key, ok := item.Key.StringCast()
		if !ok {
			continue
		}
		at := x
		if literal {
			if value, ok := f.src.Item(array, key); ok {
				at = value
			}
		}
		r.write(split(key), item.Value, placeOf(f.src, at.Node()), sure)
	}
}

func (r *reader) opens(f *frame, at ast.Node, prefix string, use analyzer.Use) {
	o := Open{Place: placeOf(f.src, at), Key: prefix, Use: use, Later: f.later}
	if !r.seen[o] {
		r.did++
		r.seen[o] = true
		r.open = append(r.open, o)
	}
}

// lately runs code that something is given to call: it may run at once, once all is booted, or
// never.
func (r *reader) lately(run func()) {
	r.did++
	run()
	if !r.booted {
		r.waiting = append(r.waiting, run)
	}
}

func isClass(name string, of []string) bool {
	return slices.ContainsFunc(of, func(class string) bool { return strings.EqualFold(class, name) })
}
