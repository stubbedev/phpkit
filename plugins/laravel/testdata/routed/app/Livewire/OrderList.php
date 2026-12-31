<?php

namespace Store\Livewire;

use Livewire\Component;

class OrderList extends Component
{
    public int $shown = 0;

    public function render(): mixed
    {
        return view('orders');
    }
}
