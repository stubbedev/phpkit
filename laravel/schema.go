package laravel

import (
	"cmp"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	schemaParamTable    = "table"
	schemaParamCallback = "callback"
	schemaParamFrom     = "from"
	schemaParamTo       = "to"
	schemaParamType     = "type"
	schemaParamName     = "name"
)

const (
	migrationsDir    = "migrations"
	downMethod       = "down"
	schemaFacade     = `Illuminate\Support\Facades\Schema`
	schemaAlias      = "Schema"
	blueprintClass   = `Illuminate\Database\Schema\Blueprint`
	connectionMethod = "connection"
	setConnection    = "setConnection"
	createMethod     = "create"
	tableMethod      = "table"
	dropMethod       = "drop"
	dropIfExists     = "dropIfExists"
	renameMethod     = "rename"
	nullableMethod   = "nullable"
	unsignedMethod   = "unsigned"
	trueConstant     = "true"
	foreignIDFor     = "foreignIdFor"
	foreignUUIDFor   = "foreignUuidFor"
	foreignULIDFor   = "foreignUlidFor"
	dropColumnMethod = "dropColumn"
	typeSuffix       = "_type"
	keySeparator     = "_"
	defaultKey       = "id"

	rememberTokenColumn = "remember_token"
	createdAtColumn     = "created_at"
	updatedAtColumn     = "updated_at"
	deletedAtColumn     = "deleted_at"
	uuidColumn          = "uuid"
	ulidColumn          = "ulid"
	ipAddressColumn     = "ip_address"
	macAddressColumn    = "mac_address"

	softDeletesMethod         = "softDeletes"
	softDeletesTzMethod       = "softDeletesTz"
	softDeletesDatetimeMethod = "softDeletesDatetime"
	dropSoftDeletesMethod     = "dropSoftDeletes"
	dropSoftDeletesTzMethod   = "dropSoftDeletesTz"
	ipAddressMethod           = "ipAddress"
	macAddressMethod          = "macAddress"

	blueprintRememberToken        = "remembertoken"
	blueprintDropRememberToken    = "dropremembertoken"
	blueprintTimestamps           = "timestamps"
	blueprintTimestampsTz         = "timestampstz"
	blueprintDatetimes            = "datetimes"
	blueprintNullableTimestamps   = "nullabletimestamps"
	blueprintNullableTimestampsTz = "nullabletimestampstz"
	blueprintDropTimestamps       = "droptimestamps"
	blueprintDropTimestampsTz     = "droptimestampstz"

	blueprintAddColumn             = "addcolumn"
	blueprintInteger               = "integer"
	blueprintTinyInteger           = "tinyinteger"
	blueprintSmallInteger          = "smallinteger"
	blueprintMediumInteger         = "mediuminteger"
	blueprintBigInteger            = "biginteger"
	blueprintYear                  = "year"
	blueprintIncrements            = "increments"
	blueprintID                    = "id"
	blueprintUnsignedBigInteger    = "unsignedbiginteger"
	blueprintUnsignedInteger       = "unsignedinteger"
	blueprintUnsignedMediumInteger = "unsignedmediuminteger"
	blueprintUnsignedSmallInteger  = "unsignedsmallinteger"
	blueprintUnsignedTinyInteger   = "unsignedtinyinteger"
	blueprintIntegerIncrements     = "integerincrements"
	blueprintMediumIncrements      = "mediumincrements"
	blueprintSmallIncrements       = "smallincrements"
	blueprintTinyIncrements        = "tinyincrements"
	blueprintBigIncrements         = "bigincrements"
	blueprintForeignID             = "foreignid"
	blueprintChar                  = "char"
	blueprintDateTimeTz            = "datetimetz"
	blueprintDate                  = "date"
	blueprintDateTime              = "datetime"
	blueprintForeignULID           = "foreignulid"
	blueprintForeignUUID           = "foreignuuid"
	blueprintIPAddress             = "ipaddress"
	blueprintJSON                  = "json"
	blueprintJSONB                 = "jsonb"
	blueprintLineString            = "linestring"
	blueprintLongText              = "longtext"
	blueprintMacAddress            = "macaddress"
	blueprintMediumText            = "mediumtext"
	blueprintMultiLineString       = "multilinestring"
	blueprintString                = "string"
	blueprintText                  = "text"
	blueprintTime                  = "time"
	blueprintTimestamp             = "timestamp"
	blueprintTimestampTz           = "timestamptz"
	blueprintTimeTz                = "timetz"
	blueprintULID                  = "ulid"
	blueprintUUID                  = "uuid"
	blueprintBinary                = "binary"
	blueprintBoolean               = "boolean"
	blueprintGeometry              = "geometry"
	blueprintGeometryCollection    = "geometrycollection"
	blueprintMultiPoint            = "multipoint"
	blueprintMultiPolygon          = "multipolygon"
	blueprintMultiPolygonZ         = "multipolygonz"
	blueprintPoint                 = "point"
	blueprintPolygon               = "polygon"
	blueprintComputed              = "computed"
	blueprintDouble                = "double"
	blueprintFloat                 = "float"
	blueprintUnsignedDecimal       = "unsigneddecimal"
	blueprintDecimal               = "decimal"
	blueprintAfter                 = "after"
	blueprintDropColumn            = "dropcolumn"
	blueprintDropIfExists          = "dropifexists"
	blueprintDropSoftDeletes       = "dropsoftdeletes"
	blueprintDropSoftDeletesTz     = "dropsoftdeletestz"
	blueprintRemoveColumn          = "removecolumn"
	blueprintDrop                  = "drop"
	blueprintDropForeign           = "dropforeign"
	blueprintDropFullText          = "dropfulltext"
	blueprintDropIndex             = "dropindex"
	blueprintDropPrimary           = "dropprimary"
	blueprintDropUnique            = "dropunique"
	blueprintForeign               = "foreign"
	blueprintFullText              = "fulltext"
	blueprintIndex                 = "index"
	blueprintPrimary               = "primary"
	blueprintRawIndex              = "rawindex"
	blueprintRenameIndex           = "renameindex"
	blueprintSpatialIndex          = "spatialindex"
	blueprintUnique                = "unique"
	blueprintDropSpatialIndex      = "dropspatialindex"
	blueprintVectorIndex           = "vectorindex"
	blueprintDropMorphs            = "dropmorphs"
	blueprintEnum                  = "enum"
	blueprintMorphs                = "morphs"
	blueprintNullableMorphs        = "nullablemorphs"
	blueprintNullableNumericMorphs = "nullablenumericmorphs"
	blueprintNullableULIDMorphs    = "nullableulidmorphs"
	blueprintNullableUUIDMorphs    = "nullableuuidmorphs"
	blueprintNumericMorphs         = "numericmorphs"
	blueprintRename                = "rename"
	blueprintRenameColumn          = "renamecolumn"
	blueprintSet                   = "set"
	blueprintSoftDeletesTz         = "softdeletestz"
	blueprintSoftDeletesDatetime   = "softdeletesdatetime"
	blueprintSoftDeletes           = "softdeletes"
	blueprintULIDMorphs            = "ulidmorphs"
	blueprintUUIDMorphs            = "uuidmorphs"
)

