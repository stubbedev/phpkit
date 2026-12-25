<?php

namespace SettledAsserts;

use function PHPStan\dumpType;

final class Assert
{
    /** @phpstan-assert !null $value */
    public static function notNull(mixed $value): void
    {
        if ($value === null) {
            throw new \InvalidArgumentException();
        }
    }

    /** @phpstan-assert int $value */
    public static function int(mixed $value): void
    {
        if (!is_int($value)) {
            throw new \InvalidArgumentException();
        }
    }

    /** @phpstan-assert =positive-int $value */
    public static function positive(int $value): void
    {
        if ($value < 1) {
            throw new \InvalidArgumentException();
        }
    }

    /**
     * @template T of object
     * @param class-string<T> $class
     * @phpstan-assert T $value
     */
    public static function instance(mixed $value, string $class): void
    {
        if (!$value instanceof $class) {
            throw new \InvalidArgumentException();
        }
    }

    /**
     * @phpstan-assert int $value
     * @phpstan-assert !null $other
     */
    public static function both(mixed $value, mixed $other): void
    {
        if (!is_int($value) || $other === null) {
            throw new \InvalidArgumentException();
        }
    }

    /** @phpstan-assert !null $value */
    public function held(mixed $value): void
    {
        if ($value === null) {
            throw new \InvalidArgumentException();
        }
    }

    /**
     * @phpstan-assert !null $value
     * @return int
     */
    public static function counted(mixed $value): int
    {
        return $value === null ? throw new \InvalidArgumentException() : 1;
    }

    /** @phpstan-assert !null $value */
    public static function untyped(mixed $value)
    {
        if ($value === null) {
            throw new \InvalidArgumentException();
        }
    }
}

/** @phpstan-assert int $value */
function assertInt(mixed $value): void
{
    if (!is_int($value)) {
        throw new \InvalidArgumentException();
    }
}

class Holder
{
    public ?int $value = null;

    /** @phpstan-assert !null $this->value */
    public function filled(): void
    {
        if ($this->value === null) {
            throw new \InvalidArgumentException();
        }
    }
}

function repeated(?int $a): void
{
    Assert::notNull($a);
    Assert::notNull($a);
}

function known(int $a, \stdClass $o, Assert $assert): void
{
    Assert::int($a);
    assertInt($a);
    Assert::instance($o, \stdClass::class);
    $assert->held($a);
    Assert::both($a, $o);
}

function impossible(string $a, null $b): void
{
    if (rand(0, 1) === 1) {
        Assert::int($a);
    } else {
        Assert::notNull($b);
    }
}

function undecided(mixed $a, ?int $b, int $c, object $o, int|string $d): void
{
    Assert::int($a);
    dumpType($a);
    Assert::notNull($b);
    dumpType($b);
    Assert::positive($c);
    Assert::positive($c);
    Assert::instance($o, \stdClass::class);
    Assert::both(1, $d === 'x' ? null : 2);
}

function returning(int $a): void
{
    Assert::counted($a);
    Assert::untyped($a);
}

/** @param int $a */
function documented($a): void
{
    Assert::int($a);
}

function members(Holder $h): void
{
    $h->filled();
    dumpType($h->value);
    $h->filled();
}

function assigned(int $given): void
{
    Assert::int($a = $given);
    dumpType($a);
}

trait Asserting
{
    public function check(int $a): void { Assert::int($a); }
}

class UsesAsserting
{
    use Asserting;
}
