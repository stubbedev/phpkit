package project

import (
	"fmt"
	"sync"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/symbols"
)

type ClassSource func(name string) (path, src string, ok bool)

type suppliedClass struct {
	decl  Decl[symbols.ClassSymbol]
	table *symbols.Table
	src   string
	ok    bool
}

type supplies struct {
	mu     sync.Mutex
	source ClassSource
	byName map[string]suppliedClass
	byPath map[string]string
}

func (x *Index) SupplyClasses(s ClassSource) {
	x.supply.mu.Lock()
	defer x.supply.mu.Unlock()
	x.supply.source = s
	x.supply.forget()
}

func (s *supplies) forget() { s.byName, s.byPath = nil, nil }

func (x *Index) forgetSupplied() {
	x.supply.mu.Lock()
	defer x.supply.mu.Unlock()
	x.supply.forget()
}

func (x *Index) Supplied(path string) (string, bool) {
	c, ok := x.suppliedAt(path)
	return c.src, ok
}

func (x *Index) suppliedAt(path string) (suppliedClass, bool) {
	s := &x.supply
	s.mu.Lock()
	defer s.mu.Unlock()
	name, ok := s.byPath[hostfs.Key(path)]
	return s.byName[name], ok
}

func (x *Index) supplied(name string) (Decl[symbols.ClassSymbol], bool) {
	s := &x.supply
	var buf [keyBuffer]byte
	key := names.AppendKey(buf[:0], names.Class, name)
	s.mu.Lock()
	source := s.source
	got, seen := s.byName[string(key)]
	s.mu.Unlock()
	if source == nil || seen {
		return got.decl, got.ok
	}
	got = x.supplyClass(source, name)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byName == nil {
		s.byName, s.byPath = map[string]suppliedClass{}, map[string]string{}
	}
	s.byName[string(key)] = got
	if got.ok {
		s.byPath[hostfs.Key(got.decl.Path)] = string(key)
	}
	return got.decl, got.ok
}

func (x *Index) supplyClass(source ClassSource, name string) suppliedClass {
	path, src, ok := source(name)
	if !ok {
		return suppliedClass{}
	}
	table, err := symbols.Parse(src, x.version)
	if err != nil {
		panic(fmt.Sprintf(errSupplied, name, path, err))
	}
	for i := range table.NumClasses() {
		if c := table.ClassAt(i); names.SameName(names.Class, c.Name(), name) {
			return suppliedClass{decl: Decl[symbols.ClassSymbol]{path, c}, table: table, src: src, ok: true}
		}
	}
	panic(fmt.Sprintf(errSuppliedElsewhere, path, name))
}
