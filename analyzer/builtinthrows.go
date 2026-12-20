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
	functionSprintf:          sinceValueErrors,
	functionPrintf:           sinceValueErrors,
	functionFprintf:          sinceValueErrors,
	functionVsprintf:         sinceValueErrors,
	functionVprintf:          sinceValueErrors,
	functionVfprintf:         sinceValueErrors,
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
		if t := throws(thrownCall{from: a, args: args, declared: declared}); !t.IsNil() {
			a.throwsType(t, false)
		}
		return
	}
	switch {
	case !declared.IsNil():
		a.throwsType(declared, true)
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

func sinceValueErrors(c thrownCall) types.Type {
	if !c.since(token.PHP80) {
		return types.Type{}
	}
	return c.declared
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
	keys, okKeys := ast.As[ast.Variable](c.args[0].value)
	values, okValues := ast.As[ast.Variable](c.args[1].value)
	if okKeys && okValues && ast.VariableName(c.from.src.Text, keys) == ast.VariableName(c.from.src.Text, values) {
		return types.Type{}
	}
	return c.declared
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
	if !c.since(token.PHP80) {
		return types.Type{}
	}
	return c.declared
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
	case !c.spread() && len(c.args) < 2:
		return c.class(token.TextTypeError)
	}
	return c.declared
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
