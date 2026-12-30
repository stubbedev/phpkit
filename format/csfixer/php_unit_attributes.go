package csfixer

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

// The tags of PHPUnit that have an attribute.
const (
	phpUnitAfter                    = "after"
	phpUnitAfterClass               = "afterClass"
	phpUnitBackupGlobals            = "backupGlobals"
	phpUnitBackupStaticAttributes   = "backupStaticAttributes"
	phpUnitBefore                   = "before"
	phpUnitBeforeClass              = "beforeClass"
	phpUnitDepends                  = "depends"
	phpUnitDoesNotPerformAssertions = "doesNotPerformAssertions"
	phpUnitGroup                    = "group"
	phpUnitPostCondition            = "postCondition"
	phpUnitPreCondition             = "preCondition"
	phpUnitPreserveGlobalState      = "preserveGlobalState"
	phpUnitRequires                 = "requires"
	phpUnitRunInSeparateProcess     = "runInSeparateProcess"
	phpUnitRunTestsSeparately       = "runTestsInSeparateProcesses"
	phpUnitTestDox                  = "testDox"
	phpUnitTestWith                 = "testWith"
	phpUnitTicket                   = "ticket"
)

// The attributes that are not named after their tag.
const (
	phpUnitBackupStaticProperties = "BackupStaticProperties"
	phpUnitDataProviderExternal   = "DataProviderExternal"
	phpUnitDependsAttribute       = "Depends"
	phpUnitDependsOnClass         = "OnClass"
	phpUnitDependsExternal        = "External"
	phpUnitDependsDeepClone       = "UsingDeepClone"
	phpUnitDependsShallowClone    = "UsingShallowClone"
	phpUnitRequiresPhp            = "RequiresPhp"
	phpUnitRequiresPhpunit        = "RequiresPhpunit"
	phpUnitRequiresFunction       = "RequiresFunction"
	phpUnitRequiresMethod         = "RequiresMethod"
	phpUnitTestWithAttribute      = "TestWith"
	phpUnitTestWithJSONAttribute  = "TestWithJson"
	phpUnitUsesFunction           = "UsesFunction"
	phpUnitUsesClass              = "UsesClass"
	phpUnitRequirements           = `
extension RequiresPhpExtension
function RequiresFunction
PHP RequiresPhp
PHPUnit RequiresPhpunit
OS RequiresOperatingSystem
OSFAMILY RequiresOperatingSystemFamily
setting RequiresSetting
`
)

const (
	phpUnitEnabled      = "enabled"
	phpUnitClone        = "clone"
	phpUnitShallowClone = "shallowClone"
	phpUnitTraitSuffix  = "Trait"
	phpUnitAtLeast      = ">= "
	phpUnitMethodEnds   = tokens.Blanks + token.TextLeftParen + token.TextRightParen

	patternDocEnd = "\\*+/\\n?$"
	// patternTagWords and patternTagText are of what follows a tag.
	patternTagWords = "^" + patternSpace + "+(" + patternNotSpace + "+)(?:" + patternSpace + "+(" + patternNotSpace + "+))?(?:" +
		patternSpace + "+(.+" + patternNotSpace + "))?" + patternSpace + "*(?:" + patternNewline + "|" + patternDocEnd + ")"
	patternTagText   = "^" + patternSpace + "+(.*" + patternNotSpace + ")(?:" + patternNewline + "|" + patternSpace + "*" + patternDocEnd + ")"
	patternVersion   = `^[\p{Nd}.\-]+(?:dev|(?:RC|alpha|beta)[\p{Nd}.])?$`
	patternUsedClass = `^[a-zA-Z\p{Nd}\\]+$`
	patternTestWith  = phpdoc.TextTagMark + phpUnitTestWith + patternSpace + "+"
	patternDataLines = "(?:^|" + patternNewline + ")" + patternSpace + "+\\**" + patternSpace + "*"
)

var (
	tagWords  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternTagWords) })
	tagText   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternTagText) })
	isVersion = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternVersion) })
	usedClass = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternUsedClass) })
	testWith  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternTestWith) })
	dataLines = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternDataLines) })

	phpUnitRequirementOf = wordPairs(phpUnitRequirements)
)

