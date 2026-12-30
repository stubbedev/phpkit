package tree

import (
	"iter"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

// ID is a node by its place in the tree. The zero value is no node.
type ID uint32

const None ID = 0

type node struct {
	kind         Kind
	role         Role
	token        token.Kind
	start, end   uint32
	parent       ID
	first, count uint32
}

// Comment is a comment of the file.
//
// A comment that ends with its line is without the line end, and without the one blank before a closing
// tag.
type Comment struct {
	Start, End uint32
	// IsBlock is false for one that ends with its line.
	IsBlock bool
	// IsHash tells whether it starts with a #.
	IsHash bool
}

// Tree is the syntax of one file. Its nodes are flat, and so are the lists of what each has in it, in
// the order of the source.
type Tree struct {
	Src      string
	Comments []Comment
	nodes    []node
	children []ID
}

func (t *Tree) reset(src string) {
	t.Src = src
	t.Comments = t.Comments[:0]
	t.children = t.children[:0]
	t.nodes = append(t.nodes[:0], node{}, node{kind: Program})
}

// Root is the Program.
func (t *Tree) Root() ID { return 1 }

func (t *Tree) Kind(n ID) Kind { return t.nodes[n].kind }

func (t *Tree) Is(n ID, k Kind) bool { return n != None && t.nodes[n].kind == k }

func (t *Tree) In(n ID, kinds ...Kind) bool {
	for _, k := range kinds {
		if t.Is(n, k) {
			return true
		}
	}
	return false
}

// Token gives the token of a node that is one: a Token, a Keyword, a Modifier, a UseType, an operator, a
// MagicConstant, an identifier or a literal. It is token.Invalid for a node with nodes in it.
func (t *Tree) Token(n ID) token.Kind { return t.nodes[n].token }

func (t *Tree) Role(n ID) Role { return t.nodes[n].role }

func (t *Tree) Parent(n ID) ID { return t.nodes[n].parent }

func (t *Tree) Start(n ID) uint32 { return t.nodes[n].start }

func (t *Tree) End(n ID) uint32 { return t.nodes[n].end }

func (t *Tree) Span(n ID) ast.Span {
	return ast.Span{Start: t.nodes[n].start, End: t.nodes[n].end}
}

func (t *Tree) Text(n ID) string { return t.Src[t.nodes[n].start:t.nodes[n].end] }

// Children gives all that a node has in it, its tokens too.
func (t *Tree) Children(n ID) []ID {
	of := &t.nodes[n]
	return t.children[of.first : of.first+of.count]
}

// Get gives the first child with a role, or None.
func (t *Tree) Get(n ID, r Role) ID {
	for _, c := range t.Children(n) {
		if t.nodes[c].role == r {
			return c
		}
	}
	return None
}

// Has tells whether a node has a child with a role.
func (t *Tree) Has(n ID, r Role) bool { return t.Get(n, r) != None }

// All goes over the children with a role.
func (t *Tree) All(n ID, r Role) iter.Seq[ID] {
	return func(yield func(ID) bool) {
		for _, c := range t.Children(n) {
			if t.nodes[c].role == r && !yield(c) {
				return
			}
		}
	}
}

// Count tells how many children have a role.
func (t *Tree) Count(n ID, r Role) int {
	count := 0
	for range t.All(n, r) {
		count++
	}
	return count
}
