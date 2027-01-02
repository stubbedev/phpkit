<?php

namespace Illuminate\Support;

/**
 * @template TKey of array-key
 * @template TValue
 * @implements \IteratorAggregate<TKey, TValue>
 */
class Collection implements \IteratorAggregate, \Countable, \ArrayAccess
{
    /** @var array<TKey, TValue> */
    protected $items;

    /** @param array<TKey, TValue> $items */
    public function __construct($items = [])
    {
        $this->items = $items;
    }

    /** @return array<TKey, TValue> */
    public function all()
    {
        return $this->items;
    }

    /** @return bool */
    public function isEmpty()
    {
        return empty($this->items);
    }

    /** @return bool */
    public function isNotEmpty()
    {
        return !$this->isEmpty();
    }

    /** @return static<int, TValue> */
    public function values()
    {
        return new static(array_values($this->items));
    }

    /**
     * @param (callable(TValue, TKey): array-key)|array|string $keyBy
     * @return static<array-key, TValue>
     */
    public function keyBy($keyBy)
    {
        $keyed = [];
        foreach ($this->items as $key => $item) {
            $keyed[is_callable($keyBy) ? $keyBy($item, $key) : $item->{$keyBy}] = $item;
        }

        return new static($keyed);
    }

    /** @return static<TKey, TValue> */
    public function take(int $limit)
    {
        return new static(array_slice($this->items, 0, $limit));
    }

    /** @return array<TKey, mixed> */
    public function toArray()
    {
        return array_map(static fn ($item) => is_object($item) && method_exists($item, 'toArray') ? $item->toArray() : $item, $this->items);
    }

    /** @return static<int, TKey> */
    public function keys()
    {
        return new static(array_keys($this->items));
    }

    /**
     * @template TMapped
     * @param callable(TValue, TKey): TMapped $callback
     * @return static<TKey, TMapped>
     */
    public function map(callable $callback)
    {
        $keys = array_keys($this->items);

        return new static(array_combine($keys, array_map($callback, $this->items, $keys)));
    }

    /**
     * @param ?callable(TValue, TKey): bool $callback
     * @return static<TKey, TValue>
     */
    public function filter(?callable $callback = null)
    {
        return new static($callback ? array_filter($this->items, $callback, ARRAY_FILTER_USE_BOTH) : array_filter($this->items));
    }

    /**
     * @param int $size
     * @return static<int, static<int, TValue>>
     */
    public function chunk($size)
    {
        if ($size <= 0) {
            return new static();
        }

        return new static(array_map(static fn (array $part) => new static($part), array_chunk($this->items, $size)));
    }

    /** @return TValue|null */
    public function first(?callable $callback = null)
    {
        foreach ($this->items as $key => $item) {
            if ($callback === null || $callback($item, $key)) {
                return $item;
            }
        }

        return null;
    }

    /**
     * @param (callable(TValue, TKey): mixed)|array|string $groupBy
     * @param bool $preserveKeys
     * @return static<array-key, static<array-key, TValue>>
     */
    public function groupBy($groupBy, $preserveKeys = false)
    {
        $groups = [];
        foreach ($this->items as $key => $value) {
            $groupKeys = is_callable($groupBy) && !is_string($groupBy) ? $groupBy($value, $key) : (is_array($value) ? $value[$groupBy] ?? null : $value->{$groupBy} ?? null);
            foreach (is_array($groupKeys) ? $groupKeys : [$groupKeys] as $groupKey) {
                $groups[$groupKey][] = $value;
            }
        }

        return new static(array_map(static fn (array $group) => new static($group), $groups));
    }

    /** @return TValue|null */
    public function pop()
    {
        return array_pop($this->items);
    }

    /**
     * @param callable(TValue, TKey): mixed $callback
     * @return $this
     */
    public function each(callable $callback)
    {
        foreach ($this->items as $key => $item) {
            $callback($item, $key);
        }

        return $this;
    }

    public function getIterator(): \Traversable
    {
        return new \ArrayIterator($this->items);
    }

    public function count(): int
    {
        return count($this->items);
    }

    public function offsetExists(mixed $offset): bool
    {
        return isset($this->items[$offset]);
    }

    public function offsetGet(mixed $offset): mixed
    {
        return $this->items[$offset];
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->items[$offset] = $value;
    }

    public function offsetUnset(mixed $offset): void
    {
        unset($this->items[$offset]);
    }
}
