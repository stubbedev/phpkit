<?php

namespace Undeclared\CachedReturns;

final class Cached
{
    public static function shown($word)
    {
        $first = self::cached((string) $word);
        $second = self::cached((string) $word);
        $never = self::neverCached((string) $word);
        return [$first, $second, $never];
    }

    private static function cached($word)
    {
        static $cache = [];
        if (isset($cache["k$word"])) {
            return strlen($cache["k$word"]);
        }
        $cache["k$word"] = $word . '!';
        return $cache["k$word"];
    }

    private static function neverCached($word)
    {
        static $cache = [];
        if (isset($cache[$word])) {
            return 1;
        }
        return $word;
    }
}

Cached::shown('a');
Cached::shown('b');
