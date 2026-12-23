package doctrine

import (
	"slices"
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
	dqlEmpty         = "EMPTY"
	dqlHidden        = "HIDDEN"
	dqlIndex         = "INDEX"
	dqlBy            = "BY"
	dqlInstance      = "INSTANCE"
	dqlMember        = "MEMBER"
	dqlOf            = "OF"
	dqlNew           = "NEW"
	dqlPartial       = "PARTIAL"
	sqlOn            = "ON"
	sqlAlways        = "1"
	sqlIn            = "IN"
	sqlFrom          = "FROM"
	sqlNull          = "NULL"
	sqlOpen          = "("
	sqlClose         = ")"
	sqlLeft          = "LEFT"
	sqlNamespace     = "$"
)

const (
	dqlFunctionAbs              = "ABS"
	dqlFunctionAvg              = "AVG"
	dqlFunctionBitAnd           = "BIT_AND"
	dqlFunctionBitOr            = "BIT_OR"
	dqlFunctionCoalesce         = "COALESCE"
	dqlFunctionConcat           = "CONCAT"
	dqlFunctionCurrentDate      = "CURRENT_DATE"
	dqlFunctionCurrentTime      = "CURRENT_TIME"
	dqlFunctionCurrentTimestamp = "CURRENT_TIMESTAMP"
	dqlFunctionDateAdd          = "DATE_ADD"
	dqlFunctionDateDiff         = "DATE_DIFF"
	dqlFunctionDateSub          = "DATE_SUB"
	dqlFunctionIdentity         = "IDENTITY"
	dqlFunctionLength           = "LENGTH"
	dqlFunctionLocate           = "LOCATE"
	dqlFunctionLower            = "LOWER"
	dqlFunctionMax              = "MAX"
	dqlFunctionMin              = "MIN"
	dqlFunctionMod              = "MOD"
	dqlFunctionNullif           = "NULLIF"
	dqlFunctionSize             = "SIZE"
	dqlFunctionSqrt             = "SQRT"
	dqlFunctionSubstring        = "SUBSTRING"
	dqlFunctionSum              = "SUM"
	dqlFunctionTrim             = "TRIM"
	dqlFunctionUpper            = "UPPER"
)

// scalarFunctions give what the database gives. The others that DQL has are
// custom and can give anything.
var scalarFunctions = map[string]bool{
	dqlFunctionAbs:              true,
	dqlFunctionAvg:              true,
	dqlFunctionBitAnd:           true,
	dqlFunctionBitOr:            true,
	dqlFunctionCoalesce:         true,
	dqlFunctionConcat:           true,
	dqlFunctionCurrentDate:      true,
	dqlFunctionCurrentTime:      true,
	dqlFunctionCurrentTimestamp: true,
	dqlFunctionDateAdd:          true,
	dqlFunctionDateDiff:         true,
	dqlFunctionDateSub:          true,
	dqlFunctionIdentity:         true,
	dqlFunctionLength:           true,
	dqlFunctionLocate:           true,
	dqlFunctionLower:            true,
	dqlFunctionMax:              true,
	dqlFunctionMin:              true,
	dqlFunctionMod:              true,
	dqlFunctionNullif:           true,
	dqlFunctionSize:             true,
	dqlFunctionSqrt:             true,
	dqlFunctionSubstring:        true,
	dqlFunctionSum:              true,
	dqlFunctionTrim:             true,
	dqlFunctionUpper:            true,
}

// indexing is what INDEX BY names: the field of an alias.
type indexing struct{ alias, field string }

type dqlQuery struct {
	tree    *sqlast.AST
	indexes []indexing
}

// parseDQL reads DQL with a parser for SQL, after the tokens of what only DQL
// has are put in the words of SQL. SQLite is the dialect that has the
// parameters of DQL.
func parseDQL(dql string) (dqlQuery, bool) {
	t := tokenizer.GetTokenizer()
	defer tokenizer.PutTokenizer(t)
	t.SetDialect(keywords.DialectSQLite)
	tokens, err := t.TokenizeString(strings.ReplaceAll(dql, token.TextNamespaceSeparator, sqlNamespace))
	if err != nil {
		return dqlQuery{}, false
	}
	r := dqlTokens{in: tokens}
	for len(r.in) > 0 {
		r.next()
	}
	p := parser.GetParser()
	defer parser.PutParser(p)
	p.ApplyOptions(parser.WithDialect(string(keywords.DialectSQLite)))
	tree, err := p.ParseFromModelTokens(r.out)
	return dqlQuery{tree, r.indexes}, err == nil
}

