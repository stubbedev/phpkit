<?php

namespace App\MissingTypes;

/**
 * @method array magic(array $values)
 * @property array $loose
 */
class Declarations
{
    public array $plain = [];
    public $untyped;
    /** @var array<string, mixed> */
    public array $described = [];

    public function __construct(public array $promoted, private $noType)
    {
    }

    public function iterables(\Traversable $traversable, \Iterator $iterator, iterable $iterable): void
    {
    }

    /**
     * @param list<array> $lists
     * @param array{a: array, b?: int} $shape
     * @param callable(array): void $callback
     * @param array|int[] $merged
     * @param array|array<int> $kept
     * @return array|null
     */
    public function nested($lists, $shape, $callback, $merged, $kept, mixed $explicit, $missing)
    {
        return null;
    }

    public function __clone()
    {
    }

    public function __serialize(): array
    {
        return [];
    }
}

abstract class Node
{
    /** @param array<string, mixed> $attributes */
    public function __construct(array $attributes = [])
    {
    }
}

class Arm extends Node
{
    /** @param list<int>|null $conditions */
    public function __construct(?array $conditions, int $body, array $attributes = [])
    {
        parent::__construct($attributes);
    }
}

class Undocumented extends Node
{
    public function __construct(?array $conditions, array $attributes = [])
    {
        parent::__construct($attributes);
    }
}

function intersected(int|(\Countable&\Traversable) $items): void
{
}
