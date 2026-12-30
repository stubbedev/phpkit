{{ $part->nope }} {{ $loose->nope }} {{ $product->nope }}
@if ($part !== '')
    @include('shop.part', ['part' => 'more'])
@endif
{{ $errors->nope }}
