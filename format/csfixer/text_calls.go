package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// The names of functions of PHP.
const (
	functionArrayKeys         = "array_keys"
	functionArraySearch       = "array_search"
	functionBase64Decode      = "base64_decode"
	functionBoolval           = "boolval"
	functionCallUserFunc      = "call_user_func"
	functionCallUserFuncArray = "call_user_func_array"
	functionDoubleval         = "doubleval"
	functionFloatval          = "floatval"
	functionFopen             = "fopen"
	functionImplode           = "implode"
	functionInArray           = "in_array"
	functionIntval            = "intval"
	functionMbDetectEncoding  = "mb_detect_encoding"
	functionMbDetectOrder     = "mb_detect_order"
	functionPrintf            = "printf"
	functionStrval            = "strval"
)

const (
	decimalDigits = "0123456789"
	quoteChars    = singleQuoteText + doubleQuoteText
)

var (
	argumentEnds = tokens.SetOf(token.Comma, token.RightParen)
	rightParen   = tokens.SetOf(token.RightParen)
)
