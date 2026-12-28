<?php

declare(strict_types=1);

namespace Undeclared\OnlyInstance;

class Node
{
    private static $only = null;

    public static function only()
    {
        if (self::$only === null) {
            self::$only = new Node();
        }

        return self::$only;
    }

    public function isOnly(): bool
    {
        return $this === self::$only;
    }
}
