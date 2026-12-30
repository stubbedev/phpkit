package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
)

type configFile struct{ key, path string }

// filesIn gives the files of a directory with their keys, in the order of LoadConfiguration.
func (r *reader) filesIn(dir string) ([]configFile, error) {
	var files []configFile
	err := hostfs.Walk(r.code.project.Host.FS, dir, func(path string, isDir bool) bool {
		if path != dir && strings.HasPrefix(filepath.Base(path), separator) {
			return false
		}
		if below, ok := hostfs.Within(dir, path); ok && !isDir && filepath.Ext(path) == phpExtension {
			key := strings.ReplaceAll(strings.TrimSuffix(strings.Clone(below), phpExtension), string(filepath.Separator), separator)
			files = append(files, configFile{key: key, path: strings.Clone(path)})
		}
		return true
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	slices.SortFunc(files, func(a, b configFile) int { return cmp.Compare(a.key, b.key) })
	return files, err
}

// load sets what the cached configuration has, or the files of the project and the framework.
func (r *reader) load() error {
	root := r.env.Root
	if cache := discovery.ConfigCachePath(root, r.env.Env); r.exists(cache) {
		v, s, err := r.value(cache)
		if err != nil {
			return err
		}
		if v.Kind() != consteval.Array {
			return fmt.Errorf(errEvaluating, cache, errNoArray)
		}
		r.cached, r.items = true, v
		r.origins = append(r.origins, origin{value: v, at: returned(s)})
		return nil
	}
	own, err := r.filesIn(filepath.Join(root, configDir))
	if err != nil {
		return err
	}
	var shipped []configFile
	if r.mergesOwn() {
		if shipped, err = r.filesIn(filepath.Join(r.shippedDir, configDir)); err != nil {
			return err
		}
	}
	for _, f := range shipped {
		if err := r.setFile(f); err != nil {
			return err
		}
	}
	for _, f := range own {
		base := slices.IndexFunc(shipped, func(s configFile) bool { return s.key == f.key })
		if base < 0 {
			if err := r.setFile(f); err != nil {
				return err
			}
			continue
		}
		if err := r.mergeFile(shipped[base], f); err != nil {
			return err
		}
		shipped = slices.Delete(shipped, base, base+1)
	}
	for _, f := range shipped {
		if err := r.setFile(f); err != nil {
			return err
		}
	}
	return nil
}

func (r *reader) setFile(f configFile) error {
	v, s, err := r.value(f.path)
	if err != nil {
		return err
	}
	r.write(split(f.key), v, returned(s), true)
	return nil
}

// mergeable gives the options of a file of which the framework merges the items with its own.
func (r *reader) mergeable(key string) []string {
	loads, _ := r.code.codebase.Class(classLoadConfiguration)
	look, ok := loads.Method(mergeableMethod)
	if !ok {
		return nil
	}
	v, _ := r.result(loads, look, arguments{values: []consteval.Value{consteval.StringValue(key)}})
	options, _ := texts(v)
	return options
}

// mergesOwn tells whether the framework merges its own files with those of the project, which older
// versions do not.
func (r *reader) mergesOwn() bool {
	loads, ok := r.code.codebase.Class(classLoadConfiguration)
	if !ok || !r.boots.mergesFramework {
		return false
	}
	_, ok = loads.Method(mergeableMethod)
	return ok
}

func (r *reader) mergeFile(shipped, own configFile) error {
	base, from, err := r.value(shipped.path)
	if err != nil {
		return err
	}
	v, s, err := r.value(own.path)
	if err != nil {
		return err
	}
	merged := r.merged(base, v)
	for _, option := range r.mergeable(own.key) {
		set, found := item(merged, option)
		if !found && set.Kind() != consteval.Unknown || set.Kind() == consteval.Null {
			continue
		}
		under, _ := item(base, option)
		merged = r.with(merged, []string{option}, r.merged(under, set))
	}
	r.set(split(own.key), merged)
	r.origins = append(r.origins, origin{key: split(own.key), value: base, at: returned(from)}, origin{key: split(own.key), value: v, at: returned(s)})
	return nil
}

// returned gives the expression that a file returns.
func returned(s *source) Place {
	at := s.Tree.Program().Node()
	for stmt := range s.Tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](stmt); ok && !ret.Value().IsNil() {
			at = ret.Value().Node()
			break
		}
	}
	return placeOf(s, at)
}

func placeOf(s *source, n ast.Node) Place {
	return Place{Path: s.Name, Span: n.Span(), node: n.ID()}
}
