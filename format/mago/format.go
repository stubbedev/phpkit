// Package mago formats PHP as mago does, by the settings of a mago.toml.
package mago

import (
	"sync"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// Formatter formats files. It can be used from several goroutines.
type Formatter struct {
	version token.Version
	set     Settings
}

// workspace is the memory that serves one file after another.
type workspace struct {
	parser  tree.Parser
	printer printer
	builder *layout.Builder
	output  layout.Printer
}

var workspaces = sync.Pool{New: func() any { return &workspace{builder: layout.NewBuilder()} }}

// New gives a formatter for code that is written for a version of PHP.
func New(version token.Version, set Settings) *Formatter {
	return &Formatter{version: version, set: set}
}

// Formatter gives the formatter that the configuration asks for.
func (c Config) Formatter() *Formatter { return New(c.PHPVersion, c.Settings) }

// Format gives the text of a file as it is laid out. One that PHP cannot parse is an error, and its text
// stays as it is.
func (f *Formatter) Format(path, src string) (string, error) {
	w := workspaces.Get().(*workspace)
	defer workspaces.Put(w)
	t, err := w.parser.Parse(path, src, f.version)
	if err != nil || ignoresFile(t) {
		return src, err
	}
	w.builder.Reset()
	w.printer.start(t, w.builder, f.version, f.set)
	return w.output.Print(w.builder, w.printer.program(), f.set.Printer()), nil
}
