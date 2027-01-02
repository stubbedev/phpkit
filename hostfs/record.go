package hostfs

import (
	"encoding/binary"
	"hash/maphash"
	"io"
	"io/fs"
	"iter"
	"maps"
	"math/bits"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
)

const (
	// fineClock and coarseClock are how far apart two changes may be that have the same time, in file systems that
	// keep parts of a second and in those that do not.
	fineClock   = 20 * time.Millisecond
	coarseClock = 2 * time.Second
	// recordGrain is how many paths are looked at together.
	recordGrain = 256
)

// Recording has what was asked of a file system since it began, and what it goes on from.
type Recording struct {
	fsys  fs.FS
	began time.Time
	since *Since
	lock  sync.Mutex
	asked ByPath[asking]
	ended bool
}

// asking is how something was asked for, and when that was first, after the recording began. For a Match it has the answer just
// before that, so what comes after it is found changed.
type asking struct {
	how     Accesses
	at      time.Duration
	matched uint64
}

const (
	// missing is of what was not there.
	missing Accesses = 1 << 31
	// moving is of what may have changed after it was asked for, or of a directory after something was missing in it, so that its
	// stamp tells nothing.
	moving Accesses = 1 << 30
	// ways are the others, for how something was asked for.
	ways = ^(missing | moving)
)

// recorded is a path that so many bytes of the texts are, how it was asked for, and what was there. What was missing has
// in place of that the number of the record of the directory that it was missing in. These directories come first and
// were not asked for: that one of them changed only tells to look for what was missing, as does one that was changing. A
// directory that was listed has the names in it too, as it has another stamp whenever something in it is written anew, and what
// it is apart from them. The stamp of a Match is of the names that fit.
type recorded struct {
	stamp  uint64
	names  uint64
	itself uint64
	length uint32
	asked  Accesses
}

// recordHeader begins a record. The records come after it, first those of so many directories, and then the paths.
type recordHeader struct {
	schema             uint64
	count, directories uint32
	sum, _             uint32
}

var recordSchema = sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) { cache.Layout(w, reflect.TypeFor[recordHeader](), reflect.TypeFor[recorded]()) })
})

// Record begins to note what is asked of a file system.
func Record(fsys fs.FS) *Recording {
	return &Recording{fsys: fsys, began: time.Now(), since: &Since{}}
}

// FS is the file system, which notes what it is asked for.
func (r *Recording) FS() fs.FS { return Trace(r.fsys, r.note) }

func (r *Recording) note(path string, by Access) {
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.ended || r.since.has(path, by) {
		return
	}
	of, again := r.asked.Of(path)
	if !again {
		of.at = time.Since(r.began)
	}
	if by == Match && !of.how.Has(Match) {
		of.matched = matchesNow(r.fsys, path)
	}
	of.how |= by.Alone()
}

// Asked gives what was asked for, by now and in what the recording goes on from, with how. A path may come twice, and they
// come in no order.
func (r *Recording) Asked() iter.Seq2[string, Accesses] {
	r.lock.Lock()
	asked := maps.Collect(r.asked.All())
	r.lock.Unlock()
	return func(yield func(string, Accesses) bool) {
		for i, of := range r.since.records[r.since.directories:] {
			if !yield(r.since.paths[r.since.directories+i], of.asked&ways) {
				return
			}
		}
		for path, of := range asked {
			if !yield(path, of.how) {
				return
			}
		}
	}
}

// End has the recording note nothing more and forget what it has, for who goes on with the file system but keeps nothing.
func (r *Recording) End() {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.asked, r.since, r.ended = ByPath[asking]{}, &Since{}, true
}

