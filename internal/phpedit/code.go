package phpedit

import (
	"strings"
	"unicode"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	// NameValue is the name for a value of which nothing tells what it is.
	NameValue    = "value"
	getterPrefix = "get"
	wordBreak    = "_"
	leftBrace    = "{"
	rightBrace   = "}"
)

// NameOf gives a name for the value of an expression, after what it is.
func NameOf(src string, e ast.Expr) string {
	var word string
	if class := ast.ClassName(src, e); class == token.TextNone {
		switch e.Kind() {
		case ast.KindNew:
			word = lexer.LastSegment(ast.ClassName(src, ast.Narrow[ast.New](e).Class()))
		case ast.KindCall:
			word = lexer.LastSegment(ast.FunctionName(src, ast.Narrow[ast.Call](e)))
		default:
			if _, name, _ := ast.MemberAccess(e.Node()); !name.IsNil() && name.Kind() == ast.KindIdentifierExpr {
				word = name.Span().Text(src)
			}
		}
	}
	if len(word) > len(getterPrefix) && strings.HasPrefix(word, getterPrefix) && unicode.IsUpper(rune(word[len(getterPrefix)])) {
		word = word[len(getterPrefix):]
	}
	var out strings.Builder
	for part := range strings.SplitSeq(word, wordBreak) {
		if part == token.TextNone {
			continue
		}
		if out.Len() == 0 {
			if strings.ToUpper(part) == part {
				part = strings.ToLower(part)
			}
			out.WriteString(strings.ToLower(part[:1]) + part[1:])
		} else {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	if name := out.String(); lexer.IsLabel(name) && name != token.TextThis {
		return name
	}
	return NameValue
}

// Ends tells whether control never gets behind a statement.
func Ends(s ast.Node) bool {
	switch s.Kind() {
	case ast.KindReturn:
		return true
	case ast.KindExprStmt:
		kind := ast.Narrow[ast.ExprStmt](s).Expr().Kind()
		return kind == ast.KindThrow || kind == ast.KindExit
	case ast.KindBlock:
		stmts := ast.Narrow[ast.Block](s).Stmts()
		return stmts.Len() > 0 && Ends(stmts.At(stmts.Len()-1).Node())
	case ast.KindIf:
		n := ast.Narrow[ast.If](s)
		all := !n.Else().IsNil() && Ends(n.Then().Node()) && Ends(n.Else().Node())
		for _, other := range n.ElseIfs().All() {
			all = all && Ends(other.Body().Node())
		}
		return all
	case ast.KindTry:
		n := ast.Narrow[ast.Try](s)
		all := Ends(n.Body().Node())
		for _, c := range n.Catches().All() {
			all = all && Ends(c.Body().Node())
		}
		return all || !n.Finally().IsNil() && Ends(n.Finally().Node())
	}
	return false
}

// opening gives where the body of a class begins.
func opening(src string, decl ast.Node) uint32 {
	from := decl.Span().Start
	if c, ok := ast.As[ast.ClassDecl](decl); ok && !c.Args().IsNil() {
		from = c.Args().Span().End
	}
	return from + uint32(strings.IndexByte(src[from:], token.CharLeftBrace)) + 1
}

// First puts a member before all others of a class, with an empty line behind it unless the
// line of the one that follows is alike. It also gives where in the edit the member is.
func First(src string, decl ast.Node, member string, alike func(line string) bool) (edit ast.TextEdit, at int) {
	opens := opening(src, decl)
	before := token.TextNewline + Indentation(src, decl.Span().Start) + Step
	text := before + member
	if rest := strings.TrimLeft(src[opens:], Blanks); !strings.HasPrefix(rest, token.TextNewline) {
		text += before
	} else if !alike(firstLine(strings.TrimLeft(rest, Spaces))) {
		text += token.TextNewline
	}
	return Insertion(opens, text), len(before)
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, token.TextNewline)
	return line
}

// Last puts a member behind all others of a class whose closing brace is at an offset.
func Last(src string, end uint32, indent, member string) ast.TextEdit {
	body := strings.TrimRight(src[:end], Spaces)
	text := token.TextNewline
	if !strings.HasSuffix(body, leftBrace) {
		text += token.TextNewline
	}
	return ast.TextEdit{Span: ast.Span{Start: uint32(len(body)), End: end}, Text: text + Indented(member, indent+Step) + token.TextNewline + indent}
}

// Names tells whether a text has a name that is not a part of a longer one.
func Names(text, name string) bool {
	partOf := func(c byte) bool { return lexer.IsLabelChar(c) || c == token.CharBackslash }
	for from := 0; ; {
		at := strings.Index(text[from:], name)
		if at < 0 {
			return false
		}
		at += from
		end := at + len(name)
		if (at == 0 || !partOf(text[at-1])) && (end == len(text) || !partOf(text[end])) {
			return true
		}
		from = end
	}
}

// Statements gives those of a node that is a list of them.
func Statements(n ast.Node) ast.Nodes[ast.Stmt] {
	switch n.Kind() {
	case ast.KindProgram:
		return ast.Narrow[ast.Program](n).Stmts()
	case ast.KindNamespace:
		return ast.Narrow[ast.Namespace](n).Stmts()
	case ast.KindBlock:
		return ast.Narrow[ast.Block](n).Stmts()
	case ast.KindCase:
		return ast.Narrow[ast.Case](n).Stmts()
	}
	return ast.Nodes[ast.Stmt]{}
}

// Statement widens the place of whole statements to what goes with them: their lines, and one of
// the empty lines around them.
func Statement(src string, at ast.Span) ast.Span {
	lines := Lines(src, at)
	if !strings.HasSuffix(src[:lines.Start], token.TextNewline) || !strings.HasSuffix(src[:lines.End], token.TextNewline) {
		return lines
	}
	next, _, _ := strings.Cut(src[lines.End:], token.TextNewline)
	next = strings.Trim(next, Spaces)
	switch {
	case next != token.TextNone && !strings.HasPrefix(next, rightBrace):
	case strings.HasSuffix(src[:lines.Start], token.TextNewline+token.TextNewline):
		lines.Start--
	case next == token.TextNone && strings.HasSuffix(src[:lines.Start], leftBrace+token.TextNewline) && lines.End < uint32(len(src)):
		lines.End++
	}
	return lines
}

// Dedented gives a text of whole statements for another indentation. It stays as it is when a
// text over several lines is in it, whose white space counts.
func Dedented(src string, version token.Version, at ast.Span, was, indent string) string {
	text := at.Text(src)
	if was == indent {
		return text
	}
	for _, t := range lexer.Lex(src, version) {
		if t.Start >= at.Start && t.Start < at.End && (t.Kind == token.ConstantString || t.Kind == token.EncapsedAndWhitespace || t.Kind == token.StartHeredoc) && strings.Contains(t.Text(src), token.TextNewline) {
			return text
		}
	}
	return strings.ReplaceAll(text, token.TextNewline+was, token.TextNewline+indent)
}
