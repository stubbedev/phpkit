<?php

declare(strict_types=1);

namespace LateConstants;

class Open
{
    /** @return static::NOPE */
    public function late()
    {
        return 1;
    }

    /** @return self::NOPE */
    public function early()
    {
        return 1;
    }

    /** @param static::NOPE $given */
    public function given($given): void
    {
        echo gettype($given);
    }
}

class Declaring extends Open
{
    public const NOPE = 1;
}

final class Closed
{
    /** @return static::NOPE */
    public function late()
    {
        return 1;
    }

    /** @return static::YES */
    public function declared()
    {
        return 1;
    }

    public const YES = 1;
}
