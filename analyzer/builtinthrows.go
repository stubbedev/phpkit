package analyzer

import (
	"math"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	functionIntdiv                 = "intdiv"
	functionRange                  = "range"
	functionRound                  = "round"
	functionTriggerError           = "trigger_error"
	functionUnserialize            = "unserialize"
	functionPrintf                 = "printf"
	functionFprintf                = "fprintf"
	functionVprintf                = "vprintf"
	functionVfprintf               = "vfprintf"
	functionFilterInput            = "filter_input"
	functionFilterVarArray         = "filter_var_array"
	functionFilterInputArray       = "filter_input_array"
	functionJSONValidate           = "json_validate"
	functionAssertOptions          = "assert_options"
	functionEasterDate             = "easter_date"
	functionGetCalledClass         = "get_called_class"
	functionMbHTTPInput            = "mb_http_input"
	functionMbHTTPOutput           = "mb_http_output"
	functionMbInternalEncoding     = "mb_internal_encoding"
	functionPcntlGetCPUAffinity    = "pcntl_getcpuaffinity"
	functionPcntlSetCPUAffinity    = "pcntl_setcpuaffinity"
	functionRequestParseBody       = "request_parse_body"
	functionSodiumBoxKeypair       = "sodium_crypto_box_keypair"
	functionSodiumGenerichashInit  = "sodium_crypto_generichash_init"
	functionSodiumIpcryptKeygen    = "sodium_crypto_ipcrypt_keygen"
	functionSodiumIpcryptNdKeygen  = "sodium_crypto_ipcrypt_nd_keygen"
	functionSodiumIpcryptNdxKeygen = "sodium_crypto_ipcrypt_ndx_keygen"
	functionSodiumIpcryptPfxKeygen = "sodium_crypto_ipcrypt_pfx_keygen"
	functionSodiumKemKeypair       = "sodium_crypto_kem_keypair"
	functionSodiumMlkemKeypair     = "sodium_crypto_kem_mlkem768_keypair"
	functionSodiumKxKeypair        = "sodium_crypto_kx_keypair"
	functionSodiumSignKeypair      = "sodium_crypto_sign_keypair"
	functionSodiumShake128Init     = "sodium_crypto_xof_shake128_init"
	functionSodiumShake256Init     = "sodium_crypto_xof_shake256_init"
	functionSodiumTurbo128Init     = "sodium_crypto_xof_turboshake128_init"
	functionSodiumTurbo256Init     = "sodium_crypto_xof_turboshake256_init"
	functionSplAutoloadRegister    = "spl_autoload_register"
	functionTextdomain             = "textdomain"
	functionUopzAddFunction        = "uopz_add_function"
	functionUopzDelFunction        = "uopz_del_function"
	constantFilterThrow            = "FILTER_THROW_ON_FAILURE"
	operatorLowerThan              = "<"
	operatorLt                     = "lt"
	operatorLe                     = "le"
	operatorGreaterThan            = ">"
	operatorGt                     = "gt"
	operatorGe                     = "ge"
	operatorAssign                 = "="
	operatorEq                     = "eq"
	operatorDiamond                = "<>"
	operatorNe                     = "ne"
	roundingModeMin                = 1
	roundingModeMax                = 8
	jsonEncodeFlagsAt              = 1
	jsonDecodeFlagsAt              = 3
	versionOperatorAt              = 2
	roundModeAt                    = 2
	splitLengthAt                  = 1
	assertDescriptionAt            = 1
	unserializeOptionsAt           = 1
	rangeStepAt                    = 2
	rangeDefaultStep               = 1
	rangePreciseLimit              = 1 << 53
	rangeSizeLimit                 = 0x2000000
	optionAllowedClasses           = "allowed_classes"
	optionMaxDepth                 = "max_depth"
	classNameHighByte              = 0x80
)

