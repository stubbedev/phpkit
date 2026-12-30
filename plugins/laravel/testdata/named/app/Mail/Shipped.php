<?php

namespace App\Mail;

use App\Models\Product;
use Illuminate\Mail\Mailable;

class Shipped extends Mailable
{
    public function __construct(public Product $product, protected int $sum)
    {
    }

    public function build(): static
    {
        return $this->view('shop.shipped', ['sum' => $this->sum]);
    }

    public function preview(): mixed
    {
        return $this->view('shop.preview');
    }
}
