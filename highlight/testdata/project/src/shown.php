<?php

declare(strict_types=1);

namespace App;

use App\Other\Thing as Renamed;

const LIMIT = 9;

/** A shape. */
interface Shape
{
    public const SIDES = 4;

    public function area(int $scale): int;
}

trait Named
{
    /** @deprecated */
    protected static function name(): string { return 'n'; }
}

enum Side: string
{
    case Left = 'left';
    const FIRST = self::Left;
}

/** @deprecated */
abstract class Base implements Shape
{
    use Named;

    public static int $count = 0;
    public readonly int $size;
    public function __construct(private int $kept) {}

    abstract protected function next(): static;

    public function area(int $scale): int
    {
        # one
        $twice = fn (int $by): int => $by * $scale + $this->size;
        $made = function (Shape $scale) use ($twice): int { return $scale->area(scale: 1) + $twice(2); };
        self::$count++;
        static::name();

        return (int) ($made($this) * 1.5) + self::SIDES + \strlen("a $scale b") + \App\LIMIT;
    }
}

/** @deprecated */
function old(?Base $base, Renamed $thing): ?string
{
    again: $base?->next()->area(1);
    if ($base instanceof Base && true) {
        goto again;
    }
    $class = new class extends Base { protected function next(): static { return $this; } };
    echo $class::class, Side::Left->value, PHP_EOL, Side::FIRST;

    return old(null, $thing);
}
