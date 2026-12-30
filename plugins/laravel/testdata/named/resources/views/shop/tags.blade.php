<x-alert kind="a" /> <x-notice /> <x-my-alert /> <x-basket /> <x-all-forms:text-input /> <x-all-warning /> <x-kit-alert /> <x-kit-text />
<x-parts::row :width="1" /> <x-extra::box :width="1.5" /> <x-box :width="2" /> <x-plain width="a" />
<x-module::card :width="3" /> <x-shop::forms.text-input /> <x-shop::tag />
@include('module::start', ['title' => 1]) @include('shop::total', ['sum' => 2])
<x-part tone="red" :size="1" :width="2" />
@include('shop.stock', ['product' => 1])