// dqlTokens moves tokens from in to out in the words of SQL.
type dqlTokens struct {
	in, out []models.TokenWithSpan
	indexes []indexing
}

func (r *dqlTokens) word(at int, text string) bool {
	return at < len(r.in) && strings.EqualFold(r.in[at].Token.Value, text) && r.in[at].Token.Type != models.TokenTypeString
}

func (r *dqlTokens) is(at int, kind models.TokenType) bool {
	return at < len(r.in) && r.in[at].Token.Type == kind
}

func (r *dqlTokens) put(kind models.TokenType, text string) {
	r.out = append(r.out, models.WrapToken(models.NewToken(kind, text)))
}

func (r *dqlTokens) after(kind models.TokenType) bool {
	return len(r.out) > 0 && r.out[len(r.out)-1].Token.Type == kind
}

func (r *dqlTokens) next() {
	word := r.in[0].Token
	switch {
	case r.after(models.TokenTypePeriod) && word.Type.IsKeyword():
		r.put(models.TokenTypeIdentifier, word.Value)
	case word.Type == models.TokenTypeWith:
		r.put(models.TokenTypeOn, sqlOn)
	case word.Type == models.TokenTypeJoin || word.Type == models.TokenTypeLeftJoin || word.Type == models.TokenTypeInnerJoin:
		r.join()
		return
	case word.Type == models.TokenTypeDelete && r.is(1, models.TokenTypeIdentifier):
		r.out = append(r.out, r.in[0])
		r.put(models.TokenTypeFrom, sqlFrom)
	case r.word(0, dqlEmpty) && (r.after(models.TokenTypeIs) || r.after(models.TokenTypeNot)):
		r.put(models.TokenTypeNull, sqlNull)
	case r.word(0, dqlHidden) && r.is(1, models.TokenTypeIdentifier):
		r.put(models.TokenTypeIdentifier, sqlNamespace+r.in[1].Token.Value)
		r.in = r.in[1:]
	case r.word(0, dqlNew) && r.is(1, models.TokenTypeIdentifier):
		r.put(models.TokenTypeIdentifier, sqlNamespace+strings.TrimPrefix(r.in[1].Token.Value, sqlNamespace))
		r.in = r.in[1:]
	case r.word(0, dqlIndex) && r.word(1, dqlBy) && r.is(2, models.TokenTypeIdentifier) && r.is(3, models.TokenTypePeriod) && len(r.in) > 4:
		r.indexes = append(r.indexes, indexing{r.in[2].Token.Value, r.in[4].Token.Value})
		r.in = r.in[4:]
	case r.word(0, dqlPartial) && r.is(1, models.TokenTypeIdentifier) && r.is(2, models.TokenTypePeriod) && r.is(3, models.TokenTypeLBrace):
		r.out = append(r.out, r.in[1])
		for len(r.in) > 1 && !r.is(0, models.TokenTypeRBrace) {
			r.in = r.in[1:]
		}
	case (r.word(0, dqlInstance) || r.word(0, dqlMember)) && r.word(1, dqlOf):
		r.contained()
		return
	default:
		r.out = append(r.out, r.in[0])
	}
	r.in = r.in[1:]
}

// join gives a join without a condition one that always holds, as SQL wants one
// for an outer join.
func (r *dqlTokens) join() {
	r.out = append(r.out, r.in[0])
	r.in = r.in[1:]
	for r.is(0, models.TokenTypeIdentifier) || r.is(0, models.TokenTypePeriod) || r.is(0, models.TokenTypeAs) || r.after(models.TokenTypePeriod) {
		if len(r.in) == 0 {
			return
		}
		r.next()
	}
	if !r.is(0, models.TokenTypeWith) && !r.is(0, models.TokenTypeOn) {
		r.put(models.TokenTypeOn, sqlOn)
		r.put(models.TokenTypeNumber, sqlAlways)
	}
}

