package session

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	// codeSections are the sections of the names and the code that what is known ends with. Before them are listSections:
	// the one of the files of the project, empty where these are to be listed, the one of those that were passed over, and those
	// of what was found in others.
	codeSections = 5
	listSections = 4
	// decodingGrain is how many files are decoded at a time.
	decodingGrain = 64
)

// ErrNotStored is given for what is no state of this build of phpkit and the identity asked for, and by CheckStored for
// a damaged one.
var ErrNotStored = errors.New(msgNotStored)

// Stored is a project as a Graph stored it. It answers what uses what without reading the project again, and knows
// nothing of what changed since. It serves one goroutine.
type Stored struct {
	usage
	host     fs.FS
	index    *project.Index
	codebase *codex.Codebase
	version  token.Version
	files    []string
	broken   map[string]packedLines
	declared map[string]string
}

// restoring reads the sections of a state one after the other.
type restoring struct {
	sections [][]byte
	err      error
}

func (r *restoring) bytes() []byte {
	if len(r.sections) == 0 {
		r.err = ErrNotStored
		return nil
	}
	next := r.sections[0]
	r.sections = r.sections[1:]
	return next
}

func restore[T any](r *restoring) []T { return memory.BorrowSlice[T](r.bytes()) }

func restoreGroups[T any](r *restoring) grouped[T] {
	return grouped[T]{first: restore[uint32](r), all: restore[T](r)}
}

// cut takes so many of some records off their front.
func cut[T any](from *[]T, n uint32) []T {
	taken := (*from)[:n:n]
	*from = (*from)[n:]
	return taken
}

// stateOf gives the sections of a state of this build and an identity.
func stateOf(data []byte, identity string) (*state, error) {
	of, err := sectionsOf(data)
	if err != nil {
		return nil, err
	}
	if made := lexer.StampOf(identity); of.identity != made {
		return nil, ErrNotStored
	}
	return of, nil
}

// sectionsOf checks what a state begins with, and gives its sections.
func sectionsOf(data []byte) (*state, error) {
	var head storedHeader
	begins := len(memory.BorrowValueBytes(&head))
	if copy(memory.BorrowValueBytes(&head), data) < begins {
		return nil, ErrNotStored
	}
	if head.schema != storedSchema() {
		return nil, ErrNotStored
	}
	const sizeBytes, sumBytes = 8, 4
	at := uint64(begins) + uint64(head.sections)*sizeBytes
	ends := (uint64(head.sections) + 1) * sumBytes
	if at+ends > uint64(len(data)) {
		return nil, ErrNotStored
	}
	sizes := memory.BorrowSlice[uint64](data[begins:at])
	parts := [][]byte{data[:at]}
	left := uint64(len(data)) - ends
	for _, size := range sizes {
		if size > left || aligned(size) > left-at {
			return nil, ErrNotStored
		}
		parts = append(parts, data[at:at+size:at+size])
		for _, filling := range data[at+size : at+aligned(size)] {
			if filling != 0 {
				return nil, ErrNotStored
			}
		}
		at += aligned(size)
	}
	if at != left {
		return nil, ErrNotStored
	}
	sums := memory.BorrowSlice[uint32](data[at:])
	if cache.Checksum(parts[0]) != sums[0] || head.known <= codeSections || head.known > head.sections {
		return nil, ErrNotStored
	}
	known := int(head.known)
	return &state{identity: lexer.Stamp{Hash: head.identity, Len: head.length}, graphed: head.graphed != 0, known: part{parts[1:][:known], sums[1:][:known]}, work: part{parts[1:][known:], sums[1:][known:]}}, nil
}

// state is what Graph.Store wrote: what is known of a project, and what is needed to go on with it.
type state struct {
	identity    lexer.Stamp
	graphed     bool
	known, work part
}

// part are sections with their checksums.
type part struct {
	sections [][]byte
	sums     []uint32
}

func (p part) restoring() *restoring { return &restoring{sections: p.sections} }

func (p part) isWhole() bool {
	whole := make([]bool, len(p.sections))
	parallel.For(len(p.sections), 1, func(int) func(int) {
		return func(i int) { whole[i] = cache.Checksum(p.sections[i]) == p.sums[i] }
	})
	return !slices.Contains(whole, false)
}

// CheckStored reads all of a state to tell whether it still is as it was written, or else gives ErrNotStored. A file can
// lose a part of what was written to it when the system goes down soon after.
func CheckStored(data []byte) error {
	of, err := sectionsOf(data)
	if err == nil && (!of.known.isWhole() || !of.work.isWhole()) {
		err = ErrNotStored
	}
	return err
}

