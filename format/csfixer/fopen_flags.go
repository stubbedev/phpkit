package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	fopenModes     = "acrwx"
	fopenFlagSet   = "abcertwx"
	fopenUpdates   = "+"
	fopenBinary    = "b"
	fopenText      = "t"
	fopenArguments = 4
)

var onStringArgument = onAll{token.Identifier, token.ConstantString}

type fopenFlags struct {
	onAll
	binary bool
}

func newFopenFlags(o *options) fixer {
	return fopenFlags{onStringArgument, o.flag(optionBMode, true)}
}

func (r fopenFlags) fix(f *file) {
	f.eachFopenMode(func(mode string) string {
		mode = strings.ReplaceAll(mode, fopenText, token.TextNone)
		if !r.binary {
			return strings.ReplaceAll(mode, fopenBinary, token.TextNone)
		}
		if strings.Contains(mode, fopenBinary) {
			return mode
		}
		return mode + fopenBinary
	})
}

// eachFopenMode makes the mode of each call of fopen that has it as a plain string what a function
// gives for it.
func (f *file) eachFopenMode(edit func(mode string) string) {
	for start := 0; ; {
		_, open, end, ok := f.FindCall(functionFopen, start, f.Len()-1)
		if !ok {
			return
		}
		start = open
		arguments := f.Arguments(open, end)
		if len(arguments) < 2 || len(arguments) > fopenArguments {
			continue
		}
		mode := f.trimmed(arguments[1])
		text := f.At(mode.Start)
		if mode.Start != mode.End || !text.Is(token.ConstantString) {
			continue
		}
		quote := strings.IndexAny(text.Text, quoteChars) + 1
		last := len(text.Text) - 1
		if was := text.Text[quote:last]; isFopenMode(was) {
			f.SetText(mode.Start, text.Text[:quote]+edit(was)+text.Text[last:])
		}
	}
}

// isFopenMode tells whether a text has only flags of fopen, each once, with a + after none but a mode.
func isFopenMode(mode string) bool {
	if mode == token.TextNone || mode[0] == token.CharPlus {
		return false
	}
	for i := range len(mode) {
		if mode[i] == token.CharPlus {
			if strings.IndexByte(fopenModes, mode[i-1]) < 0 {
				return false
			}
			continue
		}
		if strings.IndexByte(fopenFlagSet, mode[i]) < 0 || strings.IndexByte(mode[:i], mode[i]) >= 0 {
			return false
		}
	}
	return true
}
