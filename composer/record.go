package composer

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"iter"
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
	if _, ok := r.asked[q]; r.asked != nil && !ok {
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

// Asked gives the files that were asked for, as hostfs.Recording.Asked does.
func (r *Recording) Asked() iter.Seq2[string, hostfs.Accesses] { return r.files.Asked() }

// End has the recording note nothing more and forget what it has, for who goes on with the host but keeps nothing.
func (r *Recording) End() {
	r.lock.Lock()
	r.asked = nil
	r.lock.Unlock()
	r.files.End()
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

// Encode gives what was asked for so far and what the host answers now, for Compare. The error is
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

// Since is what a record is of, compared with what there is. It refers to the record.
type Since struct {
	*hostfs.Since
	asked []asked
}

// Compare looks at all that a record is of, as hostfs.Compare does. What changed is not known if that is the environment or
// the home of the user, or of a damaged record or one of another build of phpkit.
func Compare(host Host, record []byte) (since *Since, known bool) {
	record, all, known := parted(record)
	if !known {
		return nil, false
	}
	for _, one := range all {
		if one.of(host) != one.answer {
			return nil, false
		}
	}
	files, known := hostfs.Compare(host.FS, record)
	return &Since{files, all}, known
}

// GoOn has the recording go on from all that was compared, for what goes on from what was made of that.
func (r *Recording) GoOn(from *Since) {
	r.lock.Lock()
	defer r.lock.Unlock()
	for _, one := range from.asked {
		r.asked[one.question] = one.answer
	}
	r.files.GoOn(from.Since)
}

// parted gives the record of the files and what was asked else.
func parted(record []byte) (files []byte, all []asked, whole bool) {
	if len(record) < recordLength {
		return nil, nil, false
	}
	files, length := record[recordLength:], binary.LittleEndian.Uint64(record)
	if length > uint64(len(files)) {
		return nil, nil, false
	}
	if err := json.Unmarshal(files[length:], &all); err != nil {
		return nil, nil, false
	}
	return files[:length], all, true
}