type ColumnType uint8

const (
	ColumnMixed ColumnType = iota
	ColumnInt
	ColumnNonNegativeInt
	ColumnString
	ColumnBool
	ColumnFloat
	ColumnEnum
	ColumnSet
)

type Column struct {
	Type     ColumnType
	Nullable bool
	Options  []string
}

type Presence uint8

const (
	Missing Presence = iota
	Present
	Unknown
)

type ModelKey struct {
	Table      string
	Key        string
	ForeignKey string
}

type ModelKeys func(class string) (ModelKey, Presence)

type schemaTable struct {
	columns map[string]Column
	unknown bool
}

type Schema struct {
	tables  map[string]schemaTable
	unknown bool
}

// Creates reports whether the migrations leave a table of that name.
func (s Schema) Creates(table string) bool {
	_, ok := s.tables[table]
	return ok
}

func (s Schema) Column(table, column string) (Column, Presence) {
	t, ok := s.tables[table]
	switch {
	case s.unknown || ok && t.unknown:
		return Column{}, Unknown
	case !ok:
		return Column{}, Missing
	}
	c, ok := t.columns[column]
	if !ok {
		return Column{}, Missing
	}
	return c, Present
}

type opKind uint8

const (
	opCreate opKind = iota
	opDropTable
	opRenameTable
	opSetColumn
	opForeignKey
	opDropColumn
	opRenameColumn
	opUnknownTable
	opRawTable
	opUnknownSchema
)

