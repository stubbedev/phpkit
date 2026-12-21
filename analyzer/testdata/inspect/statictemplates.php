<?php

namespace Inspect\StaticTemplates;

/** @template T */
class Box
{
    /** @return static */
    public static function make(): static
    {
        throw new \LogicException();
    }

    public static function fetch(): void
    {
        $made = static::make();
        $made = self::make();
        $name = static::class;
    }
}
