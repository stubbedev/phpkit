<?php

namespace App;

interface Priced
{
    public function price(): int;
}

trait Rounds
{
    private function round(float $amount): int
    {
        return (int) round($amount);
    }
}

abstract class Item
{
    public function label(): string
    {
        return static::class;
    }
}

final class Product extends Item implements Priced
{
    use Rounds;

    public const GROUP = 'products';

    public function price(): int
    {
        return $this->round(1.5);
    }
}

function total(Priced ...$items): int
{
    return array_sum(array_map(fn (Priced $item) => $item->price(), $items));
}
