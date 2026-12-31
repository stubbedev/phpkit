package hostfs

import (
	"errors"
	"io"
	"io/fs"
	"slices"
)

const minReadBuffer = 64 << 10

// Reader reads files into a buffer that it uses again.
type Reader struct {
	fsys  fs.FS
	asked []Asked
	// passed tell the files that nothing is of interest in.
	passed []func(abs string) bool
	buf    []byte
}

// NewReader makes a Reader that reads every file into the same buffer. It is for one
// goroutine: Clone makes another.
func NewReader(fsys fs.FS) *Reader {
	r := &Reader{fsys: fsys}
	for {
		t, ok := r.fsys.(traced)
		if !ok {
			return r
		}
		r.fsys, r.asked = t.FS, append(r.asked, t.asked)
		if t.passed != nil {
			r.passed = append(r.passed, t.passed)
		}
	}
}

// Clone gives a Reader of the same file system with a buffer of its own.
func (r *Reader) Clone() *Reader { return &Reader{fsys: r.fsys, asked: r.asked, passed: r.passed} }

// Read gives the content of a file, which the next Read overwrites.
func (r *Reader) Read(abs string) ([]byte, error) {
	r.tell(abs, Read)
	return r.read(abs)
}

// Pick is Read for a file that is only wanted if its content is interesting, and gives nil otherwise. Who then uses something
// of it tells so with Took.
func (r *Reader) Pick(abs string, interesting func(src []byte) bool) ([]byte, error) {
	if slices.ContainsFunc(r.passed, func(passed func(string) bool) bool { return passed(abs) }) {
		r.tell(abs, Skim)
		return nil, nil
	}
	data, err := r.read(abs)
	if err != nil {
		r.tell(abs, Read)
		return nil, err
	}
	r.tell(abs, Skim)
	if !interesting(data) {
		return nil, nil
	}
	return data, nil
}

// Took tells that something was made of what is in a file that Pick gave.
func (r *Reader) Took(abs string) { r.tell(abs, Read) }

func (r *Reader) tell(abs string, by Access) {
	for _, asked := range r.asked {
		asked(abs, by)
	}
}

func (r *Reader) read(abs string) ([]byte, error) {
	if _, ok := r.fsys.(host); ok {
		return r.readHost(abs)
	}
	f, err := r.fsys.Open(Name(abs))
	if err != nil {
		return nil, err
	}
	data, err := r.fill(f.Read)
	if err != nil {
		err = &fs.PathError{Op: opRead, Path: abs, Err: err}
	}
	return data, errors.Join(err, f.Close())
}

func (r *Reader) fill(read func([]byte) (int, error)) ([]byte, error) {
	n := 0
	for {
		if n == len(r.buf) {
			r.buf = slices.Grow(r.buf, max(n, minReadBuffer))
			r.buf = r.buf[:cap(r.buf)]
		}
		m, err := read(r.buf[n:])
		n += m
		if errors.Is(err, io.EOF) {
			return r.buf[:n], nil
		}
		if err != nil {
			return nil, err
		}
	}
}
