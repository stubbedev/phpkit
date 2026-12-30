<?php

namespace App\Livewire;

use Livewire\Component;

class Counter extends Component
{
    public int $count = 0;

    public $any;

    public function render(): mixed
    {
        return view('livewire.counter')->with('step', 2);
    }
}
