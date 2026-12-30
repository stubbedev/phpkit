@php /** @var array $errors */ @endphp
{{ $product->nope }}
{{ $count->nope }}
{{ $title->nope }}
{{ $tags->nope }}
{{ $only->nope }}
@if ($title === 'Three') {{ $title }} @endif
@include('shop.part', ['part' => $product->title, 'loose' => $only])
