package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	equalsAndSpace   = "= "
	variableColumn   = 1
	fewestAligned    = 2
	documentsPerItem = 5
)

func (p *printer) parameterList(n tree.ID) layout.Doc {
	return p.print(tree.FunctionLikeParameterList, n, func() layout.Doc {
		p.parameters.huggedList = 0
		parameters := p.nodes(n, tree.RoleParameter)
		if len(parameters) == 0 {
			return p.Sequence(p.symbol(token.LeftParen), p.innerComments(p.Span(n)), p.symbol(token.RightParen))
		}
		mode := p.parametersMode(n)
		list, outer := p.NextID(), p.parameters.list
		p.parameters.list = list
		hugs := mode != layout.Force && p.hugsOnlyParameter(n)
		column, aligned := p.parameterColumn(n, parameters)
		open, commented := p.parametersOpen(p.Get(n, tree.RoleOpen), parameters, mode)
		printed := p.parameterSequence(parameters, column, aligned)
		p.parameters.list = outer
		if hugs {
			p.parameters.huggedList = list
			return p.huggedParameter(layout.Group{Mode: mode, ID: list}, open, printed)
		}
		if commented {
			mode = layout.Force
		}
		return p.GroupOf(layout.Group{Mode: mode, ID: list}, open, p.Indent(layout.SoftLine, printed),
			p.trailingCommaIfBroken(), p.danglingOr(p.End(n), layout.SoftLine), p.symbol(token.RightParen))
	})
}

// huggedParameter prints the only parameter of a list, which breaks by itself when the list does not.
func (p *printer) huggedParameter(list layout.Group, open, parameter layout.Doc) layout.Doc {
	lineIfBroken := func() layout.Doc { return p.IfBreakOf(list.ID, layout.SoftLine, layout.Empty) }
	comma := layout.Empty
	if p.hasTrailingComma() {
		comma = p.IfBreakOf(list.ID, p.symbol(token.Comma), layout.Empty)
	}
	return p.Sequence(p.GroupOf(list, open), p.IndentIfBreak(list.ID, lineIfBroken(), parameter),
		comma, lineIfBroken(), p.symbol(token.RightParen))
}

// hasTrailingComma tells whether the last parameter or variable of a list on several lines gets a
// comma, which PHP reads from 8.0 on.
func (p *printer) hasTrailingComma() bool {
	return p.set.TrailingComma && p.version >= token.PHP80
}

func (p *printer) trailingCommaIfBroken() layout.Doc {
	if !p.hasTrailingComma() {
		return layout.Empty
	}
	return p.IfBreak(p.symbol(token.Comma), layout.Empty)
}

// parametersOpen prints the opening parenthesis with the comments behind it, and tells whether these
// break the list.
func (p *printer) parametersOpen(open tree.ID, parameters []tree.ID, mode layout.BreakMode) (layout.Doc, bool) {
	inline := layout.Empty
	if mode == layout.Auto && len(parameters) == 1 {
		inline = p.blocksBetween(p.End(open), p.Start(parameters[0]))
	}
	trailing := p.trailingComments(p.Span(open))
	dangling := p.danglingBetween(p.End(open), p.Start(parameters[0]))
	return p.Sequence(p.symbol(token.LeftParen), inline, trailing, dangling),
		trailing != layout.Empty || dangling != layout.Empty
}

func (p *printer) parameterSequence(parameters []tree.ID, column layout.Column, aligned bool) layout.Doc {
	printed := p.List(documentsPerItem * len(parameters))
	for i, parameter := range parameters {
		p.parameters.column, p.parameters.hasColumn = column, aligned
		printed = append(printed, p.parameter(parameter))
		if i == len(parameters)-1 {
			break
		}
		printed = append(printed, p.symbol(token.Comma), layout.Line)
		if p.isNextLineEmpty(parameter) {
			printed = append(printed, layout.BreakParent, layout.HardLine)
		}
	}
	p.parameters.hasColumn = false
	return p.Sequence(printed...)
}

// parametersMode tells how a list breaks by what the settings have for it.
func (p *printer) parametersMode(list tree.ID) layout.BreakMode {
	first := p.Get(list, tree.RoleParameter)
	switch {
	case first == tree.None:
		return layout.Auto
	case p.set.BreakPromotedPropertiesList && p.hasParameter(list, p.isPromoted):
		return layout.Force
	case p.set.PreserveBreakingParameterList && p.hasNewlineWithin(p.Start(list), p.Start(first)):
		return layout.Preserve
	default:
		return layout.Auto
	}
}