// Encode gives what was asked for so far and how it is now, for Compare, which takes for changed what changed after it was asked
// for, as nobody can tell which version was read. What was as recorded when what it goes on from was compared is not looked at
// again: the next Compare finds what changed since.
func (r *Recording) Encode() []byte {
	r.lock.Lock()
	entries := r.since.with(&r.asked)
	r.lock.Unlock()
	parallel.For(len(entries), recordGrain, func(int) func(int) {
		return func(i int) {
			if e := &entries[i]; !e.stands {
				r.look(e)
			}
		}
	})
	var dirs []string
	var records []recorded
	places := map[string]uint64{}
	for i := range entries {
		e := &entries[i]
		if e.is.asked&missing == 0 {
			continue
		}
		dir := filepath.Dir(e.path)
		at, seen := places[dir]
		if !seen {
			held, is := r.holding(dir, e)
			if at, seen = places[held]; !seen {
				at = uint64(len(dirs))
				dirs, records = append(dirs, held), append(records, is)
				places[held] = at
			}
			places[dir] = at
		}
		e.is.stamp = at
	}
	paths := slices.Grow(dirs, len(entries))
	records = slices.Grow(records, len(entries))
	for _, e := range entries {
		paths, records = append(paths, e.path), append(records, e.is)
	}
	return encodeRecords(paths, records, len(dirs))
}

// entry is a path with its record, which stands where that is as it was, and when it was asked for since.
type entry struct {
	path   string
	is     recorded
	stands bool
	at     time.Duration
	// asked tells that the stamp is that of a Match which was asked for.
	asked bool
}

// look records what is at the path now.
func (r *Recording) look(e *entry) {
	how := e.is.asked & ways
	if how.Has(Match) {
		if !e.asked {
			e.is.stamp = matchesNow(r.fsys, e.path)
		}
		e.is = recorded{stamp: e.is.stamp, length: uint32(len(e.path)), asked: how}
		return
	}
	now := look(r.fsys, e.path, how)
	if !now.there {
		how |= missing
	}
	e.is = recorded{stamp: now.stamp, length: uint32(len(e.path)), asked: how}
	if how.Has(List) {
		e.is.itself = itself(r.fsys, e.path)
		e.is.names = namesIn(r.fsys, e.path)
	}
	if r.changedAfter(e.at, now.latest) {
		e.is.asked |= moving
	}
}

// holding gives the closest directory that there is of the one in which the entry is missing.
func (r *Recording) holding(dir string, e *entry) (string, recorded) {
	if e.stands {
		return r.since.paths[e.is.stamp], r.since.records[e.is.stamp]
	}
	for {
		now, above := look(r.fsys, dir, 1<<List), filepath.Dir(dir)
		if now.there || above == dir {
			is := recorded{stamp: now.stamp, length: uint32(len(dir)), asked: 1 << List}
			if r.changedAfter(0, now.latest) {
				is.asked |= moving
			}
			return dir, is
		}
		dir = above
	}
}

// changedAfter tells whether something that has this time may have changed after a moment of the recording.
func (r *Recording) changedAfter(at time.Duration, latest time.Time) bool {
	clock := fineClock
	if latest.Nanosecond() == 0 {
		clock = coarseClock
	}
	return latest.After(r.began.Add(at - clock))
}

func encodeRecords(paths []string, records []recorded, directories int) []byte {
	head := recordHeader{schema: recordSchema(), count: uint32(len(records)), directories: uint32(directories)}
	begins, size := len(memory.BorrowValueBytes(&head)), 0
	for _, path := range paths {
		size += len(path)
	}
	out := make([]byte, begins, begins+len(memory.BorrowBytes(records))+size)
	out = append(out, memory.BorrowBytes(records)...)
	for _, path := range paths {
		out = append(out, path...)
	}
	head.sum = cache.Checksum(out[begins:])
	copy(out, memory.BorrowValueBytes(&head))
	return out
}

// Since is what a record is of, compared with what there is. It refers to the record.
type Since struct {
	paths       []string
	records     []recorded
	directories int
	// is tells of each path that is no such directory how it is.
	is []standing
	// places has the places of these paths in is, each one more than it is, by their hashes, once somebody looked for one.
	places []uint32
	seed   maphash.Seed
}

// has tells whether a path was asked for in a way, and is as it was, so that asking for it again tells nothing new. It serves
// one goroutine.
func (s *Since) has(path string, by Access) bool {
	if len(s.is) == 0 {
		return false
	}
	if s.places == nil {
		s.find()
	}
	for at := s.slot(path); s.places[at] != 0; at = (at + 1) % len(s.places) {
		if i := int(s.places[at]) - 1; s.paths[s.directories+i] == path {
			return s.is[i] == untouched && s.records[s.directories+i].asked.Has(by)
		}
	}
	return false
}

