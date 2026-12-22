<?php

namespace App\Classes;

interface Labelled
{
    /** @var string */
    public const LABEL = 'labelled';
}

interface Named
{
    /** @var string */
    public const LABEL = 'named';
}

interface Both extends Labelled, Named {}

final class Settled implements Labelled, Named
{
    /** @var string */
    public const LABEL = 'settled';
}

/** @implements \Traversable<int, string> */
final class Walk implements \Traversable {}

/** @implements \IteratorAggregate<int, string> */
final class Aggregate implements \IteratorAggregate
{
    #[\Override]
    public function getIterator(): \Iterator
    {
        return new \ArrayIterator(['a']);
    }
}

enum Suit
{
    case Hearts;
    public $colour;
}

class Chicken extends Egg {}
class Egg extends Chicken {}

abstract class Shape
{
    public const SIDES = 4;
    final public const CORNERS = 4;
    private const HIDDEN = 1;
    /** @var int */
    public const EDGES = 4;
    public const int FACES = 1;

    protected int $size = self::HIDDEN;

    public function area(): int
    {
        return $this->size;
    }

    abstract public function name(): string;

    public function __toString(): string
    {
        return $this->name();
    }
}

final class Square extends Shape implements \Countable
{
    public const SIDES = 4;

    protected int $size = 2;

    public function area(): int
    {
        return $this->size * $this->size;
    }

    #[\Override]
    public function name(): string
    {
        return 'square';
    }

    public function count(): int
    {
        return self::SIDES;
    }

    public function __toString(): string
    {
        return 'square';
    }
}

trait Counts
{
    public function count(): int
    {
        return 0;
    }
}

final class Counter implements \Countable
{
    use Counts;
}

final class Closed
{
    private function __construct()
    {
        echo 'never';
    }

    public static function name(): string
    {
        return 'closed';
    }
}

final class Opened
{
    private function __construct(public readonly int $id) {}

    public static function of(int $id): self
    {
        return new self($id);
    }
}

/**
 * @template T
 * @psalm-consistent-constructor
 */
class Box
{
    /** @param T $value */
    public function __construct(public mixed $value) {}

    /**
     * @template U
     * @param U $value
     * @return static<U>
     */
    public function with(mixed $value): static
    {
        return new static($value);
    }

    /** @psalm-if-this-is self<int> */
    public function increment(): int
    {
        return $this->value + 1;
    }
}

/**
 * @template T
 * @psalm-consistent-constructor
 * @psalm-consistent-templates
 */
class Crate
{
    /** @param T $value */
    public function __construct(public mixed $value) {}

    /**
     * @template U
     * @param U $value
     * @return static<U>
     */
    public function with(mixed $value): static
    {
        return new static($value);
    }
}

/**
 * @param Box<int> $numbers
 * @param Box<string> $words
 */
function increments(Box $numbers, Box $words): int
{
    return $numbers->increment() + $words->increment();
}
