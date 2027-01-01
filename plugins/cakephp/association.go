package cakephp

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	belongsToMethod     = "belongsTo"
	hasOneMethod        = "hasOne"
	hasManyMethod       = "hasMany"
	belongsToManyMethod = "belongsToMany"
)

type associationKind uint8

const (
	belongsTo associationKind = iota
	hasOne
	hasMany
	belongsToMany
)

type associationSpec struct {
	method string
	class  string
	many   bool
}

var associationKinds = [...]associationSpec{
	belongsTo:     {belongsToMethod, classBelongsTo, false},
	hasOne:        {hasOneMethod, classHasOne, false},
	hasMany:       {hasManyMethod, classHasMany, true},
	belongsToMany: {belongsToManyMethod, classBelongsToMany, true},
}

type association struct {
	kind     associationKind
	alias    string
	target   string
	property string
}

func associationKindOf(method string) (associationKind, bool) {
	for kind, spec := range associationKinds {
		if strings.EqualFold(spec.method, method) {
			return associationKind(kind), true
		}
	}
	return 0, false
}

func newAssociation(kind associationKind, name, className, property string) association {
	_, alias := pluginSplit(name)
	if className == token.TextNone {
		className = name
	}
	if property == token.TextNone {
		property = alias
		if !associationKinds[kind].many {
			property = singular(alias)
		}
		property = underscore(property)
	}
	return association{kind: kind, alias: alias, target: className, property: property}
}
