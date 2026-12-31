<x-user-card />
<x-userCard />
<livewire:order-list />
@livewire('order-list')
@can('refund', $order) {{ route('home') }} {{ route('nowhere') }} @endcan