func (s *Since) find() {
	s.seed, s.places = maphash.MakeSeed(), make([]uint32, 1<<bits.Len(uint(2*len(s.is))))
	for i := range s.is {
		at := s.slot(s.paths[s.directories+i])
		for s.places[at] != 0 {
			at = (at + 1) % len(s.places)
		}
		s.places[at] = uint32(i) + 1
	}
}

func (s *Since) slot(path string) int {
	return int(maphash.String(s.seed, path) % uint64(len(s.places)))
}

// standing tells how something is that was recorded.
type standing uint8

const (
	changed standing = iota
	// relisted is of a directory of which nothing that was asked is another but the names in it.
	relisted
	// unchanged is of what has another stamp but tells the same to who asked.
	unchanged
	untouched
)

// Compare looks at all that a record is of. The record has to begin at a multiple of 8 bytes. What a damaged one is of is
// not known, or one of another build of phpkit.
func Compare(fsys fs.FS, record []byte) (since *Since, known bool) {
	records, paths, directories, known := recordsOf(record)
	if !known {
		return nil, false
	}
	same := make([]bool, directories)
	for i := range same {
		now := look(fsys, paths[i], records[i].asked)
		same[i] = now.there && now.stamp == records[i].stamp && records[i].asked&moving == 0
	}
	since = &Since{paths: paths, records: records, directories: directories, is: make([]standing, len(records)-directories)}
	parallel.For(len(since.is), recordGrain, func(int) func(int) {
		return func(i int) { since.is[i] = records[directories+i].standing(fsys, paths[directories+i], same) }
	})
	return since, true
}

// Changed gives what is not as it was recorded, sorted: files with another content, directories with other names in them, the
// paths of a Match that gives others, and what is there now or is gone.
func (s *Since) Changed() []string {
	return s.those(func(is standing) bool { return is == changed || is == relisted })
}

// Relisted gives those of Changed that are directories of which only the names in them are others, so that whoever asked what is
// at the path itself is told the same. One that came or went is among them if nobody asked that.
func (s *Since) Relisted() []string {
	return s.those(func(is standing) bool { return is == relisted })
}

func (s *Since) those(wanted func(standing) bool) (paths []string) {
	for i, is := range s.is {
		if wanted(is) {
			paths = append(paths, strings.Clone(s.paths[s.directories+i]))
		}
	}
	return paths
}

// with gives an entry for all that was recorded or asked for since, sorted.
func (s *Since) with(asked *ByPath[asking]) []entry {
	entries, met := make([]entry, 0, len(s.is)+asked.Len()), make([]bool, asked.Len())
	for i, is := range s.is {
		at := s.directories + i
		e := entry{path: s.paths[at], is: s.records[at], stands: is == untouched}
		if place, again := asked.Place(e.path); again {
			_, of := asked.At(place)
			met[place] = true
			e.stands, e.at = e.stands && of.how&^e.is.asked == 0, of.at
			e.is.asked |= of.how
			if of.how.Has(Match) && !e.stands {
				e.is.stamp, e.asked = of.matched, true
			}
		}
		entries = append(entries, e)
	}
	for place, known := range met {
		if !known {
			path, of := asked.At(place)
			entries = append(entries, entry{path: path, is: recorded{stamp: of.matched, asked: of.how}, at: of.at, asked: of.how.Has(Match)})
		}
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.path, b.path) })
	return entries
}

// GoOn has the recording go on from all that was compared, for what goes on from what was made of that.
func (r *Recording) GoOn(from *Since) { r.since = from }

// recordsOf gives the records of a record that is whole, with their paths, of which so many are directories in which
// something was missing.
func recordsOf(record []byte) (records []recorded, paths []string, directories int, whole bool) {
	var head recordHeader
	begins := len(memory.BorrowValueBytes(&head))
	if copy(memory.BorrowValueBytes(&head), record) < begins || head.schema != recordSchema() || head.sum != cache.Checksum(record[begins:]) {
		return nil, nil, 0, false
	}
	texts := begins + int(head.count)*len(memory.BorrowValueBytes(&recorded{}))
	records = memory.BorrowSlice[recorded](record[begins:texts])
	paths = make([]string, len(records))
	text := memory.BorrowString(record[texts:])
	for i, of := range records {
		paths[i], text = text[:of.length], text[of.length:]
	}
	return records, paths, int(head.directories), true
}

