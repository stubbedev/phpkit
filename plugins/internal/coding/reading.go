package coding

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/types"
)

const (
	readingGrain = 64
	errFindings  = "%s: what %s found cannot be read"
)

// Reading is how a plugin finds something in each of many files. What it finds follows from the file alone, and is kept
// together with the project, so that a file is not read again before it changes.
type Reading[F any] struct {
	// By tells what is found from what others find in the same file.
	By string
	// Reads tells of the text of a file whether there may be something in it.
	Reads func(src []byte) bool
	// Find gives what is found in a file, with types of the arena. Any number of them run at the same time.
	Find func(f *phpfile.File, arena *types.Arena) *F
	// Code writes and reads what was found.
	Code func(found *F, c *codec.Codec)
	// Take is given what was found in one file after the other, in their order, but for those in which nothing was. It gives
	// the sum of what it made of that.
	Take func(path string, found *F) phpfile.Sum
}

// Over reads the files.
func (r Reading[F]) Over(files *hostfs.Reader, paths []string) error {
	nothing := r.written(new(F))
	found, errs := make([][]byte, len(paths)), make([]error, len(paths))
	var others []int
	for i, path := range paths {
		if data, known := files.Known(path, r.By); known {
			found[i] = data
		} else if !files.Passed(path) {
			others = append(others, i)
		}
	}
	parallel.For(len(others), readingGrain, func(w int) func(int) {
		own := files
		if w > 0 {
			own = files.Clone()
		}
		arena := types.NewArena()
		return func(at int) {
			i := others[at]
			arena.Reset()
			data, err := r.look(own, paths[i], arena)
			if errs[i] = err; !bytes.Equal(data, nothing) {
				found[i] = data
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for i, data := range found {
		if data == nil {
			continue
		}
		one, c := new(F), codec.Reader(data)
		if r.Code(one, c); !c.Whole() {
			return fmt.Errorf(errFindings, paths[i], r.By)
		}
		files.Found(paths[i], r.By, data)
		if sum := r.Take(paths[i], one); sum != nil {
			files.Made(paths[i], sum)
		}
	}
	return nil
}

func (r Reading[F]) look(files *hostfs.Reader, path string, arena *types.Arena) ([]byte, error) {
	src, err := files.Pick(path, r.Reads)
	if err != nil {
		return nil, hostfs.ReadError(path, err)
	}
	if src == nil {
		return nil, nil
	}
	f, err := phpfile.Parse(path, string(src))
	if err != nil {
		return nil, err
	}
	return r.written(r.Find(f, arena)), f.Close()
}

func (r Reading[F]) written(found *F) []byte {
	return written(func(c *codec.Codec) { r.Code(found, c) })
}
