<?php

namespace ReadBefore;

final class Ending
{
    public static int $ended = 0;

    public function __destruct()
    {
        self::$ended = 1;
    }
}
