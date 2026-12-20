<?php

namespace App\Implicit;

final class Box
{
    public function __construct(private int $v)
    {
    }

    public static function value(): int
    {
        return 1;
    }

    public function get(): int
    {
        return $this->v;
    }

    public function twice(): int
    {
        return $this->get() * 2;
    }

    public static function viaStatic(): int
    {
        return self::value() + 1;
    }

    public static function lower(string $x): string
    {
        return strtolower($x);
    }

    public static function useFn(): int
    {
        return helper();
    }

    public static function half(int $x): float|int
    {
        return $x / 2;
    }

    public static function divided(int $x): float|int
    {
        return 2 / $x;
    }

    public static function matched(int $x): int
    {
        return match ($x) {
            1 => 2,
            default => 3,
        };
    }

    /** @param list<int> $xs */
    public static function counted(array $xs): int
    {
        $n = 0;
        foreach ($xs as $x) {
            $n += $x;
        }
        return $n;
    }

    public static function made(): Point
    {
        return new Point(1);
    }

    public function itself(): static
    {
        return $this;
    }

    /** @return $this */
    public function fluent()
    {
        return $this;
    }

    public function write(int $i): int
    {
        $this->v = $i;
        return 1;
    }

    public static function thrown(): int
    {
        throw new \RuntimeException();
    }

    public static function recursive(int $n): int
    {
        return $n > 0 ? self::recursive($n - 1) : 0;
    }

    public static function echoed(): int
    {
        echo 1;
        return 1;
    }

    public static function joined(\Stringable $s): string
    {
        return 'a' . $s;
    }

    public static function cast(int $i): string
    {
        return (string) $i;
    }

    public static function interpolated(int $i): string
    {
        return "a{$i}";
    }

    private function hidden(): int
    {
        return 1;
    }

    public function viaHidden(): int
    {
        $this->hidden();
        return 2;
    }

    /** @param array{int, int} $pair */
    public static function first(array $pair): int
    {
        [$a, $b] = $pair;
        return $a + $b;
    }

    public static function caught(): int
    {
        try {
            return 1;
        } catch (\Exception) {
            return 2;
        }
    }

    public static function closed(): int
    {
        $f = fn (): int => 1;
        return $f();
    }
}

function helper(): int
{
    return 2;
}

function counter(): int
{
    static $n = 0;
    return ++$n;
}

final class Point
{
    public function __construct(public int $x)
    {
    }
}

final class Assigned
{
    public int $x;

    public function __construct(int $x)
    {
        $this->x = $x;
    }
}

final class Echoed
{
    public function __construct()
    {
        echo 1;
    }
}

class Open
{
    public function get(): int
    {
        return 1;
    }

    public static function sget(): int
    {
        return 1;
    }

    public static function late(): int
    {
        return static::sget();
    }

    public function viaStatic(): int
    {
        return static::sget();
    }
}

class Child extends Open
{
    public static function sget(): int
    {
        return 2;
    }
}

/** @phpstan-all-methods-impure */
final class Marked
{
    public function get(): int
    {
        return 1;
    }
}
