<?php

namespace App\OpaqueTemplates;

/** @template T */
class Box
{
    /** @var T */
    private $value;

    /** @param T $value */
    public function __construct($value)
    {
        $this->value = $value;
    }

    /** @param T $value */
    public function set($value): void
    {
        $this->value = $value;
    }

    /** @return T */
    public function literal()
    {
        return 1;
    }

    public function argument(): void
    {
        $this->set(1);
    }

    public function property(): void
    {
        $this->value = 2;
    }
}

/** @template T of int */
final class Counter
{
    /** @param T $count */
    public function __construct(private $count)
    {
    }

    /** @param T $count */
    public function set($count): void
    {
        $this->count = $count;
    }

    public function withinBound(): void
    {
        $this->set(1);
    }

    public function outsideBound(): void
    {
        $this->set('one');
    }

    /** @return T */
    public function text()
    {
        return 'one';
    }

    /** @return static */
    public function fresh()
    {
        return new static(1);
    }
}

final class Caller
{
    /** @param Box<int> $box */
    public function receiver(Box $box): void
    {
        $box->set('x');
    }
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function identity($value)
{
    return 5;
}

/** @template T super int */
final class Floor
{
}

final class FloorUser
{
    /** @param Floor<string> $floor */
    public function below(Floor $floor): void
    {
    }

    /** @param list<string> $values */
    public function strings(array $values): void
    {
    }

    public function inferred(): void
    {
        $this->strings(floored('x'));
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
