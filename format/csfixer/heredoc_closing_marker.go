package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	defaultHeredocMarker = "EOD"
	markerExtension      = string(rune(token.CharUnderscore))

	markerCSS    = "CSS"
	markerDiff   = "DIFF"
	markerHTML   = "HTML"
	markerJS     = "JS"
	markerJSON   = "JSON"
	markerMD     = "MD"
	markerPHP    = "PHP"
	markerPython = "PYTHON"
	markerRST    = "RST"
	markerTS     = "TS"
	markerSQL    = "SQL"
	markerXML    = "XML"
	markerYAML   = "YAML"
)

var reservedMarkers = []string{
	markerCSS, markerDiff, markerHTML, markerJS, markerJSON, markerMD, markerPHP,
	markerPython, markerRST, markerTS, markerSQL, markerXML, markerYAML,
}

type heredocClosingMarker struct {
	onKind
	marker string
	// reserved has the markers that stay, by their name in upper case.
	reserved map[string]string
	quoted   bool
}

func newHeredocClosingMarker(o *options) fixer {
	r := heredocClosingMarker{
		onKind:   onKind(token.StartHeredoc),
		marker:   o.text(optionClosingMarker, defaultHeredocMarker),
		reserved: map[string]string{},
		quoted:   o.flag(optionExplicitHeredocStyle, false),
	}
	for _, marker := range o.texts(optionReservedClosingMarkers, reservedMarkers, nil) {
		r.reserved[strings.ToUpper(marker)] = marker
	}
	return r
}

func (r heredocClosingMarker) fix(f *file) {
	start := 0
	for i := range f.Len() {
		switch f.At(i).Kind {
		case token.StartHeredoc:
			start = i
		case token.EndHeredoc:
			r.rename(f, start, i)
		}
	}
}

func (r heredocClosingMarker) rename(f *file, start, end int) {
	last := f.At(end).Text
	label := strings.TrimLeft(last, token.TextBlanks)
	marker := freeHeredocMarker(r.replacement(label), f.Text(start+1, end-1))
	quote := token.TextNone
	if strings.Contains(f.At(start).Text, singleQuoteText) {
		quote = singleQuoteText
	} else if r.quoted {
		quote = doubleQuoteText
	}
	f.SetText(start, withHeredocLabel(f.At(start).Text, quote+marker+quote))
	f.SetText(end, last[:len(last)-len(label)]+marker)
}

func (r heredocClosingMarker) replacement(marker string) string {
	marker = strings.ToUpper(marker)
	for {
		if reserved, ok := r.reserved[marker]; ok {
			return reserved
		}
		shorter, ok := strings.CutSuffix(marker, markerExtension)
		if !ok {
			return r.marker
		}
		marker = shorter
	}
}

// freeHeredocMarker makes a marker longer until no line of the content could be the end of the heredoc.
func freeHeredocMarker(marker, content string) string {
	for text := newWordText(content); text.hasLineWithMarker(marker); {
		marker += markerExtension
	}
	return marker
}

func (w wordText) hasLineWithMarker(marker string) bool {
	starts := true
	for i := 0; i < len(w.text); {
		if starts && strings.HasPrefix(w.text[i:], marker) && w.wordEnd(i+len(marker)) == i+len(marker) {
			return true
		}
		r, size := w.runeAt(i)
		starts = strings.ContainsRune(lineBreakChars, r) || starts && w.isSpace(r)
		i += size
	}
	return false
}