// OpenStored gives the project that Graph.Store wrote. All that it gives refers to data, which has to
// begin at a multiple of 8 bytes, may be read-only, and must stay as it is. The error is ErrNotStored for a state that
// another build of phpkit or one with another identity wrote. Only what a question needs is read of data, so that it has
// to be as it was written, which CheckStored tells.
func OpenStored(data []byte, identity string, host fs.FS, autoload *composer.Autoload, version token.Version) (*Stored, error) {
	of, err := stateOf(data, identity)
	if err != nil {
		return nil, err
	}
	if !of.graphed {
		return nil, ErrNotStored
	}
	r := of.known.restoring()
	known, err := restoreKept(r, version)
	if err != nil {
		return nil, err
	}
	s := &Stored{host: host, version: version, broken: map[string]packedLines{}, declared: map[string]string{}}
	s.index = known.index(autoload)
	s.codebase = codex.NewWithBuiltins(s.index, known.builtins)
	s.below = map[string]map[Symbol]bool{}
	s.declaring = func(use func(Declarations)) { use(s.codebase) }
	s.restore(r)
	if err := errors.Join(s.restoreFiles(r), r.err); err != nil {
		return nil, fmt.Errorf(errStored, err)
	}
	return s, nil
}

func (t *codeTable) restore(r *restoring) {
	codes, texts, text := restore[packedCode](r), restore[storedString](r), memory.BorrowString(r.bytes())
	names := make([]string, len(texts))
	for i, of := range texts {
		names[i] = text[of.at:][:of.length]
	}
	t.keep()
	t.names.lend(names, restore[uint32](r))
	t.codes.lend(codes, restore[uint32](r))
}

// restore takes what the state knows of what uses what.
func (s *usage) restore(r *restoring) {
	last := len(r.sections) - codeSections
	s.codes.restore(&restoring{sections: r.sections[last:]})
	names := s.codes.names.all
	s.edges.share(edgeRun{edges: restore[packedEdge](r)})
	use := func(of storedUse) analyzer.Use {
		return analyzer.Use{Kind: of.kind, Class: names[of.class], Name: names[of.name], Method: names[of.method], Closure: of.closure, Leading: int(of.leading), Why: of.why}
	}
	for _, of := range restore[storedUse](r) {
		s.uses.all = append(s.uses.all, use(of))
	}
	for _, of := range restore[storedSubject](r) {
		s.subjects.all = append(s.subjects.all, calling.Subject{Class: names[of.class], Name: names[of.name], Like: names[of.like], Open: of.open != 0})
	}
	fans, members := restore[storedFan](r), restore[member](r)
	s.fans.all = make([]*fan, len(fans))
	for i, of := range fans {
		s.fans.all[i] = &fan{members: cut(&members, of.members), all: of.all != 0}
	}
	s.batches = batches{codes: slices.Clip(restore[uint32](r)), ends: slices.Clip(restore[uint32](r))}
	s.files, s.triggered = restoreRanges(r, names), restoreRanges(r, names)
	in := &inwardEdges{
		direct: restoreGroups[edgeID](r), fanned: restoreGroups[fanMember](r), fans: restoreGroups[edgeID](r),
		batched: restoreGroups[uint32](r), batches: restoreGroups[edgeID](r), itself: map[uint32][]packedEdge{}, named: map[string][]uint32{},
	}
	for itself := restore[packedEdge](r); len(itself) > 0; {
		to := itself[0].to
		end := slices.IndexFunc(itself, func(e packedEdge) bool { return e.to != to })
		if end < 0 {
			end = len(itself)
		}
		in.itself[to] = cut(&itself, uint32(end))
	}
	in.open = restore[edgeID](r)
	named, places := restore[storedNamed](r), restore[uint32](r)
	for _, of := range named {
		in.named[names[of.name]] = cut(&places, of.count)
	}
	unnamed, counts, uncertain := restore[storedUse](r), restore[uint32](r), restore[uint32](r)
	for i, of := range unnamed {
		in.unnamed = append(in.unnamed, openUses{use: use(of), in: cut(&uncertain, counts[i])})
	}
	s.into, s.turned = in, turned{edges: in, count: s.edges.count, read: map[string]struct{}{}}
}

func restoreRanges(r *restoring, names []string) map[string][]edgeRange {
	files, ranges := restore[storedRanges](r), restore[edgeRange](r)
	of := make(map[string][]edgeRange, len(files))
	for _, one := range files {
		of[names[one.path]] = cut(&ranges, one.count)
	}
	return of
}