type op struct {
	kind     opKind
	table    string
	name     string
	to       string
	column   Column
	model    string
	keyed    bool
	byID     bool
	unsigned bool
}

type Migrations struct{ ops []op }

func MigrationsDir(root string) string { return filepath.Join(root, databaseDir, migrationsDir) }

func ReadMigrations(fsys fs.FS, dir string) (Migrations, error) {
	var paths []string
	err := hostfs.Walk(fsys, dir, func(abs string, isDir bool) bool {
		if !isDir && strings.EqualFold(filepath.Ext(abs), token.TextSourceExtension) {
			paths = append(paths, strings.Clone(abs))
		}
		return true
	})
	if errors.Is(err, fs.ErrNotExist) {
		return Migrations{}, nil
	}
	if err != nil {
		return Migrations{}, hostfs.ListError(dir, err)
	}
	slices.SortFunc(paths, func(a, b string) int {
		return cmp.Or(strings.Compare(filepath.Base(a), filepath.Base(b)), strings.Compare(a, b))
	})
	var r migrationReader
	for _, path := range paths {
		src, err := hostfs.ReadString(fsys, path)
		if err != nil {
			return Migrations{}, hostfs.ReadError(path, err)
		}
		if err := phpfile.Inspect(path, src, r.file); err != nil {
			return Migrations{}, err
		}
	}
	return Migrations{ops: r.ops}, nil
}

type migrationReader struct {
	f   *phpfile.File
	ops []op
}

func (r *migrationReader) emit(o op) { r.ops = append(r.ops, o) }

func (r *migrationReader) file(f *phpfile.File) {
	if len(f.Tree.Errors) > 0 {
		return
	}
	r.f = f
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		c, ok := ast.As[ast.ClassDecl](n)
		if !ok {
			return true
		}
		for _, member := range c.Members().All() {
			m, ok := ast.As[ast.Method](member)
			if !ok || m.Name().Span().Text(f.Src) == downMethod || m.Body().IsNil() || m.Body().Stmts().Len() == 0 {
				continue
			}
			ast.Walk(m.Body().Node(), func(n ast.Node) bool {
				switch n.Kind() {
				case ast.KindExprStmt:
					r.statement(ast.Narrow[ast.ExprStmt](n).Expr())
				case ast.KindStaticCall:
					call := ast.Narrow[ast.StaticCall](n)
					r.rawStatement(call.Name(), call.Args())
				case ast.KindMethodCall:
					call := ast.Narrow[ast.MethodCall](n)
					r.rawStatement(call.Name(), call.Args())
				}
				return true
			})
		}
		return true
	})
}

func (r *migrationReader) statement(x ast.Expr) {
	call, name, ok := r.schemaCall(x)
	if !ok {
		return
	}
	switch name {
	case createMethod:
		r.alterTable(call, true)
	case tableMethod:
		r.alterTable(call, false)
	case dropMethod, dropIfExists:
		if t, ok := r.literalArg(call, 0, schemaParamTable); ok {
			r.emit(op{kind: opDropTable, table: t})
		}
	case renameMethod:
		from, fromOK := r.literalArg(call, 0, schemaParamFrom)
		to, toOK := r.literalArg(call, 1, schemaParamTo)
		if fromOK && toOK {
			r.emit(op{kind: opRenameTable, table: from, to: to})
		}
	}
}

