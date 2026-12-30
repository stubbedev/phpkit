package refactor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	titlePullUp = "Move to %s"
)

// pullUp moves a method or a constant to the class that the class around it extends.
func (w *work) pullUp() {
	k, _, ok := w.class()
	if !ok || k.Decl().Kind() != symbols.Class {
		return
	}
	parent, ok := w.in.Class(k.Decl().Parent())
	if !ok || !slices.Contains(w.s.Files(), parent.Decl().File().Path()) {
		return
	}
	var member ast.Node
	var modifiers ast.Nodes[ast.Modifier]
	var kind symbols.MemberKind
	var name ast.Span
	if m, _ := innermost[ast.Method](w.chain); !m.IsNil() {
		member, modifiers, kind, name = m.Node(), m.Modifiers(), symbols.Method, m.Name().Span()
		if m.Attrs().Len() > 0 || m.Body().IsNil() {
			return
		}
	} else if c, _ := innermost[ast.ClassConst](w.chain); !c.IsNil() && c.Items().Len() == 1 {
		member, modifiers, kind, name = c.Node(), c.Modifiers(), symbols.Constant, c.Items().At(0).Name().Span()
		if c.Attrs().Len() > 0 {
			return
		}
	} else {
		return
	}
	word := w.text(name)
	if !name.Covers(w.at) || strings.HasPrefix(word, token.TextMagicPrefix) || !w.fits(parent, k, kind, word) || !w.usable(member, parent) {
		return
	}
	path := parent.Decl().File().Path()
	there, err := w.s.InspectUses(path)
	if err != nil || !there.Tree.Clean() || there.Scan.StrictTypes() != w.seen.Scan.StrictTypes() {
		return
	}
	target := &work{s: w.s, in: w.in, path: path, seen: there}
	end := parent.Decl().Span().End - 1
	from := member.Span()
	if doc := ast.DocOf(member); doc != (ast.Span{}) {
		from.Start = min(from.Start, doc.Start)
	}
	text, ok := carry(w, from, target, end, nil)
	if !ok || there.Src[end] != token.CharRightBrace {
		return
	}
	if hasModifier(modifiers, token.Private) {
		at := strings.LastIndex(text[:len(text)-len(w.text(member.Span()))], token.TextBlockCommentEnd) + 1
		text = text[:at] + strings.Replace(text[at:], token.TextPrivate, token.TextProtected, 1)
	}
	outer := phpedit.Indentation(there.Src, end)
	was := phpedit.Indentation(w.seen.Src, from.Start)
	if was != outer+phpedit.Step {
		return
	}
	body := strings.TrimRight(there.Src[:end], phpedit.Spaces)
	between := token.TextNewline + token.TextNewline
	if strings.HasSuffix(body, leftBrace) {
		between = token.TextNewline
	}
	removed := phpedit.Lines(w.seen.Src, from)
	if strings.HasPrefix(w.seen.Src[removed.End:], token.TextNewline) {
		removed.End++
	} else if before := w.seen.Src[:removed.Start]; strings.HasSuffix(before, token.TextNewline+token.TextNewline) {
		removed.Start--
	}
	edits := map[string]ast.TextEdits{w.path: {phpedit.Removal(removed)}}
	edits[path] = append(edits[path], ast.TextEdit{Span: ast.Span{Start: uint32(len(body)), End: end}, Text: between + was + text + token.TextNewline + outer})
	w.found = append(w.found, Refactoring{Kind: MoveCode, Title: fmt.Sprintf(titlePullUp, parent.Name()), Edits: edits})
}

// fits tells whether no class at or below the parent has a member of the name but one, or
// answers for those that it does not have.
func (w *work) fits(parent, k codex.Class, kind symbols.MemberKind, name string) bool {
	if _, has := parent.Member(kind, name); has || kind == symbols.Constant && isCase(parent, name) {
		return false
	}
	below, _ := w.in.Below(parent.Name())
	for _, b := range append(below, parent.Decl()) {
		sub, ok := w.in.Class(b.Name())
		if !ok {
			return false
		}
		if look, has := sub.Member(kind, name); has && look.Declaring() != k.Decl() {
			return false
		}
		if kind != symbols.Method {
			continue
		}
		for _, magic := range [...]string{token.TextCall, token.TextCallStatic} {
			if _, has := sub.Method(magic); has {
				return false
			}
		}
	}
	return true
}

func isCase(k codex.Class, name string) bool {
	_, ok := k.Case(name)
	return ok
}

// usable tells whether some code of a class does the same in the class above.
func (w *work) usable(member ast.Node, parent codex.Class) bool {
	fine := true
	own := map[ast.NodeID]bool{}
	ast.Walk(member, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindStatic, ast.KindMagicConst, ast.KindVariableVariable, ast.KindClosure:
			fine = false
		case ast.KindName, ast.KindIdentifierExpr:
			word := w.text(n.Span())
			fine = fine && !strings.EqualFold(word, token.TextSelf) && !strings.EqualFold(word, token.TextParent)
		}
		own[n.ID()] = true
		for _, use := range w.seen.Uses(n.ID()) {
			if use.Class == token.TextNone && use.Known() {
				continue
			}
			declared, ok := use.Declared(w.in)
			if !ok || !use.Known() {
				fine = false
				break
			}
			if declared.Member.Visibility() == symbols.Public && !w.onThis(n) {
				continue
			}
			look, has := parent.Member(declared.Member.Kind(), declared.Member.Name())
			fine = fine && has && look.Declaring() == declared.Class && (declared.Member.Visibility() != symbols.Private || look.Declaring() == parent.Decl())
		}
		return fine
	})
	return fine && !strings.Contains(w.text(member.Span()), token.TextSelf+token.TextDoubleColon)
}

// onThis tells of an access of a member of $this or static.
func (w *work) onThis(n ast.Node) bool {
	receiver, _, _ := ast.MemberAccess(n)
	if receiver.IsNil() {
		return false
	}
	text := w.text(receiver.Span())
	return text == nameThis || strings.EqualFold(text, token.TextStatic)
}
