<?php

namespace GeneratedCollections;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 *
 * @implements \IteratorAggregate<TKey, TValue>
 */
class Lazy implements \IteratorAggregate
{
    /** @param iterable<TKey, TValue>|(\Closure(): \Generator<TKey, TValue, mixed, void>)|null $source */
    final public function __construct(private mixed $source = null) {}

    /** @return \Traversable<TKey, TValue> */
    public function getIterator(): \Traversable
    {
        return new \ArrayIterator([]);
    }

    /** @return static<TKey, TValue> */
    public function remembered(\Iterator $items): static
    {
        return new static(static function () use ($items) {
            while ($items->valid()) {
                yield $items->key() => $items->current();
                $items->next();
            }
        });
    }

    /** @return static */
    public function plain(\Iterator $items): static
    {
        return new static(static function () use ($items) {
            foreach ($items as $key => $value) {
                yield $key => $value;
            }
        });
    }

    /** @return static<int, mixed> */
    public function plucked(callable $key): static
    {
        return new static(function () use ($key) {
            foreach ($this as $value) {
                yield $key($value) => $value;
            }
        });
    }

    /**
     * @template TPad
     *
     * @param TPad $value
     *
     * @return static<int, TPad|TValue>
     */
    public function padded(int $size, $value)
    {
        return new static(function () use ($size, $value) {
            $count = 0;
            foreach ($this as $index => $item) {
                yield $index => $item;
                $count++;
            }
            while ($count++ < $size) {
                yield $value;
            }
        });
    }

    /** @return static<TKey, TValue> */
    public function same(): static
    {
        return new static(function () {
            foreach ($this as $key => $value) {
                yield $key => $value;
            }
        });
    }
}

/** @param \Closure(): \Generator<array-key, string> $items */
function takes(\Closure $items): void {}

function passes(mixed $value): void
{
    takes(static function () use ($value) {
        yield $value => 'a';
    });
    takes(static function () use ($value) {
        yield 'a' => $value;
    });
    takes(static function () {
        yield 'a' => 'b';
    });
}
