package consteval_test

import (
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/token"
)

const (
	builderCases = "builder.txt"
	copyCases    = "copy.txt"
	mergeCases   = "merge.txt"
	scalarCases  = "scalars.txt"
	stepCases    = "steps.txt"
	refusedStep  = "!"
	numberBase   = 10
	numberBits   = 64
	errBuilder   = "%s: %s, then %s => %s\n got %s\nwant %s"
	errHandedOut = "%s: %s, then %s => %s changed the value handed out before it\n got %s\nwant %s"
	errMerge     = "merge %s and %s\n got %s\nwant %s"
	errScalar    = "%s %s: got %s, PHP %s gives %s"
	errScalarArg = "%s %s: %v"
	errKind      = "unknown scalar kind %q"
	errStep      = "%s%s: got %s, %t, want %s"
)

func phpValue(t *testing.T, expr string) consteval.Value {
	t.Helper()
	v, _ := returnedValue(t, sourcePrefix+returnPrefix+expr+returnSuffix)
	return v
}

var latestRule = consteval.IndexRuleFor(token.Latest)

func mergedBuilder(base consteval.Value) consteval.ArrayBuilder {
	b := consteval.NewArrayBuilder(0, latestRule)
	b.Merge(base)
	return b
}

func copiedBuilder(base consteval.Value) consteval.ArrayBuilder {
	return consteval.NewArrayBuilderFrom(base, latestRule)
}

func TestArrayBuilderSetAndPush(t *testing.T) {
	starts := map[string]func(consteval.Value) consteval.ArrayBuilder{
		builderCases: mergedBuilder,
		copyCases:    copiedBuilder,
	}
	for cases, start := range starts {
		for _, c := range casefile.Fixed(t, cases, 4) {
			base, key, value, want := c[0], c[1], c[2], c[3]
			b := start(phpValue(t, base))
			handedOut := b.Value()
			shown := constevaltest.Show(handedOut)
			if key == token.TextNone {
				b.Push(phpValue(t, value))
			} else {
				b.Set(phpValue(t, key), phpValue(t, value))
			}
			if got := constevaltest.Show(b.Value()); got != want {
				t.Errorf(errBuilder, cases, base, key, value, got, want)
			}
			if got := constevaltest.Show(handedOut); got != shown {
				t.Errorf(errHandedOut, cases, base, key, value, got, shown)
			}
		}
	}
}

func TestArrayBuilderMerge(t *testing.T) {
	for _, c := range casefile.Fixed(t, mergeCases, 3) {
		left, right, want := c[0], c[1], c[2]
		b := consteval.NewArrayBuilder(0, latestRule)
		b.Merge(phpValue(t, left))
		b.Merge(phpValue(t, right))
		if got := constevaltest.Show(b.Value()); got != want {
			t.Errorf(errMerge, left, right, got, want)
		}
	}
}

func TestScalarConstructors(t *testing.T) {
	for _, c := range casefile.Fixed(t, scalarCases, 3) {
		kind, text, expr := c[0], c[1], c[2]
		var v consteval.Value
		switch kind {
		case token.TextInt:
			n, err := strconv.ParseInt(text, numberBase, numberBits)
			if err != nil {
				t.Fatalf(errScalarArg, kind, text, err)
			}
			v = consteval.IntValue(n)
		case token.TextFloat:
			f, err := strconv.ParseFloat(text, numberBits)
			if err != nil {
				t.Fatalf(errScalarArg, kind, text, err)
			}
			v = consteval.FloatValue(f)
		default:
			t.Fatalf(errKind, kind)
		}
		got, want := constevaltest.Show(v), constevaltest.Show(phpValue(t, expr))
		if got != want {
			t.Errorf(errScalar, kind, text, got, expr, want)
		}
	}
}

func TestSteps(t *testing.T) {
	steps := [...]struct {
		op    token.Kind
		apply func(consteval.Value) (consteval.Value, bool)
	}{{token.Increment, consteval.Increment}, {token.Decrement, consteval.Decrement}}
	for _, c := range casefile.Fixed(t, stepCases, 1+len(steps)) {
		for i, step := range steps {
			got, ok := step.apply(phpValue(t, c[0]))
			want := c[1+i]
			if ok != (want != refusedStep) || ok && constevaltest.Show(got) != constevaltest.Show(phpValue(t, want)) {
				t.Errorf(errStep, step.op.Text(), c[0], constevaltest.Show(got), ok, want)
			}
		}
	}
}
