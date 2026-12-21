<?php

namespace Inspect\NamedStatic;

abstract class Number
{
    final public static function of(int $value): static
    {
        return new static;
    }

    /** @return static */
    public function same()
    {
        return $this;
    }
}

class Decimal extends Number
{
    public function onObject(): void
    {
        $ancestor = Number::of(1);
        $own = Decimal::of(1);
        $forwarded = [self::of(1), static::of(1), parent::of(1)];
        $instance = [Number::same(), Decimal::same(), parent::same()];
    }

    public static function onClass(): void
    {
        $ancestor = Number::of(1);
        $own = Decimal::of(1);
        $forwarded = [self::of(1), static::of(1), parent::of(1)];
    }
}
