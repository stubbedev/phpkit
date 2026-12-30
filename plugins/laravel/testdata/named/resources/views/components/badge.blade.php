@props(['label', 'size' => 3, 'tone' => null, 'on' => false, 'of' => null, 'any'])
{{ $label->nope }}
{{ $size->nope }}
{{ $tone->nope }}
{{ $on->nope }}
{{ $of->nope }}
{{ $fontSize->nope }}
{{ $head->nope }}
{{ $slot->nope }}
@if (!empty($any->id)) {{ $any->name() }} @endif
