<?php

namespace DeadWrites\Kinds;

function use_(mixed ...$x): void
{
    echo count($x);
}
class A
{
    /** @param array<string,int> $m */
    function f(array $m): void
    {
        foreach ($m as $k => $v) {
            echo $v;
        }
        foreach ($m as $v2) {
            echo 1;
        }
        foreach ($m as $k3 => $v3) {
            $k3 = 1;
            echo $k3, $v3;
        }
        foreach ($m as $v4) {
            $v4 = 2;
            echo $v4;
        }
        foreach ($m as $k5 => $v5) {
            $z = $k5 . 'x';
            echo $v5;
        }
        foreach ($m as $_k => $v6) {
            echo $v6;
        }
    }
    function steps(int $n): int
    {
        $i = 0;
        echo $i;
        $i++;
        $j = 0;
        echo $j;
        --$j;
        $k = 0;
        echo $k;
        $k++;
        $k = 5;
        echo $k;
        $a = 1;
        $b = $a + 1;
        $c = $b;
        $q = $n;
        $q++;
        return $n++;
    }
    function flow(int $n): int
    {
        $a = 1;
        while (rand() > 3) {
            $a = $a + 1;
        }
        $b = 1;
        while (rand() > 3) {
            $b++;
        }
        $c = 0;
        foreach ([1, 2] as $x) {
            $c = $c + $x;
        }
        $s = '';
        foreach ([1, 2] as $x) {
            $s .= $x;
        }
        return $n;
    }
    function red(bool $b): int
    {
        $x = 1;
        if ($b) {
            $x = 1;
            echo $x;
        }
        $x = 1;
        echo $x;
        $arr = ['a' => 1, 'b' => 2];
        $arr['a'] = 1;
        echo $arr['a'];
        $n = null;
        if ($b) {
            $n = null;
        }
        use_($n, $arr);
        $e = [];
        $e = [];
        use_($e);
        return $x;
    }
    /** @param 1 $p */
    function red2(int $p): int
    {
        $p = 1;
        return $p;
    }
    function items(): int
    {
        $a = ['x' => 1, 'y' => 2, 'z' => 3];
        $a['y'] = 4;
        echo $a['x'], $a['y'];
        $l = [1, 2, 3];
        echo $l[0];
        $un = ['q' => 1];
        $w = ['q' => $a['x'], 'r' => 2];
        return $w['r'];
    }
    /** @param array<int,int> $m */
    function loops(array $m, int $p, int $k): int
    {
        $v = 10;
        foreach ($m as $v) {
            echo $v;
        }
        foreach ($m as $k => $t) {
            echo $k, $t;
        }
        $i = 3;
        echo $i;
        for ($i = 0; $i < 10; $i++) {
            echo 1;
        }
        foreach ($m as $p) {
            echo $p;
        }
        foreach ($m as $s1) {
            echo $s1;
        }
        foreach ($m as $s1) {
            echo $s1;
        }
        return $v + $i + $k + $p;
    }
    function c(): void
    {
        try {
            use_(1);
        } catch (\Exception $e) {
        }
        try {
            use_(1);
        } catch (\Exception $e) {
            $m = $e;
        }
        [$a, $b] = [1, 2];
        echo $a;
        [$c, $d] = [1, 2];
        echo $c;
        $d = 4;
        echo $d;
        $never = 1;
        $never = 2;
        $f = function () use ($a) {
            $g = $a;
        };
        $f();
        $r = $x = 5;
        echo $r;
        echo $y = 7;
    }
}
