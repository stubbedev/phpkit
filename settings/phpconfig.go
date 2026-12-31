package settings

import (
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/neon"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

// phpEntries gives what a configuration written in PHP returns as the entries of one in NEON, and
// whether that is all of it: what the file computes from the machine it runs on is left out.
func phpEntries(path, src string) (entries []neon.Entry, all bool, err error) {
	err = phpfile.Inspect(path, src, func(f *phpfile.File) {
		opts := consteval.Symbolic(consteval.IndexRuleFor(token.Latest))
		v, returned := consteval.Prepare(f.Tree, f.Src, f.Names).Run(opts)
		p := phpConfig{all: returned && v.Kind() == consteval.Array}
		if p.all {
			p.items(neon.NoParent, v)
		}
		entries, all = p.entries, p.all
	})
	return entries, all, err
}

type phpConfig struct {
	entries []neon.Entry
	all     bool
}

func (p *phpConfig) items(parent int, of consteval.Value) {
	p.all = p.all && of.Complete()
	for _, item := range of.Items().All() {
		entry := neon.Entry{Parent: parent, Quoted: item.Value.Kind() == consteval.String}
		switch key, named := item.Key.Text(); {
		case named:
			entry.Key = key
		case item.Key.Kind() == consteval.Int:
			entry.Item = true
		default:
			continue
		}
		if item.Value.Kind() == consteval.Array {
			p.entries = append(p.entries, entry)
			p.items(len(p.entries)-1, item.Value)
			continue
		}
		text, known := textOf(item.Value)
		if !known {
			p.all = false
			continue
		}
		entry.Value = text
		p.entries = append(p.entries, entry)
	}
}

// textOf writes a value as NEON has it. A path is one from the directory of the file.
func textOf(v consteval.Value) (string, bool) {
	if path, is := v.Path(); is {
		return path, true
	}
	if on, is := v.Bool(); is {
		if on {
			return token.TextTrue, true
		}
		return token.TextFalse, true
	}
	return v.StringCast()
}
