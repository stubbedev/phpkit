package hostfs

import (
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"maps"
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
	msgChanging = "it changed while it was recorded"
	// fineClock and coarseClock are how far apart two changes may be that have the same time, in file systems that
	// keep parts of a second and in those that do not.
	fineClock   = 20 * time.Millisecond
	coarseClock = 2 * time.Second
	// recordGrain is how many paths are looked at together.
	recordGrain = 256
)

// ErrChanging is given for what changed since its recording began, of which nobody can tell which version was read.
var ErrChanging = errors.New(msgChanging)

// Recording has what was asked of a file system since it began.
type Recording struct {
	fsys  fs.FS
	began time.Time
	lock  sync.Mutex
	asked map[string]accesses
}

// accesses is a set of the ways that something was asked for.
type accesses uint32

func (a accesses) has(by Access) bool { return a&(1<<by) != 0 }

// missing is of what was not there.
const missing accesses = 1 << 31

// recorded is a path that so many bytes of the texts are, how it was asked for, and what was there. What was missing has
// in place of that the number of the record of the directory that it was missing in. These directories come first and
// were not asked for: that one of them changed only tells to look for what was missing. A directory that was listed has
// the names in it too, as it has another stamp whenever something in it is written anew.
type recorded struct {
	stamp  uint64
	names  uint64
	length uint32
	asked  accesses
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
	return &Recording{fsys: fsys, began: time.Now(), asked: map[string]accesses{}}
}

// FS is the file system, which notes what it is asked for.
func (r *Recording) FS() fs.FS { return Trace(r.fsys, r.note) }

func (r *Recording) note(path string, by Access) {
	r.lock.Lock()
	defer r.lock.Unlock()
	if was := r.asked[path]; !was.has(by) {
		r.asked[strings.Clone(path)] = was | 1<<by
	}
}

// Encode gives what was asked for so far and how it is now, for Changes. The error is ErrChanging where something
// changed since the recording began.
func (r *Recording) Encode() ([]byte, error) {
	r.lock.Lock()
	asked := maps.Clone(r.asked)
	r.lock.Unlock()
	paths := slices.Sorted(maps.Keys(asked))
	records, latest := make([]recorded, len(paths)), make([]time.Time, len(paths))
	parallel.For(len(paths), recordGrain, func(int) func(int) {
		return func(i int) {
			how := asked[paths[i]]
			now := look(r.fsys, paths[i], how)
			if !now.there {
				how |= missing
			}
			records[i], latest[i] = recorded{stamp: now.stamp, length: uint32(len(paths[i])), asked: how}, now.latest
			if how.has(List) {
				records[i].names = namesIn(r.fsys, paths[i], how)
			}
		}
	})
	var dirs []string
	var holding []recorded
	places := map[string]uint64{}
	for i, path := range paths {
		if records[i].asked&missing == 0 {
			continue
		}
		dir := filepath.Dir(path)
		at, seen := places[dir]
		if !seen {
			held, now := r.holding(dir)
			if at, seen = places[held]; !seen {
				at = uint64(len(dirs))
				dirs, holding, latest = append(dirs, held), append(holding, recorded{stamp: now.stamp, length: uint32(len(held)), asked: 1 << List}), append(latest, now.latest)
				places[held] = at
			}
			places[dir] = at
		}
		records[i].stamp = at
	}
	paths, records = append(dirs, paths...), append(holding, records...)
	if slices.ContainsFunc(latest, r.changing) {
		return nil, ErrChanging
	}
	return encodeRecords(paths, records, len(dirs)), nil
}

// holding gives the closest directory that there is of one in which something is missing.
func (r *Recording) holding(dir string) (string, found) {
	for {
		now, above := look(r.fsys, dir, 1<<List), filepath.Dir(dir)
		if now.there || above == dir {
			return dir, now
		}
		dir = above
	}
}

// changing tells whether something may have changed again, after it was read, without having another time.
func (r *Recording) changing(latest time.Time) bool {
	clock := fineClock
	if latest.Nanosecond() == 0 {
		clock = coarseClock
	}
	return latest.After(r.began.Add(-clock))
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

// Changes gives what a record is of and is not as it was then, sorted: files with another content, directories with other
// names in them, and what is there now or is gone. The record has to begin at a multiple of 8 bytes. What a damaged one is
// of is not known, or one of another build of phpkit.
func Changes(fsys fs.FS, record []byte) (paths []string, known bool) {
	records, all, directories, known := recordsOf(record)
	if !known {
		return nil, false
	}
	same := make([]bool, directories)
	for i := range same {
		now := look(fsys, all[i], records[i].asked)
		same[i] = now.there && now.stamp == records[i].stamp
	}
	records, all = records[len(same):], all[len(same):]
	changed := make([]bool, len(records))
	parallel.For(len(records), recordGrain, func(int) func(int) {
		return func(i int) { changed[i] = !records[i].isStill(fsys, all[i], same) }
	})
	for i, path := range all {
		if changed[i] {
			paths = append(paths, strings.Clone(path))
		}
	}
	return paths, true
}

// GoOn has the recording note all that a record is of, for what goes on from what was made of that. It tells whether that is
// known, as Changes does.
func (r *Recording) GoOn(record []byte) (known bool) {
	records, paths, directories, known := recordsOf(record)
	r.lock.Lock()
	defer r.lock.Unlock()
	for i := directories; i < len(records); i++ {
		r.asked[strings.Clone(paths[i])] |= records[i].asked &^ missing
	}
	return known
}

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

// isStill tells whether what is at the path is as it was. Same tells which of the directories are that things were
// missing in.
func (r recorded) isStill(fsys fs.FS, path string, same []bool) bool {
	gone := r.asked&missing != 0
	if gone && same[r.stamp] {
		return true
	}
	now := look(fsys, path, r.asked)
	if gone || !now.there {
		return gone && !now.there
	}
	return now.stamp == r.stamp || r.asked.has(List) && !r.asked.has(Read) && namesIn(fsys, path, r.asked) == r.names
}

// namesIn tells a directory with some names in it, and what these are, from all others.
func namesIn(fsys fs.FS, dir string, asked accesses) uint64 {
	entries, err := fs.ReadDir(fsys, Name(dir))
	if err != nil {
		return 0
	}
	names := binary.LittleEndian.AppendUint64(nil, look(fsys, dir, asked&^(1<<List)).stamp)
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

func look(fsys fs.FS, path string, asked accesses) (now found) {
	name := Name(path)
	var is version
	var target string
	if asked.has(Look) {
		if link, err := fs.Lstat(fsys, name); err == nil && link.Mode()&fs.ModeSymlink != 0 {
			target, _ = fs.ReadLink(fsys, name)
			now.there = true
		}
	}
	info, err := fs.Stat(fsys, name)
	if err == nil {
		now.there = true
		is.kind = uint64(info.Mode().Type())
		if asked.has(Read) || asked.has(Skim) || asked.has(List) {
			is, now.latest = versionOf(info)
		}
	}
	now.stamp = lexer.StampOf(memory.BorrowString(memory.BorrowValueBytes(&is)) + target).Hash
	return now
}

// version tells one version of a file from all others.
type version struct{ kind, size, modified, changed, device, node uint64 }

// plainVersion is of a file system that only tells the size and the time of a file.
func plainVersion(info fs.FileInfo) (version, time.Time) {
	at := info.ModTime()
	return version{kind: uint64(info.Mode().Type()), size: uint64(info.Size()), modified: uint64(at.UnixNano())}, at
}
