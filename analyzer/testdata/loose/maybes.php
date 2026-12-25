<?php

namespace App\Loose;

interface Shape
{
}

class Circle
{
}

final class Arguments
{
    /** @param int<1, max> $count */
    public function positive(int $count): void
    {
    }

    /** @param non-empty-string $text */
    public function nonEmpty(string $text): void
    {
    }

    /** @param list<int> $values */
    public function listed(array $values): void
    {
    }

    /** @param array<mixed> $values */
    public function anyArray(array $values): void
    {
    }

    public function whole(int $number): void
    {
    }

    public function shape(Shape $shape): void
    {
    }

    /** @param callable(int, string): bool $check */
    public function checked(callable $check): void
    {
    }

    /** @param array<Circle> $circles */
    public function circles(array $circles): void
    {
    }

    /** @param 8|16 $flag */
    public function flag(int $flag): void
    {
    }

    public function circle(Shape $shape): Circle
    {
        return $shape;
    }

    /**
     * @template T of object
     * @param class-string<T> $class
     * @return T
     */
    public function made(string $class): object
    {
        return null;
    }

    /**
     * @param array<int, int> $keyed
     * @param string|array<mixed> $either
     * @param int|string $key
     */
    public function pass(int $count, string $text, array $keyed, $either, $key, float $ratio, Circle $circle): void
    {
        $this->positive($count);
        $this->nonEmpty($text);
        $this->listed($keyed);
        $this->anyArray($either);
        $this->whole($key);
        $this->whole($text);
        $this->whole($ratio);
        $this->shape($circle);
        $this->positive(0);
        $this->checked(function (): void {
        });
        $this->checked(fn (int $number, string $name): bool => $number > 0);
        $this->circles(['circle']);
        $this->flag($count);
    }
}

final class Offsets
{
    /** @param list<string>|false $parts */
    public function first($parts, int $number, Shape $shape, callable $call, Circle $circle): string
    {
        $part = $parts[0];
        $digit = $number[0];
        $item = $shape[0];
        $called = $call[0];
        return $circle[0];
    }
}

interface Reader
{
    public function read(): string;
}

interface Writer
{
    public function write(string $text): void;
}

final class Members
{
    public function use(Reader|Writer $stream, object $any, Circle $circle): mixed
    {
        $stream->write('text');
        $circle->radius();
        echo $any->name;
        return $circle->radius;
    }
}

final class Conversions
{
    /**
     * @param string|array<mixed> $either
     * @return 'a'|'b'
     */
    public function convert(object $any, string|\Closure $text, $either, Circle $circle, string $name): string
    {
        echo (string) $any;
        echo "{$text}";
        echo 'x' . $either;
        echo (string) $circle;
        return $name;
    }

    /** @return 8|16 */
    public function flag(int $flag): int
    {
        return $flag;
    }

    /** @param list<string> $names */
    public function decoded(array $names): array
    {
        return array_map('rawurldecode', $names);
    }

    public function circle(object $any): Circle
    {
        return $any;
    }
}

final class Yields
{
    /** @return iterable<int, Circle> */
    public function circles(object $any, int|Circle $either, int $number): iterable
    {
        yield $any;
        yield $either;
        yield $number;
    }
}

/**
 * @template-covariant T
 */
final class Box
{
    /** @param T $value */
    public function __construct(private readonly mixed $value)
    {
    }

    /** @return T */
    public function value(): mixed
    {
        return $this->value;
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Items
{
    /**
     * @param iterable<TKey, TValue>|null $items
     * @return self<TKey, TValue>
     */
    public function make(?iterable $items): self
    {
        return $this;
    }

    /**
     * @param TValue|null $first
     * @param TValue|null $second
     * @return list<self<TKey, TValue>>
     */
    public function pairs($first, $second): array
    {
        return [$this->make([$first, $second]), $this->make([$this, $this])];
    }

    /**
     * @param Box<string|int> $either
     * @param Box<float> $number
     * @return list<Box<string>>
     */
    public function boxes(Box $either, Box $number): array
    {
        return [$either, $number];
    }
}

class Disc extends Circle
{
}

/**
 * @template TValue
 */
class Bag
{
    /**
     * @template TMapped
     * @param callable(TValue): TMapped $map
     * @return static<TMapped>
     */
    public function map(callable $map): static
    {
        return $this;
    }

    /**
     * @param Box<Circle> $circles
     * @return Box<Disc>
     */
    public function discs(Box $circles): Box
    {
        return $circles;
    }
}

function concatenated(\stdClass|string $either, \stdClass $object, ?\stdClass $maybe): string
{
    return $either . $maybe . $object;
}