// phpUnitAttribute is an attribute to write: its name without the namespace, and its arguments.
type phpUnitAttribute struct {
	name      string
	arguments []tokens.Token
}

func (a phpUnitAttribute) tokens(space tokens.Token) []tokens.Token {
	all := []tokens.Token{space, tokens.Of(token.Attribute)}
	all = append(all, tokens.NameTokens(token.TextNamespaceSeparator+phpUnitAttributeSpace+a.name)...)
	if len(a.arguments) > 0 {
		all = append(all, tokens.Of(token.LeftParen))
		all = append(all, a.arguments...)
		all = append(all, tokens.Of(token.RightParen))
	}
	return append(all, tokens.Of(token.RightBracket).WithKind(tokens.AttributeClose))
}

// tagScope is where a tag has an attribute for it.
type tagScope uint8

const (
	anyScope tagScope = iota
	classScope
	methodScope
)

type attributedTag struct {
	scope tagScope
	// attributes gives what stands for the annotation, or nothing when that cannot be read.
	attributes func(a *docs.Annotation) []phpUnitAttribute
}

var attributedTags = map[string]attributedTag{
	phpUnitAfter:                    {methodScope, bareAttribute},
	phpUnitAfterClass:               {methodScope, bareAttribute},
	phpUnitBackupGlobals:            {anyScope, switchAttribute},
	phpUnitBackupStaticAttributes:   {anyScope, switchAttribute},
	phpUnitBefore:                   {methodScope, bareAttribute},
	phpUnitBeforeClass:              {methodScope, bareAttribute},
	phpUnitCovers:                   {classScope, coversAttribute},
	phpUnitCoversNothing:            {anyScope, bareAttribute},
	phpUnitDataProvider:             {methodScope, providerAttribute},
	phpUnitDepends:                  {methodScope, dependsAttribute},
	phpUnitDoesNotPerformAssertions: {anyScope, bareAttribute},
	phpUnitGroup:                    {anyScope, textAttribute},
	valueLarge:                      {classScope, bareAttribute},
	valueMedium:                     {classScope, bareAttribute},
	phpUnitPostCondition:            {methodScope, bareAttribute},
	phpUnitPreCondition:             {methodScope, bareAttribute},
	phpUnitPreserveGlobalState:      {anyScope, switchAttribute},
	phpUnitRequires:                 {anyScope, requiresAttribute},
	phpUnitRunInSeparateProcess:     {methodScope, bareAttribute},
	phpUnitRunTestsSeparately:       {classScope, bareAttribute},
	valueSmall:                      {classScope, bareAttribute},
	phpUnitTest:                     {methodScope, bareAttribute},
	phpUnitTestDox:                  {anyScope, textAttribute},
	phpUnitTestWith:                 {methodScope, testWithAttributes},
	phpUnitTicket:                   {anyScope, textAttribute},
	tagUses:                         {classScope, usesAttribute},
}

type phpUnitAttributes struct {
	onAll
	keepAnnotations bool
}

func newPhpUnitAttributes(o *options) fixer {
	return phpUnitAttributes{onAll: phpUnitCandidate, keepAnnotations: o.flag(optionKeepAnnotations, false)}
}

var attributedParts = methodModifiers.With(token.Comment, token.Function, token.Whitespace)

func (r phpUnitAttributes) fix(f *file) {
	if f.Version < token.PHP80 {
		return
	}
	f.eachTestCase(func(open, end int) {
		start := open
		if doc := f.methodDoc(f.testCaseClass(open)); f.At(doc).Is(token.DocComment) {
			start = doc
		}
		for i := end; i >= start; i-- {
			if f.At(i).Is(token.DocComment) {
				r.attribute(f, i)
			}
		}
	})
}

