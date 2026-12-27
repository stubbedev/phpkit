<?php

namespace Agreed\KnownItems;

final class Items
{
    private static mixed $shared = [];

    public function writtenToStatic(string $key): mixed
    {
        self::$shared[$key] = 1;

        return self::$shared[$key];
    }

    public function madeInStatic(string $key): mixed
    {
        if (!isset(self::$shared[$key])) {
            self::$shared[$key] = 1;
        }

        return self::$shared[$key];
    }

    public function anotherOfStatic(string $key, string $other): mixed
    {
        self::$shared[$key] = 1;

        return self::$shared[$other];
    }

    public function forgottenOfStatic(string $key, string $other): mixed
    {
        self::$shared[$key] = 1;
        self::$shared = $other === '' ? [] : self::$shared;

        return self::$shared[$key];
    }
}
