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
	fsys fs.FS
	// told are those who trace the file system.
	told []traced
	buf  []byte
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
		r.fsys, r.told = t.FS, append(r.told, t)
	}
}

// Clone gives a Reader of the same file system with a buffer of its own.
func (r *Reader) Clone() *Reader { return &Reader{fsys: r.fsys, told: r.told} }

// Read gives the content of a file, which the next Read overwrites.
func (r *Reader) Read(abs string) ([]byte, error) {
	r.tell(abs, Read)
	return r.read(abs)
}

// Pick is Read for a file that is only wanted if its content is interesting, and gives nil otherwise. Who then uses something
// of it tells so with Made, or with Took if that follows from more than the file.
func (r *Reader) Pick(abs string, interesting func(src []byte) bool) ([]byte, error) {
	if r.Passed(abs) {
		return nil, nil
	}
	data, err := r.Peek(abs)
	if err != nil || !interesting(data) {
		return nil, err
	}
	return data, nil
}

// Passed tells whether a file is known to have nothing of interest, so that Pick does not read it.
func (r *Reader) Passed(abs string) bool {
	passed := slices.ContainsFunc(r.told, func(t traced) bool { return t.Passed != nil && t.Passed(abs) })
	if passed {
		r.tell(abs, Skim)
	}
	return passed
}

// Peek is Read for who tells with Made what it makes of the file, if anything.
func (r *Reader) Peek(abs string) ([]byte, error) {
	data, err := r.read(abs)
	if err != nil {
		r.tell(abs, Read)
		return nil, err
	}
	r.tell(abs, Skim)
	return data, nil
}

// Took tells that something was made of what is in a file that Pick or Peek gave.
func (r *Reader) Took(abs string) { r.tell(abs, Read) }

// Made tells what was made of a file that Pick or Peek gave, by a sum that is asked for if anybody wants to know. It is another once
// something else would be made of the file, and 0 if nothing was.
func (r *Reader) Made(abs string, sum func() uint64) {
	if len(r.told) == 0 {
		return
	}
	of := sum()
	if of == 0 {
		return
	}
	for _, t := range r.told {
		if t.Made != nil {
			t.Made(abs, of)
		} else {
			t.asked(abs, Read)
		}
	}
}

// Known gives what the one of that name told with Found of a file, which then need not be read.
func (r *Reader) Known(abs, by string) ([]byte, bool) {
	for _, t := range r.told {
		if t.Known == nil {
			continue
		}
		if data, known := t.Known(abs, by); known {
			r.tell(abs, Skim)
			return data, true
		}
	}
	return nil, false
}

// Found tells what the one of that name found in a file that Pick or Peek gave, if anything, which has to follow from the file alone.
func (r *Reader) Found(abs, by string, data []byte) {
	for _, t := range r.told {
		if t.Found != nil {
			t.Found(abs, by, data)
		}
	}
}

func (r *Reader) tell(abs string, by Access) {
	for _, t := range r.told {
		t.asked(abs, by)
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