var builtinThrowTags = map[string][]string{
	functionArrayChunk:             {token.TextValueError},
	functionArrayCombine:           {token.TextValueError},
	functionAssertOptions:          {token.TextValueError},
	functionGetClass:               {token.TextTypeError, token.TextError},
	functionIntdiv:                 {token.TextDivisionByZero, token.TextArithmeticError},
	functionJSONDecode:             {token.TextValueError},
	functionJSONValidate:           {token.TextValueError},
	functionMin:                    {token.TextValueError},
	functionMax:                    {token.TextValueError},
	functionSprintf:                {token.TextValueError, token.TextArgumentCount},
	functionPrintf:                 {token.TextValueError, token.TextArgumentCount},
	functionFprintf:                {token.TextValueError, token.TextArgumentCount},
	functionVsprintf:               {token.TextValueError},
	functionVprintf:                {token.TextValueError},
	functionVfprintf:               {token.TextValueError},
	functionRange:                  {token.TextValueError},
	functionRound:                  {token.TextValueError},
	functionStrSplit:               {token.TextValueError},
	functionTriggerError:           {token.TextValueError},
	functionUnserialize:            {token.TextTypeError, token.TextValueError},
	functionVersionCompare:         {token.TextValueError},
	functionEasterDate:             {token.TextValueError},
	functionGetCalledClass:         {token.TextError},
	functionMbHTTPInput:            {token.TextValueError},
	functionMbHTTPOutput:           {token.TextValueError},
	functionMbInternalEncoding:     {token.TextValueError},
	functionPcntlGetCPUAffinity:    {token.TextValueError},
	functionPcntlSetCPUAffinity:    {token.TextTypeError, token.TextValueError},
	functionRequestParseBody:       {token.TextRequestParseBody},
	functionSodiumBoxKeypair:       {token.TextSodiumException},
	functionSodiumGenerichashInit:  {token.TextSodiumException},
	functionSodiumIpcryptKeygen:    {token.TextSodiumException},
	functionSodiumIpcryptNdKeygen:  {token.TextSodiumException},
	functionSodiumIpcryptNdxKeygen: {token.TextSodiumException},
	functionSodiumIpcryptPfxKeygen: {token.TextSodiumException},
	functionSodiumKemKeypair:       {token.TextSodiumException},
	functionSodiumMlkemKeypair:     {token.TextSodiumException},
	functionSodiumKxKeypair:        {token.TextSodiumException},
	functionSodiumSignKeypair:      {token.TextSodiumException},
	functionSodiumShake128Init:     {token.TextSodiumException},
	functionSodiumShake256Init:     {token.TextSodiumException},
	functionSodiumTurbo128Init:     {token.TextSodiumException},
	functionSodiumTurbo256Init:     {token.TextSodiumException},
	functionSplAutoloadRegister:    {token.TextTypeError},
	functionTextdomain:             {token.TextValueError},
	functionUopzAddFunction:        {token.TextRuntimeException},
	functionUopzDelFunction:        {token.TextRuntimeException},
}

var versionOperators = []string{
	operatorLowerThan, operatorLt, token.TextIsSmallerOrEqual, operatorLe, operatorGreaterThan, operatorGt,
	token.TextIsGreaterOrEqual, operatorGe, token.TextIsEqual, operatorAssign, operatorEq, token.TextIsNotEqual, operatorDiamond, operatorNe,
}

type thrownCall struct {
	from     *Analyzer
	args     []argument
	declared types.Type
}

type builtinThrow func(c thrownCall) types.Type

var builtinThrows = map[string]builtinThrow{
	functionArrayChunk:       arrayChunkThrows,
	functionArrayCombine:     arrayCombineThrows,
	functionAssert:           assertThrows,
	functionGetClass:         getClassThrows,
	functionIntdiv:           intdivThrows,
	functionJSONEncode:       jsonThrows(jsonEncodeFlagsAt),
	functionJSONDecode:       jsonThrows(jsonDecodeFlagsAt),
	functionMin:              minMaxThrows,
	functionMax:              minMaxThrows,
	functionSprintf:          printfThrows(printfFormatAt),
	functionPrintf:           printfThrows(printfFormatAt),
	functionFprintf:          printfThrows(printfStreamFormatAt),
	functionVsprintf:         vprintfThrows(printfFormatAt),
	functionVprintf:          vprintfThrows(printfFormatAt),
	functionVfprintf:         vprintfThrows(printfStreamFormatAt),
	functionRange:            rangeThrows,
	functionRound:            roundThrows,
	functionStrSplit:         strSplitThrows,
	functionTriggerError:     triggerErrorThrows,
	functionUnserialize:      unserializeThrows,
	functionVersionCompare:   versionCompareThrows,
	functionFilterVar:        filterThrows,
	functionFilterInput:      filterThrows,
	functionFilterVarArray:   filterThrows,
	functionFilterInputArray: filterThrows,
}

