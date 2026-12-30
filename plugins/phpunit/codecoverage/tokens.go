package codecoverage

import (
	"sort"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

func (f *file) tokenAt(offset uint32) int {
	return sort.Search(len(f.tokens), func(i int) bool { return f.tokens[i].End > offset })
}

func (f *file) comments(at int) bool {
	return f.tokens[at].Kind == token.Comment || f.tokens[at].Kind == token.DocComment
}

func (f *file) dropped(at int) bool {
	switch f.tokens[at].Kind {
	case token.Whitespace, token.OpenTag, token.Comment, token.DocComment, token.BadCharacter:
		return true
	}
	return false
}

// after gives the next token that the parser of PHP sees.
func (f *file) after(at int) int {
	for at++; at < len(f.tokens) && f.dropped(at); at++ {
	}
	return at
}

func (f *file) before(at int) int {
	for at--; at >= 0 && f.dropped(at); at-- {
	}
	return at
}

func (f *file) commentBefore(at int) (int, bool) {
	for at--; at >= 0 && f.dropped(at); at-- {
		if f.comments(at) {
			return at, true
		}
	}
	return 0, false
}

func (f *file) spanOf(at int) ast.Span {
	return ast.Span{Start: f.tokens[at].Start, End: f.tokens[at].End}
}

// each goes through a list of statements as php-parser has it, from a token on. A closing tag
// and the end of the list, where that ends a block, are statements there when a comment is before
// them. For these it gives the place of the comment's end.
func (f *file) each(list ast.Nodes[ast.Stmt], from int, block bool, statement func(ast.Stmt), empty func(ast.Span)) {
	closes := func(at int) {
		if _, commented := f.commentBefore(at); commented {
			empty(f.spanOf(at))
		}
	}
	at := from
	for _, st := range list.All() {
		for first := f.tokenAt(st.Span().Start); at < first; at++ {
			if f.tokens[at].Kind == token.CloseTag {
				closes(at)
			}
		}
		if st.Kind() == ast.KindNop {
			closes(at)
		} else {
			statement(st)
		}
		at = f.tokenAt(st.Span().End-1) + 1
	}
	for ; at < len(f.tokens) && (f.dropped(at) || f.tokens[at].Kind == token.CloseTag); at++ {
		if f.tokens[at].Kind == token.CloseTag {
			closes(at)
		}
	}
	if !block {
		return
	}
	if comment, commented := f.commentBefore(at); commented {
		end := f.tokens[comment].End
		empty(ast.Span{Start: end, End: end})
	}
}
