<?php

namespace App\TemplateKeyWrites;

/**
 * @template TKey of array-key
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue>
 */
final class ArrayKeyNullable implements \ArrayAccess
{
    /** @var array<TKey, TValue> */
    private array $items = [];

    /** @param TKey $offset */
    public function offsetExists($offset): bool
    {
        return isset($this->items[$offset]);
    }

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet($offset): mixed
    {
        return $this->items[$offset];
    }

    /**
     * @param TKey|null $offset
     * @param TValue $value
     */
    public function offsetSet($offset, $value): void
    {
    }

    /** @param TKey $offset */
    public function offsetUnset($offset): void
    {
    }

    /** @param TKey $key */
    public function copy($key): void
    {
        $this[$key] = $this->items[$key];
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue>
 */
final class ArrayKeyOnly implements \ArrayAccess
{
    /** @var array<TKey, TValue> */
    private array $items = [];

    /** @param TKey $offset */
    public function offsetExists($offset): bool
    {
        return isset($this->items[$offset]);
    }

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet($offset): mixed
    {
        return $this->items[$offset];
    }

    /**
     * @param TKey $offset
     * @param TValue $value
     */
    public function offsetSet($offset, $value): void
    {
    }

    /** @param TKey $offset */
    public function offsetUnset($offset): void
    {
    }

    /** @param TKey $key */
    public function copy($key): void
    {
        $this[$key] = $this->items[$key];
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue>
 */
final class ArrayKeyOrInt implements \ArrayAccess
{
    /** @var array<TKey, TValue> */
    private array $items = [];

    /** @param TKey $offset */
    public function offsetExists($offset): bool
    {
        return isset($this->items[$offset]);
    }

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet($offset): mixed
    {
        return $this->items[$offset];
    }

    /**
     * @param TKey|int $offset
     * @param TValue $value
     */
    public function offsetSet($offset, $value): void
    {
    }

    /** @param TKey $offset */
    public function offsetUnset($offset): void
    {
    }

    /** @param TKey $key */
    public function copy($key): void
    {
        $this[$key] = $this->items[$key];
    }
}

/**
 * @template TKey of int
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue>
 */
final class IntNullable implements \ArrayAccess
{
    /** @var array<TKey, TValue> */
    private array $items = [];

    /** @param TKey $offset */
    public function offsetExists($offset): bool
    {
        return isset($this->items[$offset]);
    }

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet($offset): mixed
    {
        return $this->items[$offset];
    }

    /**
     * @param TKey|null $offset
     * @param TValue $value
     */
    public function offsetSet($offset, $value): void
    {
    }

    /** @param TKey $offset */
    public function offsetUnset($offset): void
    {
    }

    /** @param TKey $key */
    public function copy($key): void
    {
        $this[$key] = $this->items[$key];
    }
}

/**
 * @template TKey of int|string
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue>
 */
final class UnionNullable implements \ArrayAccess
{
    /** @var array<TKey, TValue> */
    private array $items = [];

    /** @param TKey $offset */
    public function offsetExists($offset): bool
    {
        return isset($this->items[$offset]);
    }

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet($offset): mixed
    {
        return $this->items[$offset];
    }

    /**
     * @param TKey|null $offset
     * @param TValue $value
     */
    public function offsetSet($offset, $value): void
    {
    }

    /** @param TKey $offset */
    public function offsetUnset($offset): void
    {
    }

    /** @param TKey $key */
    public function copy($key): void
    {
        $this[$key] = $this->items[$key];
    }
}