func (a *Analyzer) builtinFunctionThrows(fn codex.Member, args []argument) {
	declared := a.thrownClasses(builtinThrowTags[fn.Name()])
	if throws, ok := builtinThrows[fn.Name()]; ok {
		a.extensionThrows(throws, thrownCall{from: a, args: args, declared: declared})
		return
	}
	switch {
	case !declared.IsNil():
		a.throwsType(declared, thrownTagged)
	case len(args) > 0 || requiredParams(fn) > 0:
		a.throwsAnything()
	}
}

func (a *Analyzer) thrownClasses(names []string) types.Type {
	if len(names) == 0 {
		return types.Type{}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for _, name := range names {
		a.typeBuf = append(a.typeBuf, a.arena.Named(name, types.Exact))
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func requiredParams(fn codex.Member) int {
	n := 0
	for p := range fn.Params() {
		if p.Flags()&(symbols.Optional|symbols.Variadic) == 0 {
			n++
		}
	}
	return n
}

func (c thrownCall) since(v token.Version) bool { return c.from.cb.Version() >= v }

func (c thrownCall) spread() bool {
	for _, arg := range c.args {
		if arg.unpack || arg.name != token.TextNone {
			return true
		}
	}
	return false
}

func (c thrownCall) class(name string) types.Type { return c.from.arena.Named(name, types.Exact) }

func (c thrownCall) nativeLiteral(i int) (types.Type, bool) {
	arg := c.args[i]
	switch arg.value.Kind() {
	case ast.KindLiteral, ast.KindConstFetch:
		return arg.typ, settled(arg.typ)
	case ast.KindClassConstFetch:
		return arg.typ, arg.typ.Kind() == types.KindEnumCase
	}
	return types.Type{}, false
}

func (c thrownCall) positiveLiteral(i int) bool {
	t, ok := c.nativeLiteral(i)
	return ok && c.from.allOf(t, func(atom types.Type) bool {
		r := atom.Range()
		return isInt(atom) && r.HasMin && r.Min >= 1
	})
}

func arrayChunkThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread() || len(c.args) <= splitLengthAt || !c.positiveLiteral(splitLengthAt):
		return c.declared
	}
	return types.Type{}
}

func strSplitThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread():
		return c.declared
	case len(c.args) <= splitLengthAt || c.positiveLiteral(splitLengthAt):
		return types.Type{}
	}
	return c.declared
}

func arrayCombineThrows(c thrownCall) types.Type {
	if c.spread() || len(c.args) < 2 {
		return c.declared
	}
	if keys, values := c.args[0].typ, c.args[1].typ; keys.Kind() == types.KindShape && values.Kind() == types.KindShape {
		if keys.Len() != values.Len() {
			return c.declared
		}
		if scalarKeys(keys) {
			return types.Type{}
		}
	}
	keys, okKeys := ast.As[ast.Variable](c.args[0].value)
	values, okValues := ast.As[ast.Variable](c.args[1].value)
	if okKeys && okValues && ast.VariableName(c.from.src.Text, keys) == ast.VariableName(c.from.src.Text, values) {
		return types.Type{}
	}
	return c.declared
}

func scalarKeys(keys types.Type) bool {
	for i := range keys.Len() {
		switch keys.At(i).Value().Kind() {
		case types.KindIntLit, types.KindStringLit, types.KindFloatLit, types.KindTrue, types.KindFalse, types.KindNull:
		default:
			return false
		}
	}
	return true
}

func assertThrows(c thrownCall) types.Type {
	if c.spread() {
		return c.class(token.TextThrowable)
	}
	if len(c.args) <= assertDescriptionAt {
		return c.declared
	}
	if custom := c.args[assertDescriptionAt].typ; c.from.allOf(custom, c.from.throwable) {
		return custom
	}
	return c.declared
}

func getClassThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread():
		return c.declared
	case len(c.args) == 0 && c.from.fn.inClass:
		return types.Type{}
	case len(c.args) == 0:
		return c.class(token.TextError)
	}
	if object := c.args[0].value; object.Kind() == ast.KindNew || isThis(object, c.from.src.Text) {
		return types.Type{}
	}
	return c.class(token.TextTypeError)
}

