package csfixer

import (
	"strings"
	"unicode/utf8"
)

type noHomoglyphNames struct{ onAny }

// homoglyphs has a word for each character of ASCII, followed by those that look like it.
const homoglyphs = "0０ 1１ 2２ 3３ 4４ 5５ 6６ 7７ 8８ 9９ AΑАＡ BʙΒВＢ CϹСⅭＣ DⅮＤ EΕЕＥ FϜＦ GɢԌＧ HʜΗНＨ" +
	" IΙІⅠＩ JЈＪ KΚКＫ LʟⅬＬ MΜМⅯＭ NɴΝＮ OΟОＯ PΡРＰ QＱ RʀＲ SЅＳ TΤТＴ UＵ VѴⅤＶ WＷ" +
	" XΧХⅩＸ YʏΥҮＹ ZΖＺ _＿ aɑаａ bЬｂ cϲсⅽｃ dԁⅾｄ eеｅ fｆ gɡｇ hһｈ iɩіⅰｉ jјｊ kｋ lⅼｌ" +
	" mⅿｍ nｎ oοоｏ pрｐ qｑ rｒ sѕｓ tｔ uｕ vνѵⅴｖ wѡｗ xхⅹｘ yуｙ zｚ"

var asciiOfHomoglyph = func() map[rune]rune {
	all := make(map[rune]rune, len(homoglyphs)/utf8.UTFMax)
	for word := range strings.FieldsSeq(homoglyphs) {
		ascii := rune(word[0])
		for _, r := range word[1:] {
			all[r] = ascii
		}
	}
	return all
}()

func (noHomoglyphNames) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); t.In(nameOrVariable) && utf8.ValidString(t.Text) {
			f.SetText(i, strings.Map(withoutHomoglyph, t.Text))
		}
	}
}

func withoutHomoglyph(r rune) rune {
	if ascii, ok := asciiOfHomoglyph[r]; ok {
		return ascii
	}
	return r
}
