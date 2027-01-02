package session

import (
	"context"
	"fmt"
	"io"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/types"
)

const (
	// storedAlign is what everything in a state begins at a multiple of.
	storedAlign = 8
)

// These records of a stored state have its strings by their number among the names of the code.
type (
	// storedHeader begins a state. After it come the lengths of the sections, these, each filled up to
	// storedAlign, and the checksums of what is before them and of each section.
	storedHeader struct {
		schema uint64
		// identity and length are the lexer.Stamp of what the state was made with, as its owner tells.
		identity uint64
		length   uint32
		sections uint32
		// known is how many sections come first that OpenStored needs.
		known uint32
		// graphed is 1 where the graph has all files, which OpenStored needs too.
		graphed uint32
	}

	storedString struct{ at, length uint32 }

	// storedFile is a file with what it declares, the bodies of which have so many bytes, and its packedLines if it is one of
	// the session. The heads of all are apart from the bodies, as they are read for each question.
	storedFile struct {
		path, src          uint32
		table, scan, lines uint32
		// scanned tells that there is a scan.
		scanned uint32
		// analysed tells that it is one of the files of the session.
		analysed uint32
		_        uint32
	}

	storedSupply struct{ class, path, src uint32 }

	storedUse struct {
		class, name, method uint32
		closure             ast.NodeID
		leading             int32
		kind                analyzer.UseKind
		why                 analyzer.Unknown
		_                   [2]byte
	}

	storedSubject struct {
		class, name, like uint32
		open              uint32
	}

	// storedFan has so many of the members, which follow each other.
	storedFan struct{ members, all uint32 }

	// storedRanges are so many of the ranges of edges, those of a file.
	storedRanges struct{ path, count uint32 }

	storedNamed struct{ name, count uint32 }

	// storedUsers is a trait with so many of the files, which follow each other.
	storedUsers struct{ trait, files uint32 }
)

var storedSchema = sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) {
		cache.Layout(w, reflect.TypeFor[storedHeader](), reflect.TypeFor[storedString](), reflect.TypeFor[storedFile](), reflect.TypeFor[storedSupply](),
			reflect.TypeFor[storedUse](), reflect.TypeFor[storedSubject](), reflect.TypeFor[storedFan](), reflect.TypeFor[storedRanges](), reflect.TypeFor[storedNamed](), reflect.TypeFor[storedUsers](),
			reflect.TypeFor[packedCode](), reflect.TypeFor[packedEdge](), reflect.TypeFor[member](), reflect.TypeFor[edgeRange](), reflect.TypeFor[fanMember](),
			reflect.TypeFor[storedBody](), reflect.TypeFor[storedAnswer](), reflect.TypeFor[storedRendered](), reflect.TypeFor[storedChecked](), reflect.TypeFor[storedNames](), reflect.TypeFor[storedSaid](), reflect.TypeFor[storedName](), reflect.TypeFor[storedMade](), reflect.TypeFor[storedFound](), reflect.TypeFor[codex.Heir](),
			reflect.TypeFor[storedPassing](), reflect.TypeFor[storedCall](), reflect.TypeFor[storedVariable](), reflect.TypeFor[types.Packed](),
			reflect.TypeFor[packedFanKey](), reflect.TypeFor[storedKnown](), reflect.TypeFor[storedTold](), reflect.TypeFor[storedRegistered](), reflect.TypeFor[storedMissing](), reflect.TypeFor[packedAsking]())
		analyzer.InferencesSchema(w)
		project.PlacesSchema(w)
		fmt.Fprint(w, len(new(askedFor).all()), len(storedSums{}.names), endBatch, cache.FieldSep, packedCode{path: 1, class: 2, name: 3}.hash())
	})
})

// storing collects the sections of a state. They are written from where they are, as together they are large.
type storing struct {
	sizes []uint64
	write []func(w io.Writer) error
	known uint32
	// graphed tells that the graph has all files.
	graphed bool
}

func (s *storing) section(size int, write func(w io.Writer) error) {
	s.sizes, s.write = append(s.sizes, uint64(size)), append(s.write, write)
}

type summing struct {
	to   io.Writer
	size uint64
	sum  uint32
}

func (s *summing) Write(p []byte) (int, error) {
	n, err := s.to.Write(p)
	s.sum, s.size = cache.Update(s.sum, p[:n]), s.size+uint64(n)
	return n, err
}

// writeTo writes the state that the sections make.
func (s *storing) writeTo(w io.Writer, identity string) error {
	made := lexer.StampOf(identity)
	head := storedHeader{schema: storedSchema(), identity: made.Hash, length: made.Len, sections: uint32(len(s.sizes)), known: s.known, graphed: word(s.graphed)}
	front := summing{to: w}
	if _, err := front.Write(memory.BorrowValueBytes(&head)); err != nil {
		return err
	}
	if _, err := front.Write(memory.BorrowBytes(s.sizes)); err != nil {
		return err
	}
	sums := []uint32{front.sum}
	for i, write := range s.write {
		to := summing{to: w}
		if err := write(&to); err != nil {
			return err
		}
		if to.size != s.sizes[i] {
			return fmt.Errorf(errSectionSize, i, to.size, s.sizes[i])
		}
		if err := fill(w, to.size); err != nil {
			return err
		}
		sums = append(sums, to.sum)
	}
	_, err := w.Write(memory.BorrowBytes(sums))
	return err
}

