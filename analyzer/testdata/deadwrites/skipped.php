<?php

namespace DeadWrites\Skipped;

class A
{
    public int $p = 0;
    /** @param int<0,max> $n */
    function a(int $n, array $l): int
    {
        $x = 1;
        $y = 2;
        $z = 3;
        $w = 4;
        if ($n < 0) {
            foreach ($l as $q) {
                $x = $q;
            }
            try {
                echo 1;
            } catch (\Exception) {
                echo 2;
            }
            unset($l['a'], $w);
            $this->p = 1;
            $z++;
            [$k, $j] = [1, 2];
        }
        $x = 5;
        $z = 6;
        $u = 7;
        return 1;
    }
    /** @param int<0,max> $n */
    function b(int $n, array $l): int
    {
        $x = 1;
        if ($n < 0) {
            $x = 2;
        }
        $x = 3;
        $y = 4;
        if ($n < 0) {
            die;
        }
        return $x;
    }
    /** @param int<0,max> $n */
    function c(int $n): int
    {
        $x = 1;
        if ($n < 0) {
            exec('x');
        } else {
            $x = 2;
        }
        return 3;
    }
}
