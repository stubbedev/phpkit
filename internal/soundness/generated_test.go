package soundness

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	grammarPath = "testdata/generated/grammar.txt"

	grammarIndent    = "\t"
	templateMark     = " |"
	templateGap      = " "
	escapedLine      = `\n`
	escapedMark      = `\|`
	partOpen         = "@"
	referenceOpen    = "@{"
	referenceClose   = "}"
	repeatMark       = "*"
	rangeMark        = "-"
	enterPrefix      = "+"
	leavePrefix      = "-"
	negation         = "!"
	numberMark       = "#"
	nameMark         = "@"
	programSymbol    = "program"
	functionSymbol   = "function"
	conditionDeep    = "deep"
	conditionFull    = "full"
	deepestNesting   = 3
	errGrammar       = "%s:%d: %s cannot be read"
	errNothingToPick = "nothing to pick for %s in %v"
	errUndefined     = "%s is not in the grammar"
)

type partKind uint8

const (
	literalPart partKind = iota
	// referencePart is another symbol, or a list of what the symbol gives.
	referencePart
	// againPart repeats what an earlier reference of the same template gave.
	againPart
	// numberPart is a number that no other production of the program has.
	numberPart
	namePart
)

type part struct {
	kind   partKind
	text   string
	list   bool
	least  int
	most   int
	enters []string
	leaves []string
	child  int
}

// production is one way to write a symbol. Its conditions have to be in the context, or
// not to be in it. A weight of 0 leaves it to the reducer.
type production struct {
	symbol     string
	weight     int
	conditions []string
	parts      []part
}

func (p *production) fits(context []string) bool {
	return !slices.ContainsFunc(p.conditions, func(condition string) bool {
		unwanted, negated := strings.CutPrefix(condition, negation)
		return slices.Contains(context, unwanted) == negated
	})
}

func (p *production) deepens() bool { return slices.Contains(p.conditions, conditionDeep) }

func (p *production) references() int {
	n := 0
	for _, piece := range p.parts {
		if piece.kind == referencePart {
			n++
		}
	}
	return n
}

type grammar struct {
	t           *testing.T
	productions map[string][]*production
}

// readGrammar reads the grammar of the programs, with the productions of others added to it.
func readGrammar(t *testing.T, others ...string) grammar {
	t.Helper()
	g := grammar{t: t, productions: map[string][]*production{}}
	for _, path := range append([]string{grammarPath}, others...) {
		g.read(path)
	}
	for _, productions := range g.productions {
		for _, p := range productions {
			for _, piece := range p.parts {
				if piece.kind == referencePart && g.productions[piece.text] == nil {
					t.Fatalf(errUndefined, piece.text)
				}
			}
		}
	}
	return g
}

func (g grammar) read(path string) {
	g.t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		g.t.Fatal(err)
	}
	symbol := token.TextNone
	for number, line := range strings.Split(string(text), token.TextNewline) {
		written, indented := strings.CutPrefix(line, grammarIndent)
		if !indented {
			symbol = line
			continue
		}
		p, ok := readProduction(symbol, written)
		if !ok {
			g.t.Fatalf(errGrammar, path, number+1, written)
		}
		g.productions[symbol] = append(g.productions[symbol], p)
	}
}

func readProduction(symbol, line string) (*production, bool) {
	head, template, ok := strings.Cut(line, templateMark)
	words := strings.Fields(head)
	if !ok || len(words) == 0 {
		return nil, false
	}
	weight, err := strconv.Atoi(words[0])
	if err != nil {
		return nil, false
	}
	template = strings.TrimPrefix(template, templateGap)
	parts, ok := readTemplate(strings.NewReplacer(escapedLine, token.TextNewline, escapedMark, lineageSeparator).Replace(template))
	return &production{symbol: symbol, weight: weight, conditions: words[1:], parts: parts}, ok
}

func readTemplate(template string) ([]part, bool) {
	var out []part
	for {
		text, rest, more := strings.Cut(template, partOpen)
		if text != token.TextNone {
			out = append(out, part{kind: literalPart, text: text})
		}
		if !more || rest == token.TextNone {
			return out, !more
		}
		mark := rest[:1]
		template = rest[1:]
		switch mark {
		case numberMark:
			out = append(out, part{kind: numberPart})
		case nameMark:
			out = append(out, part{kind: namePart})
		case referenceOpen[len(partOpen):]:
			written, after, closed := strings.Cut(template, referenceClose)
			reference, ok := readReference(written)
			if !closed || !ok {
				return nil, false
			}
			out, template = append(out, reference), after
		default:
			child, err := strconv.Atoi(mark)
			if err != nil {
				return nil, false
			}
			out = append(out, part{kind: againPart, child: child - 1})
		}
	}
}

