package builtins_test

import (
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

func BenchmarkTable(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := symbols.Parse(builtins.Source(token.Latest), builtins.Syntax); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkConstant(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for v := token.PHP74; v <= token.Latest; v++ {
			for _, name := range [...]string{allErrors, logUser, builtins.UnknownDefault} {
				builtins.Constant(v, name)
			}
		}
	}
}
