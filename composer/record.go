package composer

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/lexer"
)

// Recording has what was asked of a host since it began: its files, its environment, and the home of its user.
type Recording struct {
	host  Host
	files *hostfs.Recording
	lock  sync.Mutex
	asked map[question]answer
}

type questionKind uint8

const (
	askVariable questionKind = iota
	askPrefix
	askHome
)

type question struct {
	Kind questionKind
	Name string
}

// answer has only the stamp of a value, which may be a secret.
type answer struct {
	Is    bool
	Value lexer.Stamp
}

type asked struct {
	question
	answer
}

func (q question) of(host Host) answer {
	switch q.Kind {
	case askVariable:
		value, ok := host.Environ.Lookup(q.Name)
		return answer{ok, lexer.StampOf(value)}
	case askPrefix:
		return answer{Is: host.Environ.HasPrefix(q.Name)}
	}
	home, err := host.PasswdHome()
	return answer{err == nil, lexer.StampOf(home)}
}

// Record begins to note what is asked of a host.
func Record(host Host) *Recording {
	return &Recording{host: host, files: hostfs.Record(host.FS), asked: map[question]answer{}}
}

func (r *Recording) note(q question) {
	r.lock.Lock()
	defer r.lock.Unlock()
	if _, ok := r.asked[q]; !ok {
		r.asked[q] = q.of(r.host)
	}
}

// Host is the host, which notes what it is asked for.
func (r *Recording) Host() Host {
	return Host{FS: r.files.FS(), Environ: recordedEnvironment{r}, PasswdHome: func() (string, error) {
		r.note(question{Kind: askHome})
		return r.host.PasswdHome()
	}}
}

type recordedEnvironment struct{ r *Recording }

func (e recordedEnvironment) Lookup(name string) (string, bool) {
	e.r.note(question{askVariable, name})
	return e.r.host.Environ.Lookup(name)
}

func (e recordedEnvironment) HasPrefix(prefix string) bool {
	e.r.note(question{askPrefix, prefix})
	return e.r.host.Environ.HasPrefix(prefix)
}

// Encode gives what was asked for so far and what the host answers now, for Unchanged. The error is
// hostfs.ErrChanging where a file changed since the recording began.
func (r *Recording) Encode() ([]byte, error) {
	files, err := r.files.Encode()
	if err != nil {
		return nil, err
	}
	r.lock.Lock()
	defer r.lock.Unlock()
	all := make([]asked, 0, len(r.asked))
	for q, a := range r.asked {
		all = append(all, asked{q, a})
	}
	slices.SortFunc(all, func(a, b asked) int { return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name)) })
	questions, err := json.Marshal(all)
	if err != nil {
		return nil, err
	}
	out := binary.LittleEndian.AppendUint64(make([]byte, 0, recordLength+len(files)+len(questions)), uint64(len(files)))
	return append(append(out, files...), questions...), nil
}

// recordLength is what the length of the record of the files takes, which comes first.
const recordLength = 8

// Unchanged tells whether a host answers all that a record is of as it did then. The record has to begin at a multiple
// of 8 bytes. A damaged one, or one of another build of phpkit, is of nothing that is as it was.
func Unchanged(host Host, record []byte) bool {
	if len(record) < recordLength {
		return false
	}
	files, length := record[recordLength:], binary.LittleEndian.Uint64(record)
	if length > uint64(len(files)) {
		return false
	}
	var all []asked
	if err := json.Unmarshal(files[length:], &all); err != nil {
		return false
	}
	for _, one := range all {
		if one.of(host) != one.answer {
			return false
		}
	}
	return hostfs.Unchanged(host.FS, files[:length])
}
