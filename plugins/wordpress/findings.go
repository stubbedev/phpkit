package wordpress

import (
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/types"
)

// findings are all that one file tells of the hooks. The types are of its arena.
type findings struct {
	arena *types.Arena
	hooks []Hook
}

// take adds the hooks that no file before this one documents.
func (s *App) take(_ string, found *findings) phpfile.Sum {
	for _, one := range found.hooks {
		if _, seen := s.hooks[one.Name]; !seen {
			s.hooks[one.Name] = s.arena.Import(one.Argument)
		}
	}
	return found.sum
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	found.arena = coding.Arena(c, found.arena)
	codec.List(c, &found.hooks, func(c *codec.Codec, one *Hook) {
		c.Text(&one.Name)
		coding.Type(c, found.arena, &one.Argument)
	})
}
