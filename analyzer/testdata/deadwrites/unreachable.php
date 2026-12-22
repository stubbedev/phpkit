<?php

namespace DeadWrites\Unreachable;

class C
{
    /** @param int<0,max> $n */
    function a(int $n): int
    {
        if ($n < 0) {
            throw new \Exception("n {$n}");
        }
        $x = 1;
        $x = 2;
        foreach ([1, 2] as $i) {
            echo 1;
        }
        return $x;
    }
    /** @param int<0,max> $n */
    function b(int $n, int $q): int
    {
        $y = $q;
        if ($n < 0) {
            return $y;
        }
        $y = 2;
        return 1;
    }
    /** @param int<0,max> $n */
    function c(int $n, int $q): int
    {
        $y = $q;
        if ($n < 0) {
            sort($y);
        }
        $y = 2;
        return 1;
    }
    /** @param int<0,max> $n */
    function d(int $n, int $q): int
    {
        $y = $q;
        if ($n < 0) {
            $z = 1;
        } else {
            $y = 2;
        }
        return 1;
    }
    /** @param int<0,max> $n */
    function e(int $n, int $q): int
    {
        $y = $q;
        if ($n >= 0) {
            return 3;
        }
        $y = 2;
        return $y;
    }
    /** @param int<0,max> $n */
    function f(int $n, int $q): int
    {
        $y = $q;
        if ($n >= 0) {
            return 3;
        } else {
            return $y;
        }
    }
    /** @param int<0,max> $n */
    function g(int $n, int $q): int
    {
        while ($n < 0) {
            return $q;
        }
        $u = 1;
        $u = 2;
        return $u;
    }
}
