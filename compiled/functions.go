package compiled

import "github.com/stubbedev/phpkit/token"

const (
	functionArrayKeyExists = "array_key_exists"
	functionArrayMultisort = "array_multisort"
	functionArraySlice     = "array_slice"
	functionBoolval        = "boolval"
	functionCallUserArray  = "call_user_func_array"
	functionCallUserFunc   = "call_user_func"
	functionChr            = "chr"
	functionCount          = "count"
	functionDechex         = "dechex"
	functionDoubleval      = "doubleval"
	functionFloatval       = "floatval"
	functionGetCalledClass = "get_called_class"
	functionGetClass       = "get_class"
	functionGettype        = "gettype"
	functionImplode        = "implode"
	functionInArray        = "in_array"
	functionIntval         = "intval"
	functionIsArray        = "is_array"
	functionIsBool         = "is_bool"
	functionIsDouble       = "is_double"
	functionIsFloat        = "is_float"
	functionIsInt          = "is_int"
	functionIsInteger      = "is_integer"
	functionIsLong         = "is_long"
	functionIsNull         = "is_null"
	functionIsNumeric      = "is_numeric"
	functionIsObject       = "is_object"
	functionIsResource     = "is_resource"
	functionIsScalar       = "is_scalar"
	functionIsString       = "is_string"
	functionMax            = "max"
	functionMin            = "min"
	functionOrd            = "ord"
	functionPregMatch      = "preg_match"
	functionPregReplace    = "preg_replace"
	functionPropertyExists = "property_exists"
	functionShellExec      = "shell_exec"
	functionSizeof         = "sizeof"
	functionStrContains    = "str_contains"
	functionStrReplace     = "str_replace"
	functionStrStartsWith  = "str_starts_with"
	functionStrlen         = "strlen"
	functionStrpos         = "strpos"
	functionStrstr         = "strstr"
	functionStrtr          = "strtr"
	functionStrval         = "strval"
	functionSubstr         = "substr"
	functionTrim           = "trim"
)

// arity is with how many arguments PHP has an instruction of its own for a function.
type arity struct{ least, most int }

// instructed are the functions that PHP compiles to one instruction after those of the arguments.
var instructed = map[string]arity{
	functionStrlen: {1, 1}, functionIsNull: {1, 1}, functionIsBool: {1, 1}, functionIsLong: {1, 1}, functionIsInt: {1, 1}, functionIsInteger: {1, 1},
	functionIsFloat: {1, 1}, functionIsDouble: {1, 1}, functionIsString: {1, 1}, functionIsArray: {1, 1}, functionIsObject: {1, 1}, functionIsResource: {1, 1},
	functionIsScalar: {1, 1}, functionBoolval: {1, 1}, functionIntval: {1, 1}, functionFloatval: {1, 1}, functionDoubleval: {1, 1}, functionStrval: {1, 1},
	functionChr: {1, 1}, functionOrd: {1, 1}, functionCount: {1, 1}, functionSizeof: {1, 1}, functionGetClass: {0, 1}, functionGetCalledClass: {0, 0},
	functionGettype: {1, 1}, functionArrayKeyExists: {2, 2},
}

// frameless are those that PHP calls without a frame.
var frameless = map[string]arity{
	functionMin: {2, 2}, functionMax: {2, 2}, functionInArray: {2, 3}, functionTrim: {1, 2}, functionImplode: {1, 2}, token.TextDirname: {1, 2}, functionStrstr: {2, 3},
	functionStrpos: {2, 3}, functionStrContains: {2, 2}, functionStrStartsWith: {2, 2}, functionSubstr: {2, 3}, functionStrtr: {2, 3}, functionStrReplace: {3, 3},
	functionDechex: {1, 1}, functionIsNumeric: {1, 1}, functionPregMatch: {2, 2}, functionPregReplace: {3, 3}, functionPropertyExists: {2, 2}, token.TextClassExists: {1, 2},
}
