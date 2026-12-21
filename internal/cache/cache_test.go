package cache

import (
	"io"
	"reflect"
	"testing"
)

const errLayoutPanic = "Layout(%v) panicked: %v, want a panic: %v"

type (
	packedFields struct {
		A    uint32
		B    uint16
		C, D uint8
	}
	gapBetween struct {
		A uint8
		B uint32
	}
	gapAtEnd struct {
		A uint32
		B uint8
	}
	gapInside struct {
		A [1]gapAtEnd
	}
	filledGap struct {
		A uint8
		_ [3]uint8
		B uint32
	}
)

func TestLayoutRejectsPadding(t *testing.T) {
	for typ, padded := range map[reflect.Type]bool{
		reflect.TypeFor[packedFields](): false,
		reflect.TypeFor[filledGap]():    false,
		reflect.TypeFor[gapBetween]():   true,
		reflect.TypeFor[gapAtEnd]():     true,
		reflect.TypeFor[gapInside]():    true,
	} {
		func() {
			defer func() {
				if r := recover(); (r != nil) != padded {
					t.Errorf(errLayoutPanic, typ, r, padded)
				}
			}()
			Layout(io.Discard, typ)
		}()
	}
}
