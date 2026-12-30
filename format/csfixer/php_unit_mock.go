package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitGetMock              = "getMock"
	phpUnitGetUnconstructedMock = "getMockWithoutInvokingTheOriginalConstructor"
	phpUnitCreateMock           = "createMock"
	phpUnitCreatePartialMock    = "createPartialMock"
)

type phpUnitMock struct {
	onAll
	partial bool
}

func newPhpUnitMock(o *options) fixer {
	target := newPhpUnitTarget(o, phpUnitNewest, phpUnit54, phpUnit55, phpUnitNewest)
	return phpUnitMock{onAll: phpUnitCandidate, partial: target.has(phpUnit55)}
}

func (r phpUnitMock) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := open; i < end; i++ {
			if !f.At(i).IsObjectOperator() {
				continue
			}
			i = f.Next(i)
			switch method := f.At(i); {
			case method.IsWord(token.Identifier, phpUnitGetUnconstructedMock):
				f.Set(i, tokens.Name(phpUnitCreateMock))
			case method.IsWord(token.Identifier, phpUnitGetMock):
				switch f.countArguments(f.Next(i)) {
				case 1:
					f.Set(i, tokens.Name(phpUnitCreateMock))
				case 2:
					if r.partial {
						f.Set(i, tokens.Name(phpUnitCreatePartialMock))
					}
				}
			}
		}
	})
}
