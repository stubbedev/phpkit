package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/changes"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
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

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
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
	ctx := context.Background()
	must(uses(ctx, s))
	must(neverRun(ctx, s, session.Code{Symbol: show, Path: path}))
	must(callers(ctx, s, find))
	order, _ := seen.TypeAt(last("$order\")"))
	must(sources(ctx, s, path, order.ID()))
	must(effects(ctx, s, find.Class, find.Name))
	must(rename(ctx, s, path, last("find("), "fetch"))
	breaks(s, newer, find.Class, find.Name)
	below(s, `Acme\Counted`)
	changed(s, newer, find.Class)
	now := strings.Replace(path, os.Args[1], os.Args[2], 1)
	after, err := newer.Source(now)
	must(err)
	must(touched(ctx, newer, []changes.File{{Before: &plugins.Source{Path: now, Src: seen.Src}, After: &plugins.Source{Path: now, Src: after}}}))
	for _, src := range []string{seen.Src, seen.Src[:last("}")]} {
		fmt.Println(returned("orders.php", src))
	}
	for _, dir := range []string{"src/Models", "tests"} {
		fmt.Println(namespace(os.Args[1], filepath.Join(os.Args[1], dir)))
	}
}

// What does each piece of code run, read and write, also where PHP calls something unasked?
func uses(ctx context.Context, s *session.Session) error {
	return session.InspectAllUses(ctx, s, func(path string, seen session.Inspection) (found []string) {
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			for _, use := range seen.Uses(n.ID()) {
				found = append(found, fmt.Sprintln(n.Span().Text(seen.Src), use.Kind, use.Class, use.Name, use.Why))
			}
			return true
		})
		return found
	}, func(path string, found []string) { fmt.Print(strings.Join(found, "")) })
}

// Which code does none of the entries reach?
func neverRun(ctx context.Context, s *session.Session, entries ...session.Code) error {
	graph := s.Graph()
	walk, err := graph.From(ctx, entries...)
	if err != nil {
		return err
	}
	for _, path := range s.Files() {
		for _, code := range graph.In(path) {
			_, reached := walk.Reached(code)
			if _, may := walk.MayReach(code); !reached && !may {
				fmt.Println("never runs", code.Symbol.Class, code.Symbol.Name)
			}
		}
	}
	return nil
}

// What leads to a member, up to three uses away, also where a framework runs it?
func callers(ctx context.Context, s *session.Session, of session.Symbol) error {
	found, err := s.Graph().To(ctx, session.Limit{Depth: 3}, session.Code{Symbol: of})
	if err != nil {
		return err
	}
	for use := range found.Arrivals() {
		from := "something outside"
		if use.From != session.Outside {
			from = found.Steps[use.From].Symbol.Name
		}
		fmt.Println(found.Steps[use.To].Symbol.Name, "is used by", from, use.By, use.Certainty)
	}
	for use := range found.Open() {
		fmt.Println("maybe by", use.From.Symbol.Name, use.Use.Why)
	}
	return nil
}

// Where may the value of an expression come from, through the whole project?
func sources(ctx context.Context, s *session.Session, path string, expr ast.NodeID) error {
	walk, err := s.Flow().Origins(ctx, path, expr, nil)
	if err != nil {
		return err
	}
	for i, step := range walk.Steps {
		if seen, _ := s.Inspect(step.Path); step.End && step.Node != 0 {
			fmt.Println("from", seen.Tree.Node(step.Node).Span().Text(seen.Src), "in", len(walk.Way(i)), "steps")
		}
	}
	fmt.Println("all known:", len(walk.Open) == 0)
	return nil
}

// What does running a method do besides giving a result, and what does it throw?
func effects(ctx context.Context, s *session.Session, class, method string) error {
	var look codex.Lookup
	s.Read(func(in session.Declarations) {
		k, _ := in.Class(class)
		look, _ = k.Method(method)
	})
	does, err := s.Effects(ctx, look.Member())
	if err != nil {
		return err
	}
	for _, effect := range does {
		fmt.Println(effect.Kind, effect.Use.Class, effect.Use.Name)
	}
	classes, extent, err := s.Throws(ctx, look.Member())
	fmt.Println(classes, extent)
	return err
}

// What has to be written anew to rename what stands at an offset?
func rename(ctx context.Context, s *session.Session, path string, offset uint32, name string) error {
	symbols, _ := s.SymbolsAt(path, offset)
	found, err := s.References(ctx, session.SearchEvery, symbols...)
	for _, at := range found {
		if at.Kind == session.ReferenceDeclares || at.Kind == session.ReferenceNames {
			fmt.Println("write", name, "at", at.Span)
		}
	}
	return err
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

// What has to be looked at again when a class, interface or trait changes?
func below(s *session.Session, name string) {
	s.Read(func(in session.Declarations) {
		declared, all := in.Below(name)
		for _, k := range declared {
			fmt.Println("below", name, k.Kind(), k.Name())
		}
		fmt.Println("all:", all)
	})
}

// Which methods of a class do something else in a new version?
func changed(before, after *session.Session, class string) {
	before.Read(func(was session.Declarations) {
		after.Read(func(is session.Declarations) {
			old, _ := was.Class(class)
			now, _ := is.Class(class)
			for look := range old.Members() {
				if look.Member().Kind() != symbols.Method {
					continue
				}
				given, still := now.Method(look.Member().Name())
				if !still || !look.Member().DoesAs(given.Member()) {
					fmt.Println("does something else", look.Member().Name())
				}
			}
		})
	})
}

// Which members does a change touch, and which others take from them?
func touched(ctx context.Context, after *session.Session, files []changes.File) error {
	found, err := changes.Of(files, nil, token.PHP85)
	if err != nil {
		return err
	}
	for _, c := range found {
		fmt.Println("changed", c.Now().Symbol.Name, c.Parts)
	}
	effects, err := changes.Affected(ctx, after, found)
	if err != nil {
		return err
	}
	for _, e := range effects {
		fmt.Println(e.Symbol.Class, e.Symbol.Name, e.Taking, found[e.Of].Now().Symbol.Name)
	}
	configured, err := changes.Configured(after, files, nil)
	for _, c := range configured {
		fmt.Println(c.Path, "known", c.Known, "runs more", len(c.Added), "less", len(c.Removed))
	}
	return err
}

// What does each function return and yield itself, and not a closure in it?
func returned(path, src string) error {
	tree, err := parser.Parse(src, token.PHP85)
	if err != nil {
		return err
	}
	defer tree.Close()
	if err := tree.Err(path, src); err != nil {
		return err
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if f, ok := ast.As[ast.FunctionDecl](n); ok {
			for r := range ast.Returns(f) {
				fmt.Println(f.Name().Span().Text(src), r.Span().Text(src))
			}
			fmt.Println("a generator:", ast.HasYield(f))
		}
		return true
	})
	return nil
}

// In which namespace is a new class of a directory, and is it for development only?
func namespace(root, dir string) error {
	_, rules, err := composer.LocateRules(composer.OSHost(), root)
	if err != nil {
		return err
	}
	name, ruled := rules.Autoload.Namespace(dir)
	_, dev := rules.AutoloadDev.Namespace(dir)
	fmt.Println("namespace", name, ruled, "for development", dev)
	return nil
}
