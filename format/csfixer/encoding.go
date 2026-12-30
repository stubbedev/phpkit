package csfixer

import (
	"strings"
)

const byteOrderMark = "\xef\xbb\xbf"

type encoding struct{ always }

func (encoding) fix(f *file) {
	if text, marked := strings.CutPrefix(f.At(0).Text, byteOrderMark); marked {
		f.SetText(0, text)
	}
}
