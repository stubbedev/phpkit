// Package mocking finds the methods that tests name as they say what a double of a class does. A
// double has only methods that the class has, so such a test breaks with the method.
package mocking

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

// Doubles are the names of the calls by which a library makes and configures doubles.
type Doubles struct {
	// Making make a double of the class that comes first. What follows may name methods.
	Making []string
	// Naming take the names of methods, as texts or as the keys of an array.
	Naming []string
	// Opening give an object of which the next call, by its name, stands for the method, if they are
	// given nothing.
	Opening []string
}

// Code gives the rule that reads the tests of a project.
func (d Doubles) Code() calling.Code {
	return calling.Code{
		In: func(_, src string) bool {
			return slices.ContainsFunc(d.Making, func(name string) bool { return strings.Contains(src, name) }) ||
				slices.ContainsFunc(d.Naming, func(name string) bool { return strings.Contains(src, name) })
		},
		Read: func(in calling.Reading, found *calling.Found) {
			r := reader{Doubles: d, in: in, found: found}
			r.walk(in.Tree.Program().Node(), nil)
		},
	}
}

type reader struct {
	Doubles
	in    calling.Reading
	found *calling.Found
	// made are the classes that the file makes doubles of.
	made []string
}

func has(names []string, name string) bool {
	return slices.ContainsFunc(names, func(one string) bool { return token.EqualFoldASCII(one, name) })
}

// walk goes through code in which a double that is given to a closure is one of some classes.
func (r *reader) walk(root ast.Node, given []string) {
	ast.Walk(root, func(n ast.Node) bool {
		c, ok := r.in.Written(n)
		if !ok || c.Kind() == ast.KindCall {
			return true
		}
		if has(r.Making, c.Name) {
			made := r.classesOf(c)
			r.made = append(r.made, made...)
			for _, arg := range c.Args.Args().All() {
				if arg.Value().IsNil() {
					continue
				}
				switch arg.Value().Kind() {
				case ast.KindClosure, ast.KindArrowFunction:
					r.walk(arg.Value().Node(), made)
				case ast.KindArray:
					r.names(arg.Value(), made)
				}
			}
			receiver, _, _ := ast.MemberAccess(n)
			r.walk(receiver.Node(), given)
			return false
		}
		classes := func() []string { return append(r.chain(n), given...) }
		if has(r.Naming, c.Name) {
			for _, arg := range c.Args.Args().All() {
				if !arg.Value().IsNil() {
					r.names(arg.Value(), classes())
				}
			}
		}
		if on, ok := ast.As[ast.MethodCall](n); ok {
			if before, ok := r.in.Written(on.Object().Node()); ok && has(r.Opening, before.Name) && before.Args.Args().Len() == 0 {
				r.run(c.Name, c.At, classes())
			}
		}
		return true
	})
}

// classesOf gives the classes that a call makes a double of.
func (r *reader) classesOf(c calling.Called) (classes []string) {
	if c.Args.Args().Len() == 0 || c.Args.Args().At(0).Value().IsNil() {
		return nil
	}
	for _, of := range r.in.Subjects(c.Args.Args().At(0).Value()) {
		if of.Class != token.TextNone {
			classes = append(classes, of.Class)
		}
	}
	return classes
}

// chain gives the classes of the objects that a chain of calls goes through.
func (r *reader) chain(n ast.Node) (classes []string) {
	for {
		c, ok := r.in.Call(n)
		if !ok || c.Kind() == ast.KindCall {
			return classes
		}
		classes = append(classes, c.Held...)
		if has(r.Making, c.Name) {
			return append(classes, r.classesOf(c)...)
		}
		on, ok := ast.As[ast.MethodCall](n)
		if !ok {
			return classes
		}
		n = on.Object().Node()
	}
}

// names reads the names of methods: a text, each of an array, or its keys.
func (r *reader) names(x ast.Expr, classes []string) {
	if x.Kind() != ast.KindArray {
		if text, ok := r.in.File.Text(x); ok {
			name, _, _ := strings.Cut(text, token.TextObjectOperator)
			r.run(name, x.Span(), classes)
		}
		return
	}
	for _, item := range ast.Narrow[ast.Array](x).Items().All() {
		switch {
		case item.IsNil() || item.Value().IsNil():
		case !item.Key().IsNil():
			r.names(item.Key(), classes)
		default:
			r.names(item.Value(), classes)
		}
	}
}

// run tells of the method in the class of the double. Where that is not known it may be any that the
// file made before.
func (r *reader) run(method string, at ast.Span, classes []string) {
	if !r.has(method, at, classes, calling.Certain) {
		r.has(method, at, r.made, calling.ByName)
	}
}

func (r *reader) has(method string, at ast.Span, classes []string, certainty calling.Certainty) (some bool) {
	for i, class := range classes {
		k, ok := r.in.Class(class)
		if !ok || slices.Contains(classes[:i], class) {
			continue
		}
		if look, ok := k.Method(method); ok {
			r.found.Run(calling.Call{Kind: calling.Double, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: at, Certainty: certainty})
			some = true
		}
	}
	return some
}
