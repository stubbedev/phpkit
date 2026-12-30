package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type statementIndentation struct {
	always
	stickComment bool
	// ofBraces tells that the rule is part of braces, which leaves some lines as they are.
	ofBraces bool
}

func newStatementIndentation(o *options) fixer {
	return statementIndentation{stickComment: o.flag(optionStickCommentToNextContinuousControlStatement, false)}
}

type indentScopeKind uint8

const (
	scopeBlock indentScopeKind = iota
	scopeSignature
	scopeStatement
)

// indentScope is a block, the head of one, or a statement that the lines at a place are in.
type indentScope struct {
	kind indentScopeKind
	// skip tells that the lines of the scope keep the indent that they have.
	skip bool
	// end is the place that ends the scope, which is part of it when endInside.
	end       int
	endInside bool
	// was is the indent of the line that the scope starts on, and now the one that a statement gets.
	was, now string
	// indented tells that the lines of the scope have one indent more.
	indented bool
}

type statementIndenter struct {
	*file
	stickComment bool
	ofBraces     bool
	scopes       []indentScope
	// lineIndent is the indent of the line, and was and now that of the last line of a block.
	lineIndent, was, now string
	// bareBlocks has the places where a statement starts that is the body of a control structure.
	bareBlocks map[int]bool
	// alternatives and cases have the places of the : that start a block, with those of the keyword.
	alternatives map[int]int
	cases        map[int]bool
}

var (
	signatureStarts = tokens.Classy.With(token.Use, token.If, token.Else, token.ElseIf, token.For, token.Foreach,
		token.While, token.Do, token.Switch, token.Case, token.Default, token.Try, token.Extends, token.Implements,
		token.Const, token.Match)
	maybeWithoutBraces = tokens.SetOf(token.If, token.Else, token.ElseIf, token.For, token.Foreach, token.While, token.Do)
	indentedSignatures = tokens.SetOf(token.Extends, token.Implements, token.Const, token.Case)
	signatureEnds      = tokens.SetOf(token.LeftBrace, token.Semicolon, token.DoubleArrow, token.Implements)
	blockStarts        = tokens.SetOf(token.LeftBrace, tokens.DestructuringOpen, tokens.UseTrait, tokens.GroupImportOpen, tokens.HookOpen, token.Attribute)
	statementStops     = tokens.SetOf(token.Semicolon, token.Comma, token.RightBrace, token.CloseTag)
	betweenStatements  = statementStops.Or(tokens.Comments).With(token.OpenTag, tokens.AttributeClose)
	elseBranches       = tokens.SetOf(token.Else, token.ElseIf)
	visibilities       = tokens.SetOf(token.Var, token.Public, token.Protected, token.Private)
	lastModifiers      = visibilities.With(token.Static, token.Readonly)
	notPropertyAfter   = lastModifiers.With(token.Const, token.Function)
)

func (r statementIndentation) fix(f *file) {
	end := f.Len() - 1
	if f.At(end).IsWhitespace() {
		end--
	}
	indent := tokens.TrailingIndent(f.LineBreakText(0))
	if tag, space := f.At(0), f.At(1); r.ofBraces && tag.Is(token.OpenTag) && tokens.Newlines(tag.Text) > 0 && space.IsWhitespace() {
		if blanks := space.Text[len(strings.TrimRight(space.Text, token.TextBlanks)):]; blanks != token.TextNone {
			indent = blanks
		}
	}
	in := &statementIndenter{
		file:         f,
		stickComment: r.stickComment,
		ofBraces:     r.ofBraces,
		scopes:       []indentScope{{kind: scopeBlock, end: end, endInside: true, was: indent}},
		lineIndent:   indent,
		bareBlocks:   map[int]bool{},
		alternatives: map[int]int{},
		cases:        map[int]bool{},
	}
	for i := 0; i < f.Len() && len(in.scopes) > 0; i++ {
		in.visit(i)
	}
}

func (r *statementIndenter) scope() *indentScope {
	return &r.scopes[len(r.scopes)-1]
}

func (r *statementIndenter) enter(s indentScope) {
	r.scopes = append(r.scopes, s)
}

// leave ends the scopes that a place is after or at the end of.
func (r *statementIndenter) leave(i int) {
	for len(r.scopes) > 0 && i >= r.scope().end {
		r.scopes = r.scopes[:len(r.scopes)-1]
	}
}

