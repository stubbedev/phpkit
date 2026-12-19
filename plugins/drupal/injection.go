package drupal

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	codeDependencyInjection = "drupal-dependency-injection"
	msgDependencyInjection  = `\Drupal calls should be avoided in classes, use dependency injection instead`
	idDependencyInjection   = "globalDrupalDependencyInjection.useDependencyInjection"

	classPHPUnitTest   = `PHPUnit\Framework\Test`
	classTypedData     = `Drupal\Core\TypedData\TypedDataInterface`
	classStreamWrapper = `Drupal\Core\StreamWrapper\StreamWrapperInterface`
	classTestSiteSetup = `Drupal\TestSite\TestSetupInterface`
)

var DependencyInjection = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeDependencyInjection, Format: msgDependencyInjection, PHPStan: idDependencyInjection})

var injectionExempt = [...]string{classPHPUnitTest, classTypedData, classEntity, classStreamWrapper, classTestSiteSetup}

type injection struct {
	cb *codex.Codebase
	on []analyzer.Callee
}

func newInjection(cb *codex.Codebase) injection {
	i := injection{cb: cb}
	drupal, ok := cb.Class(classDrupal)
	if !ok {
		return i
	}
	for l := range drupal.Members() {
		if m := l.Member(); m.Kind() == symbols.Method && m.Flags()&symbols.Static != 0 {
			i.on = append(i.on, analyzer.Callee{Class: classDrupal, Name: l.Name()})
		}
	}
	return i
}

func (i injection) Callees() []analyzer.Callee { return i.on }

func (i injection) ReturnType(c analyzer.Call) (types.Type, bool) {
	if c.Kind == analyzer.StaticCall && strings.EqualFold(c.Callee.Class, classDrupal) && i.injectable(c.Caller) {
		c.Report(DependencyInjection, analyzer.WholeCall)
	}
	return types.Type{}, false
}

func (i injection) injectable(caller analyzer.Callee) bool {
	if caller.Class == token.TextNone || caller.Name == token.TextNone {
		return false
	}
	k, ok := i.cb.Class(caller.Class)
	if !ok {
		return false
	}
	switch k.Decl().Kind() {
	case symbols.Trait, symbols.Enum:
		return false
	}
	for _, exempt := range injectionExempt {
		if k.Extends(exempt) {
			return false
		}
	}
	m, ok := k.Method(caller.Name)
	return ok && m.Member().Flags()&symbols.Static == 0
}
