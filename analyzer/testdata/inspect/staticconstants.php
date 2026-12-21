<?php

namespace Inspect\StaticConstants;

class Open
{
    public const PLAIN = 1;

    /** @var int<0, 9> */
    public const DOCUMENTED = 2;

    public const int TYPED = 3;

    final public const SEALED = 4;

    /** @var int<0, 9> */
    public const int BOTH = 5;

    public function fetch(self $other): void
    {
        $seen = static::PLAIN;
        $seen = static::DOCUMENTED;
        $seen = static::TYPED;
        $seen = static::SEALED;
        $seen = static::BOTH;
        $seen = self::PLAIN;
        $seen = self::DOCUMENTED;
        $seen = self::TYPED;
        $seen = self::BOTH;
        $seen = $other::PLAIN;
        $seen = $other::DOCUMENTED;
        $seen = $other::TYPED;
        $seen = $other::BOTH;
    }
}

final class Closed
{
    public const PLAIN = 1;

    /** @var int<0, 9> */
    public const DOCUMENTED = 2;

    public function fetch(self $other): void
    {
        $seen = static::PLAIN;
        $seen = static::DOCUMENTED;
        $seen = $other::DOCUMENTED;
    }
}

/**
 * @param Open::DOCUMENTED $documented
 * @param Open::TYPED $typed
 * @param Open::* $any
 */
function referenced(int $documented, int $typed, int $any): void
{
    $seen = $documented;
    $seen = $typed;
    $seen = $any;
}
