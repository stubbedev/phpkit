<?php

namespace DocumentedOverrides;

/**
 * @method static plus(int $years = 0, int|float $weeks = 0, ?string $unit = null)
 * @method Moment minus(int|float $weeks)
 * @method static Moment at(int|string $time)
 * @method Moment same(int $weeks)
 */
class Moment
{
    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): mixed
    {
        return $name === 'plus' && $arguments === [] ? null : $this;
    }

    /** @param array<mixed> $arguments */
    public static function __callStatic(string $name, array $arguments): mixed
    {
        return $name === 'plus' && $arguments === [] ? null : new Moment();
    }
}

class Narrowed extends Moment
{
    public function plus(
        int $years = 0,
        int $weeks = 0,
        ?string $unit = null,
    ): static {
        return $this;
    }

    /** @param int $weeks */
    public function minus($weeks): Moment
    {
        return $this;
    }

    public static function at(int $time): Moment
    {
        return new Moment();
    }

    public function same(int|float $weeks): Moment
    {
        return $this;
    }
}

class Untyped extends Moment
{
    public function minus($weeks): Moment
    {
        return $this;
    }
}

/** @method void open(int|string $key) */
abstract class Unforwarded
{
}

class Opened extends Unforwarded
{
    public function open(int $key): void
    {
        echo $key;
    }
}

/** @method void open(int|string $key) */
interface Opening
{
}

class Implemented implements Opening
{
    public function open(int $key): void
    {
        echo $key;
    }
}
