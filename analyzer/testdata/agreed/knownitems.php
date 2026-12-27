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

    public function found(mixed $rows, string $sought): mixed
    {
        $key = array_search($sought, $rows, true);
        if ($key !== false) {
            return $rows[$key];
        }

        return null;
    }

    public function foundWithin(mixed $rows, string $row, string $sought): mixed
    {
        $key = array_search($sought, $rows[$row], true);
        if ($key !== false) {
            unset($rows[$row][$key]);
        }

        return $rows;
    }

    public function notFound(mixed $rows, string $sought): mixed
    {
        $key = array_search($sought, $rows, true);

        return $rows[$key];
    }

    public function foundInOther(mixed $rows, mixed $others, string $sought): mixed
    {
        $key = array_search($sought, $rows, true);
        if ($key !== false) {
            return $others[$key];
        }

        return null;
    }

    public function foundBefore(mixed $rows, mixed $others, string $sought): mixed
    {
        $key = array_search($sought, $rows, true);
        $rows = $others;
        if ($key !== false) {
            return $rows[$key];
        }

        return null;
    }

    public function foundInRowOfOldKey(mixed $rows, string $key, string $sought): mixed
    {
        $key = array_search($sought, $rows[$key], true);
        if ($key !== false) {
            return $rows[$key];
        }

        return null;
    }
}
