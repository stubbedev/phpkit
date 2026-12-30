{{-- <x-hidden a="1"/> --}}
@verbatim <x-verbatim/> @endverbatim
<x-card title="a {{ $b }}" :of="$c > 1" ::js="d" :$user on @class(['a' => $e]) @click="f" wire:model.live='g'>
    <x-slot:head class="h">x</x-slot:head>
    <x-inner.part/>
    <x-slot name="foot-note">y</x-slot>
    <x:slot name="{{ $z }}">w</x:slot>
</x-card>
<x-other {{ $attributes->merge(['a' => 1]) }} size=3 />
<x-kon::table.tr data-id="1"><x-slot:cell>z</x-slot></x-kon::table.tr>
<x-slot:stray>nobody</x-slot>
<x-cut title="