func (r *migrationReader) schemaCall(x ast.Expr) (ast.ArgList, string, bool) {
	if call, ok := ast.As[ast.StaticCall](x); ok && r.isSchema(call.Class()) {
		return call.Args(), r.f.Identifier(call.Name()), true
	}
	call, ok := ast.As[ast.MethodCall](x)
	if !ok {
		return ast.ArgList{}, token.TextNone, false
	}
	conn, ok := ast.As[ast.StaticCall](call.Object())
	if !ok || !r.isSchema(conn.Class()) {
		return ast.ArgList{}, token.TextNone, false
	}
	if n := r.f.Identifier(conn.Name()); n != connectionMethod && n != setConnection {
		return ast.ArgList{}, token.TextNone, false
	}
	return call.Args(), r.f.Identifier(call.Name()), true
}

func (r *migrationReader) isSchema(class ast.Expr) bool {
	name := r.f.ClassName(class)
	return strings.EqualFold(name, schemaFacade) || strings.EqualFold(name, schemaAlias)
}

func (r *migrationReader) literalArg(args ast.ArgList, position int, name string) (string, bool) {
	x, ok := args.Find(position, name, r.f.Src)
	if !ok {
		return token.TextNone, false
	}
	return r.literal(x)
}

func (r *migrationReader) literal(x ast.Expr) (string, bool) {
	s, ok := ast.StringValue(x, r.f.Src)
	return strings.Clone(s), ok
}

type nameKind uint8

const (
	nameAbsent nameKind = iota
	nameText
	nameConstant
)

func (r *migrationReader) name(x ast.Expr) (string, nameKind) {
	if x.IsNil() {
		return token.TextNone, nameAbsent
	}
	if s, ok := r.literal(x); ok {
		return s, nameText
	}
	if _, ok := ast.As[ast.ClassConstFetch](x); ok {
		return token.TextNone, nameConstant
	}
	return token.TextNone, nameAbsent
}

func (r *migrationReader) alterTable(args ast.ArgList, creating bool) {
	tableArg, ok := args.Find(0, schemaParamTable, r.f.Src)
	if !ok {
		return
	}
	table, kind := r.name(tableArg)
	switch kind {
	case nameConstant:
		r.emit(op{kind: opUnknownSchema})
		return
	case nameAbsent:
		return
	}
	if creating {
		r.emit(op{kind: opCreate, table: table})
	}
	callback, ok := args.Find(1, schemaParamCallback, r.f.Src)
	if !ok {
		return
	}
	param, stmts, ok := r.blueprintClosure(callback)
	if !ok {
		return
	}
	if class, typed := r.f.TypeName(param.Type()); typed && !strings.EqualFold(class, blueprintClass) {
		return
	}
	r.columns(table, r.f.Variable(param.Var()), stmts)
}

func (r *migrationReader) blueprintClosure(x ast.Expr) (ast.Param, []ast.Expr, bool) {
	if fn, ok := ast.As[ast.ArrowFunction](x); ok {
		return firstParam(fn.Params(), []ast.Expr{fn.Body()})
	}
	fn, ok := ast.As[ast.Closure](x)
	if !ok {
		return ast.Param{}, nil, false
	}
	var stmts []ast.Expr
	for _, s := range fn.Body().Stmts().All() {
		if s.Kind() != ast.KindIf {
			stmts = appendExpr(stmts, s.Node())
			continue
		}
		ast.Walk(s.Node(), func(n ast.Node) bool {
			stmts = appendExpr(stmts, n)
			return true
		})
	}
	return firstParam(fn.Params(), stmts)
}

