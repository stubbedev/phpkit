<div {{ $attributes->merge(['class' => 'panel']) }} {{ $attributes->nope() }}>
    {{ $slot ?? 'nothing' }} {{ $slot->isEmpty() ? 'empty' : $slot->gone() }}
    @if ($errors->any()) {{ $errors->nope() }} @endif
    @isset($errors) yes @endisset
    @foreach (['a'] as $letter)
        {{ $loop->first ? $letter : $loop->nope }} {{ $loop->parent->index }}
    @endforeach
    @if ($free) @php $label = 'a' @endphp @endif
    {{ $label }}
</div>
@php /** @var list<string> $errors */ @endphp
{{ $errors[0] }} {{ $errors->first }}