// contained makes INSTANCE OF and MEMBER OF the IN of SQL, whose right side is
// in parentheses.
func (r *dqlTokens) contained() {
	r.put(models.TokenTypeIn, sqlIn)
	r.in = r.in[2:]
	if r.is(0, models.TokenTypeLParen) {
		return
	}
	r.put(models.TokenTypeLParen, sqlOpen)
	for len(r.in) > 0 {
		r.next()
		if !r.after(models.TokenTypePeriod) && !r.is(0, models.TokenTypePeriod) {
			break
		}
	}
	r.put(models.TokenTypeRParen, sqlClose)
}

func className(name string) (string, bool) {
	class := strings.ReplaceAll(name, sqlNamespace, token.TextNamespaceSeparator)
	return strings.TrimPrefix(class, token.TextNamespaceSeparator), strings.Contains(name, sqlNamespace)
}

// classIn is the name that a part of a query gives a class, if it gives one.
func classIn(n sqlast.Node) string {
	switch t := n.(type) {
	case *sqlast.TableReference:
		return t.Name
	case *sqlast.UpdateStatement:
		return t.TableName
	case *sqlast.DeleteStatement:
		return t.TableName
	case *sqlast.FunctionCall:
		return t.Name
	case *sqlast.Identifier:
		return t.Name
	}
	return token.TextNone
}

// entitySource is an entity that a query reads under an alias. It has no model
// if its class is not a known entity.
type entitySource struct {
	alias    string
	model    *model
	root     bool
	optional bool
}

func (s entitySource) column(name string) (column, bool) {
	if s.model == nil {
		return column{}, false
	}
	return s.model.column(name)
}

func (r *resolver) sourcesOf(query *sqlast.SelectStatement) ([]entitySource, bool) {
	sources := make([]entitySource, 0, len(query.From)+len(query.Joins))
	for _, from := range query.From {
		class, _ := className(from.Name)
		if from.Alias == token.TextNone {
			return nil, false
		}
		m, _ := r.entity(class)
		sources = append(sources, entitySource{alias: from.Alias, model: m, root: true})
	}
	for _, join := range query.Joins {
		if join.Comma {
			return nil, false
		}
		joined := entitySource{alias: join.Right.Alias, optional: strings.HasPrefix(join.Type, sqlLeft)}
		class, _ := className(join.Right.Name)
		if alias, field, linked := strings.Cut(join.Right.Name, pathSeparator); linked {
			from, ok := sourceNamed(sources, alias)
			if !ok {
				return nil, false
			}
			col, _ := from.column(field)
			class, joined.optional = col.target, joined.optional || from.optional
		} else {
			joined.root = true
		}
		joined.model, _ = r.entity(class)
		sources = append(sources, joined)
	}
	return sources, true
}

func sourceNamed(sources []entitySource, alias string) (entitySource, bool) {
	at := slices.IndexFunc(sources, func(s entitySource) bool { return s.alias == alias })
	if at < 0 {
		return entitySource{}, false
	}
	return sources[at], true
}

// selection is what the columns of a query give for a row.
type selection struct {
	entity      types.Type
	entityAlias string
	entityKey   string
	object      types.Type
	fields      []indexing
	unnamed     int
}

// rowsOf is what DQL gives: a row, or an array of rows by what INDEX BY names.
func (r *resolver) rowsOf(dst *types.Arena, dql string) (types.Type, bool) {
	parsed, ok := parseDQL(dql)
	if !ok || len(parsed.tree.Statements) != 1 {
		return types.Type{}, false
	}
	query, ok := parsed.tree.Statements[0].(*sqlast.SelectStatement)
	if !ok {
		return types.Type{}, false
	}
	sources, ok := r.sourcesOf(query)
	if !ok {
		return types.Type{}, false
	}
	r.items = r.items[:0]
	var s selection
	for _, expr := range query.Columns {
		if !r.selects(dst, &s, sources, expr) {
			return types.Type{}, false
		}
	}
	row, ok := r.row(dst, s)
	if !ok {
		return types.Type{}, false
	}
	return r.indexedRows(dst, row, s, sources, parsed.indexes), true
}