func (r *statementIndenter) visit(i int) {
	t := r.At(i)
	if r.bareBlocks[i] {
		r.enter(indentScope{
			kind: scopeBlock, end: r.statementEnd(i, r.Len()-1) + 1, endInside: true, was: r.lineIndent, indented: true,
		})
	}
	_, alternative := r.alternatives[i]
	ofArray := t.Is(tokens.ArrayBracketOpen) || t.Is(token.LeftParen) && r.At(r.Prev(i)).Is(token.Array)
	property := r.startsProperty(i)
	switch {
	case t.In(blockStarts), t.Is(token.LeftParen) && !ofArray, alternative, r.cases[i]:
		r.enterBlock(i)
		r.leave(i)
	case ofArray:
		r.enter(indentScope{kind: scopeStatement, skip: true, end: r.BlockEnd(i), endInside: true, was: r.was, now: r.now})
	case property, t.In(signatureStarts):
		end := r.signatureEnd(i)
		r.enter(indentScope{
			kind: scopeSignature, end: end, endInside: true, was: r.lineIndent, indented: property || t.In(indentedSignatures),
		})
	case t.Is(token.Function):
		r.enter(indentScope{kind: scopeSignature, end: r.functionHeadEnd(i), endInside: true, was: r.lineIndent})
	case t.IsWhitespace():
		if tokens.Newlines(r.tagSpaceBefore(i)+t.Text) > 0 && !r.keepsComment(i+1) {
			r.indentLine(i)
		}
	case r.At(i - 1).Is(token.OpenTag):
		if tokens.Newlines(r.At(i-1).Text) > 0 && !r.keepsComment(i+1) {
			r.indentLine(i)
			r.visitCode(i, t)
		}
	default:
		r.visitCode(i, t)
	}
}

func (r *statementIndenter) visitCode(i int, t tokens.Token) {
	if r.HasLineBreak(i) {
		r.lineIndent = tokens.TrailingIndent(r.LineBreakText(i))
	}
	r.leave(i)
	if len(r.scopes) == 0 || t.In(betweenStatements) || r.scope().kind != scopeBlock {
		return
	}
	if end := r.statementEnd(i, r.scope().end); end != i {
		r.enter(indentScope{kind: scopeStatement, end: end, was: r.was, now: r.now, indented: true})
	}
}

func (r *statementIndenter) enterBlock(i int) {
	s := indentScope{kind: scopeBlock, end: i, endInside: true, was: r.lineIndent, indented: true}
	if before := r.scope(); before.kind == scopeSignature {
		s.was = before.was
	}
	s.skip = r.ofBraces && r.At(r.Prev(r.Prev(i))).In(tokens.Functions)
	switch t := r.At(i); {
	case t.Is(tokens.UseTrait):
		s.end = r.NextOf(i, semicolon)
	case t.Is(tokens.DestructuringOpen):
		s.end = r.NextOf(i, tokens.SetOf(tokens.DestructuringClose))
	case t.Is(tokens.HookOpen):
		s.end = r.NextOf(i, tokens.SetOf(tokens.HookClose))
	case !t.Is(token.Colon):
		s.end = r.BlockEnd(i)
	case r.cases[i]:
		s.end, s.endInside = r.caseEnd(i)
	case r.IsAlternativeColon(i):
		s.end = r.AlternativeEnd(r.alternatives[i])
	}
	r.enter(s)
}

// signatureEnd gives the place that ends the head of the structure that starts at a place, and notes
// where its body starts when that is not in braces.
func (r *statementIndenter) signatureEnd(start int) int {
	first := r.At(start)
	space, condition := tokens.None, start
	ternaries := 0
	i := start + 1
	for ; i < r.Len(); i++ {
		t := r.At(i)
		switch {
		case t.Is(token.LeftParen):
			i = r.BlockEnd(i)
			condition = i
		case t.Is(tokens.ArrayBracketOpen):
			i = r.BlockEnd(i)
		case t.In(signatureEnds):
			return i
		case t.Is(token.Question):
			ternaries++
		case t.Is(token.Colon) && ternaries > 0:
			ternaries--
		case t.Is(token.Colon):
			if first.In(caseLabels) {
				r.cases[i] = true
			} else {
				r.alternatives[i] = start
			}
			return i
		case !first.In(maybeWithoutBraces):
		case t.IsWhitespace():
			space = i
		case !t.IsComment():
			if space != tokens.None {
				i = space
			}
			r.bareBlocks[i] = true
			return condition
		}
	}
	return i
}

func (r *statementIndenter) functionHeadEnd(i int) int {
	for i++; i < r.Len() && !r.At(i).In(bodyOrEnd); i++ {
		if r.At(i).Is(token.LeftParen) {
			i = r.BlockEnd(i)
		}
	}
	return i
}

// tagSpaceBefore gives the white space of a tag right before a place.
func (r *statementIndenter) tagSpaceBefore(i int) string {
	tag := r.At(i - 1)
	if !tag.Is(token.OpenTag) {
		return token.TextNone
	}
	return tag.Text[len(strings.TrimRight(tag.Text, token.TextSpaces)):]
}

// indentLine gives the line that starts with the white space at a place, or right before it, its indent.
func (r *statementIndenter) indentLine(i int) {
	t, tagSpace := r.At(i), r.tagSpaceBefore(i)
	space, next := tagSpace, i
	if t.IsWhitespace() {
		space += t.Text
		next++
	}
	if s := r.scope(); s.kind == scopeStatement {
		space = swapLastIndent(space, s.was, s.now, atTextEnd)
	} else {
		r.was = tokens.TrailingIndent(space)
		indent := r.was
		if !s.skip {
			indent = s.was
			if s.indented && r.isInside(next, s) {
				indent += r.Indent
			}
		}
		space = setLastIndent(space, indent)
		r.now = tokens.TrailingIndent(space)
	}
	r.lineIndent = tokens.TrailingIndent(space)
	after := i + 1
	if r.EnsureSpaceAt(i, 0, strings.TrimPrefix(space, tagSpace)) {
		after++
	}
	if comment := r.At(after); comment.IsComment() {
		r.SetText(after, swapLineIndents(comment.Text, r.was, r.now))
	}
}

