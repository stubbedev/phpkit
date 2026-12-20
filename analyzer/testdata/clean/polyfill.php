<?php

namespace Polyfill;

if (\PHP_VERSION_ID >= 80000) {
    class Token extends \PhpToken
    {
    }
    return;
}

class Token
{
    private const IGNORABLE = [1 => true];

    public int $id = 0;

    public function isIgnorable(): bool
    {
        return isset(self::IGNORABLE[$this->id]);
    }

    /** @return list<static> */
    public static function tokenize(): array
    {
        self::init();
        return [];
    }

    private static function init(): void
    {
    }
}