// aligned gives how many bytes something takes with what the next one is to begin after.
func aligned(size uint64) uint64 { return (size + storedAlign - 1) / storedAlign * storedAlign }

func fill(w io.Writer, size uint64) error {
	var none [storedAlign]byte
	_, err := w.Write(none[:aligned(size)-size])
	return err
}

// store adds a section of records that are in several slices.
func store[T any](s *storing, parts ...[]T) {
	size := 0
	for _, part := range parts {
		size += len(memory.BorrowBytes(part))
	}
	s.section(size, func(w io.Writer) error {
		for _, part := range parts {
			if _, err := w.Write(memory.BorrowBytes(part)); err != nil {
				return err
			}
		}
		return nil
	})
}

func storeGroups[T any](s *storing, of *grouped[T]) {
	store(s, of.first)
	store(s, of.all)
}

// Store writes what the graph and its session know, for OpenStored and Reopen. The first question that needs the whole
// project is asked for this. The identity is all that a state rests on: how the project was looked at, and a
// composer.Recording of what it was read from. The error is that of w or ctx.
func (g *Graph) Store(ctx context.Context, w io.Writer, identity string) error {
	if err := g.readWhole(ctx); err != nil {
		return err
	}
	g.s.gate.read()
	defer g.s.gate.leave()
	return g.store(w, identity, storing{graphed: true})
}

// Store writes what the session knows, for Reopen, which gives it a graph that has read nothing yet. It is for who keeps
// what was found in each file: the change that Reopen gives names the files with others where all were analysed before. The
// identity is as that of Graph.Store, and the error that of w.
func (s *Session) Store(w io.Writer, identity string) error {
	s.gate.read()
	defer s.gate.leave()
	g := s.Graph()
	g.into = g.turn(nil)
	return g.store(w, identity, storing{})
}

func (g *Graph) store(w io.Writer, identity string, s storing) error {
	work := g.work()
	for _, of := range [...]encoded{g.s.codebase.Builtins(), g.s.index.Builtins()} {
		s.section(of.EncodedSize(), func(w io.Writer) error { return of.Encode(w, lexer.Stamp{}) })
	}
	g.storeEdges(&s)
	g.s.storeFiles(&s, &g.codes.names)
	store(&s, g.codes.names.numbers(g.s.sources))
	store(&s, g.codes.names.numbers(g.s.seen.passed(g.s.keyOf)))
	of, found := g.s.seen.foundIn(g.s.keyOf)
	known := make([]storedFound, len(of))
	for i, one := range of {
		known[i] = storedFound{g.codes.names.number(one.path), g.codes.names.number(one.by), uint32(len(found[i]))}
	}
	store(&s, known)
	store(&s, found...)
	g.codes.store(&s)
	s.known = uint32(len(s.sizes))
	work.store(&s)
	defer runtime.KeepAlive(g)
	return s.writeTo(w, identity)
}

func (t *codeTable) store(s *storing) {
	store(s, t.codes.all)
	texts := make([]storedString, len(t.names.all))
	at := uint32(0)
	for i, name := range t.names.all {
		texts[i] = storedString{at, uint32(len(name))}
		at += uint32(len(name))
	}
	store(s, texts)
	s.section(int(at), func(w io.Writer) error {
		for _, name := range t.names.all {
			if _, err := io.WriteString(w, name); err != nil {
				return err
			}
		}
		return nil
	})
	store(s, t.names.slots)
	store(s, t.codes.slots)
}

// storeRanges adds the edges of each file, also of one that has none, as that was read as well.
func storeRanges(s *storing, names *numbered[string], of map[string][]edgeRange) {
	files, ranges := make([]storedRanges, 0, len(of)), make([][]edgeRange, 0, len(of))
	for _, path := range slices.Sorted(maps.Keys(of)) {
		files, ranges = append(files, storedRanges{names.number(path), uint32(len(of[path]))}), append(ranges, of[path])
	}
	store(s, files)
	store(s, ranges...)
}

