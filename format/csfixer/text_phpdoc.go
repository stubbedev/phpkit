package csfixer

import "github.com/stubbedev/phpkit/phpdoc"

// The names of tags, without their @, beyond those that docs has.
const (
	tagAccess            = "access"
	tagAPI               = "api"
	tagAuthor            = "author"
	tagCategory          = "category"
	tagCopyright         = "copyright"
	tagDeprecated        = "deprecated"
	tagExample           = "example"
	tagID                = "id"
	tagInheritdoc        = "inheritdoc"
	tagInheritdocs       = "inheritdocs"
	tagInternal          = "internal"
	tagLicense           = "license"
	tagLink              = "link"
	tagPackage           = "package"
	tagSee               = "see"
	tagSource            = "source"
	tagSubpackage        = "subpackage"
	tagTableOfContents   = "toc"
	tagNoNamedArguments  = "no-named-arguments"
	tagTodo              = "todo"
	tagTutorial          = "tutorial"
	tagUses              = "uses"
	tagVersion           = "version"
	inheritdocAnnotation = phpdoc.TextTagMark + tagInheritdoc
	fullStops            = ".。"
	docLineStart         = " *"
	docLineText          = docLineStart + oneSpace
	docCommentClose      = " */"
)

// Parts of the patterns that the rules for docblocks have. They mean by white space what PCRE does.
const (
	patternSpaces    = "\\t-\\r \\x{85}\\x{180E}\\p{Z}"
	patternSpace     = "[" + patternSpaces + "]"
	patternNotSpace  = "[^" + patternSpaces + "]"
	patternBlank     = "[\\t\\x{180E}\\p{Zs}]"
	patternNewline   = "(?:\\r\\n|[\\n\\v\\f\\r])"
	patternAnyCase   = "(?i)"
	patternOr        = "|"
	patternGroupEnds = ")"
)