func intdivThrows(c thrownCall) types.Type {
	if c.spread() || len(c.args) < 2 {
		return c.declared
	}
	divisor := c.args[1].typ
	if mayBeInt(c.args[0].typ, math.MinInt64) && mayBeInt(divisor, -1) {
		return c.class(token.TextArithmeticError)
	}
	if mayBeInt(divisor, 0) {
		return c.class(token.TextDivisionByZero)
	}
	return types.Type{}
}

func mayBeInt(t types.Type, v int64) bool {
	if isUnknown(t) {
		return true
	}
	for atom := range t.Atoms() {
		r := atom.Range()
		if !isInt(atom) || (!r.HasMin || r.Min <= v) && (!r.HasMax || r.Max >= v) {
			return true
		}
	}
	return false
}

func jsonThrows(flagsAt int) builtinThrow {
	return func(c thrownCall) types.Type {
		if c.spread() {
			return c.class(token.TextJSONException)
		}
		if flagsAt >= len(c.args) || !c.from.mayContainConstant(c.args[flagsAt].value, c.args[flagsAt].typ, constantJSONThrow) {
			return types.Type{}
		}
		return c.class(token.TextJSONException)
	}
}

func minMaxThrows(c thrownCall) types.Type {
	switch {
	case len(c.args) == 0:
		return c.declared
	case !c.since(token.PHP80):
		return types.Type{}
	case len(c.args) > 1 && !c.spread():
		return types.Type{}
	}
	if first, ok := c.nativeLiteral(0); ok && !c.args[0].unpack && !c.from.anyOf(first, isArray) {
		return types.Type{}
	}
	if first := c.args[0]; first.value.Kind() == ast.KindArray && !first.unpack && c.from.allOf(first.typ, func(t types.Type) bool { return isArray(t) && t.NonEmpty() }) {
		return types.Type{}
	}
	return c.declared
}

func rangeThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread() || len(c.args) < 2:
		return c.declared
	}
	starts, okStarts := c.preciseInts(0)
	ends, okEnds := c.preciseInts(1)
	steps, okSteps := c.from.arena.IntLit(rangeDefaultStep), true
	if len(c.args) > rangeStepAt {
		steps, okSteps = c.preciseInts(rangeStepAt)
	}
	if !okStarts || !okEnds || !okSteps {
		return c.declared
	}
	for start := range starts.Atoms() {
		for end := range ends.Atoms() {
			for step := range steps.Atoms() {
				if !c.validRange(start.IntValue(), end.IntValue(), step.IntValue()) {
					return c.declared
				}
			}
		}
	}
	return types.Type{}
}

func (c thrownCall) preciseInts(i int) (types.Type, bool) {
	t, ok := c.nativeLiteral(i)
	return t, ok && c.from.allOf(t, func(atom types.Type) bool {
		return atom.Kind() == types.KindIntLit && absInt(atom.IntValue()) <= rangePreciseLimit
	})
}

func (c thrownCall) validRange(start, end, step int64) bool {
	span := absInt(end - start)
	switch {
	case start == end, step == 0, span < absInt(step), span/absInt(step)+1 >= rangeSizeLimit:
		return false
	}
	return !c.since(token.PHP83) || step > 0 || start > end
}

func absInt(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func roundThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP84):
		return types.Type{}
	case c.spread():
		return c.declared
	case len(c.args) <= roundModeAt:
		return types.Type{}
	}
	mode, ok := c.nativeLiteral(roundModeAt)
	if ok && c.from.allOf(mode, validRoundingMode) {
		return types.Type{}
	}
	return c.declared
}

func validRoundingMode(atom types.Type) bool {
	if atom.Kind() == types.KindEnumCase {
		return atom.Class() == token.TextRoundingMode
	}
	r := atom.Range()
	return isInt(atom) && r.HasMin && r.HasMax && r.Min >= roundingModeMin && r.Max <= roundingModeMax
}

func triggerErrorThrows(c thrownCall) types.Type {
	if len(c.args) == 0 {
		return c.declared
	}
	return c.class(token.TextThrowable)
}

func unserializeThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread():
		return c.declared
	case len(c.args) <= unserializeOptionsAt:
		return c.class(token.TextTypeError)
	}
	options := c.args[unserializeOptionsAt]
	if !literalArray(options.value) || options.typ.Kind() != types.KindShape || !c.from.validUnserializeOptions(options.typ) {
		return c.declared
	}
	if allowed, ok := shapeEntry(options.typ, c.from.arena.StringLit(optionAllowedClasses)); ok && !allowed.Optional() && c.from.noClasses(allowed.Value()) {
		return types.Type{}
	}
	return c.class(token.TextTypeError)
}

func literalArray(e ast.Expr) bool {
	array, ok := ast.As[ast.Array](e)
	if !ok {
		return false
	}
	for _, item := range array.Items().All() {
		if item.Unpack() || item.ByRef() || !item.Key().IsNil() && item.Key().Kind() != ast.KindLiteral || !literalValue(item.Value()) {
			return false
		}
	}
	return true
}

func literalValue(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindLiteral, ast.KindConstFetch:
		return true
	}
	return literalArray(e)
}

func (a *Analyzer) validUnserializeOptions(options types.Type) bool {
	if allowed, ok := shapeEntry(options, a.arena.StringLit(optionAllowedClasses)); ok {
		classes := allowed.Value()
		if !a.allOf(classes, isBoolean) && !a.classNameList(classes) {
			return false
		}
	}
	depth, ok := shapeEntry(options, a.arena.StringLit(optionMaxDepth))
	return !ok || a.allOf(depth.Value(), func(atom types.Type) bool {
		r := atom.Range()
		return isInt(atom) && r.HasMin && r.Min >= 0
	})
}

func (a *Analyzer) classNameList(t types.Type) bool {
	return a.allOf(t, func(atom types.Type) bool {
		if atom.Kind() != types.KindShape {
			return false
		}
		for i := range atom.Len() {
			name := atom.At(i).Value()
			if name.Kind() != types.KindStringLit || !serializableClassName(name.Literal()) {
				return false
			}
		}
		return true
	})
}

func serializableClassName(name string) bool {
	for i := range len(name) {
		c := name[i]
		if !isDigit(c) && !asciiLetter(c) && c != token.CharUnderscore && c != token.CharBackslash && c < classNameHighByte {
			return false
		}
	}
	return true
}

func (a *Analyzer) noClasses(t types.Type) bool {
	return a.allOf(t, func(atom types.Type) bool {
		return atom.Kind() == types.KindFalse || atom.Kind() == types.KindShape && atom.Len() == 0
	})
}

func versionCompareThrows(c thrownCall) types.Type {
	switch {
	case !c.since(token.PHP80):
		return types.Type{}
	case c.spread():
		return c.declared
	case len(c.args) <= versionOperatorAt:
		return types.Type{}
	}
	operator := c.args[versionOperatorAt].typ
	if !isUnknown(operator) && c.from.allOf(operator, func(atom types.Type) bool {
		return atom.Kind() == types.KindStringLit && slices.Contains(versionOperators, atom.Literal())
	}) {
		return types.Type{}
	}
	return c.declared
}

func filterThrows(c thrownCall) types.Type {
	if _, ok := c.from.cb.Constant(constantFilterThrow); !ok || !c.since(token.PHP85) {
		return types.Type{}
	}
	return c.class(token.TextFilterFailed)
}

func (a *Analyzer) mayContainConstant(e ast.Expr, t types.Type, name string) bool {
	switch e.Kind() {
	case ast.KindConstFetch:
		fetch := ast.Narrow[ast.ConstFetch](e)
		text := fetch.Name().Span().Text(a.src.Text)
		if r, ok := a.src.Names.Lookup(fetch.Name().ID()); ok && (r.Global() == name || r.Name == name) || text == name {
			return true
		}
		if _, ok := codex.KeywordConstant(a.arena, text); ok {
			return false
		}
		if r, ok := a.src.Names.Lookup(fetch.Name().ID()); ok {
			if _, found := a.cb.Constant(r.Name); found {
				return false
			}
			if _, found := a.cb.Constant(r.Global()); found {
				return false
			}
		}
	case ast.KindBinary:
		if b := ast.Narrow[ast.Binary](e); b.Op() == token.BitwiseOr {
			return a.mayContainConstant(b.Left(), types.Type{}, name) || a.mayContainConstant(b.Right(), types.Type{}, name)
		}
	}
	k, ok := a.cb.Constant(name)
	if !ok {
		return false
	}
	flag := k.Value()
	if flag.Kind() != types.KindIntLit || isUnknown(t) {
		return ok
	}
	return a.anyOf(t, func(atom types.Type) bool {
		switch atom.Kind() {
		case types.KindIntLit:
			return atom.IntValue()&flag.IntValue() == flag.IntValue()
		case types.KindNull, types.KindTrue, types.KindFalse, types.KindBool, types.KindFloat, types.KindFloatLit, types.KindString,
			types.KindStringLit, types.KindArray, types.KindList, types.KindShape:
			return false
		}
		return true
	})
}