func readReference(written string) (part, bool) {
	words := strings.Fields(written)
	if len(words) == 0 {
		return part{}, false
	}
	symbol, times, list := strings.Cut(words[0], repeatMark)
	out := part{kind: referencePart, text: symbol, list: list}
	if list {
		least, most, ranged := strings.Cut(times, rangeMark)
		if !ranged {
			most = least
		}
		var failed [2]error
		out.least, failed[0] = strconv.Atoi(least)
		out.most, failed[1] = strconv.Atoi(most)
		if failed != [2]error{} {
			return part{}, false
		}
	}
	for _, word := range words[1:] {
		entered, enters := strings.CutPrefix(word, enterPrefix)
		left, leaves := strings.CutPrefix(word, leavePrefix)
		switch {
		case enters:
			out.enters = append(out.enters, entered)
		case leaves:
			out.leaves = append(out.leaves, left)
		default:
			return part{}, false
		}
	}
	return out, true
}

// tree is a program as it was put together: what a production gave, or a list of such.
type tree struct {
	by       *production
	children []*tree
	number   int
}

func (n *tree) isList() bool { return n.by == nil }

func (n *tree) isA(symbol string) bool { return !n.isList() && n.by.symbol == symbol }

func (n *tree) text(name string) string {
	var b strings.Builder
	n.write(&b, name)
	return b.String()
}

func (n *tree) write(b *strings.Builder, name string) {
	if n.isList() {
		for _, item := range n.children {
			item.write(b, name)
			b.WriteString(token.TextNewline)
		}
		return
	}
	child := 0
	for _, piece := range n.by.parts {
		switch piece.kind {
		case literalPart:
			b.WriteString(piece.text)
		case numberPart:
			b.WriteString(strconv.Itoa(n.number))
		case namePart:
			b.WriteString(name)
		case againPart:
			n.children[piece.child].write(b, name)
		case referencePart:
			n.children[child].write(b, name)
			child++
		}
	}
}

// generator puts programs together at random, but always the same ones for a seed.
type generator struct {
	grammar grammar
	rng     *rand.Rand
	nested  map[string]int
	number  int
}

func (g grammar) program(seed, number uint64, context ...string) *tree {
	made := generator{grammar: g, rng: rand.New(rand.NewPCG(seed, number)), nested: map[string]int{}}
	return made.expand(programSymbol, context)
}

func (g *generator) expand(symbol string, context []string) *tree {
	if g.nested[symbol] < deepestNesting {
		context = append(slices.Clip(context), conditionDeep)
	}
	p := g.pick(symbol, context)
	g.number++
	n := &tree{by: p, number: g.number}
	if p.deepens() {
		g.nested[symbol]++
		defer func() { g.nested[symbol]-- }()
	}
	for _, piece := range p.parts {
		if piece.kind == referencePart {
			n.children = append(n.children, g.reference(piece, context))
		}
	}
	return n
}

func (g *generator) reference(piece part, context []string) *tree {
	inner := slices.DeleteFunc(slices.Clone(context), func(held string) bool {
		return held == conditionDeep || slices.Contains(piece.leaves, held)
	})
	inner = append(inner, piece.enters...)
	if !piece.list {
		return g.expand(piece.text, inner)
	}
	items := &tree{}
	for range piece.least + g.rng.IntN(piece.most-piece.least+1) {
		items.children = append(items.children, g.expand(piece.text, inner))
	}
	return items
}

func (g *generator) pick(symbol string, context []string) *production {
	total := 0
	for _, p := range g.grammar.productions[symbol] {
		if p.fits(context) {
			total += p.weight
		}
	}
	if total == 0 {
		panic(fmt.Sprintf(errNothingToPick, symbol, context))
	}
	at := g.rng.IntN(total)
	for _, p := range g.grammar.productions[symbol] {
		if !p.fits(context) {
			continue
		}
		if at < p.weight {
			return p
		}
		at -= p.weight
	}
	panic(fmt.Sprintf(errNothingToPick, symbol, context))
}
