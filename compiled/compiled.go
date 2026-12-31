// Package compiled tells where PHP puts the instructions of a file, without compiling it: the
// lines that have any, which are those that PCOV counts as executable, and the instructions that
// jump, with the outcome of a branch that each way of a jump stands for. With these the lines and
// outcomes that an extension saw in a run are led back to the code.
//
// It follows the compiler of PHP 8.5 without the optimizer, as coverage is measured. What PHP
// compiles a call to depends on what is loaded by then. Taken to be known are the functions and
// classes of PHP itself and what the file declares before the call, and nothing of other files.
// Constants are those of the command line of Linux and the first release of the version. Lines of
// property hooks are given, which PCOV 1.0.12 leaves out.
package compiled

import (
	"math/bits"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
)

// Declarations looks up what PHP itself declares. A codex.Codebase does.
type Declarations interface {
	Function(name string) (codex.Member, bool)
	Class(name string) (codex.Class, bool)
	Constant(name string) (codex.Constant, bool)
}

// Source is a file, what its names stand for and what decides in it, as branches.Find gives it.
type Source struct {
	Tree     *ast.File
	Text     string
	Names    *names.Table
	Branches branches.Table
}

// Way is where a jump goes.
type Way uint8

const (
	// OnTrue is when what is tested holds, is there, matches or is caught.
	OnTrue Way = iota
	OnFalse
	numWays
)

// None is the outcome of a way that is none of the branch, as when a case does not match and the
// next one is tried.
const None = ^uint32(0)

// Jump is an instruction at which a branch goes one way or another.
type Jump struct {
	// Outcomes are places in the Outcomes of the table, by Way.
	Outcomes [numWays]uint32
	// Branch and Unit are places in the table.
	Branch, Unit uint32
	Line         uint32
	Kind         JumpKind
}

// JumpKind is what an instruction asks.
type JumpKind uint8

const (
	// JumpTest is of a condition.
	JumpTest JumpKind = iota
	// JumpRepeat is of the condition of a loop that may run again.
	JumpRepeat
	JumpShortCircuit
	JumpCoalesce
	JumpShortTernary
	JumpNullsafe
	// JumpIterable is what a foreach starts with, and JumpNext what it asks for each item.
	JumpIterable
	JumpNext
	// JumpArm is of one condition of a match, and JumpCase of one of a switch.
	JumpArm
	JumpCase
	// JumpTable goes to any arm of a match or any case of a switch at once.
	JumpTable
	// JumpDefault is taken when no arm of a match or no case of a switch is.
	JumpDefault
	// JumpUnmatched throws the UnhandledMatchError when no condition of a match holds. For a
	// match that has a table that is one of the ways of JumpTable.
	JumpUnmatched
	JumpCatch
	// JumpFinally runs a finally block as its try is left, and JumpThrown is the first instruction
	// of the block, which an exception gets to without a jump.
	JumpFinally
	JumpThrown
	numJumpKinds
)

// Code is what PHP compiles a file to, as far as Read tells. Lines are counted from 1.
type Code struct {
	// Lines are those that have an instruction that PCOV counts and that can be reached.
	Lines []uint32
	// Jumps are those that can be reached, by their unit, their line and the order of the
	// instructions. PHP compiles some twice, in arguments of a function that it may call either way.
	Jumps []Jump
	// choices are the matches and switches, in the order in which they are compiled.
	choices []choice
	// order has the units but the file in the order in which they are compiled, some twice.
	order []uint32
}

// choice is a match or a switch, and the line of the instruction that chooses when PHP knows all
// that is chosen from. It knows the constants of a class that was loaded before the file, which the
// file does not tell.
type choice struct{ unit, line, branch uint32 }

// Read tells what PHP makes of a file.
func Read(source Source, known Declarations) Code {
	c := newCompiler(source, known)
	c.file()
	slices.SortStableFunc(c.jumps, inOrder)
	return Code{Lines: c.executable(), Jumps: c.jumps, choices: c.choices, order: c.order}
}

func (c *compiler) executable() []uint32 {
	n := 0
	for _, word := range c.lines {
		n += bits.OnesCount64(word)
	}
	lines := make([]uint32, 0, n)
	for i, word := range c.lines {
		for ; word != 0; word &= word - 1 {
			lines = append(lines, uint32(i*wordBits+bits.TrailingZeros64(word)))
		}
	}
	return lines
}

func ofPHP(f *codex.File) bool { return f.Path() == builtins.Path }