const (
	methodModify               = "modify"
	methodSub                  = "sub"
	methodCreateFromDateString = "createFromDateString"
	methodCreateElement        = "createElement"
	methodGet                  = "get"
	methodRemove               = "remove"
	dsMapDefaultAt             = 1
)

var builtinMemberThrows = map[signatureKey]builtinThrow{
	{token.TextDateInterval, token.TextConstructor}:      dateIntervalThrows,
	{token.TextDateInterval, methodCreateFromDateString}: parsedDateThrows(token.TextDateMalformedSpan, relativeDate),
	{token.TextDateTime, token.TextConstructor}:          dateTimeThrows,
	{token.TextDateTimeImmutable, token.TextConstructor}: dateTimeThrows,
	{token.TextDateTime, methodModify}:                   parsedDateThrows(token.TextDateMalformed, dateText),
	{token.TextDateTimeImmutable, methodModify}:          parsedDateThrows(token.TextDateMalformed, dateText),
	{token.TextDateTime, methodSub}:                      dateThrows(token.TextDateBadOperation),
	{token.TextDateTimeImmutable, methodSub}:             dateThrows(token.TextDateBadOperation),
	{token.TextDateTimeZone, token.TextConstructor}:      dateTimeZoneThrows,
	{token.TextReflectionClass, token.TextConstructor}:   reflectionClassThrows,
	{token.TextReflectionConst, token.TextConstructor}:   reflectionMemberThrows(token.TextException, classConstantNamed),
	{token.TextReflectionMethod, token.TextConstructor}:  reflectionMemberThrows(token.TextReflectionFailure, methodNamed),
	{token.TextReflectionProp, token.TextConstructor}:    reflectionMemberThrows(token.TextReflectionFailure, instancePropertyNamed),
	{token.TextReflectionFunc, token.TextConstructor}:    reflectionFunctionThrows,
	{token.TextSimpleXMLElement, token.TextConstructor}:  simpleXMLThrows,
	{token.TextDOMDocument, methodCreateElement}:         createElementThrows,
	{token.TextDsMap, methodGet}:                         dsMapThrows,
	{token.TextDsMap, methodRemove}:                      dsMapThrows,
}

func builtinMemberThrow(look codex.Lookup) (builtinThrow, bool) {
	throws, ok := builtinMemberThrows[signatureKey{look.Declaring().Name(), look.Name()}]
	return throws, ok
}

func (a *Analyzer) builtinMethodThrows(look codex.Lookup, args []argument) {
	if throws, ok := builtinMemberThrow(look); ok {
		a.extensionThrows(throws, thrownCall{from: a, args: args})
		return
	}
	a.throwsAnything()
}

func (a *Analyzer) extensionThrows(throws builtinThrow, c thrownCall) {
	if t := throws(c); !t.IsNil() {
		a.throwsType(t, thrownDirectly)
	}
}

func createElementThrows(c thrownCall) types.Type {
	if c.firstText(asciiXMLName) {
		return types.Type{}
	}
	return c.class(token.TextDOMException)
}

func asciiXMLName(name string) bool {
	if name == token.TextNone || isDigit(name[0]) || name[0] == token.CharMinus || name[0] == token.CharDot {
		return false
	}
	for i := range len(name) {
		if c := name[i]; !asciiLetter(c) && !isDigit(c) && c != token.CharUnderscore && c != token.CharMinus && c != token.CharDot {
			return false
		}
	}
	return true
}