func (r *migrationReader) afterClosure(x ast.Expr) (ast.Param, []ast.Expr, bool) {
	if fn, ok := ast.As[ast.ArrowFunction](x); ok {
		return firstParam(fn.Params(), []ast.Expr{fn.Body()})
	}
	fn, ok := ast.As[ast.Closure](x)
	if !ok {
		return ast.Param{}, nil, false
	}
	var stmts []ast.Expr
	for _, s := range fn.Body().Stmts().All() {
		stmts = appendExpr(stmts, s.Node())
	}
	return firstParam(fn.Params(), stmts)
}

func appendExpr(stmts []ast.Expr, n ast.Node) []ast.Expr {
	if e, ok := ast.As[ast.ExprStmt](n); ok {
		return append(stmts, e.Expr())
	}
	return stmts
}

func firstParam(params ast.Nodes[ast.Param], stmts []ast.Expr) (ast.Param, []ast.Expr, bool) {
	if params.Len() == 0 {
		return ast.Param{}, nil, false
	}
	return params.At(0), stmts, true
}

type columnCall struct {
	outer    ast.MethodCall
	first    ast.MethodCall
	method   string
	nullable bool
	unsigned bool
	first0   ast.Expr
	second   ast.Expr
}

func (r *migrationReader) columns(table, param string, stmts []ast.Expr) {
	current := table
	for _, x := range stmts {
		outer, ok := ast.As[ast.MethodCall](x)
		if !ok || r.f.Identifier(outer.Name()) == token.TextNone {
			continue
		}
		c := columnCall{outer: outer, first: outer}
		root := x
		for {
			call, ok := ast.As[ast.MethodCall](root)
			if !ok {
				break
			}
			switch r.f.Identifier(call.Name()) {
			case nullableMethod:
				c.nullable = c.nullable || nullableArgument(r.f, call)
			case unsignedMethod:
				c.unsigned = true
			}
			c.first = call
			root = call.Object()
		}
		v, ok := ast.As[ast.Variable](root)
		c.method = r.f.Identifier(c.first.Name())
		if !ok || r.f.Variable(v) != param || c.method == token.TextNone {
			continue
		}
		if args := c.first.Args().Args(); args.Len() > 0 {
			c.first0 = args.At(0).Value()
			if args.Len() > 1 {
				c.second = args.At(1).Value()
			}
		}
		current = r.column(table, current, c)
	}
}

func nullableArgument(f *phpfile.File, call ast.MethodCall) bool {
	args := call.Args().Args()
	if args.Len() == 0 {
		return true
	}
	fetch, ok := ast.As[ast.ConstFetch](args.At(0).Value())
	return !ok || strings.EqualFold(fetch.Span().Text(f.Src), trueConstant)
}

func (r *migrationReader) column(table, current string, c columnCall) string {
	switch c.method {
	case foreignIDFor, foreignUUIDFor, foreignULIDFor:
		r.foreignKey(current, c)
		return current
	}
	name, kind := r.name(c.first0)
	switch kind {
	case nameConstant:
		r.emit(op{kind: opUnknownTable, table: current})
		return current
	case nameAbsent:
		if c.method == dropColumnMethod {
			r.dropColumns(current, c.first0)
		}
		if r.unnamed(current, strings.ToLower(c.method)) {
			return current
		}
		named, ok := defaultColumns[c.method]
		if !ok {
			return current
		}
		name = named
	}
	method := strings.ToLower(c.method)
	if method == blueprintAddColumn {
		method, name = r.addedColumn(c.first.Args())
	}
	return r.alter(table, current, method, name, c)
}

func (r *migrationReader) addedColumn(args ast.ArgList) (string, string) {
	method, _ := r.literalArg(args, 0, schemaParamType)
	name, _ := r.literalArg(args, 1, schemaParamName)
	method = strings.ToLower(method)
	if method == blueprintAddColumn {
		method = token.TextNone
	}
	return method, name
}

