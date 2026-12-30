package xmlattr

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/stubbedev/phpkit/ast"
)

// Walk visits each element of a source as it begins, with its place and the elements that it is in, the
// outermost first. These are only lent.
func Walk(src string, visit func(t xml.StartElement, at ast.Span, within []xml.StartElement)) error {
	d := xml.NewDecoder(strings.NewReader(src))
	var within []xml.StartElement
	for {
		start := d.InputOffset()
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			visit(t, ast.Span{Start: uint32(start), End: uint32(d.InputOffset())}, within)
			within = append(within, t)
		case xml.EndElement:
			if len(within) > 0 {
				within = within[:len(within)-1]
			}
		}
	}
}
