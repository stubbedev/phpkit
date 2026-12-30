package csfixer

import (
	"regexp"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitExpectedException     = "expectedException"
	phpUnitExpectedCode          = "expectedExceptionCode"
	phpUnitExpectedMessage       = "expectedExceptionMessage"
	phpUnitExpectedMessageRegExp = "expectedExceptionMessageRegExp"

	phpUnitSetExpectedException       = "setExpectedException"
	phpUnitSetExpectedExceptionRegExp = "setExpectedExceptionRegExp"

	emptyDocBlock      = "/** */"
	patternDocNewlines = patternSpace + "*" + patternNewline + "+" + patternSpace + "*\\*" + patternSpace + "*"
)

var (
	docNewlines         = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternDocNewlines) })
	beforeExpectingTest = tokens.SetOf(token.Public, token.Protected, token.Private, token.Final, token.Abstract, token.Comment)
)

type phpUnitNoExpectationAnnotation struct {
	onAll
	regExp, classConst bool
}

func newPhpUnitNoExpectationAnnotation(o *options) fixer {
	return phpUnitNoExpectationAnnotation{
		onAll:      phpUnitCandidate,
		regExp:     newPhpUnitTarget(o, phpUnitNewest, phpUnit32, phpUnit43, phpUnitNewest).has(phpUnit43),
		classConst: o.flag(optionUseClassConst, true),
	}
}

func (r phpUnitNoExpectationAnnotation) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := end - 1; i > open; i-- {
			if !f.isNamedFunction(i) {
				continue
			}
			body := f.NextOf(i, bodyOrEnd)
			doc := f.PrevNonSpace(i)
			for f.At(doc).In(beforeExpectingTest) {
				doc = f.PrevNonSpace(doc)
			}
			if f.At(body).Is(token.LeftBrace) && f.At(doc).Is(token.DocComment) && r.expectInBody(f, doc, body) {
				i = doc
			}
		}
	})
}

// expectInBody makes the annotations of a docblock about an exception a call at the start of a body.
func (r phpUnitNoExpectationAnnotation) expectInBody(f *file, doc, body int) bool {
	b := docs.Parse(f.At(doc).Text)
	expected := map[string]string{}
	for _, a := range b.Tagged(phpUnitExpectedException, phpUnitExpectedCode, phpUnitExpectedMessage, phpUnitExpectedMessageRegExp) {
		expected[a.Tag()] = expectedText(a)
		a.Remove()
	}
	if _, ok := expected[phpUnitExpectedException]; !ok {
		return false
	}
	method := phpUnitSetExpectedException
	if _, ok := expected[phpUnitExpectedMessageRegExp]; ok {
		if !r.regExp {
			return false
		}
		method = phpUnitSetExpectedExceptionRegExp
	}
	code := tokens.Lex(codeStart+phpUnitThisVariable.Text+token.TextObjectOperator+method+token.TextLeftParen+
		strings.Join(r.arguments(expected), separatorComma+oneSpace)+token.TextRightParen+statementEnd, f.Version)
	call := code.Copy(0, code.Len()-1)
	call[0] = tokens.Space(f.Newline + f.DetectIndent(doc) + f.Indent)
	text := b.String()
	if text == token.TextNone {
		text = emptyDocBlock
	}
	f.SetText(doc, text)
	f.Insert(body+1, call...)
	after := body + len(call) + 1
	f.Set(after, tokens.Space(f.Newline+f.At(after).Text))
	return true
}

// expectedText gives what follows the tag of an annotation, on one line.
func expectedText(a *docs.Annotation) string {
	content := a.String()
	tag := phpdoc.TextTagMark + a.Tag()
	for {
		at := strings.Index(content, tag)
		if at < 0 {
			return token.TextNone
		}
		content = content[at+len(tag):]
		if start := docs.SkipSpaces(content, 0); start > 0 {
			content = content[start:]
			break
		}
	}
	if rest, ok := strings.CutSuffix(content, token.TextBlockCommentEnd); ok {
		content = strings.TrimRight(rest, string(rune(token.CharAsterisk)))
	}
	return strings.TrimRight(docNewlines().ReplaceAllString(content, oneSpace), tokens.Blanks)
}

func (r phpUnitNoExpectationAnnotation) arguments(expected map[string]string) []string {
	class, _, _ := strings.Cut(strings.TrimLeft(expected[phpUnitExpectedException], token.TextNamespaceSeparator),
		string(rune(token.CharAsterisk)))
	class = strings.Trim(class, tokens.Blanks)
	arguments := make([]string, 1, 3)
	if r.classConst {
		arguments[0] = token.TextNamespaceSeparator + class + token.TextDoubleColon + token.TextClass
	} else {
		arguments[0] = quoted(class).Text
	}
	message, hasMessage := expected[phpUnitExpectedMessage]
	if !hasMessage {
		message, hasMessage = expected[phpUnitExpectedMessageRegExp]
	}
	code, hasCode := expected[phpUnitExpectedCode]
	switch {
	case hasMessage:
		arguments = append(arguments, quoted(exportEscapes.Replace(message)).Text)
	case hasCode:
		arguments = append(arguments, token.TextNull)
	}
	if hasCode {
		arguments = append(arguments, code)
	}
	return arguments
}

// exportEscapes escapes what var_export() does.
var exportEscapes = strings.NewReplacer(token.TextNamespaceSeparator, token.TextNamespaceSeparator+token.TextNamespaceSeparator,
	singleQuoteText, escapedSingleQuote)