// keepsComment tells whether the token at a place is a comment that braces does not indent: code that is
// commented out, or one of several lines of comments with code between them.
func (r *statementIndenter) keepsComment(i int) bool {
	comment := r.At(i)
	if !r.ofBraces || !comment.IsComment() || strings.HasPrefix(comment.Text, token.TextBlockCommentStart) {
		return false
	}
	text := strings.TrimPrefix(strings.TrimPrefix(comment.Text, textHashComment), token.TextLineComment)
	if text == token.TextNone || strings.HasPrefix(text, r.Indent) {
		return true
	}
	first, last := r.farthestComment(i, r.PrevOf), r.farthestComment(i, r.NextOf)
	for at := first + 1; at < last; at++ {
		if t := r.At(at); !t.IsWhitespace() && !t.IsComment() {
			return true
		}
	}
	return false
}

// farthestComment gives the place of the last of the comments of one line that follow each other from a
// place on, with nothing more than one end of a line between two of them.
func (r *statementIndenter) farthestComment(i int, sibling func(int, tokens.Set) int) int {
	for {
		next := sibling(i, tokens.SetOf(token.Comment))
		for next != tokens.None && strings.HasPrefix(r.At(next).Text, token.TextBlockCommentStart) {
			next = sibling(next, tokens.SetOf(token.Comment))
		}
		if next == tokens.None {
			return i
		}
		lines := 0
		for at := min(i, next) + 1; at < max(i, next); at++ {
			if t := r.At(at); t.IsWhitespace() {
				lines += tokens.Newlines(t.Text)
			}
		}
		if lines > 1 {
			return i
		}
		i = next
	}
}

// isInside tells whether the line that starts with the code at a place belongs to a scope, and not to
// what ends it.
func (r *statementIndenter) isInside(i int, s *indentScope) bool {
	first, newline := tokens.None, tokens.None
	for ; i < r.Len(); i++ {
		if t := r.At(i); !t.IsWhitespace() {
			if first == tokens.None {
				first = i
			}
		} else if tokens.Newlines(t.Text) > 0 {
			newline = i
			break
		}
	}
	end := s.end
	if !s.endInside {
		end++
	}
	if (first == tokens.None || first >= end) && (newline == tokens.None || newline >= end) {
		return false
	}
	if !r.stickComment || !r.At(first).Is(token.Comment) {
		return true
	}
	closing := r.Next(first)
	return !r.At(closing).Is(token.RightBrace) || r.At(r.Prev(first)).Is(token.LeftBrace) || !r.At(r.Next(closing)).In(elseBranches)
}

// statementEnd gives the place of the last token of the statement that starts at a place, or of the
// block that it is in.
func (r *statementIndenter) statementEnd(i, blockEnd int) int {
	ifs, dos := 0, 0
	for ; i <= blockEnd; i++ {
		t := r.At(i)
		switch {
		case t.Is(token.If) && !r.At(r.Prev(i)).Is(token.Else):
			ifs++
			continue
		case t.Is(token.Do):
			dos++
			continue
		case t.In(nestedStarts):
			i = r.BlockEnd(i)
			t = r.At(i)
		}
		if !t.In(statementStops) {
			continue
		}
		next := r.Next(i)
		switch after := r.At(next); {
		case ifs > 0 && after.In(elseBranches):
			if after.Is(token.Else) && !r.At(r.Next(next)).Is(token.If) {
				ifs--
			}
			i = next
		case dos > 0 && after.Is(token.While):
			dos--
			i = next
		default:
			return r.PrevNonSpace(i)
		}
	}
	return r.Prev(blockEnd)
}

// caseEnd gives the place that ends the case whose : is at a place, and whether it is that of the next
// case.
func (r *statementIndenter) caseEnd(colon int) (int, bool) {
	for i := colon; i < r.Len(); i++ {
		switch t := r.At(i); {
		case t.Is(token.Switch):
			open := r.Next(r.BlockEnd(r.Next(i)))
			if r.At(open).Is(token.Colon) {
				i = r.AlternativeEnd(i)
			} else {
				i = r.BlockEnd(open)
			}
		case t.Is(token.LeftBrace):
			i = r.BlockEnd(i)
		case t.In(caseLabels):
			return i, true
		case t.In(switchEnds):
			return r.PrevNonSpace(i), false
		}
	}
	return colon, true
}

// startsProperty tells whether the last modifier of a property is at a place.
func (r *statementIndenter) startsProperty(i int) bool {
	if !r.At(i).In(lastModifiers) {
		return false
	}
	if next := r.Next(i); next == tokens.None || r.At(next).In(notPropertyAfter) {
		return false
	}
	for ; r.At(i).In(lastModifiers); i = r.Prev(i) {
		if r.At(i).In(visibilities) {
			return true
		}
	}
	return false
}
