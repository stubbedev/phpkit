<?php

namespace App\ReferencingCallbacks;

/** @template T */
class Items
{
    /** @param array<int, T> $items */
    public function __construct(protected array $items)
    {
    }

    /** @param callable(mixed, T): mixed $callback */
    public function reduce(callable $callback, mixed $initial): mixed
    {
        foreach ($this->items as $item) {
            $initial = $callback($initial, $item);
        }

        return $initial;
    }

    /** @param callable(T): void $callback */
    final public function each(callable $callback): void
    {
        foreach ($this->items as $item) {
            $callback($item);
        }
    }

    /** @param callable(T&): void $callback */
    public function change(callable $callback): void
    {
        foreach ($this->items as &$item) {
            $callback($item);
        }
    }

    public function collected(): mixed
    {
        return $this->reduce(static function (mixed &$collected, mixed $item): mixed {
            return $collected ?? $item;
        }, null);
    }
}

/** @param callable(int): void $callback */
function tapped(int $value, callable $callback): int
{
    $callback($value);

    return $value;
}

/** @param Items<int> $items */
function handed(Items $items): int
{
    $items->each(static function (int &$item): void {
        $item++;
    });
    $items->change(static function (int &$item): void {
        $item++;
    });
    $items->reduce(static fn (mixed $sum, int $item): int => $item, 0);

    return tapped(1, static function (int &$value): void {
        $value++;
    });
}

/**
 * @param list<int> $numbers
 * @return list<int>
 */
function builtins(array $numbers): array
{
    array_walk($numbers, static function (int &$number): void {
        $number++;
    });
    usort($numbers, static fn (int $a, int &$b): int => $a <=> $b);
    echo array_reduce($numbers, static fn (int &$sum, int $number): int => $sum + $number, 0);

    return array_map(static function (int &$number): int {
        return $number;
    }, $numbers);
}

interface Item
{
}

interface Save
{
    public function __invoke(Item $item, bool &$save): mixed;
}

interface Pool
{
    /** @param (callable(Item, bool): int)|Save $callback */
    public function get(callable $callback): mixed;

    /** @param callable(Item, bool): mixed $callback */
    public function only(callable $callback): mixed;
}

function pooled(Pool $pool, Save $save): void
{
    $pool->get($save);
    $pool->only($save);
}
