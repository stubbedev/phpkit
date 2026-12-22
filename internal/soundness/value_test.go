package soundness

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type valueKind uint8

const (
	unknownValue valueKind = iota
	nullValue
	boolValue
	intValue
	floatValue
	stringValue
	arrayValue
	objectValue
	caseValue
	resourceValue
)

const (
	tagNull           = 'n'
	tagTrue           = 't'
	tagFalse          = 'f'
	tagInt            = 'i'
	tagFloat          = 'd'
	tagString         = 's'
	tagCallableString = 'S'
	tagObject         = 'o'
	tagCallableObject = 'O'
	tagCase           = 'e'
	tagArray          = 'a'
	tagCallableArray  = 'A'
	tagResource       = 'r'
	numberEnd         = ";"
	sizeEnd           = ":"

	decimal = 10
	bits64  = 64

	shownFloat     = 'g'
	shownResource  = "resource"
	shownUnknown   = "?"
	arrayOpen      = "["
	arrayClose     = "]"
	arrow          = " => "
	itemSeparator  = ", "
	falsyString    = "0"
	shownFloatOpen = "float("
	callClose      = ")"
)

type value struct {
	kind     valueKind
	yes      bool
	integer  int64
	float    float64
	text     string
	callable bool
	keys     []value
	values   []value
}

func decode(encoded string) (value, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return value{}, err
	}
	v, _, err := read(string(raw))
	return v, err
}

func read(s string) (value, string, error) {
	tag, rest := s[0], s[1:]
	switch tag {
	case tagNull:
		return value{kind: nullValue}, rest, nil
	case tagTrue, tagFalse:
		return value{kind: boolValue, yes: tag == tagTrue}, rest, nil
	case tagResource:
		return value{kind: resourceValue}, rest, nil
	case tagInt:
		digits, after, _ := strings.Cut(rest, numberEnd)
		i, err := strconv.ParseInt(digits, decimal, bits64)
		return value{kind: intValue, integer: i}, after, err
	case tagFloat:
		digits, after, _ := strings.Cut(rest, numberEnd)
		b, err := hex.DecodeString(digits)
		if err != nil {
			return value{}, after, err
		}
		return value{kind: floatValue, float: math.Float64frombits(binary.BigEndian.Uint64(b))}, after, nil
	case tagString, tagCallableString:
		return readText(value{kind: stringValue, callable: tag == tagCallableString}, rest)
	case tagObject, tagCallableObject:
		return readText(value{kind: objectValue, callable: tag == tagCallableObject}, rest)
	case tagCase:
		return readText(value{kind: caseValue}, rest)
	case tagArray, tagCallableArray:
		return readArray(value{kind: arrayValue, callable: tag == tagCallableArray}, rest)
	}
	return value{}, rest, nil
}

func readSize(s string) (int, string, error) {
	digits, after, _ := strings.Cut(s, sizeEnd)
	n, err := strconv.Atoi(digits)
	return n, after, err
}

func readText(v value, s string) (value, string, error) {
	n, after, err := readSize(s)
	if err != nil {
		return v, s, err
	}
	v.text = after[:n]
	return v, after[n:], nil
}

func readArray(v value, s string) (value, string, error) {
	n, after, err := readSize(s)
	for i := 0; i < n && err == nil; i++ {
		var key, item value
		if key, after, err = read(after); err != nil {
			break
		}
		item, after, err = read(after)
		v.keys, v.values = append(v.keys, key), append(v.values, item)
	}
	return v, after, err
}

func (v value) String() string {
	switch v.kind {
	case nullValue:
		return token.TextNull
	case boolValue:
		return strconv.FormatBool(v.yes)
	case intValue:
		return strconv.FormatInt(v.integer, decimal)
	case floatValue:
		return shownFloatOpen + strconv.FormatFloat(v.float, shownFloat, -1, bits64) + callClose
	case stringValue:
		return strconv.Quote(v.text)
	case arrayValue:
		parts := make([]string, len(v.keys))
		for i := range v.keys {
			parts[i] = v.keys[i].String() + arrow + v.values[i].String()
		}
		return arrayOpen + strings.Join(parts, itemSeparator) + arrayClose
	case objectValue, caseValue:
		return v.text
	case resourceValue:
		return shownResource
	}
	return shownUnknown
}

func (v value) truthy() bool {
	switch v.kind {
	case nullValue:
		return false
	case boolValue:
		return v.yes
	case intValue:
		return v.integer != 0
	case floatValue:
		return v.float != 0
	case stringValue:
		return v.text != token.TextNone && v.text != falsyString
	case arrayValue:
		return len(v.keys) > 0
	}
	return true
}

func (v value) isList() bool {
	for i, k := range v.keys {
		if k.kind != intValue || k.integer != int64(i) {
			return false
		}
	}
	return true
}