// restoreKept takes what PHP itself declares.
func restoreKept(r *restoring, version token.Version) (kept, error) {
	builtin, err := codex.DecodeBuiltins(r.bytes(), version)
	table, tableErr := builtins.DecodeTable(r.bytes(), version)
	if err := errors.Join(err, tableErr); err != nil {
		return kept{}, fmt.Errorf(errStored, errors.Join(ErrNotStored, err))
	}
	return kept{builtins: builtin, index: func(autoload *composer.Autoload) *project.Index { return project.NewWithBuiltins(autoload, table) }}, nil
}

func (s *Stored) restoreFiles(r *restoring) error {
	files, err := restoreFiles(r, s.codes.names.all, s.version)
	if err != nil {
		return err
	}
	names := files.names
	if len(files.order) > 0 {
		first := make([]string, len(files.order))
		for i, path := range files.order {
			first[i] = names[path]
		}
		s.index.SetLoadOrder(first)
	}
	if len(files.supplied) > 0 {
		s.codebase.SupplyClasses(files.supply)
	}
	files.give(s.index, s.codebase)
	for i, of := range files.all {
		path := names[of.path]
		if src := names[of.src]; src != token.TextNone {
			s.declared[path] = src
		}
		if of.analysed != 0 {
			s.files, s.broken[path] = append(s.files, path), files.broken[i]
		}
	}
	slices.Sort(s.files)
	return nil
}

// restoredFiles are the files of a state, with what they declare.
type restoredFiles struct {
	names []string
	all   []storedFile
	// at has the place of each in all, by the key of its path, once find was called.
	at       map[string]uint32
	versions []codex.FileVersion
	broken   []packedLines
	// asked are the classes that somebody asked for and no file declares, and supplied those of them that there are.
	asked    []storedSupply
	supplied map[string]storedSupply
	order    []uint32
	places   project.Places
	traits   []codex.TraitFiles
}

