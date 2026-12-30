// Package csfixer formats PHP with the rules of PHP CS Fixer: the same names and options, and byte for
// byte the same text. The rules are written after those of PHP CS Fixer 3.95.33, whose licence is in
// LICENSE.php-cs-fixer.
package csfixer

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/stubbedev/phpkit/format/internal/syntax"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	msgUnknownRule = "a rule that is not known"
	msgBroken      = "a rule would break the syntax"
	msgIgnored     = "a comment turns off a rule that is not on"
	errIgnored     = "%s: %w: %q"
	errRule        = "%w: %s"
	errFixing      = "%s: rule %s: %w"
	defaultIndent  = "    "
)

var (
	ErrUnknownRule = errors.New(msgUnknownRule)
	// ErrBroken is given with no text when the rules make of a file what PHP cannot parse.
	ErrBroken = errors.New(msgBroken)
	// ErrIgnored is given for a file with a comment that turns off a rule that is not on, as PHP CS Fixer
	// does: the name may be wrong.
	ErrIgnored = errors.New(msgIgnored)
)

// Rule is a rule to apply by its name in PHP CS Fixer, with its options as JSON or without any.
type Rule struct {
	Name    string
	Options json.RawMessage
}

// Style is what all rules hold to.
type Style struct {
	Indent, Newline string
	Version         token.Version
	// ClassExists tells whether there is a class, interface, trait or enum of a name, as it is written where
	// it is declared. Without it only those of PHP are known.
	ClassExists func(name string) bool
}

func DefaultStyle() Style {
	return Style{Indent: defaultIndent, Newline: token.TextNewline, Version: token.Latest}
}

// Formatter applies rules. It may be used by several goroutines at once.
type Formatter struct {
	style Style
	fixes []namedFixer
}

type namedFixer struct {
	name     string
	priority int
	fixer
}

// fixer is a rule with its options. It keeps nothing about the files that it has seen.
type fixer interface {
	// candidate tells whether the rule may have something to do in a file with such tokens.
	candidate(l *tokens.List) bool
	fix(f *file)
}

// file is what a rule works on.
type file struct {
	*tokens.List
	Style
	path string
}

// definition is a rule that is known.
type definition struct {
	name     string
	priority int
	risky    bool
	build    func(o *options) fixer
}

// New gives a formatter for the rules, which it applies in the order of PHP CS Fixer.
func New(style Style, rules []Rule) (*Formatter, error) {
	f := &Formatter{style: style, fixes: make([]namedFixer, 0, len(rules))}
	for _, r := range rules {
		d, ok := byName[r.Name]
		if !ok {
			return nil, fmt.Errorf(errRule, ErrUnknownRule, r.Name)
		}
		o, err := newOptions(r)
		if err != nil {
			return nil, err
		}
		fix := d.build(o)
		if err := o.done(); err != nil {
			return nil, err
		}
		f.fixes = append(f.fixes, namedFixer{name: d.name, priority: d.priority, fixer: fix})
	}
	slices.SortFunc(f.fixes, func(a, b namedFixer) int {
		return cmp.Or(cmp.Compare(b.priority, a.priority), cmp.Compare(a.name, b.name))
	})
	return f, nil
}

// Result is a file as the rules make it, with the names of those that changed something.
type Result struct {
	Source  string
	Applied []string
}

// Format applies the rules to a file. The path is what rules go by that are about the name of the file.
// It gives an error for a file that PHP cannot parse.
func (f *Formatter) Format(path, src string) (Result, error) {
	if err := syntax.Check(path, src, f.style.Version); err != nil {
		return Result{}, err
	}
	of := &file{List: tokens.Lex(src, f.style.Version), Style: f.style, path: path}
	ignored := ignoredRules(of.List)
	for _, name := range ignored {
		if !slices.ContainsFunc(f.fixes, func(r namedFixer) bool { return r.name == name }) {
			return Result{}, fmt.Errorf(errIgnored, path, ErrIgnored, name)
		}
	}
	var applied []string
	for _, r := range f.fixes {
		if of.Len() == 0 || slices.Contains(ignored, r.name) || !r.candidate(of.List) {
			continue
		}
		if err := attempt(r, of); err != nil {
			return Result{}, fmt.Errorf(errFixing, path, r.name, err)
		}
		if of.Settle() {
			applied = append(applied, r.name)
		}
	}
	if applied == nil {
		return Result{Source: src}, nil
	}
	now := of.Source()
	if now == src {
		return Result{Source: src}, nil
	}
	if err := syntax.Check(path, now, f.style.Version); err != nil {
		return Result{}, errors.Join(ErrBroken, err)
	}
	return Result{Source: now, Applied: applied}, nil
}

// attempt gives as an error what a rule panics with on purpose: a file that it cannot make sense of.
func attempt(r namedFixer, of *file) (err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case error:
			if !errors.Is(p, tokens.ErrUnbalanced) && !errors.Is(p, docsErrType) && !errors.Is(p, docsErrLines) {
				panic(p)
			}
			err = p
		default:
			panic(p)
		}
	}()
	r.fix(of)
	return nil
}
