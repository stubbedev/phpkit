package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func open(root string) *session.Session {
	s, err := session.Open(project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP85}, analyzer.Configure(analyzer.DefaultLevel))
	if err != nil {
		log.Fatal(err)
	}
	return s
}

func main() {
	s, newer, path := open(os.Args[1]), open(os.Args[2]), os.Args[3]
	seen, err := s.InspectUses(path)
	if err != nil {
		log.Fatal(err)
	}
	last := func(text string) uint32 { return uint32(strings.LastIndex(seen.Src, text)) }
	show := session.Symbol{Kind: session.SymbolFunction, Name: `Acme\show`}
	find := session.Symbol{Kind: session.SymbolMethod, Class: `Acme\Orders`, Name: "find"}
	uses(s)
	neverRun(s, session.Code{Symbol: show, Path: path})
	order, _ := seen.TypeAt(last("$order\")"))
	sources(s, path, order.ID())
	effects(s, find.Class, find.Name)
	rename(s, path, last("find("), "fetch")
	breaks(s, newer, find.Class, find.Name)
}

// What does each piece of code run, read and write, also where PHP calls something unasked?
func uses(s *session.Session) {
	s.InspectAllUses(func(path string, seen session.Inspection) {
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			for _, use := range seen.Uses(n.ID()) {
				fmt.Println(n.Span().Text(seen.Src), use.Kind, use.Class, use.Name, use.Why)
			}
			return true
		})
	})
}

// Which code does none of the entries reach?
func neverRun(s *session.Session, entries ...session.Code) {
	graph := s.Graph()
	walk := graph.From(entries...)
	for _, path := range s.Files() {
		for _, code := range graph.In(path) {
			_, reached := walk.Reached(code)
			if _, may := walk.MayReach(code); !reached && !may {
				fmt.Println("never runs", code.Symbol.Class, code.Symbol.Name)
			}
		}
	}
}

// Where may the value of an expression come from, through the whole project?
func sources(s *session.Session, path string, expr ast.NodeID) {
	walk, err := s.Flow().Origins(path, expr, nil)
	for i, step := range walk.Steps {
		if seen, _ := s.Inspect(step.Path); step.End && step.Node != 0 {
			fmt.Println("from", seen.Tree.Node(step.Node).Span().Text(seen.Src), "in", len(walk.Way(i)), "steps")
		}
	}
	fmt.Println("all known:", err == nil && len(walk.Open) == 0)
}

// What does running a method do besides giving a result, and what does it throw?
func effects(s *session.Session, class, method string) {
	s.Read(func(in session.Declarations) {
		k, _ := in.Class(class)
		look, _ := k.Method(method)
		for _, effect := range s.Effects(look.Member()) {
			fmt.Println(effect.Kind, effect.Use.Class, effect.Use.Name)
		}
		fmt.Println(s.Throws(look.Member()))
	})
}

// What has to be written anew to rename what stands at an offset?
func rename(s *session.Session, path string, offset uint32, name string) {
	symbols, _ := s.SymbolsAt(path, offset)
	for _, at := range s.References(symbols...) {
		if at.Kind == session.ReferenceDeclares || at.Kind == session.ReferenceNames {
			fmt.Println("write", name, "at", at.Span)
		}
	}
}

// Does a method of a new version still take the calls that the old one took?
func breaks(before, after *session.Session, class, method string) {
	before.Read(func(was session.Declarations) {
		after.Read(func(is session.Declarations) {
			fits := codex.NewFitting(types.NewChecker(is), token.PHP85)
			old, _ := was.Class(class)
			now, _ := is.Class(class)
			wanted, _ := old.Method(method)
			given, _ := now.Method(method)
			for misfit := range fits.Misfits(given.Signature(), wanted.Signature()) {
				fmt.Println(method, misfit)
			}
		})
	})
}
