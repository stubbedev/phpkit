package csfixer

import (
	"sync"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// nativeNames has what PHP itself declares.
type nativeNames struct {
	// functions and classes, which are no interfaces, by the name in lower case, as PHP writes it.
	functions, classes map[string]string
	// declared has all that ::class is for, and constants those of define(), both as PHP writes them.
	declared, constants map[string]bool
}

var nativeByVersion = func() (all [token.Latest + 1]func() nativeNames) {
	for v := range all {
		all[v] = sync.OnceValue(func() nativeNames { return readNativeNames(token.Version(v)) })
	}
	return all
}()

func nativeNamesOf(v token.Version) nativeNames {
	return nativeByVersion[v]()
}

func readNativeNames(v token.Version) nativeNames {
	table := builtins.Table(v)
	n := nativeNames{
		functions: make(map[string]string, table.NumFunctions()),
		classes:   make(map[string]string, table.NumClasses()),
		declared:  make(map[string]bool, table.NumClasses()),
		constants: make(map[string]bool, table.NumConstants()),
	}
	for f := range table.Functions() {
		n.functions[token.ToLowerASCII(f.Name())] = f.Name()
	}
	for c := range table.Constants() {
		n.constants[c.Name()] = true
	}
	for c := range table.Classes() {
		n.declared[c.Name()] = true
		if c.Kind() == symbols.Class || c.Kind() == symbols.Enum {
			n.classes[token.ToLowerASCII(c.Name())] = c.Name()
		}
	}
	return n
}
