package session

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

// Included gives the path of the file that an include in the file at path runs, whether it is there
// or not. It is not known for a path of which a part is not. One that is relative, and that no file
// of the project is found by, is taken to start at the directory of the file, where PHP looks last.
// The Inspection is one of InspectUses.
func (i Inspection) Included(path string, include ast.Include) (string, bool) {
	for _, use := range i.Uses(include.Node().ID()) {
		if use.Kind == analyzer.UseInclude && use.Known() {
			return use.Name, true
		}
	}
	dir := filepath.Dir(path)
	var written strings.Builder
	for _, part := range i.Text(include.Operand().ID()) {
		if part.Of != 0 {
			return token.TextNone, false
		}
		switch part.Kind {
		case consteval.PartText:
			written.WriteString(part.Text)
		case consteval.PartDir:
			written.WriteString(filepath.Join(dir, part.Text))
		case consteval.PartFile:
			written.WriteString(path)
		}
	}
	to := written.String()
	if to == token.TextNone {
		return token.TextNone, false
	}
	if !filepath.IsAbs(to) && !os.IsPathSeparator(to[0]) {
		to = filepath.Join(dir, to)
	}
	return hostfs.OnVolumeOf(to, path), true
}
