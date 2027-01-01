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
// another text, and Done of those that do something else, by the part of that which is another. Read is all where the code
// outside of bodies is another too, on which any body of the file may rest, and Done where what that code does is.
type ChangedBodies struct {
	Read Changed
	Done [BodyParts]Changed
}

// AllBodies are those of a file of which nothing is told apart.
func AllBodies() ChangedBodies {
	all := ChangedBodies{Read: Changed{any: true}}
	for part := range all.Done {
		all.Done[part] = all.Read
	}
	return all
}

// Any tells that it may be any.
func (c ChangedBodies) Any() bool { return c.Read.any }

// Rewriting is how the bodies of two versions of a file differ.
type Rewriting struct {
	was, is lexedFile
	// known tells that there are two versions, and inside that only bodies differ.
	known, inside bool
}

// CompareBodies compares two versions of a file. Who read a body of it has asked the codebase for the member or function
// that it is of.
func CompareBodies(was, is Written) *Rewriting {
	if was.Scan == nil || is.Scan == nil {
		return &Rewriting{}
	}
	r := &Rewriting{was: was.lexed(), is: is.lexed(), known: true}
	r.inside = slices.Equal(r.was.around(), r.is.around())
	return r
}

// Rewritten is a function, or a member of a class, of which both versions have a body.
type Rewritten struct {
	// Class is empty for a function.
	Class   string
	Was, Is Member
}

// Both gives the functions and members of which both versions have one body and these differ, or nothing where more does.
func (r *Rewriting) Both() (both []Rewritten) {
	if !r.known || !r.inside {
		return nil
	}
	pair := func(class string, was, is iter.Seq[Member]) {
		held := map[memberName][]writtenBody{}
		for _, b := range r.was.bodies(was) {
			held[b.key()] = append(held[b.key()], b)
		}
		after := map[memberName]int{}
		bodies := r.is.bodies(is)
		for _, b := range bodies {
			after[b.key()]++
		}
		for _, b := range bodies {
			if before := held[b.key()]; len(before) == 1 && after[b.key()] == 1 && !sameCode(before[0], b) {
				both = append(both, Rewritten{class, before[0].of, b.of})
			}
		}
	}
	pair(token.TextNone, r.was.Scan.Functions(), r.is.Scan.Functions())
	classes := map[string][]ClassLike{}
	for class := range r.was.Scan.Classes() {
		classes[classKey(class.Name())] = append(classes[classKey(class.Name())], class)
	}
	for class := range r.is.Scan.Classes() {
		if before := classes[classKey(class.Name())]; len(before) == 1 {
			pair(class.Name(), before[0].members(), class.members())
		}
	}
	return both
}

// ChangedBodies gives what is asked for that another version of a file changed, of which the codebase has the later one.
func (c *Codebase) ChangedBodies(r *Rewriting) ChangedBodies {
	found := AllBodies()
	if !r.known {
		return found
	}
	found.Read = c.ChangedBodiesBut(r, func(_, _ Member) bool { return false })
	if r.was.Scan.scopeDoesAs(r.is.Scan) {
		for part := range BodyParts {
			found.Done[part] = c.changedBodies(r.was, r.is, func(x, y writtenBody) bool { return x.of.doesPartAs(part, y.of) })
		}
	}
	return found
}

// ChangedBodiesBut gives what ChangedBodies has as Read to who takes some bodies for the same that differ.
func (c *Codebase) ChangedBodiesBut(r *Rewriting, same func(was, is Member) bool) Changed {
	if !r.known || !r.inside {
		return Changed{any: true}
	}
	return c.changedBodies(r.was, r.is, func(x, y writtenBody) bool { return sameCode(x, y) || same(x.of, y.of) })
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

func (b writtenBody) key() memberName { return memberName{b.of.Kind(), b.name()} }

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
	d := difference{d: c.d, changed: map[ask]struct{}{}, classes: map[ask]struct{}{}, members: map[ask][]changedMember{}, telling: map[ask]struct{}{}}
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
				key := inClass{classKey(class.Name()), b.key()}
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
		d.members[class] = append(d.members[class], changedMember{key.memberName, slices.ContainsFunc(slices.Concat(had[key], has[key]), func(b writtenBody) bool { return b.of.marked() })})
		if key.kind == symbols.Method {
			d.add(ofDeclaring.about(key.name))
		}
		if key.mayTellOfObjects() {
			d.telling[class] = struct{}{}
		}
	}
	d.below()
	if len(d.changed) == 0 {
		return Changed{}
	}
	// Who rests on more than is worth telling apart has not named the members.
	d.add(ofFiles.about(token.TextNone))
	d.objects(was.Scan, is.Scan)
	return d.asks()
}

// around gives the code of a file that is outside of its members and functions, with a mark for each function: code may have it
// declared only at times. Which members a class has is for who compares those.
func (f lexedFile) around() []codeToken {
	type declaration struct {
		ast.Span
		marked bool
	}
	var all []declaration
	for m := range f.Scan.Functions() {
		all = append(all, declaration{m.Span(), true})
	}
	for class := range f.Scan.Classes() {
		for m := range class.members() {
			all = append(all, declaration{Span: m.Span()})
		}
	}
	slices.SortFunc(all, func(x, y declaration) int { return cmp.Or(cmp.Compare(x.Start, y.Start), cmp.Compare(y.End, x.End)) })
	var out []codeToken
	next := 0
	for _, t := range f.tokens {
		for next < len(all) && all[next].End <= t.Start {
			next++
		}
		if t.Kind.IsTrivia() {
			continue
		}
		if next < len(all) && all[next].Start <= t.Start {
			if all[next].marked && all[next].Start == t.Start {
				out = append(out, codeToken{})
			}
			continue
		}
		out = append(out, f.code(t))
	}
	return out
}

func (f lexedFile) code(t lexer.Token) codeToken { return codeToken{t.Kind, f.Src[t.Start:t.End]} }

// codeToken is a token with its text, or nothing in place of a function.
type codeToken struct {
	kind token.Kind
	text string
}
