package difftest

import (
	"bufio"
	"fmt"
	"strings"
)

const (
	errLine        = "line %d of the %s: %w"
	errLayout      = "line %d of the %s: want %q, got %q"
	openLayout     = " message..."
	fieldSeparator = " "
)

func eachLine(text, name, layout string, each func(fields []string) error) error {
	fixed, open := strings.CutSuffix(layout, openLayout)
	width := len(strings.Fields(fixed))
	lines := bufio.NewScanner(strings.NewReader(text))
	for n := 1; lines.Scan(); n++ {
		fields := strings.Fields(lines.Text())
		if len(fields) < width || len(fields) > width && !open {
			return fmt.Errorf(errLayout, n, name, layout, lines.Text())
		}
		if err := each(fields); err != nil {
			return fmt.Errorf(errLine, n, name, err)
		}
	}
	return lines.Err()
}
