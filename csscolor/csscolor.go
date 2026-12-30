// Package csscolor finds the colors that a file has in its text, and writes them as CSS does.
package csscolor

import (
	"fmt"
	"iter"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

const (
	hexDigits  = "[0-9a-fA-F]"
	channelOf  = `\s*(\d{1,3})\s*`
	comma      = ","
	notation   = token.TextHash + "(?:" + hexDigits + "{8}|" + hexDigits + "{6}|" + hexDigits + `{3,4})\b|rgba?\(` + channelOf + comma + channelOf + comma + channelOf + `(?:,\s*(\d*\.?\d+)\s*)?\)`
	writtenHex = token.TextHash + "%02x%02x%02x"
	writtenTwo = "%02x"
	writtenRGB = "rgb(%d, %d, %d)"
	rgbAlpha   = "rgba(%d, %d, %d, %s)"
	opaqueHex  = "ff"

	hexBase, decimalBase = 16, 10
	numberBits           = 32
	floatBits            = 64
	fixedNotation        = 'f'
	hundredths           = 100
	longHex              = 6
)

const (
	wholeGroup = iota
	redGroup
	greenGroup
	blueGroup
	alphaGroup
)

var pattern = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(notation) })

// Color has its channels from 0 to 1.
type Color struct{ Red, Green, Blue, Alpha float64 }

// In gives the colors in the strings of a file and in what is outside of PHP, written as #f00,
// #ff0000, either with two or one more digits for the alpha, rgb(255, 0, 0) or rgba(255, 0, 0, 0.5).
func In(tree *ast.File, src string) iter.Seq2[ast.Span, Color] {
	return func(yield func(ast.Span, Color) bool) {
		for _, t := range tree.Tokens(nil, src) {
			if !t.Kind.IsText() {
				continue
			}
			text := t.Text(src)
			for _, m := range pattern().FindAllStringSubmatchIndex(text, -1) {
				group := func(i int) string {
					if m[2*i] < 0 {
						return token.TextNone
					}
					return text[m[2*i]:m[2*i+1]]
				}
				if !yield(ast.Span{Start: t.Start + uint32(m[0]), End: t.Start + uint32(m[1])}, colorOf(group)) {
					return
				}
			}
		}
	}
}

func channel(digits string, base int) float64 {
	n, _ := strconv.ParseUint(digits, base, numberBits) // the pattern takes digits only
	return min(float64(n)/math.MaxUint8, 1)
}

func colorOf(group func(int) string) Color {
	if hex, ok := strings.CutPrefix(group(wholeGroup), token.TextHash); ok {
		return hexColor(hex)
	}
	alpha := 1.0
	if written := group(alphaGroup); written != token.TextNone {
		alpha, _ = strconv.ParseFloat(written, floatBits)
	}
	return Color{Red: channel(group(redGroup), decimalBase), Green: channel(group(greenGroup), decimalBase), Blue: channel(group(blueGroup), decimalBase), Alpha: min(alpha, 1)}
}

func hexColor(hex string) Color {
	if len(hex) < longHex {
		twice := make([]byte, 0, 2*len(hex))
		for i := range len(hex) {
			twice = append(twice, hex[i], hex[i])
		}
		hex = string(twice)
	}
	hex += opaqueHex
	return Color{Red: channel(hex[:2], hexBase), Green: channel(hex[2:4], hexBase), Blue: channel(hex[4:6], hexBase), Alpha: channel(hex[6:8], hexBase)}
}

func (c Color) bytes() (red, green, blue, alpha int) {
	of := func(v float64) int { return int(math.Round(v * math.MaxUint8)) }
	return of(c.Red), of(c.Green), of(c.Blue), of(c.Alpha)
}

// Hex writes the color as #ff0000, with two more digits if it is not opaque.
func (c Color) Hex() string {
	red, green, blue, alpha := c.bytes()
	hex := fmt.Sprintf(writtenHex, red, green, blue)
	if c.Alpha < 1 {
		hex += fmt.Sprintf(writtenTwo, alpha)
	}
	return hex
}

// RGB writes the color as rgb(255, 0, 0), or with rgba() if it is not opaque.
func (c Color) RGB() string {
	red, green, blue, _ := c.bytes()
	if c.Alpha < 1 {
		return fmt.Sprintf(rgbAlpha, red, green, blue, strconv.FormatFloat(math.Round(c.Alpha*hundredths)/hundredths, fixedNotation, -1, floatBits))
	}
	return fmt.Sprintf(writtenRGB, red, green, blue)
}
