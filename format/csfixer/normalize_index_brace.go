package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
)

// normalizeIndexBrace finds nothing: PHP has no $a{0} since 8.0, and the tool sees none either on it.
type normalizeIndexBrace struct{}

func (normalizeIndexBrace) candidate(*tokens.List) bool { return false }

func (normalizeIndexBrace) fix(*file) {}
