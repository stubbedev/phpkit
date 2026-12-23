package doctrine

import (
	"strings"

	"github.com/ajitpratap0/GoSQLX/pkg/models"
	sqlast "github.com/ajitpratap0/GoSQLX/pkg/sql/ast"
	"github.com/ajitpratap0/GoSQLX/pkg/sql/keywords"
	"github.com/ajitpratap0/GoSQLX/pkg/sql/parser"
	"github.com/ajitpratap0/GoSQLX/pkg/sql/tokenizer"

	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	dqlSelect        = "SELECT "
	dqlFrom          = " FROM "
	dqlCount         = "COUNT"
	dqlSpace         = string(rune(token.CharSpace))
	dqlListSeparator = string(rune(token.CharComma))
	sqlOn            = "ON"
	sqlNamespace     = "$"
)

// parseDQL reads DQL as the SQL it is but for three things: a class is a name
// with backslashes, a join takes its condition after WITH, and any word can name
// a field. SQLite is the dialect that has the parameters of DQL.
func parseDQL(dql string) (*sqlast.AST, bool) {
	t := tokenizer.GetTokenizer()
	defer tokenizer.PutTokenizer(t)
	t.SetDialect(keywords.DialectSQLite)
	tokens, err := t.TokenizeString(strings.ReplaceAll(dql, token.TextNamespaceSeparator, sqlNamespace))
	if err != nil {
		return nil, false
	}
	for i := range tokens {
		word := &tokens[i].Token
		switch {
		case i > 0 && tokens[i-1].Token.Type == models.TokenTypePeriod && word.Type.IsKeyword():
			*word = models.NewToken(models.TokenTypeIdentifier, word.Value)
		case word.Type == models.TokenTypeWith:
			*word = models.NewToken(models.TokenTypeOn, sqlOn)
		}
	}
	p := parser.GetParser()
	defer parser.PutParser(p)
	p.ApplyOptions(parser.WithDialect(string(keywords.DialectSQLite)))
	tree, err := p.ParseFromModelTokens(tokens)
	return tree, err == nil
}

func className(table string) (string, bool) {
	return strings.ReplaceAll(table, sqlNamespace, token.TextNamespaceSeparator), strings.Contains(table, sqlNamespace)
}

func tableOf(n sqlast.Node) string {
	switch t := n.(type) {
	case *sqlast.TableReference:
		return t.Name
	case *sqlast.UpdateStatement:
		return t.TableName
	case *sqlast.DeleteStatement:
		return t.TableName
	}
	return token.TextNone
}

// rowOf is what DQL that selects from one entity gives for a row.
func (r *resolver) rowOf(dst *types.Arena, dql string) (types.Type, bool) {
	tree, ok := parseDQL(dql)
	if !ok || len(tree.Statements) != 1 {
		return types.Type{}, false
	}
	query, ok := tree.Statements[0].(*sqlast.SelectStatement)
	if !ok || len(query.From) != 1 || query.From[0].Alias == token.TextNone {
		return types.Type{}, false
	}
	class, _ := className(query.From[0].Name)
	m, ok := r.entity(class)
	if !ok {
		return types.Type{}, false
	}
	r.items = r.items[:0]
	whole, unnamed := false, 0
	for _, expr := range query.Columns {
		name := token.TextNone
		if aliased, ok := expr.(*sqlast.AliasedExpression); ok {
			expr, name = aliased.Expr, aliased.Alias
		}
		switch e := expr.(type) {
		case *sqlast.Identifier:
			if e.Table == token.TextNone && e.Name == query.From[0].Alias && name == token.TextNone && !whole {
				whole = true
				continue
			}
			col, ok := m.column(e.Name)
			if !ok || e.Table != query.From[0].Alias || col.link != scalarField {
				return types.Type{}, false
			}
			if name == token.TextNone {
				name = e.Name
			}
			r.items = append(r.items, dst.ShapeItem(dst.StringLit(name), dst.Import(col.typ), false))
		case *sqlast.FunctionCall:
			if !strings.EqualFold(e.Name, dqlCount) {
				return types.Type{}, false
			}
			key := dst.StringLit(name)
			if name == token.TextNone {
				unnamed++
				key = dst.IntLit(int64(unnamed))
			}
			r.items = append(r.items, dst.ShapeItem(key, dst.IntRange(types.Range{Min: 0, HasMin: true}), false))
		default:
			return types.Type{}, false
		}
	}
	switch {
	case whole && len(r.items) == 0:
		return dst.Named(m.class, types.Exact), true
	case !whole && len(r.items) > 0:
		return dst.Shape(types.ShapeSpec{Items: r.items}), true
	}
	return types.Type{}, false
}
