<?php

declare(strict_types=1);

namespace App;

interface Sized
{
    public function size(): int;
}

interface Shape extends Sized, \Countable
{
    const SIDES = 4;
}

trait Named
{
    protected static ?string $name = null;

    /** @return non-empty-string */
    private function name(): string
    {
        return self::$name ?: 'none';
    }
}

/**
 * @template T of object
 */
abstract class Holder implements Sized
{
    use Named { name as public called; }

    /** @param T $held */
    public function __construct(public readonly object $held)
    {
    }

    /** @return T */
    final public static function made(object $of): object
    {
        return $of;
    }

    abstract protected function next(): static;
}

/** @deprecated */
final readonly class Point
{
    protected const string UNIT = 'cm';
    public private(set) int $x;
}

enum Side: string implements Sized
{
    case Left = 'left';
    case Right = 'right';

    public function size(): int
    {
        return 1;
    }
}

enum Mode
{
    case On;
}
