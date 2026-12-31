package codex

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Written is one version of a file with its text.
type Written struct {
	Scan *File
	Src  string
}

// ChangedBodies are the asks for members and functions that a new version of a file has other bodies for: Read of those with
// another text, and Done of those that do something else as far as Member.Body tells. Read is all where the code outside of
// bodies is another too, on which any body of the file may rest, and Done where what that code does is.
type ChangedBodies struct{ Read, Done Changed }

// AllBodies are those of a file of which nothing is told apart.
func AllBodies() ChangedBodies { return ChangedBodies{Changed{any: true}, Changed{any: true}} }

// ChangedBodies compares two versions of a file, of which the codebase has the later one. Who read a body of the file
// has asked the codebase for the member or function that it is of.
func (c *Codebase) ChangedBodies(was, is Written) ChangedBodies {
	if was.Scan == nil || is.Scan == nil {
		return AllBodies()
	}
	found := AllBodies()
	wasLexed, isLexed := was.lexed(), is.lexed()
	if slices.Equal(wasLexed.around(), isLexed.around()) {
		found.Read = c.changedBodies(wasLexed, isLexed, sameCode)
	}
	if was.Scan.scopeDoesAs(is.Scan) {
		found.Done = c.changedBodies(wasLexed, isLexed, func(x, y writtenBody) bool { return Body{x.of}.DoesAs(Body{y.of}) })
	}
	return found
}

// lexedFile is a version of a file with its tokens.
type lexedFile struct {
	Written
	tokens []lexer.Token
}

func (w Written) lexed() lexedFile { return lexedFile{w, lexer.Lex(w.Src, w.Scan.version)} }

// writtenBody is a member with the file that it is in.
type writtenBody struct {
	of Member
	in lexedFile
}

func (b writtenBody) name() string {
	if b.of.Kind() == symbols.Method || b.of.from == fileFunctions {
		return token.ToLowerASCII(b.of.Name())
	}
	return b.of.Name()
}

func (b writtenBody) src() string { return b.of.Span().Text(b.in.Src) }

// code gives the tokens of the body, with those comments that may tell of its code.
func (b writtenBody) code() (code []codeToken) {
	at := b.of.Span()
	first, _ := slices.BinarySearchFunc(b.in.tokens, at.Start, func(t lexer.Token, start uint32) int { return cmp.Compare(t.Start, start) })
	for _, t := range b.in.tokens[first:] {
		if t.Start >= at.End {
			break
		}
		if one := b.in.code(t); !t.Kind.IsTrivia() || strings.IndexByte(one.text, token.CharAt) >= 0 {
			code = append(code, one)
		}
	}
	return code
}

// sameCode tells whether two bodies are written alike but for white space, which tells all that they do but for the line
// that they are in.
func sameCode(x, y writtenBody) bool {
	src := x.src()
	return (src == y.src() || slices.Equal(x.code(), y.code())) && !strings.Contains(token.ToLowerASCII(src), token.TextLineConst)
}

func (f lexedFile) bodies(members iter.Seq[Member]) (all []writtenBody) {
	for m := range members {
		all = append(all, writtenBody{m, f})
	}
	return all
}

func (c *Codebase) changedBodies(was, is lexedFile, same func(x, y writtenBody) bool) Changed {
	d := difference{d: c.d, changed: map[ask]struct{}{}, classes: map[ask]struct{}{}, members: map[ask][]memberName{}}
	for _, b := range unlike(was.bodies(was.Scan.Functions()), is.bodies(is.Scan.Functions()), writtenBody.name, same) {
		d.add(ofFunction.about(b))
	}
	type inClass struct {
		class string
		memberName
	}
	inClasses := func(w lexedFile) (keys []inClass, held map[inClass][]writtenBody) {
		held = map[inClass][]writtenBody{}
		for class := range w.Scan.Classes() {
			for _, b := range w.bodies(class.members()) {
				key := inClass{classKey(class.Name()), memberName{b.of.Kind(), b.name()}}
				keys, held[key] = append(keys, key), append(held[key], b)
			}
		}
		return keys, held
	}
	before, had := inClasses(was)
	after, has := inClasses(is)
	seen := map[inClass]struct{}{}
	for _, key := range slices.Concat(before, after) {
		if _, twice := seen[key]; twice || slices.EqualFunc(had[key], has[key], same) {
			continue
		}
		seen[key] = struct{}{}
		class := ofClass.about(key.class)
		d.members[class] = append(d.members[class], key.memberName)
		if key.kind == symbols.Method {
			d.add(ofDeclaring.about(key.name))
		}
		d.objects = d.objects || key.tellsOfObjects()
	}
	d.below()
	if len(d.changed) == 0 {
		return Changed{}
	}
	// Who rests on more than is worth telling apart has not named the members.
	d.add(ofFiles.about(token.TextNone))
	if d.objects {
		d.add(ofObjects.about(token.TextNone))
	}
	return d.asks()
}

// around gives the code of a file that is outside of its members and functions, with a mark for each of these.
func (f lexedFile) around() []codeToken {
	var spans []ast.Span
	for m := range f.Scan.Functions() {
		spans = append(spans, m.Span())
	}
	for class := range f.Scan.Classes() {
		for m := range class.members() {
			spans = append(spans, m.Span())
		}
	}
	slices.SortFunc(spans, func(x, y ast.Span) int { return cmp.Or(cmp.Compare(x.Start, y.Start), cmp.Compare(y.End, x.End)) })
	var out []codeToken
	next := 0
	for _, t := range f.tokens {
		for next < len(spans) && spans[next].End <= t.Start {
			next++
		}
		if t.Kind.IsTrivia() {
			continue
		}
		if next < len(spans) && spans[next].Start <= t.Start {
			if spans[next].Start == t.Start {
				out = append(out, codeToken{})
			}
			continue
		}
		out = append(out, f.code(t))
	}
	return out
}

func (f lexedFile) code(t lexer.Token) codeToken { return codeToken{t.Kind, f.Src[t.Start:t.End]} }

// codeToken is a token with its text, or nothing in place of a member.
type codeToken struct {
	kind token.Kind
	text string
}
