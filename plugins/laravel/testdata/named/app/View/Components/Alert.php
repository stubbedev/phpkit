<?php

namespace App\View\Components;

use App\Models\Product;
use Illuminate\View\Component;

class Alert extends Component
{
    use Framed;

    public static int $shown = 0;

    protected $except = ['secret'];

    protected string $hidden = '';

    public int $secret = 1;

    public function __construct(public Product $product, public string $kind = 'info')
    {
    }

    public function icon(): string
    {
        return $this->kind;
    }

    public function matches(string $other): bool
    {
        return $other === $this->kind;
    }

    public function render(): mixed
    {
        return view('components.alert', ['kind' => 1, 'more' => 2.5]);
    }
}
