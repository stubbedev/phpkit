package project

import (
	"hash/maphash"

	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/symbols"
)

type Decl[S any] struct {
	Path   string
	Symbol S
}

type named interface{ Name() string }

const keyBuffer = 256

type fileID uint32

type entryRef uint32

const endOfList entryRef = 0

type declEntry struct {
	file   fileID
	symbol uint32
	next   entryRef
}

type declared[S named] struct {
	sym     names.Symbol
	seed    maphash.Seed
	count   func(*symbols.Table) uint32
	symbol  func(*symbols.Table, uint32) S
	heads   map[uint64]entryRef
	entries []declEntry
	free    entryRef
}

func newDeclared[S named](sym names.Symbol, seed maphash.Seed, count func(*symbols.Table) uint32, symbol func(*symbols.Table, uint32) S) declared[S] {
	return declared[S]{sym: sym, seed: seed, count: count, symbol: symbol, heads: map[uint64]entryRef{}}
}

func (d *declared[S]) addAll(files []indexed, file fileID) {
	t := files[file].table
	for i := range d.count(t) {
		d.add(files, file, i, d.symbol(t, i).Name())
	}
}

func (d *declared[S]) removeAll(files []indexed, file fileID) {
	t := files[file].table
	for i := range d.count(t) {
		d.remove(file, d.symbol(t, i).Name())
	}
}

func (d *declared[S]) hash(name string) uint64 {
	var buf [keyBuffer]byte
	return maphash.Bytes(d.seed, names.AppendKey(buf[:0], d.sym, name))
}

func (d *declared[S]) entry(r entryRef) *declEntry { return &d.entries[r-1] }

func (d *declared[S]) alloc(e declEntry) entryRef {
	if d.free == endOfList {
		d.entries = append(d.entries, e)
		return entryRef(len(d.entries))
	}
	r := d.free
	d.free = d.entry(r).next
	*d.entry(r) = e
	return r
}

func (d *declared[S]) add(files []indexed, file fileID, symbol uint32, name string) {
	h, path := d.hash(name), files[file].path
	prev, next := endOfList, d.heads[h]
	for next != endOfList && files[d.entry(next).file].path <= path {
		prev, next = next, d.entry(next).next
	}
	r := d.alloc(declEntry{file: file, symbol: symbol, next: next})
	if prev == endOfList {
		d.heads[h] = r
		return
	}
	d.entry(prev).next = r
}

func (d *declared[S]) remove(file fileID, name string) {
	h := d.hash(name)
	head, prev := d.heads[h], endOfList
	for r := head; r != endOfList; {
		e := d.entry(r)
		next := e.next
		switch {
		case e.file != file:
			prev = r
		case prev == endOfList:
			head = next
		default:
			d.entry(prev).next = next
		}
		if e.file == file {
			e.next, d.free = d.free, r
		}
		r = next
	}
	if head == endOfList {
		delete(d.heads, h)
		return
	}
	d.heads[h] = head
}

func (d *declared[S]) appendMatches(dst []Decl[S], files []indexed, name string) []Decl[S] {
	for r := d.heads[d.hash(name)]; r != endOfList; r = d.entry(r).next {
		e := d.entry(r)
		f := files[e.file]
		if s := d.symbol(f.table, e.symbol); names.SameName(d.sym, s.Name(), name) {
			dst = append(dst, Decl[S]{f.path, s})
		}
	}
	return dst
}
