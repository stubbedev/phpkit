// Package folding finds the parts of a file that a reader can fold away: what is between brackets,
// comments, use statements, heredocs and regions.
package folding

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

type Kind uint8

const (
	// Block is of what is between brackets, and between the first line of a statement and the
	// word that ends it.
	Block Kind = iota
	Heredoc
	// Comment is of one comment, or of those that end with their line and follow each other.
	Comment
	// Imports is of use statements that follow each other.
	Imports
	// Region is of what is between two comments that say region and endregion.
	Region
)

const (
	textBlock   = "block"
	textHeredoc = "heredoc"
	textComment = "comment"
	textImports = "imports"
	textRegion  = "region"

	regionStart = "region"
	regionEnd   = "endregion"
)

var kindTexts = [...]string{Block: textBlock, Heredoc: textHeredoc, Comment: textComment, Imports: textImports, Region: textRegion}

func (k Kind) String() string { return kindTexts[k] }

// Fold is a part of a file. Name is what a region is called.
type Fold struct {
	Span ast.Span
	Kind Kind
	Name string
}

// Of gives the folds of a file, the outer ones before those in them. What begins and ends on the
// same line is among them.
func Of(tree *ast.File, src string) []Fold {
	f := folder{tree: tree, src: src}
	f.tokens()
	f.imports(tree.Program().Stmts())
	slices.SortStableFunc(f.found, func(x, y Fold) int {
		return cmp.Or(cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(y.Span.End, x.Span.End))
	})
	return f.found
}

type bracket struct {
	at     uint32
	closer token.Kind
}

type folder struct {
	tree     *ast.File
	src      string
	found    []Fold
	brackets []bracket
	regions  []Fold
	// comments are those that end with their line, up to now.
	comments ast.Span
	heredoc  uint32
}

func (f *folder) add(kind Kind, at ast.Span) { f.found = append(f.found, Fold{Span: at, Kind: kind}) }

func (f *folder) tokens() {
	for _, t := range f.tree.Tokens(nil, f.src) {
		if t.Start == t.End {
			continue
		}
		if t.Kind == token.Comment {
			f.comment(t)
			continue
		}
		f.commented()
		switch t.Kind {
		case token.DocComment:
			f.add(Comment, ast.Span{Start: t.Start, End: t.End})
		case token.StartHeredoc:
			f.heredoc = t.Start
		case token.EndHeredoc:
			f.add(Heredoc, ast.Span{Start: f.heredoc, End: t.End})
		case token.EndIf, token.EndFor, token.EndForeach, token.EndWhile, token.EndSwitch, token.EndDeclare:
			f.statement(t)
		default:
			f.bracket(t)
		}
	}
	f.commented()
}

func (f *folder) bracket(t lexer.Token) {
	if closer, opens := lexer.ClosedBy(t.Kind); opens {
		f.brackets = append(f.brackets, bracket{t.End, closer})
		return
	}
	n := len(f.brackets) - 1
	for t.Kind == token.RightBrace && n >= 0 && f.brackets[n].closer != t.Kind {
		n-- // what is still being written in a block does not keep it open
	}
	if n >= 0 && f.brackets[n].closer == t.Kind {
		f.add(Block, ast.Span{Start: f.brackets[n].at, End: t.Start})
		f.brackets = f.brackets[:n]
	}
}

func (f *folder) comment(t lexer.Token) {
	line, short := strings.CutPrefix(t.Text(f.src), token.TextLineComment)
	if !short {
		line, short = strings.CutPrefix(line, token.TextHash)
	}
	line = strings.TrimRight(line, token.TextCRLF)
	at := ast.Span{Start: t.Start, End: t.Start + uint32(len(strings.TrimRight(t.Text(f.src), token.TextCRLF)))}
	if !short {
		f.commented()
		f.add(Comment, at)
		return
	}
	switch word, rest := marker(line); word {
	case regionStart:
		f.commented()
		f.regions = append(f.regions, Fold{Span: at, Kind: Region, Name: rest})
	case regionEnd:
		f.commented()
		if n := len(f.regions) - 1; n >= 0 {
			region := f.regions[n]
			region.Span.End = at.End
			f.found, f.regions = append(f.found, region), f.regions[:n]
		}
	default:
		if f.comments.End == 0 {
			f.comments.Start = at.Start
		}
		f.comments.End = at.End
	}
}

// commented ends a run of comments.
func (f *folder) commented() {
	if f.comments.End > 0 {
		f.add(Comment, f.comments)
	}
	f.comments = ast.Span{}
}

// marker gives the first word of a comment, which may have a # before it, and what is behind it.
func marker(line string) (word, rest string) {
	line = strings.TrimPrefix(strings.TrimLeft(line, token.TextSpaces), token.TextHash)
	end := 0
	for end < len(line) && lexer.IsLabelChar(line[end]) {
		end++
	}
	return line[:end], strings.TrimLeft(line[end:], token.TextSpaces)
}

// statement folds one that a word ends, from the end of the line that it begins on.
func (f *folder) statement(end lexer.Token) {
	var whole ast.Span
	ast.Covering(f.tree, ast.Span{Start: end.Start, End: end.End}, func(n ast.Node) bool {
		whole = n.Span()
		return true
	})
	if at, next := token.LineBreak(whole.Text(f.src)); next >= 0 && whole.Start+uint32(at) < end.Start {
		f.add(Block, ast.Span{Start: whole.Start + uint32(at), End: end.Start})
	}
}

func (f *folder) imports(stmts ast.Nodes[ast.Stmt]) {
	var group ast.Span
	grouped := func() {
		if group.End > 0 {
			f.add(Imports, group)
		}
		group = ast.Span{}
	}
	for _, stmt := range stmts.All() {
		if stmt.Kind() == ast.KindUse {
			if group.End == 0 {
				group.Start = stmt.Span().Start
			}
			group.End = stmt.Span().End
			continue
		}
		grouped()
		if ns, ok := ast.As[ast.Namespace](stmt); ok {
			f.imports(ns.Stmts())
		}
	}
	grouped()
}