func (p *printer) hasParameter(list tree.ID, holds func(tree.ID) bool) bool {
	for parameter := range p.All(list, tree.RoleParameter) {
		if holds(parameter) {
			return true
		}
	}
	return false
}

func (p *printer) isPromoted(parameter tree.ID) bool {
	return p.Has(parameter, tree.RoleModifier) || p.Has(parameter, tree.RoleHooks)
}

// parametersBreak tells what is known about the breaking of a list before it is printed.
func (p *printer) parametersBreak(list tree.ID) breaking {
	switch {
	case !p.Has(list, tree.RoleParameter):
		if p.hasInnerComment(p.Span(list)) {
			return mayBreak
		}
		return neverBreaks
	case p.parametersMode(list) != layout.Auto:
		return alwaysBreaks
	case p.hugsOnlyParameter(list):
		return neverBreaks
	default:
		return mayBreak
	}
}

func (p *printer) hugsOnlyParameter(list tree.ID) bool {
	if p.Count(list, tree.RoleParameter) != 1 {
		return false
	}
	parameter := p.Get(list, tree.RoleParameter)
	return !p.Has(parameter, tree.RoleAttribute) && !p.Has(parameter, tree.RoleHooks) &&
		(!p.set.BreakPromotedPropertiesList || !p.Has(parameter, tree.RoleModifier))
}

// parameterColumn gives the column of the variables, if they are aligned.
func (p *printer) parameterColumn(list tree.ID, parameters []tree.ID) (layout.Column, bool) {
	if !p.set.AlignParameters || len(parameters) < fewestAligned {
		return layout.Column{}, false
	}
	from := p.End(p.Get(list, tree.RoleOpen))
	for _, parameter := range parameters {
		if p.hasCommentIn(from, p.Start(parameter)) ||
			p.hasCommentIn(p.Start(parameter), p.Start(p.Get(parameter, tree.RoleVariable))) {
			return layout.Column{}, false
		}
		from = p.End(parameter)
	}
	column := layout.Column{Table: p.NextID(), Index: variableColumn}
	if p.hasParameter(list, func(n tree.ID) bool { return p.isPromoted(n) && !p.Has(n, tree.RoleHint) }) {
		column.Gutter = 1
	}
	return column, true
}

// hasCommentIn tells whether any part of a comment is between two offsets.
func (p *printer) hasCommentIn(start, end uint32) bool {
	i := p.firstCommentFrom(start)
	return i < len(p.Comments) && p.Comments[i].Start < end || start < end && i > 0 && p.Comments[i-1].End > start
}

func (p *printer) parameter(n tree.ID) layout.Doc {
	return p.print(tree.FunctionLikeParameter, n, func() layout.Doc {
		parts := p.List(20)
		if attributes := p.attributeLists(n); attributes != layout.Empty {
			parts = append(parts, attributes, p.lineAfterParameterAttributes())
		}
		column, aligned := p.parameters.column, p.parameters.hasColumn
		p.parameters.hasColumn = false
		if aligned {
			parts = append(parts, p.Column(layout.Column{Table: column.Table}))
		}
		parts = p.appendModifiers(parts, n)
		if hint := p.Get(n, tree.RoleHint); hint != tree.None {
			parts = append(parts, p.hint(hint), layout.Space)
		}
		prefix := token.TextNone
		if p.Has(n, tree.RoleByRef) {
			prefix = token.Ampersand.Text()
		}
		if p.Has(n, tree.RoleVariadic) {
			prefix += token.TextEllipsis
		}
		if aligned {
			column.Shift = uint8(len(prefix))
			parts = append(parts, p.Column(column))
		}
		parts = append(parts, p.Text(prefix), p.variable(p.Get(n, tree.RoleVariable)))
		if value := p.Get(n, tree.RoleDefault); value != tree.None {
			parts = append(parts, layout.Space, p.defaultValue(value))
		}
		if hooks := p.Get(n, tree.RoleHooks); hooks != tree.None {
			parts = append(parts, layout.Space, p.hookList(hooks))
		}
		return p.Group(parts...)
	})
}

func (p *printer) lineAfterParameterAttributes() layout.Doc {
	if p.set.ParameterAttributeOnNewLine && p.parameters.list != 0 {
		return p.IfBreakOf(p.parameters.list, layout.HardLine, layout.Line)
	}
	return layout.Line
}

func (p *printer) defaultValue(n tree.ID) layout.Doc {
	return p.print(tree.FunctionLikeParameterDefaultValue, n, func() layout.Doc {
		return p.Group(p.Text(equalsAndSpace), p.expression(p.Get(n, tree.RoleValue)))
	})
}