func (c thrownCall) dateException(since string) types.Type {
	if c.since(token.PHP83) {
		return c.class(since)
	}
	return c.class(token.TextException)
}

func (c thrownCall) firstText(parses func(string) bool) bool {
	return len(c.args) > 0 && c.from.allOf(c.args[0].typ, func(atom types.Type) bool {
		return atom.Kind() == types.KindStringLit && parses(atom.Literal())
	})
}

func dateIntervalThrows(c thrownCall) types.Type {
	if c.firstText(isoDuration) {
		return types.Type{}
	}
	return c.dateException(token.TextDateMalformedSpan)
}

func dateTimeThrows(c thrownCall) types.Type {
	if len(c.args) == 0 || c.firstText(dateText) {
		return types.Type{}
	}
	return c.dateException(token.TextDateMalformed)
}

func dateTimeZoneThrows(c thrownCall) types.Type {
	if len(c.args) == 0 || c.firstText(timeZoneText) {
		return types.Type{}
	}
	return c.dateException(token.TextDateBadTimeZone)
}

func parsedDateThrows(thrown string, parses func(string) bool) builtinThrow {
	return func(c thrownCall) types.Type {
		if len(c.args) == 0 || !c.since(token.PHP83) || c.firstText(parses) {
			return types.Type{}
		}
		return c.class(thrown)
	}
}

func simpleXMLThrows(c thrownCall) types.Type {
	if c.firstText(xmlDocument) {
		return types.Type{}
	}
	return c.class(token.TextException)
}

func dateThrows(thrown string) builtinThrow {
	return func(c thrownCall) types.Type {
		if len(c.args) == 0 || !c.since(token.PHP83) {
			return types.Type{}
		}
		return c.class(thrown)
	}
}

func reflectionClassThrows(c thrownCall) types.Type {
	if len(c.args) > 0 && !isUnknown(c.args[0].typ) && c.from.allOf(c.args[0].typ, c.from.classOrObject) {
		return types.Type{}
	}
	return c.class(token.TextReflectionFailure)
}

func (a *Analyzer) classOrObject(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindClassString, types.KindClassStringLit, types.KindNamed, types.KindObject, types.KindEnumCase:
		return true
	case types.KindStringLit:
		_, ok := a.classNamed(atom.Literal())
		return ok
	}
	return false
}

func classConstantNamed(k codex.Class, name string) bool {
	_, constant := k.Constant(name)
	_, enumCase := k.Case(name)
	return constant || enumCase
}

func methodNamed(k codex.Class, name string) bool {
	_, ok := k.Method(name)
	return ok
}

func instancePropertyNamed(k codex.Class, name string) bool {
	look, ok := k.Property(name)
	return ok && look.Member().Flags()&symbols.Static == 0
}

func reflectionMemberThrows(thrown string, has func(k codex.Class, name string) bool) builtinThrow {
	return func(c thrownCall) types.Type {
		if c.spread() || len(c.args) < 2 {
			return c.class(thrown)
		}
		classes, members := c.args[0].typ, c.args[1].typ
		if !c.from.allOf(members, isTextLiteral) || !c.from.allOf(classes, func(atom types.Type) bool {
			name, ok := atom.StringValue()
			if !ok {
				return false
			}
			k, found := c.from.classNamed(name)
			return found && c.from.allOf(members, func(member types.Type) bool { return has(k, member.Literal()) })
		}) {
			return c.class(thrown)
		}
		return types.Type{}
	}
}

func isTextLiteral(atom types.Type) bool { return atom.Kind() == types.KindStringLit }

func reflectionFunctionThrows(c thrownCall) types.Type {
	if len(c.args) == 0 || c.spread() || !c.from.allOf(c.args[0].typ, func(atom types.Type) bool {
		if atom.Kind() != types.KindStringLit {
			return false
		}
		_, ok := c.from.cb.Function(atom.Literal())
		return ok || atom.Literal() == token.TextNone
	}) {
		return c.class(token.TextReflectionFailure)
	}
	return types.Type{}
}

func dsMapThrows(c thrownCall) types.Type {
	if len(c.args) > dsMapDefaultAt {
		return types.Type{}
	}
	return c.class(token.TextOutOfBounds)
}
