<?php

namespace App\OpaqueTemplatesClean;

/** @template T */
final class Box
{
    /** @param T $value */
    public function __construct(private $value)
    {
    }

    /** @param T $value */
    public function set($value): void
    {
        $this->value = $value;
    }

    /** @return T */
    public function get()
    {
        return $this->value;
    }

    /**
     * @template U of T
     * @param U $value
     */
    public function narrower($value): void
    {
        $this->set($value);
    }

    /** @return static */
    public function copy()
    {
        return new static($this->value);
    }

    /** @param T $value */
    public function forward($value): void
    {
        $this->set($value);
        $this->value = $this->get();
    }
}

final class Caller
{
    /** @param Box<int> $box */
    public function receiver(Box $box): int
    {
        $box->set(1);
        return (new Box(5))->get() + $box->get();
    }
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function identity($value)
{
    return $value;
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function twice($value)
{
    return identity(identity($value));
}

/** @template T super int */
final class Floor
{
    /** @return T */
    public function least()
    {
        return 1;
    }
}

final class FloorUser
{
    /** @param Floor<int|string> $floor */
    public function within(Floor $floor): void
    {
    }

    /** @param list<int|string> $values */
    public function mixed(array $values): void
    {
        $this->mixed(floored('x'));
    }
}

/**
 * @template T super int
 * @param T $value
 * @return list<T>
 */
function floored($value): array
{
    return [$value];
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Items
{
    /**
     * @param (callable(TValue, TKey): bool)|bool|TValue $callback
     * @return static
     */
    public function reject($callback = true)
    {
        return $this;
    }

    /**
     * @param iterable<TKey, TValue> $items
     * @return static
     */
    public function from(iterable $items)
    {
        return $this;
    }

    /**
     * @param list<TValue> $values
     * @return static
     */
    public function values(array $values)
    {
        return $this->from($values);
    }

    /** @return static */
    public function unique()
    {
        $seen = [];
        return $this->reject(function ($item, $key) use (&$seen) {
            if (in_array($item, $seen, true)) {
                return true;
            }
            $seen[] = $item;

            return false;
        });
    }
}

/**
 * @template TValue
 * @template TArgs
 * @param TValue|\Closure(TArgs): TValue $value
 * @param TArgs ...$args
 * @return TValue
 */
function evaluate($value, ...$args)
{
    return $value instanceof \Closure ? $value(...$args) : $value;
}

/**
 * @template TValue
 * @template TDefault
 * @param TValue $value
 * @param TDefault|callable(TValue): TDefault $default
 */
function fallback($value, $default = null): mixed
{
    return $value ?? evaluate($default);
}

/**
 * @template TKey of array-key
 * @template TValue
 */
trait Makes
{
    /**
     * @template TMakeKey of array-key
     * @template TMakeValue
     * @param iterable<TMakeKey, TMakeValue> $items
     * @return static<TMakeKey, TMakeValue>
     */
    public static function make(iterable $items)
    {
        return new static($items);
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Lazy
{
    /** @use Makes<TKey, TValue> */
    use Makes;

    /** @param iterable<TKey, TValue> $source */
    public function __construct(private iterable $source)
    {
    }

    /**
     * @template TMakeKey of array-key
     * @template TMakeValue
     * @param iterable<TMakeKey, TMakeValue> $items
     * @return static<TMakeKey, TMakeValue>
     */
    public static function make(iterable $items)
    {
        return new static($items);
    }

    /** @return iterable<TKey, TValue> */
    public function source(): iterable
    {
        return $this->source;
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Decoded
{
    /** @param iterable<TKey, TValue> $items */
    public function __construct(private iterable $items)
    {
    }

    /** @return static<TKey, TValue> */
    public static function fromJson(string $json)
    {
        $items = json_decode($json, true);
        return new static(is_array($items) ? $items : []);
    }

    /** @return iterable<TKey, TValue> */
    public function items(): iterable
    {
        return $this->items;
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
class Pairs
{
    /** @return static<int, TValue> */
    public function values()
    {
        return $this->values();
    }

    /**
     * @template TFlatKey of array-key
     * @param TFlatKey $key
     * @return static<TFlatKey, TValue>
     */
    public function keyed($key)
    {
        return $this->values();
    }
}
