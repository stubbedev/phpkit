@php /** @var \App\Models\Product $product */ $label = 'a'; @endphp
<x-badge :any="$unknown" :$label font-size="12" tone="{{ $label }}" on :of="$product">
    <x-slot:head>Title</x-slot>
</x-badge>
<x-badge :any="$unknown" :label="$product->title" :font-size="12" size="4" :of="$product->parent"><x-slot name="head">Other</x-slot></x-badge>
<div><x-badge :any="$unknown" label='x' font-size=2 :tone="null" @class(['a' => true]) head="text"/></div>