func (g *Graph) storeEdges(s *storing) {
	names, in := &g.codes.names, g.into
	use := func(of analyzer.Use) storedUse {
		return storedUse{class: names.number(of.Class), name: names.number(of.Name), method: names.number(of.Method), closure: of.Closure, leading: int32(of.Leading), kind: of.Kind, why: of.Why}
	}
	edges := make([][]packedEdge, len(g.edges.runs))
	for i, run := range g.edges.runs {
		edges[i] = run.edges
	}
	store(s, edges...)
	uses := make([]storedUse, len(g.uses.all))
	for i, of := range g.uses.all {
		uses[i] = use(of)
	}
	store(s, uses)
	subjects := make([]storedSubject, len(g.subjects.all))
	for i, of := range g.subjects.all {
		subjects[i] = storedSubject{class: names.number(of.Class), name: names.number(of.Name), like: names.number(of.Like), open: word(of.Open)}
	}
	store(s, subjects)
	fans, members := make([]storedFan, len(g.fans.all)), make([][]member, len(g.fans.all))
	for i, of := range g.fans.all {
		fans[i], members[i] = storedFan{uint32(len(of.members)), word(of.all)}, of.members
	}
	store(s, fans)
	store(s, members...)
	store(s, g.batches.codes)
	store(s, g.batches.ends)
	storeRanges(s, names, g.files)
	storeRanges(s, names, g.triggered)
	storeGroups(s, &in.direct)
	storeGroups(s, &in.fanned)
	storeGroups(s, &in.fans)
	storeGroups(s, &in.batched)
	storeGroups(s, &in.batches)
	var itself [][]packedEdge
	for _, of := range slices.Sorted(maps.Keys(in.itself)) {
		itself = append(itself, in.itself[of])
	}
	store(s, itself...)
	store(s, in.open)
	var named []storedNamed
	var places [][]uint32
	for _, name := range slices.Sorted(maps.Keys(in.named)) {
		named, places = append(named, storedNamed{names.number(name), uint32(len(in.named[name]))}), append(places, in.named[name])
	}
	store(s, named)
	store(s, places...)
	unnamed, counts, uncertain := make([]storedUse, len(in.unnamed)), make([]uint32, len(in.unnamed)), make([][]uint32, len(in.unnamed))
	for i, of := range in.unnamed {
		unnamed[i], counts[i], uncertain[i] = use(of.use), uint32(len(of.in)), of.in
	}
	store(s, unnamed)
	store(s, counts)
	store(s, uncertain...)
}

type encoded interface {
	Encode(w io.Writer, src lexer.Stamp) error
	EncodedSize() int
}

// declaring is what a file declares, as a state has it.
type declaring interface {
	EncodeHead(w io.Writer) error
	EncodeBody(w io.Writer) error
	BodySize() int
}

// encodeBody writes the body of an encoding, and what is left to the next one.
func encodeBody(w io.Writer, of declaring) error {
	if err := of.EncodeBody(w); err != nil {
		return err
	}
	return fill(w, uint64(of.BodySize()))
}

func (s *Session) storeFiles(to *storing, names *numbered[string]) {
	var files []storedFile
	var broken [][]byte
	total, scanned := 0, 0
	for path := range s.index.Files() {
		of := s.codebase.FileVersion(path)
		at, held := s.at[hostfs.Key(path)]
		one := storedFile{path: names.number(path), src: names.number(s.declared[path]), table: uint32(of.Table.BodySize()), analysed: word(held)}
		if of.Scan != nil {
			one.scan, one.scanned = uint32(of.Scan.BodySize()), 1
			scanned++
		}
		if held {
			lines := s.files[at].body.broken
			one.lines, broken = uint32(len(lines)), append(broken, lines)
		}
		files = append(files, one)
		total += int(aligned(uint64(one.table)) + aligned(uint64(one.scan)))
	}
	store(to, files)
	each := func(size int, write func(w io.Writer, of declaring) error) {
		to.section(size, func(w io.Writer) error {
			for path := range s.index.Files() {
				of := s.codebase.FileVersion(path)
				if err := write(w, of.Table); err != nil {
					return err
				}
				if of.Scan == nil {
					continue
				}
				if err := write(w, of.Scan); err != nil {
					return err
				}
			}
			return nil
		})
	}
	each(len(files)*symbols.HeadSize+scanned*codex.HeadSize, func(w io.Writer, of declaring) error { return of.EncodeHead(w) })
	each(total, encodeBody)
	store(to, broken...)
	var supplied []storedSupply
	for _, class := range s.index.SuppliedClasses() {
		supplied = append(supplied, storedSupply{names.number(class.Name), names.number(class.Path), names.number(class.Src)})
	}
	store(to, supplied)
	order := s.index.LoadOrder()
	first := make([]uint32, len(order))
	for i, path := range order {
		first[i] = names.number(path)
	}
	store(to, first)
	for _, part := range s.index.Places() {
		store(to, part)
	}
	traits := codex.TraitFilesOf(s.codebase)
	users, using := make([]storedUsers, len(traits)), make([][]uint32, len(traits))
	for i, of := range traits {
		users[i], using[i] = storedUsers{names.number(of.Trait), uint32(len(of.Files))}, names.numbers(of.Files)
	}
	store(to, users)
	store(to, using...)
}

func word(is bool) uint32 {
	if is {
		return 1
	}
	return 0
}