func (r phpUnitAttributes) attribute(f *file, doc int) {
	scope := methodScope
	if f.At(f.NextNotOf(doc, attributedParts)).Is(token.Class) {
		scope = classScope
	}
	b := docs.Parse(f.At(doc).Text)
	present := map[string]bool{}
	for _, a := range slices.Backward(b.Annotations()) {
		tag, ok := attributedTags[a.Tag()]
		if !ok || tag.scope != anyScope && tag.scope != scope {
			continue
		}
		attributes := tag.attributes(a)
		if _, known := present[a.Tag()]; !known {
			present[a.Tag()] = len(attributes) > 0 && f.hasPhpUnitAttribute(doc, attributes[0].name)
		}
		if len(attributes) == 0 {
			continue
		}
		if !present[a.Tag()] {
			space := f.At(doc + 1)
			var inserted []tokens.Token
			for _, attribute := range attributes {
				inserted = append(inserted, attribute.tokens(space)...)
			}
			f.Insert(doc+1, inserted...)
		}
		if !r.keepAnnotations {
			a.Remove()
		}
	}
	if text := b.String(); text != token.TextNone {
		f.SetText(doc, text)
		return
	}
	f.ClearMerging(doc)
}

// hasPhpUnitAttribute tells whether what follows a docblock has an attribute, or one that stands for it.
func (f *file) hasPhpUnitAttribute(doc int, name string) bool {
	for _, group := range f.AttributeGroups(f.Next(doc)) {
		for _, a := range group.Attributes {
			written, ok := strings.CutPrefix(
				strings.TrimLeft(f.ResolveAttribute(a.Name, a.Start), token.TextNamespaceSeparator), phpUnitAttributeSpace)
			if ok && (written == name || name == phpUnitTestWithJSONAttribute && written == phpUnitTestWithAttribute) {
				return true
			}
		}
	}
	return false
}

func oneAttribute(name string, arguments ...tokens.Token) []phpUnitAttribute {
	return []phpUnitAttribute{{name: name, arguments: arguments}}
}

func attributeNameOf(a *docs.Annotation) string {
	if a.Tag() == phpUnitBackupStaticAttributes {
		return phpUnitBackupStaticProperties
	}
	return upperFirst(a.Tag())
}

// afterTag gives the groups that a pattern finds in what follows the tag of an annotation up to the last
// that is there, or nil. One before that may be empty.
func afterTag(a *docs.Annotation, pattern *regexp.Regexp) []string {
	text := a.String()
	for {
		_, rest, found := strings.Cut(text, phpdoc.TextTagMark+a.Tag())
		if !found {
			return nil
		}
		if groups := pattern.FindStringSubmatch(rest); groups != nil {
			for groups[len(groups)-1] == token.TextNone {
				groups = groups[:len(groups)-1]
			}
			return groups
		}
		text = rest
	}
}

func escapedString(text string) tokens.Token {
	return quoted(strings.ReplaceAll(text, singleQuoteText, escapedSingleQuote))
}

// nameOfClass gives the tokens of the ::class of a class.
func nameOfClass(name string) []tokens.Token {
	return append(tokens.NameTokens(name), tokens.Of(token.DoubleColon), classConstant)
}

// classAndText gives the arguments of an attribute for a member of a class.
func classAndText(class, text string) []tokens.Token {
	return append(nameOfClass(class), tokens.Of(token.Comma), tokens.Space(oneSpace), escapedString(text))
}

// classMember splits the name of a member from that of its class. What follows a second :: is lost.
func classMember(text string) (class, member string, ok bool) {
	class, member, ok = strings.Cut(text, token.TextDoubleColon)
	member, _, _ = strings.Cut(member, token.TextDoubleColon)
	return class, member, ok
}

func bareAttribute(a *docs.Annotation) []phpUnitAttribute {
	return oneAttribute(attributeNameOf(a))
}

func textAttribute(a *docs.Annotation) []phpUnitAttribute {
	groups := afterTag(a, tagText())
	if groups == nil {
		return nil
	}
	return oneAttribute(attributeNameOf(a), escapedString(groups[1]))
}

func switchAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if words == nil {
		return nil
	}
	value := token.TextFalse
	if words[1] == phpUnitEnabled {
		value = token.TextTrue
	}
	return oneAttribute(attributeNameOf(a), tokens.Name(value))
}

func coversAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if words == nil {
		return nil
	}
	parts := strings.Split(words[1], token.TextDoubleColon)
	switch {
	case len(parts) == 1 && strings.HasSuffix(parts[0], phpUnitTraitSuffix):
		return oneAttribute(phpUnitCoversTraitAttribute, nameOfClass(parts[0])...)
	case len(parts) == 1:
		return oneAttribute(phpUnitCoversClassAttribute, nameOfClass(parts[0])...)
	case len(parts) == 2 && parts[0] == token.TextNone:
		return oneAttribute(phpUnitCoversFunctionAttribute, escapedString(parts[1]))
	case len(parts) == 2 && parts[1] != token.TextNone:
		return oneAttribute(phpUnitCoversMethodAttribute, classAndText(parts[0], strings.TrimRight(parts[1], phpUnitMethodEnds))...)
	default:
		return nil
	}
}

func providerAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if words == nil {
		return nil
	}
	if class, method, ok := classMember(words[1]); ok {
		return oneAttribute(phpUnitDataProviderExternal, classAndText(class, strings.TrimRight(method, phpUnitMethodEnds))...)
	}
	return oneAttribute(phpUnitDataProviderAttribute, escapedString(strings.TrimRight(words[1], phpUnitMethodEnds)))
}

func dependsAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if words == nil {
		return nil
	}
	cloned, depended := token.TextNone, words[1]
	if len(words) > 2 {
		switch words[1] {
		case phpUnitClone:
			cloned, depended = phpUnitDependsDeepClone, words[2]
		case phpUnitShallowClone:
			cloned, depended = phpUnitDependsShallowClone, words[2]
		}
	}
	class, method, ok := classMember(depended)
	switch {
	case !ok:
		return oneAttribute(phpUnitDependsAttribute+cloned, escapedString(depended))
	case method == token.TextClass:
		return oneAttribute(phpUnitDependsAttribute+phpUnitDependsOnClass+cloned, nameOfClass(class)...)
	default:
		return oneAttribute(phpUnitDependsAttribute+phpUnitDependsExternal+cloned, classAndText(class, method)...)
	}
}

func requiresAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if len(words) <= 2 {
		return nil
	}
	name, ok := phpUnitRequirementOf[words[1]]
	if !ok {
		return nil
	}
	required, version := words[2], token.TextNone
	if len(words) > 3 {
		version = words[3]
	}
	if (name == phpUnitRequiresPhp || name == phpUnitRequiresPhpunit) && version != token.TextNone {
		return oneAttribute(name, escapedString(required+oneSpace+version))
	}
	arguments := []tokens.Token{escapedString(versionConstraint(required))}
	if class, method, ok := classMember(required); ok && name == phpUnitRequiresFunction {
		name, arguments = phpUnitRequiresMethod, classAndText(class, method)
	}
	if version != token.TextNone {
		arguments = append(arguments, tokens.Of(token.Comma), tokens.Space(oneSpace), escapedString(versionConstraint(version)))
	}
	return oneAttribute(name, arguments...)
}

func versionConstraint(version string) string {
	if isVersion().MatchString(version) {
		return phpUnitAtLeast + version
	}
	return version
}

func testWithAttributes(a *docs.Annotation) []phpUnitAttribute {
	content := testWith().ReplaceAllString(a.String(), token.TextNone)
	content = strings.Trim(dataLines().ReplaceAllString(content, token.TextNewline), tokens.Blanks)
	if content == token.TextNone {
		return nil
	}
	var all []phpUnitAttribute
	for line := range strings.SplitSeq(content, token.TextNewline) {
		all = append(all, oneAttribute(phpUnitTestWithJSONAttribute, escapedString(line))...)
	}
	return all
}

func usesAttribute(a *docs.Annotation) []phpUnitAttribute {
	words := afterTag(a, tagWords())
	if words == nil {
		return nil
	}
	if function, ok := strings.CutPrefix(words[1], token.TextDoubleColon); ok {
		return oneAttribute(phpUnitUsesFunction, escapedString(function))
	}
	if usedClass().MatchString(words[1]) {
		return oneAttribute(phpUnitUsesClass, nameOfClass(words[1])...)
	}
	return nil
}
