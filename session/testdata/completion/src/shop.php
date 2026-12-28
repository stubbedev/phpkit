<?php

namespace Shop;

const RATE = 25;

interface Priced { public function price(): int; }

trait Named { private string $name = ''; public function named(): string { return $this->name; } }

/** @template T */
abstract class Holder
{
    /** @var T */
    protected mixed $held;

    /** @return T */
    public function held(): mixed { return $this->held; }

    private function secret(): void {}

    protected static int $made = 0;

    public static function make(): static { return new static(); }
}

/** @extends Holder<Item> */
final class Cart extends Holder implements Priced
{
    use Named;

    public const LIMIT = 9;

    public function price(): int { return 1; }
}

final class Item { public int $weight = 1; public ?Cart $cart = null; }

final class Lost extends \RuntimeException {}

enum Size: string { case Small = "s"; case Large = "l"; public static function any(): self { return self::Small; } }

/** @param positive-int $count */
function buy(Item $item, int $count = 1, bool ...$flags): Cart { return new Cart(); }
