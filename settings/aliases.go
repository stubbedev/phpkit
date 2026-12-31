package settings

import (
	"strings"

	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/token"
)

const (
	aliasesPlugin = "typealiases"
	aliasesPath   = "settings://aliases.php"
	aliasesClass  = "ConfiguredTypeAliases"
	aliasesOpen   = "<?php\n\n/**\n"
	aliasOpen     = " * @phpstan-type "
	aliasesClose  = " */\ninterface " + aliasesClass + " {}\n"
)

// typeAlias is a name that every docblock of the project may use for a type.
type typeAlias struct{ name, typ string }

// valid tells whether the alias can stand in a docblock, which its text must not end.
func (a typeAlias) valid() bool {
	if strings.Contains(a.typ, token.TextBlockCommentEnd) {
		return false
	}
	var name, typ phpdoc.Doc
	named, ok := name.ParseType(a.name)
	if !ok || named.Kind() != phpdoc.KindName || strings.Contains(a.name, token.TextNamespaceSeparator) {
		return false
	}
	_, ok = typ.ParseType(a.typ)
	return ok
}

// Plugin gives a session the type aliases that the settings declare. It goes after the plugins
// whose own it may declare again.
func (s *Settings) Plugin() plugins.Plugin {
	return plugins.Plugin{Name: aliasesPlugin, Discover: func(plugins.Project) (plugins.Facts, error) {
		if len(s.aliases) == 0 {
			return plugins.Facts{}, nil
		}
		return plugins.Facts{Declared: []plugins.Source{{Path: aliasesPath, Src: s.declaredAliases()}}, Aliases: []string{aliasesClass}}, nil
	}}
}

func (s *Settings) declaredAliases() string {
	var b strings.Builder
	b.WriteString(aliasesOpen)
	for _, a := range s.aliases {
		b.WriteString(aliasOpen)
		b.WriteString(a.name)
		b.WriteByte(token.CharSpace)
		b.WriteString(a.typ)
		b.WriteString(token.TextNewline)
	}
	b.WriteString(aliasesClose)
	return b.String()
}
