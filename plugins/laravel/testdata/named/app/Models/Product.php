<?php

namespace App\Models;

final class Product
{
    public string $title = '';
    public ?Product $parent = null;

    /** @return list<Product> */
    public function variants(): array
    {
        return [];
    }

    public function price(int $decimals): string
    {
        return number_format(12.5, $decimals);
    }
}
