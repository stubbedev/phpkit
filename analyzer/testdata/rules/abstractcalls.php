<?php

namespace AbstractCalls;

interface Contract
{
    public static function make(): int;

    public function run(): int;
}

abstract class Base implements Contract
{
    abstract public static function build(): int;

    abstract public function fill(): int;

    abstract protected static function hidden(): int;

    public static function make(): int
    {
        return static::build();
    }

    public function fromSelf(): int
    {
        return self::build() + self::fill() + self::run();
    }
}

class Child extends Base
{
    public static function build(): int
    {
        return parent::build();
    }

    public function fill(): int
    {
        return parent::fill();
    }

    public function run(): int
    {
        return parent::run() + self::fill();
    }

    protected static function hidden(): int
    {
        return Base::hidden();
    }
}

trait Requires
{
    abstract public static function needed(): int;

    public function viaTrait(): int
    {
        return self::needed() + static::needed();
    }
}

final class Provides
{
    use Requires;

    public static function needed(): int
    {
        return 1;
    }
}

abstract class StillAbstract
{
    use Requires;
}

/** @param class-string<Base> $name */
function outside(string $name, Base $object): int
{
    $reference = Base::build(...);

    return Base::build() + Contract::make() + Base::make() + $name::build() + $object::build() + $reference()
        + \BackedEnum::from(1)->value + Base::hidden();
}

enum Suit: int
{
    case Hearts = 1;

    public static function first(): self
    {
        return self::from(1) ?? self::cases()[0];
    }
}

function suits(): ?Suit
{
    return Suit::tryFrom(count(Suit::cases()));
}
