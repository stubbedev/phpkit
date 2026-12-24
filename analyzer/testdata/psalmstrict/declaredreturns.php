<?php

namespace DeclaredReturns;

interface Shape
{
}

final class Circle implements Shape
{
}

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
class Bag
{
    /** @param array<TKey, TValue> $items */
    final public function __construct(protected array $items = [])
    {
    }

    /** @return static<TKey, TValue> */
    public function same(): static
    {
        return new static($this->items);
    }

    /** @return static<int, TValue> */
    public function listed(): static
    {
        return new static(array_values($this->items));
    }

    /** @return static<string, TValue> */
    public function keyed(): static
    {
        return new static(array_values($this->items));
    }

    /** @return TValue|null */
    public function first(): mixed
    {
        foreach ($this->items as $item) {
            return $item;
        }

        return null;
    }

    /** @return TValue */
    public function firstOrFail(): mixed
    {
        foreach ($this->items as $item) {
            return $item;
        }

        return null;
    }

    /** @return TValue */
    public function text(): mixed
    {
        return 'text';
    }
}

final class Own
{
    public function itself(): static
    {
        return $this;
    }

    public function other(): self
    {
        return new Circle();
    }
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function kept(mixed $value): mixed
{
    return $value;
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function replaced(mixed $value): mixed
{
    return 'text';
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function sometimes(mixed $value, bool $flag): mixed
{
    if ($flag) {
        return $value;
    }

    return 'text';
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function absent(mixed $value, bool $flag): mixed
{
    return $flag ? $value : null;
}

/**
 * @template T of object
 * @param T $value
 * @return T
 */
function bounded(object $value): object
{
    return new Circle();
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function narrowed(mixed $value): mixed
{
    if (is_string($value)) {
        return trim($value);
    }

    return $value;
}

function assignedLater(bool $flag): string
{
    $value = 'a';
    if ($flag) {
        $value = 1;
    }

    return $value;
}

function assignedInLoop(int $count): string
{
    $value = 'a';
    for ($i = 0; $i < $count; $i++) {
        $value = $i;
    }

    return $value;
}

function assignedInTry(string $json): string
{
    $value = 'a';
    try {
        $value = strlen($json);
    } catch (\Exception) {
    }

    return $value;
}

function assignedAsReturned(string $text): string
{
    return $length = strlen($text);
}

function matched(int $kind): string
{
    return match ($kind) {
        1 => 'one',
        default => 2,
    };
}

function anonymous(): Circle
{
    return new class implements Shape {
    };
}

/** @param class-string<Shape> $name */
function named(string $name): Circle
{
    return new $name();
}