func (r *migrationReader) dropColumns(table string, x ast.Expr) {
	list, ok := ast.As[ast.Array](x)
	if !ok {
		return
	}
	for _, item := range list.Items().All() {
		if name, ok := r.literal(item.Value()); ok {
			r.emit(op{kind: opDropColumn, table: table, name: name})
		}
	}
}

func (r *migrationReader) unnamed(table, method string) bool {
	switch method {
	case blueprintRememberToken:
		r.emit(op{kind: opSetColumn, table: table, name: rememberTokenColumn, column: Column{Type: ColumnString, Nullable: true}})
	case blueprintDropRememberToken:
		r.emit(op{kind: opDropColumn, table: table, name: rememberTokenColumn})
	case blueprintTimestamps, blueprintTimestampsTz, blueprintDatetimes, blueprintNullableTimestamps, blueprintNullableTimestampsTz:
		r.emit(op{kind: opSetColumn, table: table, name: createdAtColumn, column: Column{Type: ColumnString, Nullable: true}})
		r.emit(op{kind: opSetColumn, table: table, name: updatedAtColumn, column: Column{Type: ColumnString, Nullable: true}})
	case blueprintDropTimestamps, blueprintDropTimestampsTz:
		r.emit(op{kind: opDropColumn, table: table, name: createdAtColumn})
		r.emit(op{kind: opDropColumn, table: table, name: updatedAtColumn})
	default:
		return false
	}
	return true
}

var defaultColumns = map[string]string{
	softDeletesMethod: deletedAtColumn, softDeletesTzMethod: deletedAtColumn, softDeletesDatetimeMethod: deletedAtColumn,
	dropSoftDeletesMethod: deletedAtColumn, dropSoftDeletesTzMethod: deletedAtColumn,
	uuidColumn: uuidColumn, defaultKey: defaultKey, ulidColumn: ulidColumn,
	ipAddressMethod: ipAddressColumn, macAddressMethod: macAddressColumn,
}

func (r *migrationReader) foreignKey(table string, c columnCall) {
	o := op{kind: opForeignKey, table: table, column: Column{Nullable: c.nullable}, unsigned: c.unsigned}
	if fetch, ok := ast.As[ast.ClassConstFetch](c.first0); ok {
		o.model = r.f.ClassName(fetch.Class())
	} else if s, ok := r.literal(c.first0); ok {
		o.model = s
	}
	if o.model == token.TextNone {
		return
	}
	o.model = strings.Clone(strings.TrimPrefix(o.model, token.TextNamespaceSeparator))
	if name, ok := r.literal(c.second); ok {
		o.name, o.keyed = name, true
	}
	o.byID = c.method == foreignIDFor
	if !o.byID {
		o.column.Type = ColumnString
	}
	r.emit(o)
}

var columnTypes = map[string]ColumnType{
	blueprintIncrements: ColumnNonNegativeInt, blueprintID: ColumnNonNegativeInt, blueprintUnsignedBigInteger: ColumnNonNegativeInt,
	blueprintUnsignedInteger: ColumnNonNegativeInt, blueprintUnsignedMediumInteger: ColumnNonNegativeInt,
	blueprintUnsignedSmallInteger: ColumnNonNegativeInt, blueprintUnsignedTinyInteger: ColumnNonNegativeInt,
	blueprintIntegerIncrements: ColumnNonNegativeInt, blueprintMediumIncrements: ColumnNonNegativeInt,
	blueprintSmallIncrements: ColumnNonNegativeInt, blueprintTinyIncrements: ColumnNonNegativeInt,
	blueprintBigIncrements: ColumnNonNegativeInt, blueprintForeignID: ColumnNonNegativeInt,
	blueprintChar: ColumnString, blueprintDateTimeTz: ColumnString, blueprintDate: ColumnString, blueprintDateTime: ColumnString,
	blueprintForeignULID: ColumnString, blueprintForeignUUID: ColumnString, blueprintIPAddress: ColumnString,
	blueprintJSON: ColumnString, blueprintJSONB: ColumnString, blueprintLineString: ColumnString, blueprintLongText: ColumnString,
	blueprintMacAddress: ColumnString, blueprintMediumText: ColumnString, blueprintMultiLineString: ColumnString,
	blueprintString: ColumnString, blueprintText: ColumnString, blueprintTime: ColumnString, blueprintTimestamp: ColumnString,
	blueprintTimestampTz: ColumnString, blueprintTimeTz: ColumnString, blueprintULID: ColumnString, blueprintUUID: ColumnString,
	blueprintBinary:   ColumnString,
	blueprintBoolean:  ColumnBool,
	blueprintGeometry: ColumnMixed, blueprintGeometryCollection: ColumnMixed, blueprintMultiPoint: ColumnMixed,
	blueprintMultiPolygon: ColumnMixed, blueprintMultiPolygonZ: ColumnMixed, blueprintPoint: ColumnMixed,
	blueprintPolygon: ColumnMixed, blueprintComputed: ColumnMixed,
	blueprintDouble: ColumnFloat, blueprintFloat: ColumnFloat, blueprintUnsignedDecimal: ColumnFloat, blueprintDecimal: ColumnFloat,
}

