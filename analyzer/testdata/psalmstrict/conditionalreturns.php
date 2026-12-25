<?php

namespace ConditionalReturns;

/**
 * @template TKey of array-key
 * @template TValue
 */
class Items
{
    /** @param array<TKey, TValue> $items */
    final public function __construct(protected array $items = []) {}

    /** @return static */
    protected function made(mixed $items = []) { return new static((array) $items); }

    /** @return ($count is 1 ? TValue|null : static<int, TValue>) */
    public function pop(int $count = 1): mixed
    {
        if ($count === 1) {
            return array_pop($this->items);
        }

        return $this->made([1]);
    }

    /** @return ($count is 1 ? TValue|null : static<TKey, TValue>) */
    public function kept(int $count = 1): mixed
    {
        if ($count === 1) {
            return array_pop($this->items);
        }

        return $this->made([1]);
    }

    /** @return ($count is positive-int ? static<int, static> : never) */
    public function split(int $count): static
    {
        if ($count < 1) {
            throw new \InvalidArgumentException('No groups.');
        }

        return $this->made();
    }

    /**
     * @template K of array-key
     * @template V
     *
     * @param array<K, V>|V|null $value
     *
     * @return ($value is null ? array{} : ($value is array ? array<K, V> : array{V}))
     */
    public static function wrap(mixed $value): array
    {
        if (is_null($value)) {
            return [];
        }

        return is_array($value) ? $value : [$value];
    }

    /** @return ($count is 1 ? TValue|null : list<TValue>) */
    public function taken(int $count): mixed
    {
        return $count === 1 ? array_pop($this->items) : array_values($this->items);
    }
}

/**
 * @template T
 *
 * @param callable(T): bool $keep
 *
 * @return array<string, T>
 */
function spread(callable $keep, array $items): array
{
    return array_map(static fn (mixed $item): mixed => $item, $items);
}

function guessed(mixed $value): string
{
    return $value;
}