func (r *resolver) row(dst *types.Arena, s selection) (types.Type, bool) {
	switch {
	case !s.object.IsNil():
		return s.object, s.entity.IsNil() && len(r.items) == 0
	case !s.entity.IsNil():
		if len(r.items) == 0 && s.entityKey == token.TextNone {
			return s.entity, true
		}
		key := dst.IntLit(0)
		if s.entityKey != token.TextNone {
			key = dst.StringLit(s.entityKey)
		}
		r.items = append(r.items, dst.ShapeItem(key, s.entity, false))
	case len(r.items) == 0:
		return types.Type{}, false
	}
	return dst.Shape(types.ShapeSpec{Items: r.items, UnorderedKeys: true}), true
}

// selects adds a column to the row. An entity that is joined over an association
// belongs to the one it is joined to and gives no row of its own.
func (r *resolver) selects(dst *types.Arena, s *selection, sources []entitySource, expr sqlast.Expression) bool {
	name := token.TextNone
	if aliased, ok := expr.(*sqlast.AliasedExpression); ok {
		expr, name = aliased.Expr, aliased.Alias
		if strings.HasPrefix(name, sqlNamespace) {
			return true
		}
	}
	id, ok := expr.(*sqlast.Identifier)
	if !ok {
		if class, isNew := r.created(expr); isNew {
			known := s.object.IsNil() && class != token.TextNone
			s.object = dst.Named(class, types.Exact)
			return known
		}
		value, ok := r.valueOf(dst, expr)
		if !ok {
			return false
		}
		key := dst.StringLit(name)
		if name == token.TextNone {
			s.unnamed++
			key = dst.IntLit(int64(s.unnamed))
		}
		r.items = append(r.items, dst.ShapeItem(key, value, false))
		return true
	}
	if id.Table == token.TextNone {
		from, ok := sourceNamed(sources, id.Name)
		if !ok || !from.root {
			return ok
		}
		if !s.entity.IsNil() || from.optional || from.model == nil {
			return false
		}
		s.entity, s.entityAlias, s.entityKey = dst.Named(from.model.class, types.Exact), from.alias, name
		return true
	}
	from, ok := sourceNamed(sources, id.Table)
	if !ok {
		return false
	}
	col, ok := from.column(id.Name)
	if !ok || col.link != scalarField {
		return false
	}
	if name == token.TextNone {
		name = id.Name
	}
	value := dst.Import(col.typ)
	if from.optional {
		value = dst.Union(value, dst.Null())
	}
	s.fields = append(s.fields, indexing{id.Table, id.Name})
	r.items = append(r.items, dst.ShapeItem(dst.StringLit(name), value, false))
	return true
}

// created is the class that NEW makes an object of, which is empty if there is
// no such class.
func (r *resolver) created(expr sqlast.Expression) (string, bool) {
	call, ok := expr.(*sqlast.FunctionCall)
	if !ok {
		return token.TextNone, false
	}
	class, isNew := className(call.Name)
	if !isNew {
		return token.TextNone, false
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return token.TextNone, true
	}
	return k.Name(), true
}

func (r *resolver) valueOf(dst *types.Arena, expr sqlast.Expression) (types.Type, bool) {
	switch e := expr.(type) {
	case *sqlast.FunctionCall:
		if strings.EqualFold(e.Name, dqlCount) {
			return dst.IntRange(types.Range{Min: 0, HasMin: true}), true
		}
		return dst.Import(r.scalar), scalarFunctions[strings.ToUpper(e.Name)]
	case *sqlast.CaseExpression, *sqlast.SubqueryExpression, *sqlast.LiteralValue, *sqlast.BinaryExpression, *sqlast.UnaryExpression, *sqlast.SubstringExpression, *sqlast.PositionExpression:
		return dst.Import(r.scalar), true
	}
	return types.Type{}, false
}

// indexedRows gives the rows the keys that INDEX BY asks for. Rows without an
// entity only have them if the field is among the columns.
func (r *resolver) indexedRows(dst *types.Arena, row types.Type, s selection, sources []entitySource, indexes []indexing) types.Type {
	for _, index := range indexes {
		from, ok := sourceNamed(sources, index.alias)
		if !ok || !from.root || index.alias != s.entityAlias && !slices.Contains(s.fields, index) {
			continue
		}
		key := dst.ArrayKey()
		if col, ok := from.column(index.field); ok && col.typ.Kind() == types.KindInt {
			key = dst.Int()
		}
		return dst.Array(key, row, types.MaybeEmpty)
	}
	return row
}