var integerTypes = [...]string{blueprintInteger, blueprintTinyInteger, blueprintSmallInteger, blueprintMediumInteger, blueprintBigInteger, blueprintYear}

var droppers = [...]string{
	blueprintDropColumn, blueprintDropIfExists, blueprintDropSoftDeletes, blueprintDropSoftDeletesTz, blueprintRemoveColumn, blueprintDrop,
}

var indexes = [...]string{
	blueprintDropForeign, blueprintDropFullText, blueprintDropIndex, blueprintDropPrimary, blueprintDropUnique, blueprintForeign,
	blueprintFullText, blueprintIndex, blueprintPrimary, blueprintRawIndex, blueprintRenameIndex, blueprintSpatialIndex,
	blueprintUnique, blueprintDropSpatialIndex, blueprintVectorIndex,
}

type morph struct {
	id       ColumnType
	nullable bool
}

var morphs = map[string]morph{
	blueprintMorphs:                {id: ColumnInt},
	blueprintNullableMorphs:        {id: ColumnInt, nullable: true},
	blueprintNullableNumericMorphs: {id: ColumnNonNegativeInt, nullable: true},
	blueprintNullableULIDMorphs:    {id: ColumnString, nullable: true},
	blueprintNullableUUIDMorphs:    {id: ColumnString, nullable: true},
	blueprintNumericMorphs:         {id: ColumnNonNegativeInt},
	blueprintULIDMorphs:            {id: ColumnString},
	blueprintUUIDMorphs:            {id: ColumnString},
}

func (r *migrationReader) alter(table, current, method, name string, c columnCall) string {
	set := func(column Column) { r.emit(op{kind: opSetColumn, table: current, name: name, column: column}) }
	switch {
	case slices.Contains(integerTypes[:], method):
		t := ColumnInt
		if c.unsigned {
			t = ColumnNonNegativeInt
		}
		set(Column{Type: t, Nullable: c.nullable})
	case method == blueprintSoftDeletes || method == blueprintSoftDeletesTz || method == blueprintSoftDeletesDatetime:
		set(Column{Type: ColumnString, Nullable: true})
	case method == blueprintAfter:
		if param, stmts, ok := r.afterClosure(c.second); ok {
			r.columns(table, r.f.Variable(param.Var()), stmts)
		}
	case slices.Contains(droppers[:], method):
		r.emit(op{kind: opDropColumn, table: current, name: name})
	case slices.Contains(indexes[:], method):
	case method == blueprintDropMorphs:
		r.emit(op{kind: opDropColumn, table: current, name: name + typeSuffix})
		r.emit(op{kind: opDropColumn, table: current, name: name + keySeparator + defaultKey})
	case method == blueprintEnum || method == blueprintSet:
		t := ColumnEnum
		if method == blueprintSet {
			t = ColumnSet
		}
		set(Column{Type: t, Nullable: c.nullable, Options: r.options(c.second)})
	case method == blueprintRename:
		if to, ok := r.literalArg(c.outer.Args(), 0, schemaParamTo); ok {
			r.emit(op{kind: opRenameTable, table: current, to: to})
			return to
		}
	case method == blueprintRenameColumn:
		if to, ok := r.literal(c.second); ok {
			r.emit(op{kind: opRenameColumn, table: current, name: name, to: to})
		}
	default:
		if m, ok := morphs[method]; ok {
			nullable := c.nullable || m.nullable
			r.emit(op{kind: opSetColumn, table: current, name: name + typeSuffix, column: Column{Type: ColumnString, Nullable: nullable}})
			r.emit(op{kind: opSetColumn, table: current, name: name + keySeparator + defaultKey, column: Column{Type: m.id, Nullable: nullable}})
			return current
		}
		set(Column{Type: columnTypes[method], Nullable: c.nullable})
	}
	return current
}

