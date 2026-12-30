<?php

namespace Shop\View\Components\Forms;

use Illuminate\View\Component;

class TextInput extends Component
{
    public function render(): mixed
    {
        return view('shop::components.forms.text-input');
    }
}
