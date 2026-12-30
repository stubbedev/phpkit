@use('App\Models\Product')
@extends('home')
@php
    /** @var Product $product */
    /** @var list<Product> $others */
@endphp

@section('content')
    <h1 title="{{ __('cart.items') }}">{{ __('cart.empty') }}</h1>
    <x-card :product="$product->parent" :$others class="{{ $free->class }}">
        {{ $product->price('two') }} {!! $product->variants() !!}
    </x-card>
    @includeWhen($product->parent !== null, 'shop.cart', ['product' => $product->parent])
    @foreach ($others as $other)
        {{ $loop->index }}: {{ $other->title }} {{ $other->parent->title }}
        @continue($other->missing())
        {{ $other->variants() }}
    @endforeach
    @isset($free->label)
        {{ $free->label }} {{ $free->other }}
    @endisset
    @error('title', 1) {{ $message }} @enderror
    @unknown($product)
@endsection
{{ $product->ti