func (r *migrationReader) options(x ast.Expr) []string {
	list, ok := ast.As[ast.Array](x)
	if !ok {
		return nil
	}
	out := make([]string, 0, list.Items().Len())
	for _, item := range list.Items().All() {
		if s, ok := r.literal(item.Value()); ok {
			out = append(out, s)
		}
	}
	return out
}

func (m Migrations) Schema(keys ModelKeys) Schema {
	s := Schema{tables: map[string]schemaTable{}}
	for _, o := range m.ops {
		switch o.kind {
		case opUnknownSchema:
			s.unknown = true
		case opCreate:
			s.tables[o.table] = schemaTable{columns: map[string]Column{}}
		case opDropTable:
			delete(s.tables, o.table)
		case opRawTable:
			s.tables[o.table] = schemaTable{unknown: true}
		case opRenameTable:
			if t, ok := s.tables[o.table]; ok {
				delete(s.tables, o.table)
				s.tables[o.to] = t
			}
		default:
			s.alterColumn(o, keys)
		}
	}
	return s
}

func (s Schema) alterColumn(o op, keys ModelKeys) {
	t, ok := s.tables[o.table]
	if !ok || t.unknown {
		return
	}
	switch o.kind {
	case opSetColumn:
		t.columns[o.name] = o.column
	case opDropColumn:
		delete(t.columns, o.name)
	case opRenameColumn:
		if c, ok := t.columns[o.name]; ok {
			delete(t.columns, o.name)
			t.columns[o.to] = c
		}
	case opUnknownTable:
		s.tables[o.table] = schemaTable{unknown: true}
	case opForeignKey:
		s.setForeignKey(t, o, keys)
	}
}

func (s Schema) setForeignKey(t schemaTable, o op, keys ModelKeys) {
	key, presence := keys(o.model)
	if presence == Unknown {
		s.tables[o.table] = schemaTable{unknown: true}
		return
	}
	name, named := o.name, true
	switch {
	case o.keyed:
	case presence == Present:
		name = key.ForeignKey
	default:
		name, named = ForeignKey(o.model, defaultKey)
	}
	if !named {
		s.tables[o.table] = schemaTable{unknown: true}
		return
	}
	column := o.column
	if o.byID {
		column.Type = ColumnInt
		ref, found := s.Column(key.Table, key.Key)
		if presence == Present && found == Present {
			column.Type = ref.Type
		}
		if o.unsigned && (presence != Present || found != Present || ref.Type == ColumnInt) {
			column.Type = ColumnNonNegativeInt
		}
	}
	t.columns[name] = column
}

func ForeignKey(class, key string) (string, bool) {
	snaked, ok := snake([]consteval.Value{consteval.StringValue(classBasename(class))}).Text()
	return snaked + keySeparator + key, ok
}

func classBasename(class string) string {
	return class[strings.LastIndexByte(class, token.CharBackslash)+1:]
}
