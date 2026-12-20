<?php

namespace App\Variance;

/**
 * @template TKey
 * @template TValue
 */
interface Store
{
}

/**
 * @template TKey of array-key
 * @template-covariant TValue
 * @implements Store<TKey, TValue>
 */
class Box implements Store
{
    /** @var array<TKey, TValue> */
    public array $items = [];

    /** @var list<TValue> */
    public readonly array $frozen;

    /** @var array<TKey, TValue> */
    private array $hidden = [];

    /** @param array<TKey, TValue> $items */
    public function __construct(array $items)
    {
        $this->frozen = array_values($items);
        $this->hidden = $items;
    }

    /** @return TValue|null */
    public function first(): mixed
    {
        return $this->frozen[0] ?? null;
    }

    /** @param TValue $value */
    public function contains(mixed $value): bool
    {
        return in_array($value, $this->hidden, true);
    }

    /** @param callable(TValue): bool $test */
    public function every(callable $test): bool
    {
        return true;
    }

    /** @param TValue $value */
    private function remember(mixed $value): void
    {
    }
}