func restoreFiles(r *restoring, names []string, version token.Version) (*restoredFiles, error) {
	files, heads, bodies := restore[storedFile](r), r.bytes(), r.bytes()
	// at has where the heads and the bodies of each file begin.
	type place struct{ head, body uint64 }
	at, next := make([]place, len(files)), place{}
	for i, of := range files {
		at[i] = next
		next.head += uint64(symbols.HeadSize) + uint64(of.scanned)*uint64(codex.HeadSize)
		next.body += aligned(uint64(of.table)) + aligned(uint64(of.scan))
	}
	versions, errs := make([]codex.FileVersion, len(files)), make([]error, len(files))
	tables, scans := make([]symbols.Table, len(files)), make([]codex.File, len(files))
	parallel.For(len(files), decodingGrain, func(int) func(int) {
		return func(i int) {
			of, heads, bodies := files[i], heads[at[i].head:], bodies[at[i].body:]
			versions[i].Table, errs[i] = &tables[i], tables[i].DecodeTrusted(heads[:symbols.HeadSize], bodies[:of.table], version, lexer.ModeFile)
			if of.scanned != 0 {
				heads, bodies = heads[symbols.HeadSize:][:codex.HeadSize], bodies[aligned(uint64(of.table)):][:of.scan]
				versions[i].Scan, errs[i] = &scans[i], errors.Join(errs[i], scans[i].DecodeTrusted(heads, bodies, names[of.path], version, lexer.ModeFile))
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return nil, errors.Join(ErrNotStored, err)
	}
	lines, broken := r.bytes(), make([]packedLines, len(files))
	for i, of := range files {
		broken[i] = cut(&lines, of.lines)
	}
	supplied := map[string]storedSupply{}
	asked := restore[storedSupply](r)
	for _, of := range asked {
		if names[of.path] != token.TextNone {
			supplied[token.ToLowerASCII(names[of.class])] = of
		}
	}
	restored := &restoredFiles{names: names, all: files, versions: versions, broken: broken, asked: asked, supplied: supplied, order: restore[uint32](r)}
	for i := range restored.places {
		restored.places[i] = r.bytes()
	}
	users, using := restore[storedUsers](r), restore[uint32](r)
	restored.traits = make([]codex.TraitFiles, len(users))
	for i, of := range users {
		paths := make([]string, of.files)
		for at, path := range cut(&using, of.files) {
			paths[at] = names[path]
		}
		restored.traits[i] = codex.TraitFiles{Trait: names[of.trait], Files: paths}
	}
	return restored, nil
}

func (f *restoredFiles) find() {
	f.at = make(map[string]uint32, len(f.all))
	for i, of := range f.all {
		f.at[hostfs.Key(f.names[of.path])] = uint32(i)
	}
}

// scan gives what is known of the code of a file, or nil if it is none of these.
func (f *restoredFiles) scan(path string) *codex.File {
	at, ok := f.at[hostfs.Key(path)]
	if !ok {
		return nil
	}
	return f.versions[at].Scan
}

// isDeclared tells of a file that a plugin declares, which is none of the project.
func (f *restoredFiles) isDeclared(of storedFile) bool { return f.names[of.src] != token.TextNone }

// ofProject gives the place of a file of the project by the key of its path.
func (f *restoredFiles) ofProject(key string) (uint32, bool) {
	at, ok := f.at[key]
	return at, ok && !f.isDeclared(f.all[at])
}

func (f *restoredFiles) supply(name string) (path, src string, ok bool) {
	of, ok := f.supplied[token.ToLowerASCII(name)]
	return f.names[of.path], f.names[of.src], ok
}

// supplyAgain has the plugins serve the classes that no file declares, and tells whether those that somebody asked for are as they were.
func (f *restoredFiles) supplyAgain(s *Session, by additions) bool {
	if len(by.classes) == 0 {
		return len(f.asked) == 0
	}
	s.codebase.SupplyClasses(by.classSource(s.index))
	for _, of := range f.asked {
		s.index.Class(f.names[of.class])
	}
	now := map[string]project.SuppliedClass{}
	for _, class := range s.index.SuppliedClasses() {
		now[token.ToLowerASCII(class.Name)] = class
	}
	return !slices.ContainsFunc(f.asked, func(of storedSupply) bool {
		is := now[token.ToLowerASCII(f.names[of.class])]
		return is.Path != f.names[of.path] || is.Src != f.names[of.src]
	})
}

func (f *restoredFiles) give(index *project.Index, codebase *codex.Codebase) {
	index.Restore(func(yield func(string, *symbols.Table) bool) {
		for path, version := range f.each {
			if !yield(path, version.Table) {
				return
			}
		}
	}, len(f.all), f.places)
	codebase.Restore(f.each, len(f.all), f.traits)
}

func (f *restoredFiles) each(yield func(string, codex.FileVersion) bool) {
	for i, of := range f.all {
		if !yield(f.names[of.path], f.versions[i]) {
			return
		}
	}
}

// To is Graph.To.
func (s *Stored) To(ctx context.Context, limit Limit, of ...Code) (Callers, error) {
	return s.callers(ctx, limit, of)
}

// Files is Session.Files.
func (s *Stored) Files() []string { return slices.Clone(s.files) }

// Read is Session.Read.
func (s *Stored) Read(use func(Declarations)) { s.declaring(use) }

// Source gives the text of a file as it is on the disk now, or of what a plugin or PHP declares.
func (s *Stored) Source(path string) (string, error) {
	if of, ok := stubOf(path); ok {
		text, _, _ := writeStub(of, s.codebase)
		return text.Src, nil
	}
	if src, ok := s.declared[path]; ok {
		return src, nil
	}
	src, err := hostfs.ReadString(s.host, path)
	if err != nil {
		return token.TextNone, hostfs.ReadError(path, err)
	}
	return src, nil
}

// Lines gives where the lines of a text begin that Source gives, of a file of the project as it was stored.
func (s *Stored) Lines(path string) (ast.Lines, error) {
	if broken, ok := s.broken[path]; ok {
		return broken.lines(), nil
	}
	src, err := s.Source(path)
	if err != nil {
		return nil, err
	}
	return ast.NewLines(src), nil
}

// CodeAt is Session.CodeAt.
func (s *Stored) CodeAt(path string, offset uint32) (Code, error) {
	of := s.codebase.FileVersion(path)
	if of.Scan == nil {
		return Code{}, fmt.Errorf(errSource, path, ErrNotAnalysed)
	}
	return CodeAt(of.Scan, offset), nil
}

// Whole is Session.Whole, as Declaration is Session.Declaration.
func (s *Stored) Whole(of Symbol) (at Location, ok bool) {
	if at, ok = s.Declaration(of); ok {
		at = wholeOf(of, at, s.codebase)
	}
	return at, ok
}

// Declaration is Session.Declaration, but for a variable, which nothing is known of.
func (s *Stored) Declaration(of Symbol) (at Location, ok bool) { return declarationOf(of, s.codebase) }