// standing compares what is at the path with what was. Same tells which of the directories are as they were that things were
// missing in.
func (r recorded) standing(fsys fs.FS, path string, same []bool) standing {
	if r.asked.Has(Match) {
		if matchesNow(fsys, path) == r.stamp {
			return untouched
		}
		return changed
	}
	otherwise := changed
	if !(r.asked & ways).OfPath() {
		otherwise = relisted
	}
	if r.asked&moving != 0 {
		return otherwise
	}
	gone := r.asked&missing != 0
	if gone && same[r.stamp] {
		return untouched
	}
	now := look(fsys, path, r.asked)
	switch {
	case gone != !now.there:
		return otherwise
	case gone:
		return unchanged
	case now.stamp == r.stamp:
		return untouched
	case !r.asked.Has(List) || r.asked.Has(Read):
		return changed
	case itself(fsys, path) != r.itself:
		return otherwise
	case namesIn(fsys, path) == r.names:
		return unchanged
	}
	return relisted
}

// itself tells what is at a path, and where a link leads, from all others, whatever the names in a directory are.
func itself(fsys fs.FS, path string) uint64 { return look(fsys, path, Look.Alone()).stamp }

// namesIn tells a directory with some names in it, and what these are, from all others.
func namesIn(fsys fs.FS, dir string) uint64 {
	entries, err := fs.ReadDir(fsys, Name(dir))
	if err != nil {
		return 0
	}
	return stampOfEntries(entries)
}

// stampOfEntries tells some names, and what these are, from all others.
func stampOfEntries(entries []fs.DirEntry) uint64 {
	var names []byte
	for _, entry := range entries {
		names = binary.LittleEndian.AppendUint32(append(names, entry.Name()...), uint32(entry.Type()))
	}
	return lexer.StampOf(memory.BorrowString(names)).Hash
}

// found is what is at a path, and when that changed the last time, as far as it matters.
type found struct {
	there  bool
	stamp  uint64
	latest time.Time
}

func look(fsys fs.FS, path string, asked Accesses) (now found) {
	var is version
	var target string
	at := stat
	if asked.Has(Look) {
		at = lstat
	}
	info, err := at(fsys, path)
	if err == nil && info.kind&fs.ModeSymlink != 0 {
		target, _ = fs.ReadLink(fsys, Name(path))
		now.there = true
		info, err = stat(fsys, path)
	}
	if err == nil {
		now.there = true
		is.kind = uint64(info.kind)
		if asked.Content() || asked.Has(List) {
			is, now.latest = info.version, info.latest
		}
	}
	now.stamp = lexer.StampOf(memory.BorrowString(memory.BorrowValueBytes(&is)) + target).Hash
	return now
}

// fileInfo is what a record takes of an fs.FileInfo.
type fileInfo struct {
	kind fs.FileMode
	version
	latest time.Time
}

func infoOf(info fs.FileInfo, err error) (fileInfo, error) {
	if err != nil {
		return fileInfo{}, err
	}
	is, latest := versionOf(info)
	return fileInfo{info.Mode().Type(), is, latest}, nil
}

// lstat is infoOf a path itself, and stat of where that leads.
func lstat(fsys fs.FS, path string) (fileInfo, error) {
	name := Name(path)
	if _, is := fsys.(host); is && fs.ValidPath(name) {
		return hostLstat(path)
	}
	return infoOf(fs.Lstat(fsys, name))
}

func stat(fsys fs.FS, path string) (fileInfo, error) {
	name := Name(path)
	if _, is := fsys.(host); is && fs.ValidPath(name) {
		return hostStat(path)
	}
	return infoOf(fs.Stat(fsys, name))
}

// version tells one version of a file from all others.
type version struct{ kind, size, modified, changed, device, node uint64 }

// plainVersion is of a file system that only tells the size and the time of a file.
func plainVersion(info fs.FileInfo) (version, time.Time) {
	at := info.ModTime()
	return version{kind: uint64(info.Mode().Type()), size: uint64(info.Size()), modified: uint64(at.UnixNano())}, at
}
